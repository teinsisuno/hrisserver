package employee

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/hris-majalengka/api/internal/httpx"
)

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

	rows, err := h.deps.DB.QueryContext(r.Context(), `SELECT w.id, w.start_date, w.end_date, w.actual_end,
			w.tenure_start_date, w.change_reason, w.notes,
			w.work_base_id, wb.code, wb.name,
			w.department_id, d.name, w.position_id, p.name,
			w.employment_status, w.contract_type, w.payroll_cycle
		FROM employee_work_histories w
		LEFT JOIN work_bases wb ON wb.id = w.work_base_id
		LEFT JOIN departments d ON d.id = w.department_id
		LEFT JOIN positions p ON p.id = w.position_id
		WHERE w.employee_id = $1 AND w.deleted_at IS NULL
		ORDER BY w.start_date DESC, w.id DESC`, id)
	if err != nil {
		h.fail(w, err, "Gagal memuat riwayat pekerjaan.")
		return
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
			h.fail(w, err, "Gagal membaca riwayat pekerjaan.")
			return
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
	httpx.Data(w, items)
}
