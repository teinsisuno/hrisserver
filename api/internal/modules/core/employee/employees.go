package employee

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/httpx"
)

type employeeRow struct {
	ID             int64
	UUID           string
	Code           string
	NIP            sql.NullString
	NIK            sql.NullString
	Name           string
	Photo          sql.NullString
	IsActive       bool
	CreatedAt      sql.NullTime
	UpdatedAt      sql.NullTime
	UpdatedBy      sql.NullInt64
	UpdatedByName  sql.NullString
	WorkHistoryID  int64
	StartDate      time.Time
	EndDate        sql.NullTime
	TenureStart    sql.NullTime
	WorkBaseID     sql.NullInt64
	WorkBaseCode   sql.NullString
	WorkBaseName   sql.NullString
	DepartmentID   sql.NullInt64
	DepartmentName sql.NullString
	PositionID     sql.NullInt64
	PositionName   sql.NullString
	Employment     sql.NullString
	ContractType   sql.NullString
	PayrollCycle   sql.NullString
	ChangeReason   sql.NullString
	ContractID     sql.NullInt64
	ContractKind   sql.NullString
	ContractEnd    sql.NullTime
	ContractStatus sql.NullString
}

const employeeRowSelect = `SELECT e.id, e.uuid, e.employee_code, e.nip, e.nik, e.name, e.photo,
		e.is_active, e.created_at, e.updated_at, e.updated_by, u.name,
		w.id, w.start_date, w.end_date, w.tenure_start_date,
		w.work_base_id, wb.code, wb.name,
		w.department_id, d.name, w.position_id, p.name,
		w.employment_status, w.contract_type, w.payroll_cycle, w.change_reason,
		c.id, c.contract_type, c.end_date, c.status
	FROM employees e
	JOIN employee_work_histories w ON w.id = (
		SELECT w2.id FROM employee_work_histories w2
		WHERE w2.employee_id = e.id AND w2.deleted_at IS NULL%WORK_BASE_FILTER%
		ORDER BY (w2.end_date IS NULL) DESC, w2.start_date DESC, w2.id DESC
		LIMIT 1)
	LEFT JOIN work_bases wb ON wb.id = w.work_base_id
	LEFT JOIN departments d ON d.id = w.department_id
	LEFT JOIN positions p ON p.id = w.position_id
	LEFT JOIN employee_contracts c ON c.id = (
		SELECT c2.id FROM employee_contracts c2
		WHERE c2.employee_id = e.id AND c2.deleted_at IS NULL AND c2.is_latest = TRUE
		ORDER BY c2.start_date DESC, c2.id DESC LIMIT 1)
	LEFT JOIN users u ON u.id = e.updated_by`

func scanEmployeeRow(scanner interface {
	Scan(dest ...any) error
}) (*employeeRow, error) {
	row := &employeeRow{}
	err := scanner.Scan(&row.ID, &row.UUID, &row.Code, &row.NIP, &row.NIK, &row.Name,
		&row.Photo, &row.IsActive, &row.CreatedAt, &row.UpdatedAt, &row.UpdatedBy, &row.UpdatedByName,
		&row.WorkHistoryID, &row.StartDate, &row.EndDate, &row.TenureStart,
		&row.WorkBaseID, &row.WorkBaseCode, &row.WorkBaseName,
		&row.DepartmentID, &row.DepartmentName, &row.PositionID, &row.PositionName,
		&row.Employment, &row.ContractType, &row.PayrollCycle, &row.ChangeReason,
		&row.ContractID, &row.ContractKind, &row.ContractEnd, &row.ContractStatus)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (h *handler) employeeDTO(row *employeeRow) httpx.H {
	var contract any
	if row.ContractID.Valid {
		status := contractStatus(row.ContractEnd, row.ContractStatus, h.deps.Cfg.Location())
		contract = httpx.H{
			"id":            row.ContractID.Int64,
			"contract_type": row.ContractKind.String,
			"end_date":      nullDate(row.ContractEnd),
			"status":        status,
		}
	}

	var placement any
	if row.WorkHistoryID > 0 {
		placement = httpx.H{
			"id":                row.WorkHistoryID,
			"work_base_id":      nullInt(row.WorkBaseID),
			"work_base_code":    nullString(row.WorkBaseCode),
			"work_base_name":    nullString(row.WorkBaseName),
			"department_id":     nullInt(row.DepartmentID),
			"department_name":   nullString(row.DepartmentName),
			"position_id":       nullInt(row.PositionID),
			"position_name":     nullString(row.PositionName),
			"employment_status": nullString(row.Employment),
			"contract_type":     nullString(row.ContractType),
			"payroll_cycle":     nullString(row.PayrollCycle),
			"change_reason":     nullString(row.ChangeReason),
			"start_date":        row.StartDate.Format("2006-01-02"),
			"end_date":          nullDate(row.EndDate),
			"tenure_start_date": nullDate(row.TenureStart),
		}
	}

	return httpx.H{
		"id":                row.ID,
		"uuid":              row.UUID,
		"employee_code":     row.Code,
		"nip":               nullString(row.NIP),
		"nik":               nullString(row.NIK),
		"name":              row.Name,
		"is_active":         row.IsActive,
		"has_photo":         row.Photo.Valid && row.Photo.String != "",
		"work_base_id":      nullInt(row.WorkBaseID),
		"department_id":     nullInt(row.DepartmentID),
		"position_id":       nullInt(row.PositionID),
		"employment_status": nullString(row.Employment),
		"contract_type":     nullString(row.ContractType),
		"placement":         placement,
		"contract":          contract,
	}
}

// contractStatus menurunkan status dari tanggal, bukan dari kolom yang bisa basi.
func contractStatus(end sql.NullTime, stored sql.NullString, loc *time.Location) string {
	if stored.Valid && stored.String == "terminated" {
		return "terminated"
	}
	if !end.Valid {
		return "active"
	}
	todayDate := today(loc)
	switch {
	case end.Time.Before(todayDate):
		return "expired"
	case end.Time.Before(todayDate.AddDate(0, 0, 90)):
		return "expiring_soon"
	default:
		return "active"
	}
}

/* ------------------------------------------------------------- daftar -- */

type listFilters struct {
	workBaseID int64
	hasBase    bool
	search     string
	department int64
	position   int64
	status     string
}

func (h *handler) readListFilters(r *http.Request) (listFilters, map[string]string) {
	fields := map[string]string{}
	f := listFilters{}

	if id, ok := h.workBaseID(r); ok {
		f.workBaseID, f.hasBase = id, true
	} else if strings.TrimSpace(r.URL.Query().Get("work_base_id")) != "" {
		fields["work_base_id"] = "Work base tidak dikenal atau di luar akses akun."
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("department_id")); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			fields["department_id"] = "Bagian tidak valid."
		} else {
			f.department = id
		}
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("position_id")); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			fields["position_id"] = "Jabatan tidak valid."
		} else {
			f.position = id
		}
	}
	switch strings.ToLower(strings.TrimSpace(r.URL.Query().Get("is_active"))) {
	case "":
	case "1", "true":
		f.status = "1"
	case "0", "false":
		f.status = "0"
	default:
		fields["is_active"] = "Status hanya 1 atau 0."
	}
	f.search = strings.TrimSpace(r.URL.Query().Get("search"))
	if len([]rune(f.search)) > 100 {
		fields["search"] = "Pencarian maksimal 100 karakter."
	}
	return f, fields
}

func argMark(args *[]any, v any) string {
	*args = append(*args, v)
	return "$" + strconv.Itoa(len(*args))
}

func (f listFilters) where(args *[]any) string {
	clauses := []string{"e.deleted_at IS NULL"}
	if f.search != "" {
		mark := argMark(args, likePattern(f.search))
		clauses = append(clauses, "(e.name ILIKE "+mark+" OR e.employee_code ILIKE "+mark+" OR e.nip ILIKE "+mark+" OR e.nik ILIKE "+mark+")")
	}
	if f.department > 0 {
		clauses = append(clauses, "w.department_id = "+argMark(args, f.department))
	}
	if f.position > 0 {
		clauses = append(clauses, "w.position_id = "+argMark(args, f.position))
	}
	if f.status != "" {
		clauses = append(clauses, "e.is_active = "+argMark(args, f.status == "1"))
	}
	return strings.Join(clauses, " AND ")
}

func (f listFilters) rowSQL() string {
	if f.hasBase {
		return strings.Replace(employeeRowSelect, "%WORK_BASE_FILTER%", " AND w2.work_base_id = $1", 1)
	}
	return strings.Replace(employeeRowSelect, "%WORK_BASE_FILTER%", "", 1)
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	filters, fields := h.readListFilters(r)
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}
	args := []any{}
	if filters.hasBase {
		args = append(args, filters.workBaseID)
	}
	where := filters.where(&args)
	page := readPagination(r)

	sortKey := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("sort")))
	sortColumn := map[string]string{
		"name":       "e.name",
		"code":       "e.employee_code",
		"join":       "w.start_date",
		"department": "d.name",
		"position":   "p.name",
		"status":     "e.is_active",
	}[sortKey]
	if sortColumn == "" {
		sortColumn = "e.name"
	}
	direction := "ASC"
	if strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("direction")), "desc") {
		direction = "DESC"
	}

	countQuery := `SELECT COUNT(*) FROM employees e
		JOIN employee_work_histories w ON w.id = (
			SELECT w2.id FROM employee_work_histories w2
			WHERE w2.employee_id = e.id AND w2.deleted_at IS NULL%WORK_BASE_FILTER%
			ORDER BY (w2.end_date IS NULL) DESC, w2.start_date DESC, w2.id DESC LIMIT 1)
		LEFT JOIN departments d ON d.id = w.department_id
		LEFT JOIN positions p ON p.id = w.position_id
		WHERE ` + where
	if filters.hasBase {
		countQuery = strings.Replace(countQuery, "%WORK_BASE_FILTER%", " AND w2.work_base_id = $1", 1)
	} else {
		countQuery = strings.Replace(countQuery, "%WORK_BASE_FILTER%", "", 1)
	}

	var total int
	if err := h.deps.DB.QueryRowContext(r.Context(), countQuery, args...).Scan(&total); err != nil {
		h.fail(w, err, "Gagal menghitung karyawan.")
		return
	}

	limit := argMark(&args, page.PerPage)
	offset := argMark(&args, page.Offset)
	query := filters.rowSQL() + ` WHERE ` + where +
		` ORDER BY ` + sortColumn + ` ` + direction + `, e.id ASC LIMIT ` + limit + ` OFFSET ` + offset

	rows, err := h.deps.DB.QueryContext(r.Context(), query, args...)
	if err != nil {
		h.fail(w, err, "Gagal memuat karyawan.")
		return
	}
	defer rows.Close()

	items := make([]httpx.H, 0, page.PerPage)
	for rows.Next() {
		row, err := scanEmployeeRow(rows)
		if err != nil {
			h.fail(w, err, "Gagal membaca karyawan.")
			return
		}
		items = append(items, h.employeeDTO(row))
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca karyawan.")
		return
	}
	httpx.Page(w, items, page.meta(total))
}

/* -------------------------------------------------------------- stats -- */

func (h *handler) stats(w http.ResponseWriter, r *http.Request) {
	filters, fields := h.readListFilters(r)
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}
	// Kartu ringkasan tidak mengikuti filter status: angkanya menjelaskan
	// seluruh populasi yang cocok pencarian/filter bagian.
	filters.status = ""
	args := []any{}
	if filters.hasBase {
		args = append(args, filters.workBaseID)
	}
	where := filters.where(&args)

	query := `SELECT COUNT(*),
			COUNT(*) FILTER (WHERE e.is_active),
			COUNT(*) FILTER (WHERE NOT e.is_active),
			COUNT(*) FILTER (WHERE w.employment_status = 'permanent'),
			COUNT(*) FILTER (WHERE w.employment_status = 'contract')
		FROM employees e
		JOIN employee_work_histories w ON w.id = (
			SELECT w2.id FROM employee_work_histories w2
			WHERE w2.employee_id = e.id AND w2.deleted_at IS NULL%WORK_BASE_FILTER%
			ORDER BY (w2.end_date IS NULL) DESC, w2.start_date DESC, w2.id DESC LIMIT 1)
		WHERE ` + where
	if filters.hasBase {
		query = strings.Replace(query, "%WORK_BASE_FILTER%", " AND w2.work_base_id = $1", 1)
	} else {
		query = strings.Replace(query, "%WORK_BASE_FILTER%", "", 1)
	}

	var total, active, inactive, permanent, contract int
	if err := h.deps.DB.QueryRowContext(r.Context(), query, args...).
		Scan(&total, &active, &inactive, &permanent, &contract); err != nil {
		h.fail(w, err, "Gagal menghitung ringkasan karyawan.")
		return
	}
	httpx.Data(w, httpx.H{
		"total": total, "active": active, "inactive": inactive,
		"permanent": permanent, "contract": contract,
	})
}

/* -------------------------------------------------------------- opsi -- */

func (h *handler) options(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	workBaseID, hasBase := h.workBaseID(r)

	query := employeeRowSelect
	where := []string{"e.deleted_at IS NULL"}
	args := []any{}
	if hasBase {
		query = strings.Replace(query, "%WORK_BASE_FILTER%", " AND w2.work_base_id = $1", 1)
		args = append(args, workBaseID)
	} else {
		query = strings.Replace(query, "%WORK_BASE_FILTER%", "", 1)
	}
	if search != "" {
		mark := argMark(&args, likePattern(search))
		where = append(where, "(e.name ILIKE "+mark+" OR e.employee_code ILIKE "+mark+" OR e.nip ILIKE "+mark+" OR e.nik ILIKE "+mark+")")
	}
	query += ` WHERE ` + strings.Join(where, " AND ") + ` ORDER BY e.name LIMIT 50`

	rows, err := h.deps.DB.QueryContext(r.Context(), query, args...)
	if err != nil {
		h.fail(w, err, "Gagal memuat pilihan karyawan.")
		return
	}
	defer rows.Close()

	items := make([]httpx.H, 0, 20)
	for rows.Next() {
		row, err := scanEmployeeRow(rows)
		if err != nil {
			h.fail(w, err, "Gagal membaca pilihan karyawan.")
			return
		}
		items = append(items, httpx.H{
			"id": row.ID, "employee_code": row.Code, "name": row.Name,
			"nip": nullString(row.NIP), "nik": nullString(row.NIK),
			"work_base_id":  nullInt(row.WorkBaseID),
			"position_name": nullString(row.PositionName),
		})
	}
	httpx.Data(w, items)
}

/* ------------------------------------------------------------- detail -- */

func (h *handler) readEmployee(ctx context.Context, id int64) (*employeeRow, error) {
	query := strings.Replace(employeeRowSelect, "%WORK_BASE_FILTER%", "", 1) +
		` WHERE e.id = $1 AND e.deleted_at IS NULL`
	row, err := scanEmployeeRow(h.deps.DB.QueryRowContext(ctx, query, id))
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	row, err := h.readEmployee(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat karyawan.")
		return
	}

	profile, err := h.readProfile(r.Context(), id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		h.fail(w, err, "Gagal memuat profil karyawan.")
		return
	}

	var families, documents, contracts, histories int
	if err := h.deps.DB.QueryRowContext(r.Context(), `SELECT
			(SELECT COUNT(*) FROM employee_families WHERE employee_id = $1 AND deleted_at IS NULL),
			(SELECT COUNT(*) FROM employee_documents WHERE employee_id = $2 AND deleted_at IS NULL),
			(SELECT COUNT(*) FROM employee_contracts WHERE employee_id = $3 AND deleted_at IS NULL),
			(SELECT COUNT(*) FROM employee_work_histories WHERE employee_id = $4 AND deleted_at IS NULL)`,
		id, id, id, id).Scan(&families, &documents, &contracts, &histories); err != nil {
		h.fail(w, err, "Gagal menghitung data karyawan.")
		return
	}

	payload := h.employeeDTO(row)
	payload["profile"] = profile
	payload["created_at"] = nullTime(row.CreatedAt, h.deps.Cfg.Location())
	payload["updated_at"] = nullTime(row.UpdatedAt, h.deps.Cfg.Location())
	payload["updated_by"] = nil
	if row.UpdatedBy.Valid {
		payload["updated_by"] = httpx.H{"id": row.UpdatedBy.Int64, "name": row.UpdatedByName.String}
	}
	payload["stats"] = httpx.H{
		"families": families, "documents": documents,
		"contracts": contracts, "histories": histories,
	}
	httpx.Data(w, payload)
}

/* -------------------------------------------------------- form options -- */

var referenceGroups = []string{
	"gender", "religion", "marital_status", "blood_type", "bank", "ptkp",
	"employment_status", "contract_type", "payroll_cycle", "change_reason",
	"salary_change_type", "termination_type",
}

func (h *handler) formOptions(w http.ResponseWriter, r *http.Request) {
	bases, err := auth.AllowedWorkBases(r.Context(), h.deps.DB, auth.PrincipalFrom(r.Context()))
	if err != nil {
		h.fail(w, err, "Gagal memuat work base.")
		return
	}

	departments := make([]httpx.H, 0, 16)
	rows, err := h.deps.DB.QueryContext(r.Context(),
		`SELECT id, code, name FROM departments
		 WHERE deleted_at IS NULL AND is_active = TRUE ORDER BY path, sort_order, name`)
	if err != nil {
		h.fail(w, err, "Gagal memuat bagian.")
		return
	}
	for rows.Next() {
		var id int64
		var code, name string
		if err := rows.Scan(&id, &code, &name); err != nil {
			rows.Close()
			h.fail(w, err, "Gagal membaca bagian.")
			return
		}
		departments = append(departments, httpx.H{"id": id, "code": code, "name": name})
	}
	rows.Close()

	positions := make([]httpx.H, 0, 32)
	posRows, err := h.deps.DB.QueryContext(r.Context(),
		`SELECT id, department_id, code, name FROM positions
		 WHERE deleted_at IS NULL AND is_active = TRUE ORDER BY department_id, sort_order, name`)
	if err != nil {
		h.fail(w, err, "Gagal memuat jabatan.")
		return
	}
	for posRows.Next() {
		var id, deptID int64
		var code, name string
		if err := posRows.Scan(&id, &deptID, &code, &name); err != nil {
			posRows.Close()
			h.fail(w, err, "Gagal membaca jabatan.")
			return
		}
		positions = append(positions, httpx.H{
			"id": id, "department_id": deptID, "code": code, "name": name,
		})
	}
	posRows.Close()

	references := map[string][]httpx.H{}
	for _, group := range referenceGroups {
		items := make([]httpx.H, 0, 8)
		refRows, err := h.deps.DB.QueryContext(r.Context(),
			`SELECT code, label, color FROM reference_items
			 WHERE group_code = $1 AND is_active = TRUE AND deleted_at IS NULL
			 ORDER BY sort_order, label`, group)
		if err != nil {
			h.fail(w, err, "Gagal memuat referensi.")
			return
		}
		for refRows.Next() {
			var code, label, color string
			if err := refRows.Scan(&code, &label, &color); err != nil {
				refRows.Close()
				h.fail(w, err, "Gagal membaca referensi.")
				return
			}
			items = append(items, httpx.H{"code": code, "label": label, "color": color})
		}
		refRows.Close()
		references[group] = items
	}

	salaryGrades := make([]httpx.H, 0, 8)
	if gradeRows, err := h.deps.DB.QueryContext(r.Context(),
		`SELECT id, code, name FROM salary_grades
		 WHERE deleted_at IS NULL AND is_active = TRUE ORDER BY sort_order, name`); err != nil {
		h.fail(w, err, "Gagal memuat golongan gaji.")
		return
	} else {
		for gradeRows.Next() {
			var id int64
			var code, name string
			if err := gradeRows.Scan(&id, &code, &name); err != nil {
				gradeRows.Close()
				h.fail(w, err, "Gagal membaca golongan gaji.")
				return
			}
			salaryGrades = append(salaryGrades, httpx.H{"id": id, "code": code, "name": name})
		}
		if err := gradeRows.Err(); err != nil {
			gradeRows.Close()
			h.fail(w, err, "Gagal membaca golongan gaji.")
			return
		}
		gradeRows.Close()
	}

	httpx.Data(w, httpx.H{
		"work_bases":    bases,
		"departments":   departments,
		"positions":     positions,
		"salary_grades": salaryGrades,
		"references":    references,
		"family_relations": []httpx.H{
			{"code": "spouse", "label": "Suami/Istri"},
			{"code": "child", "label": "Anak"},
			{"code": "parent", "label": "Orang Tua"},
			{"code": "sibling", "label": "Saudara"},
			{"code": "other", "label": "Lainnya"},
		},
		"document_types": []httpx.H{
			{"code": "ktp", "label": "KTP"},
			{"code": "kk", "label": "Kartu Keluarga"},
			{"code": "npwp", "label": "NPWP"},
			{"code": "bpjs", "label": "BPJS"},
			{"code": "ijazah", "label": "Ijazah"},
			{"code": "transkrip", "label": "Transkrip"},
			{"code": "sertifikat", "label": "Sertifikat"},
			{"code": "kontrak", "label": "Kontrak"},
			{"code": "sk", "label": "Surat Keputusan"},
			{"code": "other", "label": "Lainnya"},
		},
	})
}
