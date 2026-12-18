package employee

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/httpx"
)

type placementChange struct {
	EmployeeID int64  `json:"employee_id"`
	WorkBaseID *int64 `json:"work_base_id"`
}

func (h *handler) placement(w http.ResponseWriter, r *http.Request) {
	bases, err := auth.AllowedWorkBases(r.Context(), h.deps.DB, auth.PrincipalFrom(r.Context()))
	if err != nil {
		h.fail(w, err, "Gagal memuat work base.")
		return
	}
	columns := make([]httpx.H, 0, len(bases)+1)
	columns = append(columns, httpx.H{"key": "unplaced", "code": "", "name": "Belum Ditempatkan"})
	for _, base := range bases {
		columns = append(columns, httpx.H{"key": base.ID, "code": base.Code, "name": base.Name})
	}

	rows, err := h.deps.DB.QueryContext(r.Context(), `SELECT e.id, e.employee_code, e.name, e.nip,
			w.work_base_id, d.name, p.name, w.employment_status,
			EXISTS (SELECT 1 FROM employee_work_histories x
			        WHERE x.employee_id = e.id AND x.work_base_id IS NOT NULL AND x.deleted_at IS NULL) AS has_base
		FROM employees e
		LEFT JOIN employee_work_histories w ON w.id = (
			SELECT w2.id FROM employee_work_histories w2
			WHERE w2.employee_id = e.id AND w2.deleted_at IS NULL
			ORDER BY (w2.end_date IS NULL) DESC, w2.start_date DESC, w2.id DESC LIMIT 1)
		LEFT JOIN departments d ON d.id = w.department_id
		LEFT JOIN positions p ON p.id = w.position_id
		WHERE e.deleted_at IS NULL
		ORDER BY e.name, e.id`)
	if err != nil {
		h.fail(w, err, "Gagal memuat papan penempatan.")
		return
	}
	defer rows.Close()

	employees := make([]httpx.H, 0, 64)
	for rows.Next() {
		var id int64
		var code, name string
		var nip sql.NullString
		var workBaseID sql.NullInt64
		var department, position, employment sql.NullString
		var hasBase bool
		if err := rows.Scan(&id, &code, &name, &nip, &workBaseID, &department, &position,
			&employment, &hasBase); err != nil {
			h.fail(w, err, "Gagal membaca papan penempatan.")
			return
		}
		key := "unplaced"
		if workBaseID.Valid {
			key = itoa(workBaseID.Int64)
		}
		employees = append(employees, httpx.H{
			"id": id, "employee_code": code, "name": name, "nip": nullString(nip),
			"placement_key": key, "work_base_id": nullInt(workBaseID),
			"department_name": nullString(department), "position_name": nullString(position),
			"employment_status": nullString(employment),
			"has_work_base":     hasBase,
		})
	}
	httpx.Data(w, httpx.H{"columns": columns, "employees": employees})
}

func (h *handler) savePlacement(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Changes []placementChange `json:"changes"`
	}
	if !decode(w, r, &body) {
		return
	}
	if len(body.Changes) == 0 {
		httpx.FieldError(w, map[string]string{"changes": "Tidak ada perubahan yang dikirim."})
		return
	}
	if len(body.Changes) > 500 {
		httpx.FieldError(w, map[string]string{"changes": "Maksimal 500 karyawan per permintaan."})
		return
	}

	fields := map[string]string{}
	seen := map[int64]bool{}
	for i, change := range body.Changes {
		prefix := "changes." + itoa(int64(i)) + "."
		if change.EmployeeID <= 0 {
			fields[prefix+"employee_id"] = "Karyawan tidak valid."
			continue
		}
		if seen[change.EmployeeID] {
			fields[prefix+"employee_id"] = "Karyawan dikirim lebih dari sekali."
		}
		seen[change.EmployeeID] = true
		if change.WorkBaseID == nil || *change.WorkBaseID <= 0 {
			fields[prefix+"work_base_id"] = "Work base tujuan wajib dipilih."
			continue
		}
		if err := h.ensureWorkBase(r, *change.WorkBaseID); err != nil {
			fields[prefix+"work_base_id"] = "Work base di luar akses akun."
		}
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	updated, created, unchanged := 0, 0, 0
	today := time.Now().In(h.deps.Cfg.Location()).Format("2006-01-02")
	for i, change := range body.Changes {
		prefix := "changes." + itoa(int64(i)) + "."
		var employeeExists int
		if err := tx.QueryRowContext(r.Context(),
			`SELECT COUNT(*) FROM employees WHERE id = $1 AND deleted_at IS NULL`,
			change.EmployeeID).Scan(&employeeExists); err != nil {
			h.fail(w, err, "Gagal memeriksa karyawan.")
			return
		}
		if employeeExists == 0 {
			fields[prefix+"employee_id"] = "Karyawan tidak ditemukan."
			continue
		}

		var hasBase int
		if err := tx.QueryRowContext(r.Context(),
			`SELECT COUNT(*) FROM employee_work_histories
			 WHERE employee_id = $1 AND work_base_id IS NOT NULL AND deleted_at IS NULL`,
			change.EmployeeID).Scan(&hasBase); err != nil {
			h.fail(w, err, "Gagal memeriksa penempatan karyawan.")
			return
		}
		if hasBase > 0 {
			fields[prefix+"work_base_id"] = "Karyawan sudah pernah ditempatkan. Pindahkan lewat Pengelolaan Karyawan."
			continue
		}

		var historyID int64
		var currentBase sql.NullInt64
		err := tx.QueryRowContext(r.Context(), `SELECT id, work_base_id
			FROM employee_work_histories WHERE employee_id = $1 AND deleted_at IS NULL
			ORDER BY (end_date IS NULL) DESC, start_date DESC, id DESC LIMIT 1`,
			change.EmployeeID).Scan(&historyID, &currentBase)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			if _, err := tx.ExecContext(r.Context(), `INSERT INTO employee_work_histories
				(uuid, employee_id, work_base_id, start_date, tenure_start_date, change_reason,
				 created_by, updated_by)
				VALUES (gen_random_uuid()::text, $1, $2, $3, $4, 'initial', $5, $6)`,
				change.EmployeeID, *change.WorkBaseID, today, today, actorID(r), actorID(r)); err != nil {
				h.fail(w, err, "Gagal membuat penempatan karyawan.")
				return
			}
			created++
		case err != nil:
			h.fail(w, err, "Gagal memuat penempatan karyawan.")
			return
		default:
			if currentBase.Valid {
				unchanged++
				continue
			}
			if _, err := tx.ExecContext(r.Context(), `UPDATE employee_work_histories
				SET work_base_id = $1, updated_by = $2, updated_at = NOW()
				WHERE id = $3`, *change.WorkBaseID, actorID(r), historyID); err != nil {
				h.fail(w, err, "Gagal menyimpan penempatan karyawan.")
				return
			}
			updated++
		}
		if err := h.record(r, tx, "update", "employee_work_history", change.EmployeeID,
			httpx.H{"work_base_id": nil}, httpx.H{"work_base_id": *change.WorkBaseID}); err != nil {
			h.fail(w, err, "Gagal mencatat audit penempatan.")
			return
		}
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan penempatan.")
		return
	}
	httpx.Data(w, httpx.H{"summary": httpx.H{
		"updated": updated, "created": created, "unchanged": unchanged, "failed": 0,
	}})
}

func itoa(value int64) string {
	return strconv.FormatInt(value, 10)
}
