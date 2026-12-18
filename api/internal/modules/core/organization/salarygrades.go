package organization

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/hris-majalengka/api/internal/httpx"
)

var salaryGradeCodePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{1,49}$`)

type salaryGradeRow struct {
	ID            int64
	UUID          string
	Code          string
	Name          string
	MinSalary     float64
	MaxSalary     float64
	Description   sql.NullString
	IsActive      bool
	SortOrder     int
	CreatedAt     sql.NullTime
	UpdatedAt     sql.NullTime
	UpdatedBy     sql.NullInt64
	UpdatedByName sql.NullString
	PositionCount int
	EmployeeCount int
}

type salaryGradePayload struct {
	Code        *string  `json:"code"`
	Name        *string  `json:"name"`
	MinSalary   *float64 `json:"min_salary"`
	MaxSalary   *float64 `json:"max_salary"`
	Description *string  `json:"description"`
	IsActive    *bool    `json:"is_active"`
	SortOrder   *int     `json:"sort_order"`
}

type salaryGradeInput struct {
	Code        string
	Name        string
	MinSalary   float64
	MaxSalary   float64
	Description *string
	IsActive    bool
	SortOrder   int
}

const salaryGradeSelect = `SELECT sg.id, sg.uuid, sg.code, sg.name, sg.min_salary, sg.max_salary,
		sg.description, sg.is_active, sg.sort_order, sg.created_at, sg.updated_at,
		sg.updated_by, u.name,
		(SELECT COUNT(*) FROM positions p
		 WHERE p.salary_grade_id = sg.id AND p.deleted_at IS NULL) AS position_count,
		(SELECT COUNT(*) FROM employee_work_histories h
		 WHERE h.salary_grade_id = sg.id) AS employee_count
	FROM salary_grades sg
	LEFT JOIN users u ON u.id = sg.updated_by`

func (h *handler) readSalaryGrade(ctx context.Context, id int64) (*salaryGradeRow, error) {
	row := &salaryGradeRow{}
	err := h.deps.DB.QueryRowContext(ctx, salaryGradeSelect+` WHERE sg.id = $1 AND sg.deleted_at IS NULL`, id).
		Scan(&row.ID, &row.UUID, &row.Code, &row.Name, &row.MinSalary, &row.MaxSalary,
			&row.Description, &row.IsActive, &row.SortOrder, &row.CreatedAt, &row.UpdatedAt,
			&row.UpdatedBy, &row.UpdatedByName, &row.PositionCount, &row.EmployeeCount)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (h *handler) salaryGradeDTO(row *salaryGradeRow) httpx.H {
	var updatedBy any
	if row.UpdatedBy.Valid {
		updatedBy = httpx.H{"id": row.UpdatedBy.Int64, "name": row.UpdatedByName.String}
	}
	return httpx.H{
		"id":             row.ID,
		"uuid":           row.UUID,
		"code":           row.Code,
		"name":           row.Name,
		"min_salary":     row.MinSalary,
		"max_salary":     row.MaxSalary,
		"description":    nullString(row.Description),
		"is_active":      row.IsActive,
		"sort_order":     row.SortOrder,
		"position_count": row.PositionCount,
		"employee_count": row.EmployeeCount,
		"created_at":     nullTime(row.CreatedAt, h.deps.Cfg.Location()),
		"updated_at":     nullTime(row.UpdatedAt, h.deps.Cfg.Location()),
		"updated_by":     updatedBy,
	}
}

func (h *handler) listSalaryGrades(w http.ResponseWriter, r *http.Request) {
	page := readPagination(r)
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if utf8.RuneCountInString(search) > 100 {
		httpx.FieldError(w, map[string]string{"search": "Pencarian maksimal 100 karakter."})
		return
	}
	status, ok := statusClause("sg", r.URL.Query().Get("status"))
	if !ok {
		httpx.FieldError(w, map[string]string{"status": "Status hanya active atau inactive."})
		return
	}

	where := `sg.deleted_at IS NULL` + status
	args := []any{}
	if search != "" {
		mark := nextMark(&args, likePattern(search))
		where += ` AND (sg.code ILIKE ` + mark + ` OR sg.name ILIKE ` + mark + `)`
	}

	var total int
	if err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM salary_grades sg WHERE `+where, args...).Scan(&total); err != nil {
		h.fail(w, err, "Gagal menghitung golongan gaji.")
		return
	}

	limit := nextMark(&args, page.PerPage)
	offset := nextMark(&args, page.Offset)
	rows, err := h.deps.DB.QueryContext(r.Context(), salaryGradeSelect+` WHERE `+where+
		` ORDER BY sg.sort_order, sg.name, sg.id LIMIT `+limit+` OFFSET `+offset,
		args...)
	if err != nil {
		h.fail(w, err, "Gagal memuat golongan gaji.")
		return
	}
	defer rows.Close()

	items := make([]httpx.H, 0, page.PerPage)
	for rows.Next() {
		row := &salaryGradeRow{}
		if err := rows.Scan(&row.ID, &row.UUID, &row.Code, &row.Name, &row.MinSalary,
			&row.MaxSalary, &row.Description, &row.IsActive, &row.SortOrder, &row.CreatedAt,
			&row.UpdatedAt, &row.UpdatedBy, &row.UpdatedByName, &row.PositionCount,
			&row.EmployeeCount); err != nil {
			h.fail(w, err, "Gagal membaca golongan gaji.")
			return
		}
		items = append(items, h.salaryGradeDTO(row))
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca golongan gaji.")
		return
	}
	httpx.Page(w, items, page.meta(total))
}

func (h *handler) getSalaryGrade(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Golongan gaji tidak ditemukan.")
		return
	}
	row, err := h.readSalaryGrade(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Golongan gaji tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat golongan gaji.")
		return
	}
	httpx.Data(w, h.salaryGradeDTO(row))
}

func (h *handler) validateSalaryGrade(ctx context.Context, raw salaryGradePayload, existing *salaryGradeRow, create bool) (salaryGradeInput, map[string]string, error) {
	fields := map[string]string{}
	in := salaryGradeInput{IsActive: true}
	if existing != nil {
		in = salaryGradeInput{
			Code:        existing.Code,
			Name:        existing.Name,
			MinSalary:   existing.MinSalary,
			MaxSalary:   existing.MaxSalary,
			Description: nil,
			IsActive:    existing.IsActive,
			SortOrder:   existing.SortOrder,
		}
		if existing.Description.Valid {
			value := existing.Description.String
			in.Description = &value
		}
	}

	if raw.Code != nil {
		code := strings.ToUpper(strings.TrimSpace(*raw.Code))
		switch {
		case !salaryGradeCodePattern.MatchString(code):
			fields["code"] = "Kode 2–50 karakter: huruf besar, angka, garis bawah, dan tanda hubung."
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
			fields["name"] = "Nama golongan wajib diisi."
		case utf8.RuneCountInString(name) > 200:
			fields["name"] = "Nama golongan maksimal 200 karakter."
		default:
			in.Name = name
		}
	} else if create {
		fields["name"] = "Nama golongan wajib diisi."
	}

	if raw.MinSalary != nil {
		in.MinSalary = *raw.MinSalary
	} else if create {
		fields["min_salary"] = "Gaji minimum wajib diisi."
	}
	if raw.MaxSalary != nil {
		in.MaxSalary = *raw.MaxSalary
	} else if create {
		fields["max_salary"] = "Gaji maksimum wajib diisi."
	}
	if in.MinSalary < 0 {
		fields["min_salary"] = "Gaji minimum tidak boleh negatif."
	}
	if in.MaxSalary < 0 {
		fields["max_salary"] = "Gaji maksimum tidak boleh negatif."
	}
	if in.MinSalary > in.MaxSalary {
		fields["max_salary"] = "Gaji maksimum harus lebih besar atau sama dengan minimum."
	}

	if raw.Description != nil {
		value := strings.TrimSpace(*raw.Description)
		if value == "" {
			in.Description = nil
		} else if utf8.RuneCountInString(value) > 2000 {
			fields["description"] = "Deskripsi maksimal 2000 karakter."
		} else {
			in.Description = &value
		}
	}
	if raw.SortOrder != nil {
		if *raw.SortOrder < 0 || *raw.SortOrder > 9999 {
			fields["sort_order"] = "Urutan harus 0–9999."
		} else {
			in.SortOrder = *raw.SortOrder
		}
	}
	if raw.IsActive != nil {
		in.IsActive = *raw.IsActive
	}

	if in.Code != "" && len(fields) == 0 {
		var used int
		query := `SELECT COUNT(*) FROM salary_grades WHERE code = $1 AND deleted_at IS NULL`
		args := []any{in.Code}
		if existing != nil {
			query += ` AND id <> ` + nextMark(&args, existing.ID)
		}
		if err := h.deps.DB.QueryRowContext(ctx, query, args...).Scan(&used); err != nil {
			return in, nil, err
		}
		if used > 0 {
			fields["code"] = "Kode sudah dipakai golongan lain."
		}
	}

	if len(fields) > 0 {
		return in, fields, nil
	}
	return in, nil, nil
}

func (h *handler) createSalaryGrade(w http.ResponseWriter, r *http.Request) {
	var raw salaryGradePayload
	if !decode(w, r, &raw) {
		return
	}
	in, fields, err := h.validateSalaryGrade(r.Context(), raw, nil, true)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa golongan gaji.")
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

	var id int64
	err = tx.QueryRowContext(r.Context(), `INSERT INTO salary_grades
		(uuid, code, name, min_salary, max_salary, description, is_active, sort_order, created_by, updated_by)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
		in.Code, in.Name, in.MinSalary, in.MaxSalary, in.Description, in.IsActive,
		in.SortOrder, actorID(r), actorID(r)).Scan(&id)
	if err != nil {
		h.fail(w, err, "Gagal menyimpan golongan gaji.")
		return
	}
	if err := h.record(r, tx, "create", "salary_grade", id, nil, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit golongan gaji.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan golongan gaji.")
		return
	}

	row, err := h.readSalaryGrade(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat golongan gaji.")
		return
	}
	httpx.Created(w, h.salaryGradeDTO(row))
}

func (h *handler) updateSalaryGrade(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Golongan gaji tidak ditemukan.")
		return
	}
	existing, err := h.readSalaryGrade(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Golongan gaji tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat golongan gaji.")
		return
	}

	var raw salaryGradePayload
	if !decode(w, r, &raw) {
		return
	}
	in, fields, err := h.validateSalaryGrade(r.Context(), raw, existing, false)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa golongan gaji.")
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

	if _, err := tx.ExecContext(r.Context(), `UPDATE salary_grades SET
		name = $1, min_salary = $2, max_salary = $3, description = $4, is_active = $5,
		sort_order = $6, updated_by = $7, updated_at = NOW()
		WHERE id = $8 AND deleted_at IS NULL`,
		in.Name, in.MinSalary, in.MaxSalary, in.Description, in.IsActive, in.SortOrder,
		actorID(r), id); err != nil {
		h.fail(w, err, "Gagal menyimpan golongan gaji.")
		return
	}
	if err := h.record(r, tx, "update", "salary_grade", id, existing, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit golongan gaji.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan golongan gaji.")
		return
	}

	row, err := h.readSalaryGrade(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat golongan gaji.")
		return
	}
	httpx.Data(w, h.salaryGradeDTO(row))
}

func (h *handler) deleteSalaryGrade(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Golongan gaji tidak ditemukan.")
		return
	}
	existing, err := h.readSalaryGrade(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Golongan gaji tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat golongan gaji.")
		return
	}
	if existing.PositionCount > 0 {
		httpx.Error(w, http.StatusConflict, "in_use",
			"Golongan gaji masih dipakai jabatan. Lepaskan dari jabatan terlebih dahulu.")
		return
	}
	if existing.EmployeeCount > 0 {
		httpx.Error(w, http.StatusConflict, "in_use",
			"Golongan gaji masih dipakai riwayat karyawan. Nonaktifkan saja.")
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(),
		`UPDATE salary_grades SET deleted_at = NOW(), is_active = FALSE, updated_by = $1, updated_at = NOW()
		 WHERE id = $2`, actorID(r), id); err != nil {
		h.fail(w, err, "Gagal menghapus golongan gaji.")
		return
	}
	if err := h.record(r, tx, "delete", "salary_grade", id, existing, nil); err != nil {
		h.fail(w, err, "Gagal mencatat audit golongan gaji.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menghapus golongan gaji.")
		return
	}
	httpx.OK(w, "Golongan gaji dihapus.")
}
