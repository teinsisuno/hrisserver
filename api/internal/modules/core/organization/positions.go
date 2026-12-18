package organization

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/hris-majalengka/api/internal/httpx"
)

var positionCodePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{1,49}$`)

type positionRow struct {
	ID                    int64
	UUID                  string
	DepartmentID          int64
	DepartmentName        string
	Code                  string
	Name                  string
	Description           sql.NullString
	JobGrade              sql.NullString
	SalaryGradeID         sql.NullInt64
	SalaryGradeCode       sql.NullString
	SalaryGradeName       sql.NullString
	ReportsToPositionID   sql.NullInt64
	ReportsToPositionName sql.NullString
	IsManagerial          bool
	MaxIncumbents         int
	Requirements          sql.NullString
	SortOrder             int
	IsActive              bool
	CreatedAt             sql.NullTime
	UpdatedAt             sql.NullTime
	UpdatedBy             sql.NullInt64
	UpdatedByName         sql.NullString
	EmployeeCount         int
}

type positionPayload struct {
	DepartmentID        *int64      `json:"department_id"`
	Code                *string     `json:"code"`
	Name                *string     `json:"name"`
	Description         *string     `json:"description"`
	JobGrade            *string     `json:"job_grade"`
	SalaryGradeID       nullableInt `json:"salary_grade_id"`
	ReportsToPositionID nullableInt `json:"reports_to_position_id"`
	IsManagerial        *bool       `json:"is_managerial"`
	MaxIncumbents       *int        `json:"max_incumbents"`
	Requirements        *string     `json:"requirements"`
	SortOrder           *int        `json:"sort_order"`
	IsActive            *bool       `json:"is_active"`
}

type positionInput struct {
	DepartmentID        int64
	Code                string
	Name                string
	Description         *string
	JobGrade            *string
	SalaryGradeID       *int64
	ReportsToPositionID *int64
	IsManagerial        bool
	MaxIncumbents       int
	Requirements        *string
	SortOrder           int
	IsActive            bool
}

const positionSelect = `SELECT p.id, p.uuid, p.department_id, d.name, p.code, p.name,
		p.description, p.job_grade, p.salary_grade_id, sg.code, sg.name,
		p.reports_to_position_id, r.name, p.is_managerial, p.max_incumbents,
		p.requirements, p.sort_order, p.is_active, p.created_at, p.updated_at,
		p.updated_by, u.name,
		(SELECT COUNT(DISTINCT h.employee_id) FROM employee_work_histories h
		 JOIN employees e ON e.id = h.employee_id
		 WHERE h.position_id = p.id AND h.end_date IS NULL
		   AND e.deleted_at IS NULL AND e.is_active = TRUE) AS employee_count
	FROM positions p
	JOIN departments d ON d.id = p.department_id
	LEFT JOIN salary_grades sg ON sg.id = p.salary_grade_id
	LEFT JOIN positions r ON r.id = p.reports_to_position_id
	LEFT JOIN users u ON u.id = p.updated_by`

func (h *handler) readPosition(ctx context.Context, id int64) (*positionRow, error) {
	row := &positionRow{}
	err := h.deps.DB.QueryRowContext(ctx, positionSelect+` WHERE p.id = $1 AND p.deleted_at IS NULL`, id).
		Scan(&row.ID, &row.UUID, &row.DepartmentID, &row.DepartmentName, &row.Code, &row.Name,
			&row.Description, &row.JobGrade, &row.SalaryGradeID, &row.SalaryGradeCode,
			&row.SalaryGradeName, &row.ReportsToPositionID, &row.ReportsToPositionName,
			&row.IsManagerial, &row.MaxIncumbents, &row.Requirements, &row.SortOrder,
			&row.IsActive, &row.CreatedAt, &row.UpdatedAt, &row.UpdatedBy,
			&row.UpdatedByName, &row.EmployeeCount)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (h *handler) positionDTO(row *positionRow) httpx.H {
	var updatedBy any
	if row.UpdatedBy.Valid {
		updatedBy = httpx.H{"id": row.UpdatedBy.Int64, "name": row.UpdatedByName.String}
	}
	return httpx.H{
		"id":                       row.ID,
		"uuid":                     row.UUID,
		"department_id":            row.DepartmentID,
		"department_name":          row.DepartmentName,
		"code":                     row.Code,
		"name":                     row.Name,
		"description":              nullString(row.Description),
		"job_grade":                nullString(row.JobGrade),
		"salary_grade_id":          nullInt(row.SalaryGradeID),
		"salary_grade_code":        nullString(row.SalaryGradeCode),
		"salary_grade_name":        nullString(row.SalaryGradeName),
		"reports_to_position_id":   nullInt(row.ReportsToPositionID),
		"reports_to_position_name": nullString(row.ReportsToPositionName),
		"is_managerial":            row.IsManagerial,
		"max_incumbents":           row.MaxIncumbents,
		"requirements":             nullString(row.Requirements),
		"sort_order":               row.SortOrder,
		"is_active":                row.IsActive,
		"employee_count":           row.EmployeeCount,
		"created_at":               nullTime(row.CreatedAt, h.deps.Cfg.Location()),
		"updated_at":               nullTime(row.UpdatedAt, h.deps.Cfg.Location()),
		"updated_by":               updatedBy,
	}
}

func (h *handler) listPositions(w http.ResponseWriter, r *http.Request) {
	page := readPagination(r)
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if utf8.RuneCountInString(search) > 100 {
		httpx.FieldError(w, map[string]string{"search": "Pencarian maksimal 100 karakter."})
		return
	}
	status, ok := statusClause("p", r.URL.Query().Get("status"))
	if !ok {
		httpx.FieldError(w, map[string]string{"status": "Status hanya active atau inactive."})
		return
	}

	where := `p.deleted_at IS NULL` + status
	args := []any{}
	if raw := strings.TrimSpace(r.URL.Query().Get("department_id")); raw != "" {
		departmentID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || departmentID <= 0 {
			httpx.FieldError(w, map[string]string{"department_id": "Bagian tidak dikenal."})
			return
		}
		where += ` AND p.department_id = ` + nextMark(&args, departmentID)
	}
	if search != "" {
		mark := nextMark(&args, likePattern(search))
		where += ` AND (p.code ILIKE ` + mark + ` OR p.name ILIKE ` + mark + `)`
	}

	var total int
	if err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM positions p WHERE `+where, args...).Scan(&total); err != nil {
		h.fail(w, err, "Gagal menghitung jabatan.")
		return
	}

	limit := nextMark(&args, page.PerPage)
	offset := nextMark(&args, page.Offset)
	rows, err := h.deps.DB.QueryContext(r.Context(), positionSelect+` WHERE `+where+
		` ORDER BY p.sort_order, p.name, p.id LIMIT `+limit+` OFFSET `+offset,
		args...)
	if err != nil {
		h.fail(w, err, "Gagal memuat jabatan.")
		return
	}
	defer rows.Close()

	items := make([]httpx.H, 0, page.PerPage)
	for rows.Next() {
		row := &positionRow{}
		if err := rows.Scan(&row.ID, &row.UUID, &row.DepartmentID, &row.DepartmentName,
			&row.Code, &row.Name, &row.Description, &row.JobGrade, &row.SalaryGradeID,
			&row.SalaryGradeCode, &row.SalaryGradeName, &row.ReportsToPositionID,
			&row.ReportsToPositionName, &row.IsManagerial, &row.MaxIncumbents,
			&row.Requirements, &row.SortOrder, &row.IsActive, &row.CreatedAt,
			&row.UpdatedAt, &row.UpdatedBy, &row.UpdatedByName, &row.EmployeeCount); err != nil {
			h.fail(w, err, "Gagal membaca jabatan.")
			return
		}
		items = append(items, h.positionDTO(row))
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca jabatan.")
		return
	}
	httpx.Page(w, items, page.meta(total))
}

func (h *handler) getPosition(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Jabatan tidak ditemukan.")
		return
	}
	row, err := h.readPosition(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Jabatan tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat jabatan.")
		return
	}
	httpx.Data(w, h.positionDTO(row))
}

func (h *handler) positionExists(ctx context.Context, id int64, activeOnly bool) (bool, error) {
	query := `SELECT COUNT(*) FROM positions WHERE id = $1 AND deleted_at IS NULL`
	if activeOnly {
		query += ` AND is_active = TRUE`
	}
	var count int
	err := h.deps.DB.QueryRowContext(ctx, query, id).Scan(&count)
	return count > 0, err
}

func (h *handler) positionCycle(ctx context.Context, startID, selfID int64) (bool, error) {
	current := startID
	for i := 0; i < 100; i++ {
		if current == selfID {
			return true, nil
		}
		var next sql.NullInt64
		err := h.deps.DB.QueryRowContext(ctx,
			`SELECT reports_to_position_id FROM positions WHERE id = $1 AND deleted_at IS NULL`,
			current).Scan(&next)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if !next.Valid {
			return false, nil
		}
		current = next.Int64
	}
	return true, nil
}

func (h *handler) validatePosition(ctx context.Context, raw positionPayload, existing *positionRow, create bool) (positionInput, map[string]string, error) {
	fields := map[string]string{}
	in := positionInput{MaxIncumbents: 1, IsActive: true}
	if existing != nil {
		in = positionInput{
			DepartmentID:  existing.DepartmentID,
			Code:          existing.Code,
			Name:          existing.Name,
			Description:   nil,
			JobGrade:      nil,
			IsManagerial:  existing.IsManagerial,
			MaxIncumbents: existing.MaxIncumbents,
			SortOrder:     existing.SortOrder,
			IsActive:      existing.IsActive,
		}
		if existing.Description.Valid {
			value := existing.Description.String
			in.Description = &value
		}
		if existing.JobGrade.Valid {
			value := existing.JobGrade.String
			in.JobGrade = &value
		}
		if existing.SalaryGradeID.Valid {
			value := existing.SalaryGradeID.Int64
			in.SalaryGradeID = &value
		}
		if existing.ReportsToPositionID.Valid {
			value := existing.ReportsToPositionID.Int64
			in.ReportsToPositionID = &value
		}
		if existing.Requirements.Valid {
			value := existing.Requirements.String
			in.Requirements = &value
		}
	}

	if raw.DepartmentID != nil {
		if create {
			in.DepartmentID = *raw.DepartmentID
		} else if *raw.DepartmentID != existing.DepartmentID {
			// Ditangani handler sebagai 409 immutable_field.
		}
	}
	if create && in.DepartmentID <= 0 {
		fields["department_id"] = "Bagian wajib dipilih."
	}

	if raw.Code != nil {
		code := strings.ToUpper(strings.TrimSpace(*raw.Code))
		switch {
		case !positionCodePattern.MatchString(code):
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
			fields["name"] = "Nama jabatan wajib diisi."
		case utf8.RuneCountInString(name) > 200:
			fields["name"] = "Nama jabatan maksimal 200 karakter."
		default:
			in.Name = name
		}
	} else if create {
		fields["name"] = "Nama jabatan wajib diisi."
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
	if raw.JobGrade != nil {
		value := strings.TrimSpace(*raw.JobGrade)
		if value == "" {
			in.JobGrade = nil
		} else if utf8.RuneCountInString(value) > 20 {
			fields["job_grade"] = "Job grade maksimal 20 karakter."
		} else {
			in.JobGrade = &value
		}
	}
	if raw.Requirements != nil {
		value := strings.TrimSpace(*raw.Requirements)
		if value == "" {
			in.Requirements = nil
		} else if utf8.RuneCountInString(value) > 5000 {
			fields["requirements"] = "Persyaratan maksimal 5000 karakter."
		} else {
			in.Requirements = &value
		}
	}

	if raw.IsManagerial != nil {
		in.IsManagerial = *raw.IsManagerial
	}
	if raw.MaxIncumbents != nil {
		if *raw.MaxIncumbents < 1 || *raw.MaxIncumbents > 999 {
			fields["max_incumbents"] = "Jumlah incumbents harus 1–999."
		} else {
			in.MaxIncumbents = *raw.MaxIncumbents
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

	if raw.SalaryGradeID.Set {
		in.SalaryGradeID = raw.SalaryGradeID.Value
	}
	salaryChanged := create
	if existing != nil {
		salaryChanged = (existing.SalaryGradeID.Valid != (in.SalaryGradeID != nil)) ||
			(existing.SalaryGradeID.Valid && in.SalaryGradeID != nil && existing.SalaryGradeID.Int64 != *in.SalaryGradeID)
	}
	if in.SalaryGradeID != nil && salaryChanged && len(fields) == 0 {
		var count int
		if err := h.deps.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM salary_grades
			 WHERE id = $1 AND is_active = TRUE AND deleted_at IS NULL`, *in.SalaryGradeID).Scan(&count); err != nil {
			return in, nil, err
		}
		if count == 0 {
			fields["salary_grade_id"] = "Golongan gaji tidak ditemukan atau nonaktif."
		}
	}

	if raw.ReportsToPositionID.Set {
		in.ReportsToPositionID = raw.ReportsToPositionID.Value
	}
	reportsChanged := create
	if existing != nil {
		reportsChanged = (existing.ReportsToPositionID.Valid != (in.ReportsToPositionID != nil)) ||
			(existing.ReportsToPositionID.Valid && in.ReportsToPositionID != nil && existing.ReportsToPositionID.Int64 != *in.ReportsToPositionID)
	}
	if in.ReportsToPositionID != nil && reportsChanged && len(fields) == 0 {
		exists, err := h.positionExists(ctx, *in.ReportsToPositionID, false)
		if err != nil {
			return in, nil, err
		}
		if !exists {
			fields["reports_to_position_id"] = "Jabatan atasan tidak ditemukan."
		} else if existing != nil {
			cycle, err := h.positionCycle(ctx, *in.ReportsToPositionID, existing.ID)
			if err != nil {
				return in, nil, err
			}
			if cycle {
				fields["reports_to_position_id"] = "Atasan jabatan tidak boleh membentuk siklus."
			}
		}
	}

	if in.Code != "" && len(fields) == 0 {
		var used int
		query := `SELECT COUNT(*) FROM positions WHERE code = $1 AND deleted_at IS NULL`
		args := []any{in.Code}
		if existing != nil {
			query += ` AND id <> ` + nextMark(&args, existing.ID)
		}
		if err := h.deps.DB.QueryRowContext(ctx, query, args...).Scan(&used); err != nil {
			return in, nil, err
		}
		if used > 0 {
			fields["code"] = "Kode sudah dipakai jabatan lain."
		}
	}

	if len(fields) > 0 {
		return in, fields, nil
	}
	return in, nil, nil
}

func (h *handler) createPosition(w http.ResponseWriter, r *http.Request) {
	var raw positionPayload
	if !decode(w, r, &raw) {
		return
	}
	in, fields, err := h.validatePosition(r.Context(), raw, nil, true)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa jabatan.")
		return
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	var departmentActive int
	if err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM departments WHERE id = $1 AND is_active = TRUE AND deleted_at IS NULL`,
		in.DepartmentID).Scan(&departmentActive); err != nil {
		h.fail(w, err, "Gagal memeriksa bagian.")
		return
	}
	if departmentActive == 0 {
		httpx.FieldError(w, map[string]string{"department_id": "Bagian tidak ditemukan atau nonaktif."})
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var id int64
	err = tx.QueryRowContext(r.Context(), `INSERT INTO positions
		(uuid, department_id, code, name, description, job_grade, salary_grade_id,
		 reports_to_position_id, is_managerial, max_incumbents, requirements, sort_order,
		 is_active, created_by, updated_by)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14) RETURNING id`,
		in.DepartmentID, in.Code, in.Name, in.Description, in.JobGrade, in.SalaryGradeID,
		in.ReportsToPositionID, in.IsManagerial, in.MaxIncumbents, in.Requirements,
		in.SortOrder, in.IsActive, actorID(r), actorID(r)).Scan(&id)
	if err != nil {
		h.fail(w, err, "Gagal menyimpan jabatan.")
		return
	}
	if err := h.record(r, tx, "create", "position", id, nil, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit jabatan.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan jabatan.")
		return
	}

	row, err := h.readPosition(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat jabatan.")
		return
	}
	httpx.Created(w, h.positionDTO(row))
}

func (h *handler) updatePosition(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Jabatan tidak ditemukan.")
		return
	}
	existing, err := h.readPosition(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Jabatan tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat jabatan.")
		return
	}

	var raw positionPayload
	if !decode(w, r, &raw) {
		return
	}
	if raw.DepartmentID != nil && *raw.DepartmentID != existing.DepartmentID {
		httpx.Error(w, http.StatusConflict, "immutable_field",
			"Bagian jabatan tidak dapat diubah. Buat jabatan baru dan nonaktifkan yang lama.")
		return
	}

	in, fields, err := h.validatePosition(r.Context(), raw, existing, false)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa jabatan.")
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

	if _, err := tx.ExecContext(r.Context(), `UPDATE positions SET
		name = $1, description = $2, job_grade = $3, salary_grade_id = $4,
		reports_to_position_id = $5, is_managerial = $6, max_incumbents = $7,
		requirements = $8, sort_order = $9, is_active = $10, updated_by = $11, updated_at = NOW()
		WHERE id = $12 AND deleted_at IS NULL`,
		in.Name, in.Description, in.JobGrade, in.SalaryGradeID, in.ReportsToPositionID,
		in.IsManagerial, in.MaxIncumbents, in.Requirements, in.SortOrder, in.IsActive,
		actorID(r), id); err != nil {
		h.fail(w, err, "Gagal menyimpan jabatan.")
		return
	}
	if err := h.record(r, tx, "update", "position", id, existing, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit jabatan.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan jabatan.")
		return
	}

	row, err := h.readPosition(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat jabatan.")
		return
	}
	httpx.Data(w, h.positionDTO(row))
}

func (h *handler) deletePosition(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Jabatan tidak ditemukan.")
		return
	}
	existing, err := h.readPosition(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Jabatan tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat jabatan.")
		return
	}
	var histories int
	if err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM employee_work_histories WHERE position_id = $1`, id).Scan(&histories); err != nil {
		h.fail(w, err, "Gagal memeriksa riwayat jabatan.")
		return
	}
	if histories > 0 {
		httpx.Error(w, http.StatusConflict, "in_use",
			"Jabatan masih dipakai riwayat karyawan. Nonaktifkan saja.")
		return
	}
	var subordinates int
	if err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM positions WHERE reports_to_position_id = $1 AND deleted_at IS NULL`,
		id).Scan(&subordinates); err != nil {
		h.fail(w, err, "Gagal memeriksa atasan jabatan.")
		return
	}
	if subordinates > 0 {
		httpx.Error(w, http.StatusConflict, "in_use",
			"Jabatan masih menjadi atasan jabatan lain. Lepaskan hubungan atasan terlebih dahulu.")
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(),
		`UPDATE positions SET deleted_at = NOW(), is_active = FALSE, updated_by = $1, updated_at = NOW()
		 WHERE id = $2`, actorID(r), id); err != nil {
		h.fail(w, err, "Gagal menghapus jabatan.")
		return
	}
	if err := h.record(r, tx, "delete", "position", id, existing, nil); err != nil {
		h.fail(w, err, "Gagal mencatat audit jabatan.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menghapus jabatan.")
		return
	}
	httpx.OK(w, "Jabatan dihapus.")
}
