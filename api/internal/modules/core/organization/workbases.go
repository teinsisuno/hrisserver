package organization

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hris-majalengka/api/internal/httpx"
)

var workBaseCodePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9-]{1,19}$`)

var workBaseTypes = map[string]bool{
	"plant": true, "office": true, "warehouse": true, "client": true, "other": true,
}

var errLastActive = errors.New("work base aktif terakhir")

type workBaseRow struct {
	ID            int64
	UUID          string
	BranchID      int64
	Code          string
	Name          string
	Type          string
	Address       sql.NullString
	Timezone      string
	IsPrimary     bool
	IsActive      bool
	SortOrder     int
	CreatedAt     sql.NullTime
	UpdatedAt     sql.NullTime
	UpdatedBy     sql.NullInt64
	UpdatedByName sql.NullString
	PointCount    int
	EmployeeCount int
}

type workBasePayload struct {
	Code      *string `json:"code"`
	Name      *string `json:"name"`
	Type      *string `json:"type"`
	Address   *string `json:"address"`
	Timezone  *string `json:"timezone"`
	IsPrimary *bool   `json:"is_primary"`
	IsActive  *bool   `json:"is_active"`
	SortOrder *int    `json:"sort_order"`
}

type workBaseInput struct {
	Code      string
	Name      string
	Type      string
	Address   *string
	Timezone  string
	IsPrimary bool
	IsActive  bool
	SortOrder int
}

const workBaseSelect = `SELECT w.id, w.uuid, w.branch_id, w.code, w.name, w.type, w.address,
		w.timezone, w.is_primary, w.is_active, w.sort_order, w.created_at, w.updated_at,
		w.updated_by, u.name,
		(SELECT COUNT(*) FROM work_base_points p
		 WHERE p.work_base_id = w.id AND p.deleted_at IS NULL) AS point_count,
		(SELECT COUNT(DISTINCT h.employee_id) FROM employee_work_histories h
		 JOIN employees e ON e.id = h.employee_id
		 WHERE h.work_base_id = w.id AND h.end_date IS NULL
		   AND e.deleted_at IS NULL AND e.is_active = TRUE) AS employee_count
	FROM work_bases w
	LEFT JOIN users u ON u.id = w.updated_by`

func (h *handler) branchInfo(ctx context.Context) (int64, string, error) {
	var id int64
	var timezone string
	err := h.deps.DB.QueryRowContext(ctx,
		`SELECT id, COALESCE(NULLIF(timezone, ''), 'Asia/Jakarta') FROM branch ORDER BY id LIMIT 1`).
		Scan(&id, &timezone)
	return id, timezone, err
}

func (h *handler) readWorkBase(ctx context.Context, id int64) (*workBaseRow, error) {
	row := &workBaseRow{}
	err := h.deps.DB.QueryRowContext(ctx, workBaseSelect+` WHERE w.id = $1 AND w.deleted_at IS NULL`, id).
		Scan(&row.ID, &row.UUID, &row.BranchID, &row.Code, &row.Name, &row.Type, &row.Address,
			&row.Timezone, &row.IsPrimary, &row.IsActive, &row.SortOrder, &row.CreatedAt,
			&row.UpdatedAt, &row.UpdatedBy, &row.UpdatedByName, &row.PointCount, &row.EmployeeCount)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (h *handler) workBaseDTO(row *workBaseRow) httpx.H {
	var updatedBy any
	if row.UpdatedBy.Valid {
		updatedBy = httpx.H{"id": row.UpdatedBy.Int64, "name": row.UpdatedByName.String}
	}
	return httpx.H{
		"id":             row.ID,
		"uuid":           row.UUID,
		"branch_id":      row.BranchID,
		"code":           row.Code,
		"name":           row.Name,
		"type":           row.Type,
		"address":        nullString(row.Address),
		"timezone":       row.Timezone,
		"is_primary":     row.IsPrimary,
		"is_active":      row.IsActive,
		"sort_order":     row.SortOrder,
		"point_count":    row.PointCount,
		"employee_count": row.EmployeeCount,
		"created_at":     nullTime(row.CreatedAt, h.deps.Cfg.Location()),
		"updated_at":     nullTime(row.UpdatedAt, h.deps.Cfg.Location()),
		"updated_by":     updatedBy,
	}
}

func (h *handler) listWorkBases(w http.ResponseWriter, r *http.Request) {
	page := readPagination(r)
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if utf8.RuneCountInString(search) > 100 {
		httpx.FieldError(w, map[string]string{"search": "Pencarian maksimal 100 karakter."})
		return
	}
	status, ok := statusClause("w", r.URL.Query().Get("status"))
	if !ok {
		httpx.FieldError(w, map[string]string{"status": "Status hanya active atau inactive."})
		return
	}

	where := `w.deleted_at IS NULL` + status
	args := []any{}
	if search != "" {
		mark := nextMark(&args, likePattern(search))
		where += ` AND (w.code ILIKE ` + mark + ` OR w.name ILIKE ` + mark + `)`
	}

	var total int
	if err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM work_bases w WHERE `+where, args...).Scan(&total); err != nil {
		h.fail(w, err, "Gagal menghitung work base.")
		return
	}

	limit := nextMark(&args, page.PerPage)
	offset := nextMark(&args, page.Offset)
	rows, err := h.deps.DB.QueryContext(r.Context(), workBaseSelect+` WHERE `+where+
		` ORDER BY w.is_primary DESC, w.sort_order, w.name, w.id LIMIT `+limit+` OFFSET `+offset,
		args...)
	if err != nil {
		h.fail(w, err, "Gagal memuat work base.")
		return
	}
	defer rows.Close()

	items := make([]httpx.H, 0, page.PerPage)
	for rows.Next() {
		row := &workBaseRow{}
		if err := rows.Scan(&row.ID, &row.UUID, &row.BranchID, &row.Code, &row.Name, &row.Type,
			&row.Address, &row.Timezone, &row.IsPrimary, &row.IsActive, &row.SortOrder,
			&row.CreatedAt, &row.UpdatedAt, &row.UpdatedBy, &row.UpdatedByName,
			&row.PointCount, &row.EmployeeCount); err != nil {
			h.fail(w, err, "Gagal membaca work base.")
			return
		}
		items = append(items, h.workBaseDTO(row))
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca work base.")
		return
	}
	httpx.Page(w, items, page.meta(total))
}

func (h *handler) getWorkBase(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Work base tidak ditemukan.")
		return
	}
	row, err := h.readWorkBase(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Work base tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat work base.")
		return
	}
	httpx.Data(w, h.workBaseDTO(row))
}

func (h *handler) validateWorkBase(ctx context.Context, raw workBasePayload, existing *workBaseRow,
	branchID int64, branchTZ string, create bool) (workBaseInput, map[string]string, error) {
	fields := map[string]string{}
	in := workBaseInput{Type: "plant", IsActive: true, Timezone: branchTZ}

	if existing != nil {
		in = workBaseInput{
			Code:      existing.Code,
			Name:      existing.Name,
			Type:      existing.Type,
			Address:   nil,
			Timezone:  existing.Timezone,
			IsPrimary: existing.IsPrimary,
			IsActive:  existing.IsActive,
			SortOrder: existing.SortOrder,
		}
		if existing.Address.Valid {
			address := existing.Address.String
			in.Address = &address
		}
	}

	if raw.Code != nil {
		code := strings.ToUpper(strings.TrimSpace(*raw.Code))
		switch {
		case !workBaseCodePattern.MatchString(code):
			fields["code"] = "Kode 2–20 karakter: huruf besar, angka, dan tanda hubung."
		case existing != nil && code != existing.Code:
			fields["code"] = "Kode tidak dapat diubah."
		default:
			in.Code = code
		}
	} else if create {
		fields["code"] = "Kode wajib diisi."
	}

	if raw.Name != nil {
		name := strings.TrimSpace(*raw.Name)
		switch {
		case name == "":
			fields["name"] = "Nama wajib diisi."
		case utf8.RuneCountInString(name) > 255:
			fields["name"] = "Nama maksimal 255 karakter."
		default:
			in.Name = name
		}
	} else if create {
		fields["name"] = "Nama wajib diisi."
	}

	if raw.Type != nil {
		kind := strings.ToLower(strings.TrimSpace(*raw.Type))
		if !workBaseTypes[kind] {
			fields["type"] = "Tipe work base tidak dikenal."
		} else {
			in.Type = kind
		}
	}

	if raw.Address != nil {
		address := strings.TrimSpace(*raw.Address)
		if address == "" {
			in.Address = nil
		} else if utf8.RuneCountInString(address) > 2000 {
			fields["address"] = "Alamat maksimal 2000 karakter."
		} else {
			in.Address = &address
		}
	}

	if raw.Timezone != nil {
		timezone := strings.TrimSpace(*raw.Timezone)
		if timezone == "" {
			timezone = branchTZ
		}
		if _, err := time.LoadLocation(timezone); err != nil {
			fields["timezone"] = "Zona waktu tidak dikenal."
		} else {
			in.Timezone = timezone
		}
	}

	if raw.IsPrimary != nil {
		in.IsPrimary = *raw.IsPrimary
	}
	if raw.IsActive != nil {
		in.IsActive = *raw.IsActive
	}
	if !in.IsActive {
		in.IsPrimary = false
	}

	if raw.SortOrder != nil {
		if *raw.SortOrder < 0 || *raw.SortOrder > 9999 {
			fields["sort_order"] = "Urutan harus 0–9999."
		} else {
			in.SortOrder = *raw.SortOrder
		}
	}

	if in.Code != "" && len(fields) == 0 {
		var used int
		query := `SELECT COUNT(*) FROM work_bases
			WHERE branch_id = $1 AND code = $2 AND deleted_at IS NULL`
		args := []any{branchID, in.Code}
		if existing != nil {
			query += ` AND id <> ` + nextMark(&args, existing.ID)
		}
		if err := h.deps.DB.QueryRowContext(ctx, query, args...).Scan(&used); err != nil {
			return in, nil, err
		}
		if used > 0 {
			fields["code"] = "Kode sudah dipakai work base lain."
		}
	}

	if len(fields) > 0 {
		return in, fields, nil
	}
	return in, nil, nil
}

func (h *handler) createWorkBase(w http.ResponseWriter, r *http.Request) {
	var raw workBasePayload
	if !decode(w, r, &raw) {
		return
	}
	branchID, branchTZ, err := h.branchInfo(r.Context())
	if err != nil {
		h.fail(w, err, "Gagal membaca identitas cabang.")
		return
	}
	in, fields, err := h.validateWorkBase(r.Context(), raw, nil, branchID, branchTZ, true)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa work base.")
		return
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

	var active int
	if err := tx.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM work_bases WHERE branch_id = $1 AND is_active = TRUE AND deleted_at IS NULL`,
		branchID).Scan(&active); err != nil {
		h.fail(w, err, "Gagal memeriksa work base aktif.")
		return
	}
	if active == 0 {
		in.IsPrimary = true
	}
	if in.IsPrimary {
		if _, err := tx.ExecContext(r.Context(),
			`UPDATE work_bases SET is_primary = FALSE WHERE branch_id = $1 AND is_primary = TRUE`, branchID); err != nil {
			h.fail(w, err, "Gagal mengatur work base utama.")
			return
		}
	}

	var id int64
	err = tx.QueryRowContext(r.Context(), `INSERT INTO work_bases
		(uuid, branch_id, code, name, type, address, timezone, is_primary, is_active, sort_order, created_by, updated_by)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id`,
		branchID, in.Code, in.Name, in.Type, in.Address, in.Timezone, in.IsPrimary, in.IsActive,
		in.SortOrder, actorID(r), actorID(r)).Scan(&id)
	if err != nil {
		h.fail(w, err, "Gagal menyimpan work base.")
		return
	}
	if err := h.record(r, tx, "create", "work_base", id, nil, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit work base.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan work base.")
		return
	}

	row, err := h.readWorkBase(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat work base baru.")
		return
	}
	httpx.Created(w, h.workBaseDTO(row))
}

func (h *handler) updateWorkBase(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Work base tidak ditemukan.")
		return
	}
	existing, err := h.readWorkBase(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Work base tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat work base.")
		return
	}

	var raw workBasePayload
	if !decode(w, r, &raw) {
		return
	}
	branchID, branchTZ, err := h.branchInfo(r.Context())
	if err != nil {
		h.fail(w, err, "Gagal membaca identitas cabang.")
		return
	}
	in, fields, err := h.validateWorkBase(r.Context(), raw, existing, branchID, branchTZ, false)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa work base.")
		return
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	if existing.IsActive && !in.IsActive {
		var others int
		if err := h.deps.DB.QueryRowContext(r.Context(),
			`SELECT COUNT(*) FROM work_bases
			 WHERE branch_id = $1 AND is_active = TRUE AND deleted_at IS NULL AND id <> $2`,
			branchID, id).Scan(&others); err != nil {
			h.fail(w, err, "Gagal memeriksa work base aktif.")
			return
		}
		if others == 0 {
			httpx.Error(w, http.StatusConflict, "last_active",
				"Tidak dapat menonaktifkan work base aktif terakhir.")
			return
		}
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	if in.IsPrimary {
		if _, err := tx.ExecContext(r.Context(),
			`UPDATE work_bases SET is_primary = FALSE WHERE branch_id = $1 AND id <> $2 AND is_primary = TRUE`,
			branchID, id); err != nil {
			h.fail(w, err, "Gagal mengatur work base utama.")
			return
		}
	}

	if _, err := tx.ExecContext(r.Context(), `UPDATE work_bases SET
		name = $1, type = $2, address = $3, timezone = $4, is_primary = $5, is_active = $6,
		sort_order = $7, updated_by = $8, updated_at = NOW()
		WHERE id = $9 AND deleted_at IS NULL`,
		in.Name, in.Type, in.Address, in.Timezone, in.IsPrimary, in.IsActive,
		in.SortOrder, actorID(r), id); err != nil {
		h.fail(w, err, "Gagal menyimpan work base.")
		return
	}
	if err := h.ensurePrimary(r.Context(), tx, branchID); err != nil {
		h.fail(w, err, "Gagal mengatur work base utama.")
		return
	}
	if err := h.record(r, tx, "update", "work_base", id, existing, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit work base.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan work base.")
		return
	}

	row, err := h.readWorkBase(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat work base.")
		return
	}
	httpx.Data(w, h.workBaseDTO(row))
}

func (h *handler) ensurePrimary(ctx context.Context, tx *sql.Tx, branchID int64) error {
	var primary int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM work_bases
		 WHERE branch_id = $1 AND is_primary = TRUE AND is_active = TRUE AND deleted_at IS NULL`,
		branchID).Scan(&primary); err != nil {
		return err
	}
	if primary > 0 {
		return nil
	}
	_, err := tx.ExecContext(ctx, `UPDATE work_bases SET is_primary = TRUE
		WHERE id = (
			SELECT id FROM work_bases
			WHERE branch_id = $1 AND is_active = TRUE AND deleted_at IS NULL
			ORDER BY sort_order, name, id LIMIT 1
		)`, branchID)
	return err
}

func (h *handler) deleteWorkBase(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Work base tidak ditemukan.")
		return
	}
	existing, err := h.readWorkBase(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Work base tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat work base.")
		return
	}

	var histories, usersAssigned int
	if err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM employee_work_histories WHERE work_base_id = $1`, id).Scan(&histories); err != nil {
		h.fail(w, err, "Gagal memeriksa pemakaian work base.")
		return
	}
	if histories > 0 {
		httpx.Error(w, http.StatusConflict, "in_use",
			"Work base masih dipakai riwayat karyawan. Nonaktifkan saja.")
		return
	}
	if err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM user_work_bases WHERE work_base_id = $1`, id).Scan(&usersAssigned); err != nil {
		h.fail(w, err, "Gagal memeriksa pemakaian work base.")
		return
	}
	if usersAssigned > 0 {
		httpx.Error(w, http.StatusConflict, "in_use",
			"Work base masih ditugaskan ke pengguna. Lepaskan penugasan terlebih dahulu.")
		return
	}

	branchID := existing.BranchID
	if err := h.checkLastActive(r.Context(), branchID, id); err != nil {
		if errors.Is(err, errLastActive) {
			httpx.Error(w, http.StatusConflict, "last_active",
				"Tidak dapat menghapus work base aktif terakhir.")
			return
		}
		h.fail(w, err, "Gagal memeriksa work base aktif.")
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(r.Context(),
		`UPDATE work_base_points SET deleted_at = NOW(), is_active = FALSE
		 WHERE work_base_id = $1 AND deleted_at IS NULL`, id); err != nil {
		h.fail(w, err, "Gagal menghapus titik absen work base.")
		return
	}
	if _, err := tx.ExecContext(r.Context(),
		`UPDATE work_bases SET deleted_at = NOW(), is_active = FALSE, is_primary = FALSE,
		 updated_by = $1, updated_at = NOW() WHERE id = $2`, actorID(r), id); err != nil {
		h.fail(w, err, "Gagal menghapus work base.")
		return
	}
	if err := h.ensurePrimary(r.Context(), tx, branchID); err != nil {
		h.fail(w, err, "Gagal mengatur work base utama.")
		return
	}
	if err := h.record(r, tx, "delete", "work_base", id, existing, nil); err != nil {
		h.fail(w, err, "Gagal mencatat audit work base.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menghapus work base.")
		return
	}
	httpx.OK(w, "Work base dihapus.")
}

func (h *handler) checkLastActive(ctx context.Context, branchID, excludeID int64) error {
	var active int
	if err := h.deps.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM work_bases
		 WHERE branch_id = $1 AND is_active = TRUE AND deleted_at IS NULL AND id <> $2`,
		branchID, excludeID).Scan(&active); err != nil {
		return err
	}
	if active == 0 {
		return errLastActive
	}
	return nil
}
