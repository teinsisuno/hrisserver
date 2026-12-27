package employee

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/httpx"
)

var movementReasons = map[string]bool{
	"promotion": true, "demotion": true, "rotation": true,
	"transfer": true, "appointment": true,
}

type movementBody struct {
	ChangeReason           *string `json:"change_reason"`
	EffectiveDate          *string `json:"effective_date"`
	WorkBaseID             *int64  `json:"work_base_id"`
	DepartmentID           *int64  `json:"department_id"`
	PositionID             *int64  `json:"position_id"`
	SalaryGradeID          *int64  `json:"salary_grade_id"`
	EmploymentStatus       *string `json:"employment_status"`
	ContractType           *string `json:"contract_type"`
	ContractDurationMonths *int64  `json:"contract_duration_months"`
	ContractNumber         *string `json:"contract_number"`
	PayrollCycle           *string `json:"payroll_cycle"`
	Notes                  *string `json:"notes"`
}

type movementInput struct {
	Reason                 string
	EffectiveDate          string
	WorkBaseID             *int64
	DepartmentID           *int64
	PositionID             *int64
	SalaryGradeID          *int64
	EmploymentStatus       *string
	ContractType           *string
	PayrollCycle           *string
	ContractDurationMonths int64
	ContractNumber         string
	Notes                  *string
}

type rehireBody struct {
	StartDate              *string `json:"start_date"`
	WorkBaseID             *int64  `json:"work_base_id"`
	DepartmentID           *int64  `json:"department_id"`
	PositionID             *int64  `json:"position_id"`
	SalaryGradeID          *int64  `json:"salary_grade_id"`
	EmploymentStatus       *string `json:"employment_status"`
	ContractType           *string `json:"contract_type"`
	ContractDurationMonths *int64  `json:"contract_duration_months"`
	ContractNumber         *string `json:"contract_number"`
	PayrollCycle           *string `json:"payroll_cycle"`
	Notes                  *string `json:"notes"`
}

type rehireInput struct {
	StartDate              string
	WorkBaseID             int64
	DepartmentID           *int64
	PositionID             *int64
	SalaryGradeID          *int64
	EmploymentStatus       string
	ContractType           string
	ContractDurationMonths int64
	ContractNumber         string
	PayrollCycle           *string
	Notes                  *string
}

type lockedEmployee struct {
	ID       int64
	Code     string
	Name     string
	IsActive bool
}

type workPeriod struct {
	ID               int64
	EmployeeID       int64
	WorkBaseID       sql.NullInt64
	DepartmentID     sql.NullInt64
	PositionID       sql.NullInt64
	SalaryGradeID    sql.NullInt64
	EmploymentStatus sql.NullString
	ContractType     sql.NullString
	PayrollCycle     sql.NullString
	StartDate        string
	EndDate          sql.NullString
	ActualEnd        sql.NullString
	TenureStartDate  sql.NullString
	ChangeReason     sql.NullString
	Notes            sql.NullString
}

const workPeriodColumns = `id, employee_id, work_base_id, department_id, position_id, salary_grade_id,
	employment_status, contract_type, payroll_cycle,
	to_char(start_date, 'YYYY-MM-DD'), to_char(end_date, 'YYYY-MM-DD'),
	to_char(actual_end, 'YYYY-MM-DD'), to_char(tenure_start_date, 'YYYY-MM-DD'),
	change_reason, notes`

func scanWorkPeriod(scanner interface{ Scan(dest ...any) error }) (*workPeriod, error) {
	row := &workPeriod{}
	err := scanner.Scan(&row.ID, &row.EmployeeID, &row.WorkBaseID, &row.DepartmentID,
		&row.PositionID, &row.SalaryGradeID, &row.EmploymentStatus, &row.ContractType,
		&row.PayrollCycle, &row.StartDate, &row.EndDate, &row.ActualEnd,
		&row.TenureStartDate, &row.ChangeReason, &row.Notes)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func latestPeriodTx(ctx context.Context, tx *sql.Tx, employeeID int64) (*workPeriod, error) {
	row, err := scanWorkPeriod(tx.QueryRowContext(ctx, `SELECT `+workPeriodColumns+`
		FROM employee_work_histories
		WHERE employee_id = $1 AND deleted_at IS NULL
		ORDER BY (end_date IS NULL) DESC, start_date DESC, id DESC
		LIMIT 1 FOR UPDATE`, employeeID))
	if err != nil {
		return nil, err
	}
	return row, nil
}

func periodByIDTx(ctx context.Context, tx *sql.Tx, id int64, lock bool) (*workPeriod, error) {
	query := `SELECT ` + workPeriodColumns + ` FROM employee_work_histories
		WHERE id = $1 AND deleted_at IS NULL`
	if lock {
		query += ` FOR UPDATE`
	}
	return scanWorkPeriod(tx.QueryRowContext(ctx, query, id))
}

func lockEmployeeTx(ctx context.Context, tx *sql.Tx, id int64) (*lockedEmployee, error) {
	row := &lockedEmployee{}
	err := tx.QueryRowContext(ctx, `SELECT id, employee_code, name, is_active
		FROM employees WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, id).
		Scan(&row.ID, &row.Code, &row.Name, &row.IsActive)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func assertNoOverlap(ctx context.Context, tx *sql.Tx, employeeID int64, start, end string, ignoreID int64, field string) error {
	if end == "" {
		end = "9999-12-31"
	}
	var count int
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM employee_work_histories
		WHERE employee_id = $1 AND deleted_at IS NULL
		  AND start_date <= $2 AND (end_date IS NULL OR end_date >= $3)
		  AND id <> $4`, employeeID, end, start, ignoreID).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return workReject(field, "Periode kerja bertumpang tindih dengan periode lain. Periksa tanggal berlaku.")
	}
	return nil
}

func insertWorkPeriod(ctx context.Context, tx *sql.Tx, employeeID int64, values map[string]any, actor int64) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `INSERT INTO employee_work_histories
		(uuid, employee_id, work_base_id, department_id, position_id, salary_grade_id,
		 employment_status, contract_type, payroll_cycle, start_date, end_date, actual_end,
		 tenure_start_date, change_reason, notes, created_by, updated_by)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id`,
		employeeID, values["work_base_id"], values["department_id"], values["position_id"],
		values["salary_grade_id"], values["employment_status"], values["contract_type"],
		values["payroll_cycle"], values["start_date"], values["end_date"], values["actual_end"],
		values["tenure_start_date"], values["change_reason"], values["notes"], actor, actor).Scan(&id)
	return id, err
}

func pickNullableInt(input *int64, current sql.NullInt64) any {
	if input != nil {
		return *input
	}
	if current.Valid {
		return current.Int64
	}
	return nil
}

func pickNullableString(input *string, current sql.NullString) any {
	if input != nil {
		value := strings.TrimSpace(*input)
		if value == "" {
			return nil
		}
		return value
	}
	if current.Valid && current.String != "" {
		return current.String
	}
	return nil
}

func nextContractNumber(ctx context.Context, tx *sql.Tx, employeeCode, effective string) (string, error) {
	code := strings.ReplaceAll(strings.TrimSpace(employeeCode), " ", "")
	base := "AUTO-" + code + "-" + strings.ReplaceAll(effective, "-", "")
	candidate := base
	for i := 2; ; i++ {
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM employee_contracts
			WHERE contract_number = $1 AND deleted_at IS NULL`, candidate).Scan(&count); err != nil {
			return "", err
		}
		if count == 0 {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s-%d", base, i)
	}
}

func (h *handler) validateMoveRefs(ctx context.Context, r *http.Request, fields map[string]string,
	workBaseID, departmentID, positionID, salaryGradeID *int64,
	employmentStatus, contractType, payrollCycle *string) error {
	if workBaseID != nil {
		if err := h.ensureWorkBase(r, *workBaseID); err != nil {
			fields["work_base_id"] = "Work base tidak dikenal atau di luar akses akun."
		}
	}
	if departmentID != nil {
		var exists bool
		if err := h.deps.DB.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM departments
			WHERE id = $1 AND deleted_at IS NULL AND is_active = TRUE)`, *departmentID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			fields["department_id"] = "Bagian tidak ditemukan atau nonaktif."
		}
	}
	if positionID != nil {
		var exists bool
		if err := h.deps.DB.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM positions
			WHERE id = $1 AND deleted_at IS NULL AND is_active = TRUE)`, *positionID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			fields["position_id"] = "Jabatan tidak ditemukan atau nonaktif."
		}
	}
	if salaryGradeID != nil {
		var exists bool
		if err := h.deps.DB.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM salary_grades
			WHERE id = $1 AND deleted_at IS NULL)`, *salaryGradeID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			fields["salary_grade_id"] = "Golongan gaji tidak ditemukan."
		}
	}
	for field, spec := range map[string]struct {
		value *string
		group string
	}{
		"employment_status": {employmentStatus, "employment_status"},
		"contract_type":     {contractType, "contract_type"},
		"payroll_cycle":     {payrollCycle, "payroll_cycle"},
	} {
		if spec.value == nil || strings.TrimSpace(*spec.value) == "" {
			continue
		}
		ok, err := referenceExists(ctx, h.deps.DB, spec.group, strings.TrimSpace(*spec.value), true)
		if err != nil {
			return err
		}
		if !ok {
			fields[field] = "Nilai tidak dikenal pada katalog referensi."
		}
	}
	return nil
}

func normalizePositiveID(value *int64) *int64 {
	if value == nil || *value <= 0 {
		return nil
	}
	copied := *value
	return &copied
}

func normalizeText(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func (h *handler) validateMovement(ctx context.Context, r *http.Request, body *movementBody) (movementInput, map[string]string, error) {
	in := movementInput{}
	fields := map[string]string{}

	reason := strings.TrimSpace(deref(body.ChangeReason))
	if !movementReasons[reason] {
		fields["change_reason"] = "Alasan perubahan tidak dikenal."
	} else {
		ok, err := referenceExists(ctx, h.deps.DB, "change_reason", reason, true)
		if err != nil {
			return in, nil, err
		}
		if !ok {
			fields["change_reason"] = "Alasan perubahan tidak dikenal."
		} else {
			in.Reason = reason
		}
	}

	if body.EffectiveDate == nil || strings.TrimSpace(*body.EffectiveDate) == "" {
		fields["effective_date"] = "Tanggal berlaku wajib diisi."
	} else if parsed, ok := parseDate(*body.EffectiveDate); !ok {
		fields["effective_date"] = "Tanggal berlaku tidak valid (YYYY-MM-DD)."
	} else {
		in.EffectiveDate = parsed.Format("2006-01-02")
	}

	in.WorkBaseID = normalizePositiveID(body.WorkBaseID)
	in.DepartmentID = normalizePositiveID(body.DepartmentID)
	in.PositionID = normalizePositiveID(body.PositionID)
	in.SalaryGradeID = normalizePositiveID(body.SalaryGradeID)
	in.EmploymentStatus = normalizeText(body.EmploymentStatus)
	in.ContractType = normalizeText(body.ContractType)
	in.PayrollCycle = normalizeText(body.PayrollCycle)
	in.Notes = normalizeText(body.Notes)
	if in.Notes != nil && utf8.RuneCountInString(*in.Notes) > 2000 {
		fields["notes"] = "Catatan maksimal 2000 karakter."
	}
	if body.ContractNumber != nil {
		in.ContractNumber = strings.TrimSpace(*body.ContractNumber)
		if utf8.RuneCountInString(in.ContractNumber) > 100 {
			fields["contract_number"] = "Nomor kontrak maksimal 100 karakter."
		}
	}
	if body.ContractDurationMonths != nil {
		if *body.ContractDurationMonths < 0 {
			fields["contract_duration_months"] = "Durasi kontrak tidak valid."
		} else {
			in.ContractDurationMonths = *body.ContractDurationMonths
		}
	}

	if in.WorkBaseID == nil && in.DepartmentID == nil && in.PositionID == nil &&
		in.EmploymentStatus == nil && in.ContractType == nil {
		fields["work_base_id"] = "Pilih minimal satu perubahan (base kerja, bagian, jabatan, status kepegawaian, atau jenis kontrak)."
	}
	if err := h.validateMoveRefs(ctx, r, fields, in.WorkBaseID, in.DepartmentID, in.PositionID,
		in.SalaryGradeID, in.EmploymentStatus, in.ContractType, in.PayrollCycle); err != nil {
		return in, nil, err
	}

	if reason == "appointment" || reason == "demotion" {
		if in.EmploymentStatus == nil {
			fields["employment_status"] = "Status kepegawaian wajib diisi untuk " + reason + "."
		} else if ok, err := isActiveStatusWith(ctx, h.deps.DB, *in.EmploymentStatus); err != nil {
			return in, nil, err
		} else if !ok {
			fields["employment_status"] = "Status kepegawaian harus status aktif."
		}
		if in.ContractType == nil {
			fields["contract_type"] = "Jenis kontrak wajib diisi untuk " + reason + "."
		}
		if in.ContractType != nil && *in.ContractType == "pkwt" && in.ContractDurationMonths <= 0 {
			fields["contract_duration_months"] = "Durasi kontrak (bulan) wajib untuk PKWT."
		}
	}
	return in, fields, nil
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func (h *handler) movementStore(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	existing, err := h.readEmployee(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat karyawan.")
		return
	}
	_ = existing

	var body movementBody
	if !decode(w, r, &body) {
		return
	}
	in, fields, err := h.validateMovement(r.Context(), r, &body)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa pergerakan.")
		return
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}
	if (in.Reason == "appointment" || in.Reason == "demotion") &&
		!hasCorePermission(r, "employee.contract", auth.Create) {
		httpx.Forbidden(w, "employee.contract", string(auth.Create))
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	historyID, err := h.applyMovement(r.Context(), r, tx, id, in, actorID(r))
	if err != nil {
		h.respondWorkFailure(w, err, "Gagal menyimpan pergerakan.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan pergerakan.")
		return
	}
	item, err := h.loadWorkHistoryItem(r.Context(), historyID)
	if err != nil {
		h.fail(w, err, "Gagal memuat periode kerja yang baru.")
		return
	}
	httpx.JSON(w, http.StatusCreated, httpx.H{
		"data": item, "message": "Pergerakan karyawan berhasil dicatat.",
	})
}

func (h *handler) applyMovement(ctx context.Context, r *http.Request, tx *sql.Tx,
	employeeID int64, in movementInput, actor int64) (int64, error) {
	employee, err := lockEmployeeTx(ctx, tx, employeeID)
	if err != nil {
		return 0, err
	}
	if !employee.IsActive {
		return 0, workReject("employee", "Karyawan sudah nonaktif. Pergerakan tidak dapat dilakukan.")
	}

	previous, err := latestPeriodTx(ctx, tx, employeeID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, workReject("employee", "Karyawan belum memiliki periode kerja. Catat penempatan awal terlebih dahulu.")
	}
	if err != nil {
		return 0, err
	}

	if err := periodFitsEffective(previous.StartDate, previous.EndDate.String, in.EffectiveDate, false); err != nil {
		return 0, err
	}
	inheritedEnd := ""
	if previous.EndDate.Valid && previous.EndDate.String >= in.EffectiveDate {
		inheritedEnd = previous.EndDate.String
	}

	if _, err := tx.ExecContext(ctx, `UPDATE employee_work_histories
		SET end_date = $1, updated_by = $2, updated_at = NOW() WHERE id = $3`,
		addDays(in.EffectiveDate, -1), actor, previous.ID); err != nil {
		return 0, err
	}
	if err := assertNoOverlap(ctx, tx, employeeID, in.EffectiveDate, inheritedEnd, previous.ID, "effective_date"); err != nil {
		return 0, err
	}

	values := map[string]any{
		"work_base_id":      pickNullableInt(in.WorkBaseID, previous.WorkBaseID),
		"department_id":     pickNullableInt(in.DepartmentID, previous.DepartmentID),
		"position_id":       pickNullableInt(in.PositionID, previous.PositionID),
		"salary_grade_id":   pickNullableInt(in.SalaryGradeID, previous.SalaryGradeID),
		"employment_status": pickNullableString(in.EmploymentStatus, previous.EmploymentStatus),
		"contract_type":     pickNullableString(in.ContractType, previous.ContractType),
		"payroll_cycle":     pickNullableString(in.PayrollCycle, previous.PayrollCycle),
		"start_date":        in.EffectiveDate,
		"end_date":          nil,
		"actual_end":        nil,
		"tenure_start_date": resolveTenureStart(previous.TenureStartDate.String, previous.StartDate, in.Reason, in.EffectiveDate),
		"change_reason":     in.Reason,
		"notes":             nil,
	}
	if inheritedEnd != "" {
		values["end_date"] = inheritedEnd
	}
	if in.Notes != nil {
		values["notes"] = *in.Notes
	}
	newID, err := insertWorkPeriod(ctx, tx, employeeID, values, actor)
	if err != nil {
		return 0, err
	}

	if in.Reason == "appointment" || in.Reason == "demotion" {
		if err := h.replaceContract(ctx, r, tx, employee, newID, in, actor, isSuperadmin(r)); err != nil {
			return 0, err
		}
	}

	if err := h.record(r, tx, "create", "employee_work_history", newID, nil, httpx.H{
		"employee_id": employeeID, "start_date": in.EffectiveDate,
		"end_date": values["end_date"], "change_reason": in.Reason,
		"work_base_id": values["work_base_id"], "department_id": values["department_id"],
		"position_id": values["position_id"], "employment_status": values["employment_status"],
		"contract_type": values["contract_type"],
	}); err != nil {
		return 0, err
	}
	return newID, nil
}

func (h *handler) replaceContract(ctx context.Context, r *http.Request, tx *sql.Tx,
	employee *lockedEmployee, historyID int64, in movementInput, actor int64, bypassDate bool) error {
	type contractRow struct {
		ID        int64
		StartDate string
		EndDate   string
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, COALESCE(to_char(start_date,'YYYY-MM-DD'),''),
			COALESCE(to_char(end_date,'YYYY-MM-DD'),'')
		FROM employee_contracts
		WHERE employee_id = $1 AND is_latest = TRUE AND deleted_at IS NULL FOR UPDATE`, employee.ID)
	if err != nil {
		return err
	}
	contracts := make([]contractRow, 0, 2)
	for rows.Next() {
		var row contractRow
		if err := rows.Scan(&row.ID, &row.StartDate, &row.EndDate); err != nil {
			rows.Close()
			return err
		}
		contracts = append(contracts, row)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	expectedStart := ""
	for _, row := range contracts {
		if row.EndDate != "" {
			expectedStart = addDays(row.EndDate, 1)
		}
	}
	if expectedStart != "" && in.EffectiveDate != expectedStart && !bypassDate {
		return workReject("effective_date", fmt.Sprintf(
			"Tanggal berlaku harus %s (sehari setelah kontrak terakhir berakhir).",
			humanDate(expectedStart)))
	}

	limit := addDays(in.EffectiveDate, -1)
	for _, row := range contracts {
		endDate := limit
		if row.EndDate != "" && row.EndDate < limit {
			endDate = row.EndDate
		}
		if row.StartDate != "" && endDate < row.StartDate {
			endDate = row.StartDate
		}
		if _, err := tx.ExecContext(ctx, `UPDATE employee_contracts
			SET end_date = $1, status = 'expired', is_latest = FALSE,
			    updated_by = $2, updated_at = NOW() WHERE id = $3`,
			endDate, actor, row.ID); err != nil {
			return err
		}
	}

	if in.ContractType == nil || strings.TrimSpace(*in.ContractType) == "" {
		return workReject("contract_type", "Jenis kontrak wajib diisi untuk pengangkatan/demosi.")
	}
	contractType := *in.ContractType
	months := in.ContractDurationMonths
	if contractType == "pkwt" && months <= 0 {
		return workReject("contract_duration_months", "Durasi kontrak (bulan) wajib untuk PKWT.")
	}
	var endDate any
	if months > 0 {
		end, err := contractEndDate(in.EffectiveDate, int(months))
		if err != nil {
			return workReject("contract_duration_months", "Durasi kontrak tidak valid.")
		}
		endDate = end
	}

	number := in.ContractNumber
	if number == "" {
		number, err = nextContractNumber(ctx, tx, employee.Code, in.EffectiveDate)
		if err != nil {
			return err
		}
	} else {
		var dup int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM employee_contracts
			WHERE contract_number = $1 AND deleted_at IS NULL`, number).Scan(&dup); err != nil {
			return err
		}
		if dup > 0 {
			return workReject("contract_number", "Nomor kontrak sudah dipakai.")
		}
	}

	var notes any
	if in.Notes != nil {
		notes = *in.Notes
	}
	var contractID int64
	if err := tx.QueryRowContext(ctx, `INSERT INTO employee_contracts
		(uuid, employee_id, work_history_id, contract_number, contract_type, start_date, end_date,
		 status, is_latest, notes, created_by, updated_by, created_at, updated_at)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, 'active', TRUE, $7, $8, $8, NOW(), NOW())
		RETURNING id`,
		employee.ID, historyID, number, contractType, in.EffectiveDate, endDate, notes, actor).Scan(&contractID); err != nil {
		return err
	}
	return h.record(r, tx, "create", "employee_contract", contractID, nil, httpx.H{
		"employee_id": employee.ID, "work_history_id": historyID,
		"contract_number": number, "contract_type": contractType,
		"start_date": in.EffectiveDate, "end_date": endDate, "status": "active", "is_latest": true,
	})
}

func (h *handler) rehireStore(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	if _, err := h.readEmployee(r.Context(), id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpx.NotFound(w, "Karyawan tidak ditemukan.")
		} else {
			h.fail(w, err, "Gagal memuat karyawan.")
		}
		return
	}
	if !hasCorePermission(r, "employee.contract", auth.Create) {
		httpx.Forbidden(w, "employee.contract", string(auth.Create))
		return
	}

	var body rehireBody
	if !decode(w, r, &body) {
		return
	}
	in, fields, err := h.validateRehire(r.Context(), r, &body)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa rekrut ulang.")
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

	historyID, err := h.applyRehire(r.Context(), r, tx, id, in, actorID(r))
	if err != nil {
		h.respondWorkFailure(w, err, "Gagal menyimpan rekrut ulang.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan rekrut ulang.")
		return
	}
	item, err := h.loadWorkHistoryItem(r.Context(), historyID)
	if err != nil {
		h.fail(w, err, "Gagal memuat periode kerja yang baru.")
		return
	}
	httpx.JSON(w, http.StatusCreated, httpx.H{
		"data": item, "message": "Karyawan berhasil direkrut ulang.",
	})
}

func (h *handler) validateRehire(ctx context.Context, r *http.Request, body *rehireBody) (rehireInput, map[string]string, error) {
	in := rehireInput{}
	fields := map[string]string{}

	if body.StartDate == nil || strings.TrimSpace(*body.StartDate) == "" {
		fields["start_date"] = "Tanggal mulai wajib diisi."
	} else if parsed, ok := parseDate(*body.StartDate); !ok {
		fields["start_date"] = "Tanggal mulai tidak valid (YYYY-MM-DD)."
	} else {
		in.StartDate = parsed.Format("2006-01-02")
	}
	if body.WorkBaseID == nil || *body.WorkBaseID <= 0 {
		fields["work_base_id"] = "Work base wajib dipilih."
	} else {
		in.WorkBaseID = *body.WorkBaseID
		if err := h.ensureWorkBase(r, in.WorkBaseID); err != nil {
			fields["work_base_id"] = "Work base tidak dikenal atau di luar akses akun."
		}
	}
	in.DepartmentID = normalizePositiveID(body.DepartmentID)
	in.PositionID = normalizePositiveID(body.PositionID)
	in.SalaryGradeID = normalizePositiveID(body.SalaryGradeID)
	in.PayrollCycle = normalizeText(body.PayrollCycle)
	in.Notes = normalizeText(body.Notes)
	if in.Notes != nil && utf8.RuneCountInString(*in.Notes) > 2000 {
		fields["notes"] = "Catatan maksimal 2000 karakter."
	}

	if body.EmploymentStatus == nil || strings.TrimSpace(*body.EmploymentStatus) == "" {
		fields["employment_status"] = "Status kepegawaian wajib diisi."
	} else {
		value := strings.TrimSpace(*body.EmploymentStatus)
		ok, err := isActiveStatusWith(ctx, h.deps.DB, value)
		if err != nil {
			return in, nil, err
		}
		if !ok {
			fields["employment_status"] = "Status kepegawaian harus status aktif; status keluar hanya lewat Pengakhiran Kerja."
		} else {
			in.EmploymentStatus = value
		}
	}
	if body.ContractType == nil || strings.TrimSpace(*body.ContractType) == "" {
		fields["contract_type"] = "Jenis kontrak wajib diisi."
	} else {
		value := strings.TrimSpace(*body.ContractType)
		ok, err := referenceExists(ctx, h.deps.DB, "contract_type", value, true)
		if err != nil {
			return in, nil, err
		}
		if !ok {
			fields["contract_type"] = "Jenis kontrak tidak dikenal."
		} else {
			in.ContractType = value
		}
	}
	if body.ContractDurationMonths != nil {
		if *body.ContractDurationMonths < 0 {
			fields["contract_duration_months"] = "Durasi kontrak tidak valid."
		} else {
			in.ContractDurationMonths = *body.ContractDurationMonths
		}
	}
	if in.ContractType == "pkwt" && in.ContractDurationMonths <= 0 {
		fields["contract_duration_months"] = "Durasi kontrak (bulan) wajib untuk PKWT."
	}
	if body.ContractNumber != nil {
		in.ContractNumber = strings.TrimSpace(*body.ContractNumber)
		if utf8.RuneCountInString(in.ContractNumber) > 100 {
			fields["contract_number"] = "Nomor kontrak maksimal 100 karakter."
		}
	}
	if err := h.validateMoveRefs(ctx, r, fields, nil, in.DepartmentID, in.PositionID,
		in.SalaryGradeID, nil, nil, in.PayrollCycle); err != nil {
		return in, nil, err
	}
	return in, fields, nil
}

func (h *handler) applyRehire(ctx context.Context, r *http.Request, tx *sql.Tx,
	employeeID int64, in rehireInput, actor int64) (int64, error) {
	employee, err := lockEmployeeTx(ctx, tx, employeeID)
	if err != nil {
		return 0, err
	}
	if employee.IsActive {
		return 0, workReject("employee", "Karyawan masih aktif. Rekrut ulang hanya untuk karyawan yang sudah keluar.")
	}
	previous, err := latestPeriodTx(ctx, tx, employeeID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, workReject("employee", "Karyawan belum memiliki periode kerja. Gunakan Rekrutmen Baru.")
	}
	if err != nil {
		return 0, err
	}
	if !previous.EndDate.Valid || previous.EndDate.String == "" {
		return 0, workReject("employee", "Periode kerja terakhir masih berjalan. Tutup lewat Pengakhiran Kerja lebih dulu.")
	}
	if in.StartDate <= previous.EndDate.String {
		return 0, workReject("start_date", fmt.Sprintf(
			"Tanggal mulai harus setelah periode kerja terakhir berakhir (%s).",
			humanDate(previous.EndDate.String)))
	}
	if err := assertNoOverlap(ctx, tx, employeeID, in.StartDate, "", 0, "start_date"); err != nil {
		return 0, err
	}

	workBase := in.WorkBaseID
	values := map[string]any{
		"work_base_id":      workBase,
		"department_id":     pickNullableInt(in.DepartmentID, previous.DepartmentID),
		"position_id":       pickNullableInt(in.PositionID, previous.PositionID),
		"salary_grade_id":   pickNullableInt(in.SalaryGradeID, previous.SalaryGradeID),
		"employment_status": in.EmploymentStatus,
		"contract_type":     in.ContractType,
		"payroll_cycle":     pickNullableString(in.PayrollCycle, previous.PayrollCycle),
		"start_date":        in.StartDate,
		"end_date":          nil,
		"actual_end":        nil,
		"tenure_start_date": in.StartDate,
		"change_reason":     "rehire",
		"notes":             nil,
	}
	if in.Notes != nil {
		values["notes"] = *in.Notes
	}
	newID, err := insertWorkPeriod(ctx, tx, employeeID, values, actor)
	if err != nil {
		return 0, err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE employee_contracts
		SET is_latest = FALSE, updated_by = $1, updated_at = NOW()
		WHERE employee_id = $2 AND deleted_at IS NULL AND is_latest = TRUE`, actor, employeeID); err != nil {
		return 0, err
	}

	var endDate any
	if in.ContractDurationMonths > 0 {
		end, err := contractEndDate(in.StartDate, int(in.ContractDurationMonths))
		if err != nil {
			return 0, workReject("contract_duration_months", "Durasi kontrak tidak valid.")
		}
		endDate = end
	}
	number := in.ContractNumber
	if number == "" {
		number, err = nextContractNumber(ctx, tx, employee.Code, in.StartDate)
		if err != nil {
			return 0, err
		}
	} else {
		var dup int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM employee_contracts
			WHERE contract_number = $1 AND deleted_at IS NULL`, number).Scan(&dup); err != nil {
			return 0, err
		}
		if dup > 0 {
			return 0, workReject("contract_number", "Nomor kontrak sudah dipakai.")
		}
	}
	var notes any
	if in.Notes != nil {
		notes = *in.Notes
	}
	var contractID int64
	if err := tx.QueryRowContext(ctx, `INSERT INTO employee_contracts
		(uuid, employee_id, work_history_id, contract_number, contract_type, start_date, end_date,
		 status, is_latest, notes, created_by, updated_by, created_at, updated_at)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, 'active', TRUE, $7, $8, $8, NOW(), NOW())
		RETURNING id`,
		employeeID, newID, number, in.ContractType, in.StartDate, endDate, notes, actor).Scan(&contractID); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE employees SET is_active = TRUE,
		updated_by = $1, updated_at = NOW() WHERE id = $2`, actor, employeeID); err != nil {
		return 0, err
	}
	if err := h.record(r, tx, "update", "employee", employeeID,
		httpx.H{"is_active": false}, httpx.H{"is_active": true}); err != nil {
		return 0, err
	}
	if err := h.record(r, tx, "create", "employee_work_history", newID, nil, httpx.H{
		"employee_id": employeeID, "start_date": in.StartDate, "change_reason": "rehire",
		"tenure_start_date": in.StartDate, "work_base_id": workBase,
	}); err != nil {
		return 0, err
	}
	if err := h.record(r, tx, "create", "employee_contract", contractID, nil, httpx.H{
		"employee_id": employeeID, "work_history_id": newID, "contract_number": number,
		"contract_type": in.ContractType, "start_date": in.StartDate, "end_date": endDate,
		"status": "active", "is_latest": true,
	}); err != nil {
		return 0, err
	}
	return newID, nil
}

func (h *handler) respondWorkFailure(w http.ResponseWriter, err error, fallback string) {
	var fe *workFieldError
	if errors.As(err, &fe) {
		httpx.FieldError(w, map[string]string{fe.field: fe.message})
		return
	}
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Data tidak ditemukan.")
		return
	}
	h.fail(w, err, fallback)
}
