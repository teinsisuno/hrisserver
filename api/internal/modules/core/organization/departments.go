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

const departmentMaxDepth = 5

var departmentCodePattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{1,49}$`)

type departmentRow struct {
	ID                int64
	UUID              string
	ParentID          sql.NullInt64
	ParentName        sql.NullString
	Code              string
	Name              string
	Description       sql.NullString
	ManagerEmployeeID sql.NullInt64
	CostCenter        sql.NullString
	Level             int
	Path              string
	SortOrder         int
	IsActive          bool
	CreatedAt         sql.NullTime
	UpdatedAt         sql.NullTime
	UpdatedBy         sql.NullInt64
	UpdatedByName     sql.NullString
	ChildrenCount     int
	PositionCount     int
	EmployeeCount     int
}

type departmentPayload struct {
	ParentID    nullableInt `json:"parent_id"`
	Code        *string     `json:"code"`
	Name        *string     `json:"name"`
	Description *string     `json:"description"`
	CostCenter  *string     `json:"cost_center"`
	SortOrder   *int        `json:"sort_order"`
	IsActive    *bool       `json:"is_active"`
}

type departmentInput struct {
	ParentID    *int64
	Code        string
	Name        string
	Description *string
	CostCenter  *string
	Level       int
	Path        string
	SortOrder   int
	IsActive    bool
}

const departmentSelect = `SELECT d.id, d.uuid, d.parent_id, p.name, d.code, d.name,
		d.description, d.manager_employee_id, d.cost_center, d.level, d.path,
		d.sort_order, d.is_active, d.created_at, d.updated_at, d.updated_by, u.name,
		(SELECT COUNT(*) FROM departments c
		 WHERE c.parent_id = d.id AND c.deleted_at IS NULL) AS children_count,
		(SELECT COUNT(*) FROM positions pos
		 WHERE pos.department_id = d.id AND pos.deleted_at IS NULL) AS position_count,
		(SELECT COUNT(DISTINCT h.employee_id) FROM employee_work_histories h
		 JOIN employees e ON e.id = h.employee_id
		 WHERE h.department_id = d.id AND h.end_date IS NULL
		   AND e.deleted_at IS NULL AND e.is_active = TRUE) AS employee_count
	FROM departments d
	LEFT JOIN departments p ON p.id = d.parent_id
	LEFT JOIN users u ON u.id = d.updated_by`

func (h *handler) readDepartment(ctx context.Context, id int64) (*departmentRow, error) {
	row := &departmentRow{}
	err := h.deps.DB.QueryRowContext(ctx, departmentSelect+` WHERE d.id = $1 AND d.deleted_at IS NULL`, id).
		Scan(&row.ID, &row.UUID, &row.ParentID, &row.ParentName, &row.Code, &row.Name,
			&row.Description, &row.ManagerEmployeeID, &row.CostCenter, &row.Level, &row.Path,
			&row.SortOrder, &row.IsActive, &row.CreatedAt, &row.UpdatedAt, &row.UpdatedBy,
			&row.UpdatedByName, &row.ChildrenCount, &row.PositionCount, &row.EmployeeCount)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (h *handler) departmentDTO(row *departmentRow) httpx.H {
	var updatedBy any
	if row.UpdatedBy.Valid {
		updatedBy = httpx.H{"id": row.UpdatedBy.Int64, "name": row.UpdatedByName.String}
	}
	return httpx.H{
		"id":                  row.ID,
		"uuid":                row.UUID,
		"parent_id":           nullInt(row.ParentID),
		"parent_name":         nullString(row.ParentName),
		"code":                row.Code,
		"name":                row.Name,
		"description":         nullString(row.Description),
		"manager_employee_id": nullInt(row.ManagerEmployeeID),
		"cost_center":         nullString(row.CostCenter),
		"level":               row.Level,
		"path":                row.Path,
		"sort_order":          row.SortOrder,
		"is_active":           row.IsActive,
		"children_count":      row.ChildrenCount,
		"position_count":      row.PositionCount,
		"employee_count":      row.EmployeeCount,
		"created_at":          nullTime(row.CreatedAt, h.deps.Cfg.Location()),
		"updated_at":          nullTime(row.UpdatedAt, h.deps.Cfg.Location()),
		"updated_by":          updatedBy,
	}
}

func (h *handler) listDepartments(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if utf8.RuneCountInString(search) > 100 {
		httpx.FieldError(w, map[string]string{"search": "Pencarian maksimal 100 karakter."})
		return
	}
	status, ok := statusClause("d", r.URL.Query().Get("status"))
	if !ok {
		httpx.FieldError(w, map[string]string{"status": "Status hanya active atau inactive."})
		return
	}

	where := `d.deleted_at IS NULL` + status
	args := []any{}
	if search != "" {
		mark := nextMark(&args, likePattern(search))
		where += ` AND (d.code ILIKE ` + mark + ` OR d.name ILIKE ` + mark + `)`
	}

	rows, err := h.deps.DB.QueryContext(r.Context(), departmentSelect+` WHERE `+where+
		` ORDER BY d.path, d.sort_order, d.name, d.id LIMIT 500`, args...)
	if err != nil {
		h.fail(w, err, "Gagal memuat bagian.")
		return
	}
	defer rows.Close()

	items := make([]httpx.H, 0, 16)
	for rows.Next() {
		row := &departmentRow{}
		if err := rows.Scan(&row.ID, &row.UUID, &row.ParentID, &row.ParentName, &row.Code,
			&row.Name, &row.Description, &row.ManagerEmployeeID, &row.CostCenter, &row.Level,
			&row.Path, &row.SortOrder, &row.IsActive, &row.CreatedAt, &row.UpdatedAt,
			&row.UpdatedBy, &row.UpdatedByName, &row.ChildrenCount, &row.PositionCount,
			&row.EmployeeCount); err != nil {
			h.fail(w, err, "Gagal membaca bagian.")
			return
		}
		items = append(items, h.departmentDTO(row))
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca bagian.")
		return
	}
	httpx.Data(w, items)
}

func (h *handler) getDepartment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Bagian tidak ditemukan.")
		return
	}
	row, err := h.readDepartment(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Bagian tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat bagian.")
		return
	}
	httpx.Data(w, h.departmentDTO(row))
}

func (h *handler) validateDepartment(ctx context.Context, raw departmentPayload, existing *departmentRow, create bool) (departmentInput, map[string]string, error) {
	fields := map[string]string{}
	in := departmentInput{Level: 1, Path: "/", IsActive: true}
	if existing != nil {
		in = departmentInput{
			ParentID:    nil,
			Code:        existing.Code,
			Name:        existing.Name,
			Description: nil,
			CostCenter:  nil,
			Level:       existing.Level,
			Path:        existing.Path,
			SortOrder:   existing.SortOrder,
			IsActive:    existing.IsActive,
		}
		if existing.ParentID.Valid {
			value := existing.ParentID.Int64
			in.ParentID = &value
		}
		if existing.Description.Valid {
			value := existing.Description.String
			in.Description = &value
		}
		if existing.CostCenter.Valid {
			value := existing.CostCenter.String
			in.CostCenter = &value
		}
	}

	if raw.Code != nil {
		code := strings.ToUpper(strings.TrimSpace(*raw.Code))
		switch {
		case !departmentCodePattern.MatchString(code):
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
			fields["name"] = "Nama bagian wajib diisi."
		case utf8.RuneCountInString(name) > 200:
			fields["name"] = "Nama bagian maksimal 200 karakter."
		default:
			in.Name = name
		}
	} else if create {
		fields["name"] = "Nama bagian wajib diisi."
	}

	if raw.Description != nil {
		description := strings.TrimSpace(*raw.Description)
		if description == "" {
			in.Description = nil
		} else if utf8.RuneCountInString(description) > 2000 {
			fields["description"] = "Deskripsi maksimal 2000 karakter."
		} else {
			in.Description = &description
		}
	}
	if raw.CostCenter != nil {
		costCenter := strings.TrimSpace(*raw.CostCenter)
		if costCenter == "" {
			in.CostCenter = nil
		} else if utf8.RuneCountInString(costCenter) > 50 {
			fields["cost_center"] = "Cost center maksimal 50 karakter."
		} else {
			in.CostCenter = &costCenter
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

	// parent_id: tidak dikirim = tetap; null = jadikan akar.
	if raw.ParentID.Set {
		in.ParentID = raw.ParentID.Value
	}

	parentChanged := create
	if existing != nil {
		parentChanged = (existing.ParentID.Valid != (in.ParentID != nil)) ||
			(existing.ParentID.Valid && in.ParentID != nil && existing.ParentID.Int64 != *in.ParentID)
	}

	if in.Code != "" && len(fields) == 0 {
		var used int
		query := `SELECT COUNT(*) FROM departments WHERE code = $1 AND deleted_at IS NULL`
		args := []any{in.Code}
		if existing != nil {
			query += ` AND id <> ` + nextMark(&args, existing.ID)
		}
		if err := h.deps.DB.QueryRowContext(ctx, query, args...).Scan(&used); err != nil {
			return in, nil, err
		}
		if used > 0 {
			fields["code"] = "Kode sudah dipakai bagian lain."
		}
	}

	if in.ParentID != nil && parentChanged && len(fields) == 0 {
		if existing != nil && *in.ParentID == existing.ID {
			fields["parent_id"] = "Bagian tidak boleh menjadi induk dirinya sendiri."
		} else {
			parent, err := h.readDepartment(ctx, *in.ParentID)
			if errors.Is(err, sql.ErrNoRows) {
				fields["parent_id"] = "Induk tidak ditemukan."
			} else if err != nil {
				return in, nil, err
			} else if !parent.IsActive {
				fields["parent_id"] = "Induk tidak aktif."
			} else if existing != nil && strings.HasPrefix(parent.Path, existing.Path) {
				fields["parent_id"] = "Induk tidak boleh berada di bawah bagian ini."
			} else if parent.Level+1 > departmentMaxDepth {
				fields["parent_id"] = "Kedalaman bagian maksimal 5 level."
			} else {
				in.Level = parent.Level + 1
			}
		}
	} else if in.ParentID == nil {
		in.Level = 1
	}

	if len(fields) > 0 {
		return in, fields, nil
	}
	return in, nil, nil
}

func (h *handler) createDepartment(w http.ResponseWriter, r *http.Request) {
	var raw departmentPayload
	if !decode(w, r, &raw) {
		return
	}
	in, fields, err := h.validateDepartment(r.Context(), raw, nil, true)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa bagian.")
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
	err = tx.QueryRowContext(r.Context(), `INSERT INTO departments
		(uuid, parent_id, code, name, description, cost_center, level, path, sort_order, is_active, created_by, updated_by)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, '/', $7, $8, $9, $10) RETURNING id`,
		in.ParentID, in.Code, in.Name, in.Description, in.CostCenter, in.Level, in.SortOrder,
		in.IsActive, actorID(r), actorID(r)).Scan(&id)
	if err != nil {
		h.fail(w, err, "Gagal menyimpan bagian.")
		return
	}
	path := "/" + strconv.FormatInt(id, 10) + "/"
	if in.ParentID != nil {
		parent, err := h.readDepartment(r.Context(), *in.ParentID)
		if err != nil {
			h.fail(w, err, "Gagal memuat induk bagian.")
			return
		}
		path = parent.Path + strconv.FormatInt(id, 10) + "/"
	}
	if _, err := tx.ExecContext(r.Context(),
		`UPDATE departments SET path = $1 WHERE id = $2`, path, id); err != nil {
		h.fail(w, err, "Gagal menghitung path bagian.")
		return
	}
	in.Path = path
	if err := h.record(r, tx, "create", "department", id, nil, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit bagian.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan bagian.")
		return
	}

	row, err := h.readDepartment(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat bagian.")
		return
	}
	httpx.Created(w, h.departmentDTO(row))
}

func (h *handler) updateDepartment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Bagian tidak ditemukan.")
		return
	}
	existing, err := h.readDepartment(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Bagian tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat bagian.")
		return
	}

	var raw departmentPayload
	if !decode(w, r, &raw) {
		return
	}
	in, fields, err := h.validateDepartment(r.Context(), raw, existing, false)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa bagian.")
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

	parentChanged := (existing.ParentID.Valid && in.ParentID != nil && existing.ParentID.Int64 != *in.ParentID) ||
		(existing.ParentID.Valid && in.ParentID == nil) ||
		(!existing.ParentID.Valid && in.ParentID != nil)

	newPath := existing.Path
	newLevel := in.Level
	if in.ParentID == nil {
		newPath = "/" + strconv.FormatInt(id, 10) + "/"
		newLevel = 1
	} else {
		parent, err := h.readDepartment(r.Context(), *in.ParentID)
		if err != nil {
			h.fail(w, err, "Gagal memuat induk bagian.")
			return
		}
		newPath = parent.Path + strconv.FormatInt(id, 10) + "/"
		newLevel = parent.Level + 1
	}

	if _, err := tx.ExecContext(r.Context(), `UPDATE departments SET
		parent_id = $1, name = $2, description = $3, cost_center = $4, level = $5, path = $6,
		sort_order = $7, is_active = $8, updated_by = $9, updated_at = NOW()
		WHERE id = $10 AND deleted_at IS NULL`,
		in.ParentID, in.Name, in.Description, in.CostCenter, newLevel, newPath,
		in.SortOrder, in.IsActive, actorID(r), id); err != nil {
		h.fail(w, err, "Gagal menyimpan bagian.")
		return
	}

	if parentChanged {
		delta := newLevel - existing.Level
		if _, err := tx.ExecContext(r.Context(), `UPDATE departments
			SET level = level + $1, path = CONCAT($2, SUBSTR(path, $3))
			WHERE path LIKE CONCAT($4, '%') AND id <> $5`,
			delta, newPath, len(existing.Path)+1, existing.Path, id); err != nil {
			h.fail(w, err, "Gagal memindahkan turunan bagian.")
			return
		}
	}
	in.Path = newPath
	in.Level = newLevel
	if err := h.record(r, tx, "update", "department", id, existing, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit bagian.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan bagian.")
		return
	}

	row, err := h.readDepartment(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat bagian.")
		return
	}
	httpx.Data(w, h.departmentDTO(row))
}

func (h *handler) deleteDepartment(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Bagian tidak ditemukan.")
		return
	}
	existing, err := h.readDepartment(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Bagian tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat bagian.")
		return
	}
	if existing.ChildrenCount > 0 {
		httpx.Error(w, http.StatusConflict, "in_use",
			"Bagian masih punya sub-bagian. Hapus atau pindahkan sub-bagian terlebih dahulu.")
		return
	}
	if existing.PositionCount > 0 {
		httpx.Error(w, http.StatusConflict, "in_use",
			"Bagian masih punya jabatan. Hapus atau pindahkan jabatan terlebih dahulu.")
		return
	}
	if existing.EmployeeCount > 0 {
		httpx.Error(w, http.StatusConflict, "in_use",
			"Bagian masih dipakai karyawan aktif. Pindahkan karyawan terlebih dahulu.")
		return
	}
	var histories int
	if err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM employee_work_histories WHERE department_id = $1`, id).Scan(&histories); err != nil {
		h.fail(w, err, "Gagal memeriksa riwayat bagian.")
		return
	}
	if histories > 0 {
		httpx.Error(w, http.StatusConflict, "in_use",
			"Bagian masih dipakai riwayat karyawan. Nonaktifkan saja.")
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(),
		`UPDATE departments SET deleted_at = NOW(), is_active = FALSE, updated_by = $1, updated_at = NOW()
		 WHERE id = $2`, actorID(r), id); err != nil {
		h.fail(w, err, "Gagal menghapus bagian.")
		return
	}
	if err := h.record(r, tx, "delete", "department", id, existing, nil); err != nil {
		h.fail(w, err, "Gagal mencatat audit bagian.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menghapus bagian.")
		return
	}
	httpx.OK(w, "Bagian dihapus.")
}
