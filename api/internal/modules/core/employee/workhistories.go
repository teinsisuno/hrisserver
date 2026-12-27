package employee

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/hris-majalengka/api/internal/httpx"
)

func (h *handler) loadWorkHistories(ctx context.Context, employeeID int64) ([]httpx.H, error) {
	rows, err := h.deps.DB.QueryContext(ctx, `SELECT w.id, w.start_date, w.end_date, w.actual_end,
			w.tenure_start_date, w.change_reason, w.notes,
			w.work_base_id, wb.code, wb.name,
			w.department_id, d.name, w.position_id, p.name,
			w.employment_status, w.contract_type, w.payroll_cycle
		FROM employee_work_histories w
		LEFT JOIN work_bases wb ON wb.id = w.work_base_id
		LEFT JOIN departments d ON d.id = w.department_id
		LEFT JOIN positions p ON p.id = w.position_id
		WHERE w.employee_id = $1 AND w.deleted_at IS NULL
		ORDER BY w.start_date DESC, w.id DESC`, employeeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]httpx.H, 0, 4)
	for rows.Next() {
		var (
			historyID                       int64
			startDate                       sql.NullTime
			endDate, actualEnd, tenureStart sql.NullTime
			changeReason, notes             sql.NullString
			workBaseID                      sql.NullInt64
			workBaseCode, workBaseName      sql.NullString
			departmentID                    sql.NullInt64
			departmentName                  sql.NullString
			positionID                      sql.NullInt64
			positionName                    sql.NullString
			employmentStatus, contractType  sql.NullString
			payrollCycle                    sql.NullString
		)
		if err := rows.Scan(&historyID, &startDate, &endDate, &actualEnd, &tenureStart, &changeReason, &notes,
			&workBaseID, &workBaseCode, &workBaseName, &departmentID, &departmentName,
			&positionID, &positionName, &employmentStatus, &contractType, &payrollCycle); err != nil {
			return nil, err
		}
		items = append(items, httpx.H{
			"id":                historyID,
			"start_date":        nullDate(startDate),
			"end_date":          nullDate(endDate),
			"actual_end":        nullDate(actualEnd),
			"tenure_start_date": nullDate(tenureStart),
			"change_reason":     nullString(changeReason),
			"notes":             nullString(notes),
			"work_base_id":      nullInt(workBaseID),
			"work_base_code":    nullString(workBaseCode),
			"work_base_name":    nullString(workBaseName),
			"department_id":     nullInt(departmentID),
			"department_name":   nullString(departmentName),
			"position_id":       nullInt(positionID),
			"position_name":     nullString(positionName),
			"employment_status": nullString(employmentStatus),
			"contract_type":     nullString(contractType),
			"payroll_cycle":     nullString(payrollCycle),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (h *handler) loadWorkHistoryItem(ctx context.Context, id int64) (httpx.H, error) {
	var employeeID int64
	if err := h.deps.DB.QueryRowContext(ctx,
		`SELECT employee_id FROM employee_work_histories WHERE id = $1 AND deleted_at IS NULL`, id).
		Scan(&employeeID); err != nil {
		return nil, err
	}
	items, err := h.loadWorkHistories(ctx, employeeID)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if value, ok := item["id"].(int64); ok && value == id {
			return item, nil
		}
	}
	return nil, sql.ErrNoRows
}

func (h *handler) workHistories(w http.ResponseWriter, r *http.Request) {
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
	items, err := h.loadWorkHistories(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat riwayat pekerjaan.")
		return
	}
	httpx.Data(w, items)
}

type workHistoryUpdateBody struct {
	WorkBaseID       nullableInt    `json:"work_base_id"`
	DepartmentID     nullableInt    `json:"department_id"`
	PositionID       nullableInt    `json:"position_id"`
	SalaryGradeID    nullableInt    `json:"salary_grade_id"`
	EmploymentStatus nullableString `json:"employment_status"`
	ContractType     nullableString `json:"contract_type"`
	PayrollCycle     nullableString `json:"payroll_cycle"`
	ChangeReason     nullableString `json:"change_reason"`
	Notes            nullableString `json:"notes"`
	StartDate        nullableString `json:"start_date"`
	EndDate          nullableString `json:"end_date"`
	TenureStartDate  nullableString `json:"tenure_start_date"`
}

func matchNullableInt(current sql.NullInt64, next nullableInt) (changed bool, value any, errMsg string) {
	if !next.Set {
		return false, nil, ""
	}
	if next.Value == nil {
		if !current.Valid {
			return false, nil, ""
		}
		return true, nil, ""
	}
	if *next.Value <= 0 {
		return false, nil, "Nilai tidak valid."
	}
	if current.Valid && current.Int64 == *next.Value {
		return false, nil, ""
	}
	return true, *next.Value, ""
}

func matchNullableString(current sql.NullString, next nullableString) (changed bool, value any) {
	if !next.Set {
		return false, nil
	}
	nextValue := ""
	if next.Value != nil {
		nextValue = strings.TrimSpace(*next.Value)
	}
	currentValue := ""
	if current.Valid {
		currentValue = strings.TrimSpace(current.String)
	}
	if currentValue == nextValue {
		return false, nil
	}
	if nextValue == "" {
		return true, nil
	}
	return true, nextValue
}

func (h *handler) workHistoryUpdate(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	historyID, ok := pathID(r, "hid")
	if !ok {
		httpx.NotFound(w, "Periode kerja tidak ditemukan.")
		return
	}
	if _, err := h.readEmployee(r.Context(), employeeID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpx.NotFound(w, "Karyawan tidak ditemukan.")
		} else {
			h.fail(w, err, "Gagal memuat karyawan.")
		}
		return
	}
	var body workHistoryUpdateBody
	if !decode(w, r, &body) {
		return
	}
	if body.WorkBaseID.Set && body.WorkBaseID.Value != nil {
		if *body.WorkBaseID.Value <= 0 || h.ensureWorkBase(r, *body.WorkBaseID.Value) != nil {
			httpx.FieldError(w, map[string]string{"work_base_id": "Work base tidak dikenal atau di luar akses akun."})
			return
		}
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var employeeActive bool
	if err := tx.QueryRowContext(r.Context(), `SELECT is_active FROM employees
		WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, employeeID).Scan(&employeeActive); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpx.NotFound(w, "Karyawan tidak ditemukan.")
		} else {
			h.fail(w, err, "Gagal mengunci karyawan.")
		}
		return
	}
	period, err := periodByIDTx(r.Context(), tx, historyID, true)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && period.EmployeeID != employeeID) {
		httpx.NotFound(w, "Periode kerja tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat periode kerja.")
		return
	}

	fields := map[string]string{}
	changes := map[string]any{}

	if changed, value, message := matchNullableInt(period.WorkBaseID, body.WorkBaseID); changed {
		changes["work_base_id"] = value
	} else if message != "" {
		fields["work_base_id"] = message
	}
	for field, spec := range map[string]struct {
		current sql.NullInt64
		next    nullableInt
	}{
		"department_id":   {period.DepartmentID, body.DepartmentID},
		"position_id":     {period.PositionID, body.PositionID},
		"salary_grade_id": {period.SalaryGradeID, body.SalaryGradeID},
	} {
		changed, value, message := matchNullableInt(spec.current, spec.next)
		if message != "" {
			fields[field] = message
		} else if changed {
			if value != nil {
				var exists bool
				var err error
				switch field {
				case "department_id":
					err = tx.QueryRowContext(r.Context(), `SELECT EXISTS (SELECT 1 FROM departments
						WHERE id = $1 AND deleted_at IS NULL)`, value).Scan(&exists)
				case "position_id":
					err = tx.QueryRowContext(r.Context(), `SELECT EXISTS (SELECT 1 FROM positions
						WHERE id = $1 AND deleted_at IS NULL)`, value).Scan(&exists)
				case "salary_grade_id":
					err = tx.QueryRowContext(r.Context(), `SELECT EXISTS (SELECT 1 FROM salary_grades
						WHERE id = $1 AND deleted_at IS NULL)`, value).Scan(&exists)
				}
				if err != nil {
					h.fail(w, err, "Gagal memeriksa referensi periode.")
					return
				}
				if !exists {
					fields[field] = "Nilai referensi tidak ditemukan."
					continue
				}
			}
			changes[field] = value
		}
	}

	for field, spec := range map[string]struct {
		current sql.NullString
		next    nullableString
		group   string
	}{
		"contract_type": {period.ContractType, body.ContractType, "contract_type"},
		"payroll_cycle": {period.PayrollCycle, body.PayrollCycle, "payroll_cycle"},
		"change_reason": {period.ChangeReason, body.ChangeReason, "change_reason"},
	} {
		changed, value := matchNullableString(spec.current, spec.next)
		if !changed {
			continue
		}
		if value != nil {
			if field == "change_reason" && value == "historical" {
				fields[field] = `Alasan "Periode Historis" hanya dipakai oleh periode yang dibuat lewat Tambah Periode Lampau.`
				continue
			}
			ok, err := referenceExists(r.Context(), tx, spec.group, value.(string), true)
			if err != nil {
				h.fail(w, err, "Gagal memeriksa referensi periode.")
				return
			}
			if !ok {
				fields[field] = "Nilai tidak dikenal pada katalog referensi."
				continue
			}
		}
		changes[field] = value
	}

	if changed, value := matchNullableString(period.EmploymentStatus, body.EmploymentStatus); changed {
		if value != nil {
			ok, err := isActiveStatusWith(r.Context(), tx, value.(string))
			if err != nil {
				h.fail(w, err, "Gagal memeriksa status kepegawaian.")
				return
			}
			if !ok {
				fields["employment_status"] = "Status berakhir hanya bisa dicatat lewat Pengakhiran Kerja, bukan koreksi periode."
				value = nil
			}
		}
		if fields["employment_status"] == "" {
			changes["employment_status"] = value
		}
	}

	if changed, value := matchNullableString(period.Notes, body.Notes); changed {
		if value != nil && utf8.RuneCountInString(value.(string)) > 2000 {
			fields["notes"] = "Catatan maksimal 2000 karakter."
		} else {
			changes["notes"] = value
		}
	}

	for field, spec := range map[string]struct {
		current sql.NullString
		next    nullableString
	}{
		"start_date":        {sql.NullString{String: period.StartDate, Valid: period.StartDate != ""}, body.StartDate},
		"end_date":          {period.EndDate, body.EndDate},
		"tenure_start_date": {period.TenureStartDate, body.TenureStartDate},
	} {
		if !spec.next.Set {
			continue
		}
		nextValue := ""
		if spec.next.Value != nil {
			nextValue = strings.TrimSpace(*spec.next.Value)
		}
		if nextValue != "" {
			parsed, ok := parseDate(nextValue)
			if !ok {
				fields[field] = "Tanggal tidak valid (YYYY-MM-DD)."
				continue
			}
			nextValue = parsed.Format("2006-01-02")
		}
		currentValue := ""
		if spec.current.Valid {
			currentValue = spec.current.String
		}
		if currentValue == nextValue {
			continue
		}
		if nextValue == "" {
			changes[field] = nil
		} else {
			changes[field] = nextValue
		}
	}

	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}
	if len(changes) == 0 {
		httpx.FieldError(w, map[string]string{"notes": "Tidak ada perubahan yang dicatat."})
		return
	}

	var terminationCount int
	if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM employee_terminations
		WHERE work_history_id = $1 AND deleted_at IS NULL`, period.ID).Scan(&terminationCount); err != nil {
		h.fail(w, err, "Gagal memeriksa rujukan pengakhiran.")
		return
	}
	if terminationCount > 0 {
		if _, ok := changes["end_date"]; ok {
			httpx.FieldError(w, map[string]string{
				"end_date": "Periode ini ditutup oleh pengakhiran kerja. Tanggal berakhirnya hanya bisa diubah lewat alur pengakhiran.",
			})
			return
		}
		if _, ok := changes["employment_status"]; ok {
			httpx.FieldError(w, map[string]string{
				"employment_status": "Status periode ini ditetapkan oleh pengakhiran kerja. Batalkan pengakhiran bila statusnya ingin diubah.",
			})
			return
		}
	}

	onlyNotes := true
	for field := range changes {
		if field != "notes" {
			onlyNotes = false
		}
	}
	if !onlyNotes {
		blockers, err := h.workHistoryBlockers(r.Context(), tx, period)
		if err != nil {
			h.fail(w, err, "Gagal memeriksa pemakaian periode.")
			return
		}
		if len(blockers) > 0 {
			httpx.FieldError(w, map[string]string{
				"period": "Periode ini sudah dirujuk data lain: " + strings.Join(blockers, ", ") +
					". Hanya catatan yang boleh diubah. Bereskan data itu lebih dulu.",
			})
			return
		}
	}

	start := period.StartDate
	if value, ok := changes["start_date"]; ok {
		if value == nil {
			start = ""
		} else {
			start = value.(string)
		}
	}
	if start == "" {
		httpx.FieldError(w, map[string]string{"start_date": "Tanggal mulai periode tidak boleh kosong."})
		return
	}
	end := period.EndDate.String
	if value, ok := changes["end_date"]; ok {
		if value == nil {
			end = ""
		} else {
			end = value.(string)
		}
	}
	if end != "" && end < start {
		httpx.FieldError(w, map[string]string{"end_date": "Tanggal berakhir tidak boleh lebih awal dari tanggal mulai periode."})
		return
	}
	if end == "" && !employeeActive {
		httpx.FieldError(w, map[string]string{"end_date": "Karyawan sudah nonaktif; periode terakhirnya tidak boleh dibuka kembali menjadi periode berjalan."})
		return
	}
	if err := assertNoOverlap(r.Context(), tx, employeeID, start, end, period.ID, "start_date"); err != nil {
		h.respondWorkFailure(w, err, "Gagal memeriksa tumpang tindih periode.")
		return
	}

	assigned := make([]string, 0, len(changes)+2)
	assignArgs := make([]any, 0, len(changes)+3)
	for field, value := range changes {
		assigned = append(assigned, field+" = $"+fmt.Sprint(len(assignArgs)+1))
		assignArgs = append(assignArgs, value)
	}
	assignArgs = append(assignArgs, actorID(r))
	assigned = append(assigned, "updated_by = $"+fmt.Sprint(len(assignArgs)))
	assignArgs = append(assignArgs, period.ID)
	assigned = append(assigned, "updated_at = NOW()")
	if _, err := tx.ExecContext(r.Context(), `UPDATE employee_work_histories SET `+
		strings.Join(assigned, ", ")+` WHERE id = $`+fmt.Sprint(len(assignArgs)),
		assignArgs...); err != nil {
		h.fail(w, err, "Gagal menyimpan koreksi periode.")
		return
	}

	oldValues := httpx.H{
		"work_base_id": nullInt(period.WorkBaseID), "department_id": nullInt(period.DepartmentID),
		"position_id": nullInt(period.PositionID), "salary_grade_id": nullInt(period.SalaryGradeID),
		"employment_status": nullString(period.EmploymentStatus), "contract_type": nullString(period.ContractType),
		"payroll_cycle": nullString(period.PayrollCycle), "change_reason": nullString(period.ChangeReason),
		"notes": nullString(period.Notes), "start_date": period.StartDate,
		"end_date": nullString(period.EndDate), "tenure_start_date": nullString(period.TenureStartDate),
	}
	if err := h.record(r, tx, "update", "employee_work_history", period.ID, oldValues, changes); err != nil {
		h.fail(w, err, "Gagal mencatat audit koreksi periode.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan koreksi periode.")
		return
	}
	item, err := h.loadWorkHistoryItem(r.Context(), historyID)
	if err != nil {
		h.fail(w, err, "Gagal memuat periode kerja.")
		return
	}
	httpx.JSON(w, http.StatusOK, httpx.H{
		"data": item, "message": "Periode kerja berhasil dikoreksi.",
	})
}

// workHistoryBlockers mengembalikan daftar data lain yang merujuk periode.
func (h *handler) workHistoryBlockers(ctx context.Context, tx *sql.Tx, period *workPeriod) ([]string, error) {
	var blockers []string
	check := func(label, query string, args ...any) error {
		var count int
		if err := tx.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			blockers = append(blockers, label)
		}
		return nil
	}
	if err := check("pengakhiran kerja", `SELECT COUNT(*) FROM employee_terminations
		WHERE work_history_id = $1 AND deleted_at IS NULL`, period.ID); err != nil {
		return nil, err
	}
	if err := check("kontrak", `SELECT COUNT(*) FROM employee_contracts
		WHERE work_history_id = $1 AND deleted_at IS NULL`, period.ID); err != nil {
		return nil, err
	}
	if err := check("hasil payroll", `SELECT COUNT(*) FROM pay_records pr
		JOIN pay_periods pp ON pp.id = pr.pay_period_id
		WHERE pr.employee_id = $1 AND pr.deleted_at IS NULL AND pp.deleted_at IS NULL
		  AND pp.start_date <= $3 AND pp.end_date >= $2`,
		period.EmployeeID, period.StartDate, firstNonEmpty(period.EndDate.String, "9999-12-31")); err != nil {
		return nil, err
	}
	return blockers, nil
}

func (h *handler) workHistoryDestroy(w http.ResponseWriter, r *http.Request) {
	employeeID, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Karyawan tidak ditemukan.")
		return
	}
	historyID, ok := pathID(r, "hid")
	if !ok {
		httpx.NotFound(w, "Periode kerja tidak ditemukan.")
		return
	}
	if _, err := h.readEmployee(r.Context(), employeeID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpx.NotFound(w, "Karyawan tidak ditemukan.")
		} else {
			h.fail(w, err, "Gagal memuat karyawan.")
		}
		return
	}
	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	period, err := periodByIDTx(r.Context(), tx, historyID, true)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && period.EmployeeID != employeeID) {
		httpx.NotFound(w, "Periode kerja tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat periode kerja.")
		return
	}
	if _, err := lockEmployeeTx(r.Context(), tx, employeeID); err != nil {
		h.respondWorkFailure(w, err, "Gagal mengunci karyawan.")
		return
	}
	var successorStart string
	err = tx.QueryRowContext(r.Context(), `SELECT to_char(start_date,'YYYY-MM-DD')
		FROM employee_work_histories
		WHERE employee_id = $1 AND id <> $2 AND deleted_at IS NULL
		  AND (start_date > $3 OR (start_date = $3 AND id > $2))
		ORDER BY start_date ASC, id ASC LIMIT 1`,
		employeeID, period.ID, period.StartDate).Scan(&successorStart)
	if err == nil && successorStart != "" {
		httpx.FieldError(w, map[string]string{
			"period": fmt.Sprintf(
				"Periode ini bukan periode terakhir (ada periode yang mulai %s). Menghapusnya meninggalkan celah tanggal — hapus dari periode terakhir, atau koreksi tanggal berakhirnya.",
				humanDate(successorStart)),
		})
		return
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		h.fail(w, err, "Gagal memeriksa periode penerus.")
		return
	}
	if period.EndDate.String == "" {
		httpx.FieldError(w, map[string]string{
			"period": "Periode yang masih berjalan tidak bisa dihapus. Tutup periodenya lebih dulu lewat pengakhiran kerja.",
		})
		return
	}
	var total int
	if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM employee_work_histories
		WHERE employee_id = $1 AND deleted_at IS NULL`, employeeID).Scan(&total); err != nil {
		h.fail(w, err, "Gagal menghitung periode kerja.")
		return
	}
	if total <= 1 {
		httpx.FieldError(w, map[string]string{
			"period": "Ini satu-satunya periode kerja karyawan. Menghapusnya menghilangkan seluruh riwayat kepegawaiannya.",
		})
		return
	}
	blockers, err := h.workHistoryBlockers(r.Context(), tx, period)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa pemakaian periode.")
		return
	}
	if len(blockers) > 0 {
		httpx.FieldError(w, map[string]string{
			"period": "Periode ini masih dirujuk data lain: " + strings.Join(blockers, ", ") +
				". Hapus atau pindahkan data itu lebih dulu.",
		})
		return
	}
	if _, err := tx.ExecContext(r.Context(), `UPDATE employee_work_histories
		SET deleted_at = NOW(), updated_by = $1, updated_at = NOW() WHERE id = $2`,
		actorID(r), period.ID); err != nil {
		h.fail(w, err, "Gagal menghapus periode kerja.")
		return
	}
	if err := h.record(r, tx, "delete", "employee_work_history", period.ID, period, nil); err != nil {
		h.fail(w, err, "Gagal mencatat audit hapus periode.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menghapus periode kerja.")
		return
	}
	httpx.JSON(w, http.StatusOK, httpx.H{"message": "Periode kerja berhasil dihapus."})
}
