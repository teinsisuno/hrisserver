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

type terminationBody struct {
	TerminationType     *string  `json:"termination_type"`
	TerminationDate     *string  `json:"termination_date"`
	EffectiveDate       *string  `json:"effective_date"`
	Reason              *string  `json:"reason"`
	SettlementAmount    *float64 `json:"settlement_amount"`
	SettlementNotes     *string  `json:"settlement_notes"`
	IsEligibleForRehire *bool    `json:"is_eligible_for_rehire"`
	ClearanceAsset      *bool    `json:"clearance_asset"`
	ClearanceFinance    *bool    `json:"clearance_finance"`
	ClearanceIT         *bool    `json:"clearance_it"`
	ClearanceNotes      *string  `json:"clearance_notes"`
}

type terminationInput struct {
	TerminationType     string
	TerminationDate     string
	EffectiveDate       string
	Reason              *string
	SettlementAmount    *float64
	SettlementNotes     *string
	IsEligibleForRehire bool
	ClearanceAsset      bool
	ClearanceFinance    bool
	ClearanceIT         bool
	ClearanceNotes      *string
}

type terminationRow struct {
	ID                       int64
	EmployeeID               int64
	EmployeeCode             string
	EmployeeName             string
	WorkHistoryID            sql.NullInt64
	TerminationType          string
	TerminationDate          string
	EffectiveDate            string
	Reason                   sql.NullString
	SettlementAmount         sql.NullFloat64
	SettlementNotes          sql.NullString
	IsEligibleForRehire      bool
	ClearanceAsset           bool
	ClearanceFinance         bool
	ClearanceIT              bool
	ClearanceNotes           sql.NullString
	ApprovalStatus           string
	ApprovedBy               sql.NullInt64
	ApprovedAt               sql.NullTime
	ApprovalNotes            sql.NullString
	PreviousEmploymentStatus sql.NullString
	CreatedAt                sql.NullTime
	UpdatedAt                sql.NullTime
}

const terminationSelect = `t.id, t.employee_id, e.employee_code, e.name, t.work_history_id,
	t.termination_type, to_char(t.termination_date,'YYYY-MM-DD'),
	to_char(t.effective_date,'YYYY-MM-DD'), t.reason, t.settlement_amount::double precision,
	t.settlement_notes, t.is_eligible_for_rehire, t.clearance_asset, t.clearance_finance,
	t.clearance_it, t.clearance_notes, t.approval_status, t.approved_by, t.approved_at,
	t.approval_notes, t.previous_employment_status, t.created_at, t.updated_at
	FROM employee_terminations t
	JOIN employees e ON e.id = t.employee_id AND e.deleted_at IS NULL`

func scanTermination(scanner interface{ Scan(dest ...any) error }) (*terminationRow, error) {
	row := &terminationRow{}
	err := scanner.Scan(&row.ID, &row.EmployeeID, &row.EmployeeCode, &row.EmployeeName,
		&row.WorkHistoryID, &row.TerminationType, &row.TerminationDate, &row.EffectiveDate,
		&row.Reason, &row.SettlementAmount, &row.SettlementNotes, &row.IsEligibleForRehire,
		&row.ClearanceAsset, &row.ClearanceFinance, &row.ClearanceIT, &row.ClearanceNotes,
		&row.ApprovalStatus, &row.ApprovedBy, &row.ApprovedAt, &row.ApprovalNotes,
		&row.PreviousEmploymentStatus, &row.CreatedAt, &row.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (h *handler) terminationDTO(row *terminationRow, labels map[string]refLabel) httpx.H {
	label, color := labelFrom(labels, sql.NullString{String: row.TerminationType, Valid: row.TerminationType != ""})
	return httpx.H{
		"id":                         row.ID,
		"employee_id":                row.EmployeeID,
		"employee_code":              row.EmployeeCode,
		"employee_name":              row.EmployeeName,
		"work_history_id":            nullInt(row.WorkHistoryID),
		"termination_type":           row.TerminationType,
		"termination_type_label":     label,
		"termination_type_warna":     color,
		"termination_date":           row.TerminationDate,
		"effective_date":             row.EffectiveDate,
		"reason":                     nullString(row.Reason),
		"settlement_amount":          nullFloat(row.SettlementAmount),
		"settlement_notes":           nullString(row.SettlementNotes),
		"is_eligible_for_rehire":     row.IsEligibleForRehire,
		"clearance_asset":            row.ClearanceAsset,
		"clearance_finance":          row.ClearanceFinance,
		"clearance_it":               row.ClearanceIT,
		"clearance_notes":            nullString(row.ClearanceNotes),
		"approval_status":            row.ApprovalStatus,
		"approved_by":                nullInt(row.ApprovedBy),
		"approved_at":                nullTime(row.ApprovedAt, h.deps.Cfg.Location()),
		"approval_notes":             nullString(row.ApprovalNotes),
		"previous_employment_status": nullString(row.PreviousEmploymentStatus),
		"created_at":                 nullTime(row.CreatedAt, h.deps.Cfg.Location()),
		"updated_at":                 nullTime(row.UpdatedAt, h.deps.Cfg.Location()),
	}
}

func minRunes(value string, limit int, field string, fields map[string]string) {
	if utf8.RuneCountInString(value) > limit {
		fields[field] = "Teks maksimal " + fmt.Sprint(limit) + " karakter."
	}
}

func (h *handler) validateTermination(ctx context.Context, body *terminationBody) (terminationInput, map[string]string, error) {
	in := terminationInput{}
	fields := map[string]string{}

	if body.TerminationType == nil || strings.TrimSpace(*body.TerminationType) == "" {
		fields["termination_type"] = "Jenis pengakhiran wajib diisi."
	} else {
		value := strings.TrimSpace(*body.TerminationType)
		ok, err := referenceExists(ctx, h.deps.DB, "termination_type", value, true)
		if err != nil {
			return in, nil, err
		}
		if !ok {
			fields["termination_type"] = "Jenis pengakhiran tidak dikenal."
		} else {
			in.TerminationType = value
		}
	}

	if body.TerminationDate == nil || strings.TrimSpace(*body.TerminationDate) == "" {
		fields["termination_date"] = "Tanggal keputusan wajib diisi."
	} else if parsed, ok := parseDate(*body.TerminationDate); !ok {
		fields["termination_date"] = "Tanggal keputusan tidak valid (YYYY-MM-DD)."
	} else {
		in.TerminationDate = parsed.Format("2006-01-02")
	}
	if body.EffectiveDate == nil || strings.TrimSpace(*body.EffectiveDate) == "" {
		fields["effective_date"] = "Tanggal efektif wajib diisi."
	} else if parsed, ok := parseDate(*body.EffectiveDate); !ok {
		fields["effective_date"] = "Tanggal efektif tidak valid (YYYY-MM-DD)."
	} else {
		in.EffectiveDate = parsed.Format("2006-01-02")
	}
	if in.TerminationDate != "" && in.EffectiveDate != "" && in.EffectiveDate < in.TerminationDate {
		fields["effective_date"] = "Tanggal efektif harus sama atau setelah tanggal keputusan."
	}

	if body.SettlementAmount != nil {
		if *body.SettlementAmount < 0 {
			fields["settlement_amount"] = "Jumlah uang pisah tidak boleh negatif."
		} else {
			value := *body.SettlementAmount
			in.SettlementAmount = &value
		}
	}
	in.Reason = normalizeText(body.Reason)
	if in.Reason != nil {
		minRunes(*in.Reason, 2000, "reason", fields)
	}
	in.SettlementNotes = normalizeText(body.SettlementNotes)
	if in.SettlementNotes != nil {
		minRunes(*in.SettlementNotes, 2000, "settlement_notes", fields)
	}
	in.ClearanceNotes = normalizeText(body.ClearanceNotes)
	if in.ClearanceNotes != nil {
		minRunes(*in.ClearanceNotes, 2000, "clearance_notes", fields)
	}
	if body.IsEligibleForRehire != nil {
		in.IsEligibleForRehire = *body.IsEligibleForRehire
	}
	if body.ClearanceAsset != nil {
		in.ClearanceAsset = *body.ClearanceAsset
	}
	if body.ClearanceFinance != nil {
		in.ClearanceFinance = *body.ClearanceFinance
	}
	if body.ClearanceIT != nil {
		in.ClearanceIT = *body.ClearanceIT
	}
	return in, fields, nil
}

func (h *handler) terminationIndex(w http.ResponseWriter, r *http.Request) {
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

	rows, err := h.deps.DB.QueryContext(r.Context(), `SELECT `+terminationSelect+`
		WHERE t.employee_id = $1 AND t.deleted_at IS NULL
		ORDER BY t.effective_date DESC, t.id DESC`, id)
	if err != nil {
		h.fail(w, err, "Gagal memuat pengakhiran karyawan.")
		return
	}
	defer rows.Close()

	labels, err := h.referenceLabels(r.Context(), "termination_type")
	if err != nil {
		h.fail(w, err, "Gagal memuat referensi jenis pengakhiran.")
		return
	}
	items := make([]httpx.H, 0, 2)
	for rows.Next() {
		row, err := scanTermination(rows)
		if err != nil {
			h.fail(w, err, "Gagal membaca pengakhiran karyawan.")
			return
		}
		items = append(items, h.terminationDTO(row, labels))
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca pengakhiran karyawan.")
		return
	}
	httpx.Data(w, items)
}

func (h *handler) terminationAll(w http.ResponseWriter, r *http.Request) {
	fields := map[string]string{}
	args := []any{}
	where := []string{"t.deleted_at IS NULL", "e.deleted_at IS NULL"}

	if raw := strings.TrimSpace(r.URL.Query().Get("work_base_id")); raw != "" {
		baseID, ok := h.workBaseID(r)
		if !ok {
			fields["work_base_id"] = "Work base tidak dikenal atau di luar akses akun."
		} else {
			mark := argMark(&args, baseID)
			where = append(where, `(SELECT w2.work_base_id FROM employee_work_histories w2
				WHERE w2.employee_id = e.id AND w2.deleted_at IS NULL
				ORDER BY (w2.end_date IS NULL) DESC, w2.start_date DESC, w2.id DESC
				LIMIT 1) = `+mark)
		}
	}
	if value := strings.TrimSpace(r.URL.Query().Get("termination_type")); value != "" {
		ok, err := referenceExists(r.Context(), h.deps.DB, "termination_type", value, false)
		if err != nil {
			h.fail(w, err, "Gagal memeriksa jenis pengakhiran.")
			return
		}
		if !ok {
			fields["termination_type"] = "Jenis pengakhiran tidak dikenal."
		} else {
			where = append(where, "t.termination_type = "+argMark(&args, value))
		}
	}
	if value := strings.TrimSpace(r.URL.Query().Get("approval_status")); value != "" {
		if value != "pending" && value != "approved" && value != "rejected" {
			fields["approval_status"] = "Status persetujuan tidak dikenal."
		} else {
			where = append(where, "t.approval_status = "+argMark(&args, value))
		}
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	page := readPagination(r)
	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM employee_terminations t
		 JOIN employees e ON e.id = t.employee_id AND e.deleted_at IS NULL
		 WHERE `+whereSQL, args...).Scan(&total); err != nil {
		h.fail(w, err, "Gagal menghitung daftar pengakhiran.")
		return
	}
	limitMark := argMark(&args, page.PerPage)
	offsetMark := argMark(&args, page.Offset)
	rows, err := h.deps.DB.QueryContext(r.Context(), `SELECT `+terminationSelect+`
		WHERE `+whereSQL+` ORDER BY t.effective_date DESC, t.id DESC LIMIT `+limitMark+` OFFSET `+offsetMark,
		args...)
	if err != nil {
		h.fail(w, err, "Gagal memuat daftar pengakhiran.")
		return
	}
	defer rows.Close()

	labels, err := h.referenceLabels(r.Context(), "termination_type")
	if err != nil {
		h.fail(w, err, "Gagal memuat referensi jenis pengakhiran.")
		return
	}
	items := make([]httpx.H, 0, page.PerPage)
	for rows.Next() {
		row, err := scanTermination(rows)
		if err != nil {
			h.fail(w, err, "Gagal membaca daftar pengakhiran.")
			return
		}
		items = append(items, h.terminationDTO(row, labels))
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca daftar pengakhiran.")
		return
	}
	httpx.Page(w, items, page.meta(total))
}

func (h *handler) periodEndTx(ctx context.Context, tx *sql.Tx, date string) (string, error) {
	var end string
	err := tx.QueryRowContext(ctx, `SELECT COALESCE(to_char(end_date,'YYYY-MM-DD'),'')
		FROM pay_periods
		WHERE deleted_at IS NULL AND start_date <= $1::date AND end_date >= $1::date
		ORDER BY start_date DESC LIMIT 1`, date).Scan(&end)
	if errors.Is(err, sql.ErrNoRows) {
		return endOfMonth(date), nil
	}
	if err != nil {
		return "", err
	}
	if end == "" {
		return endOfMonth(date), nil
	}
	return end, nil
}

func (h *handler) terminationStore(w http.ResponseWriter, r *http.Request) {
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
	var body terminationBody
	if !decode(w, r, &body) {
		return
	}
	in, fields, err := h.validateTermination(r.Context(), &body)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa pengakhiran.")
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

	terminationID, err := h.recordTermination(r.Context(), r, tx, id, in, actorID(r))
	if err != nil {
		h.respondWorkFailure(w, err, "Gagal menyimpan pengakhiran.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan pengakhiran.")
		return
	}
	row, err := h.loadTermination(r.Context(), terminationID)
	if err != nil {
		h.fail(w, err, "Gagal memuat pengakhiran yang baru.")
		return
	}
	labels, err := h.referenceLabels(r.Context(), "termination_type")
	if err != nil {
		h.fail(w, err, "Gagal memuat referensi jenis pengakhiran.")
		return
	}
	httpx.JSON(w, http.StatusCreated, httpx.H{
		"data":    h.terminationDTO(row, labels),
		"message": "Pengakhiran karyawan berhasil dicatat.",
	})
}

func (h *handler) loadTermination(ctx context.Context, id int64) (*terminationRow, error) {
	return scanTermination(h.deps.DB.QueryRowContext(ctx, `SELECT `+terminationSelect+`
		WHERE t.id = $1 AND t.deleted_at IS NULL`, id))
}

func (h *handler) recordTermination(ctx context.Context, r *http.Request, tx *sql.Tx,
	employeeID int64, in terminationInput, actor int64) (int64, error) {
	employee, err := lockEmployeeTx(ctx, tx, employeeID)
	if err != nil {
		return 0, err
	}
	if !employee.IsActive {
		return 0, workReject("employee", "Karyawan sudah nonaktif. Pengakhiran tidak dapat dilakukan.")
	}
	period, err := latestPeriodTx(ctx, tx, employeeID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, workReject("effective_date", "Karyawan belum memiliki periode kerja untuk diakhiri.")
	}
	if err != nil {
		return 0, err
	}
	if err := periodFitsEffective(period.StartDate, period.EndDate.String, in.EffectiveDate, true); err != nil {
		return 0, err
	}

	endDate, err := h.periodEndTx(ctx, tx, in.EffectiveDate)
	if err != nil {
		return 0, err
	}
	notes := firstNonEmpty(deref(in.Reason), deref(in.SettlementNotes))
	var notesValue any
	if notes != "" {
		notesValue = notes
	}
	if _, err := tx.ExecContext(ctx, `UPDATE employee_work_histories
		SET end_date = $1, actual_end = $2, employment_status = $3, change_reason = $4,
		    notes = $5, updated_by = $6, updated_at = NOW()
		WHERE id = $7`,
		endDate, in.EffectiveDate, in.TerminationType, in.TerminationType, notesValue, actor, period.ID); err != nil {
		return 0, err
	}
	var previousStatus any
	if period.EmploymentStatus.Valid && period.EmploymentStatus.String != "" {
		previousStatus = period.EmploymentStatus.String
	}
	var terminationID int64
	if err := tx.QueryRowContext(ctx, `INSERT INTO employee_terminations
		(uuid, employee_id, work_history_id, termination_type, termination_date, effective_date,
		 reason, settlement_amount, settlement_notes, is_eligible_for_rehire, clearance_asset,
		 clearance_finance, clearance_it, clearance_notes, approval_status, approved_by, approved_at,
		 previous_employment_status, created_by, updated_by, created_at, updated_at)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13,
		        'approved', $14, NOW(), $15, $14, $14, NOW(), NOW())
		RETURNING id`,
		employeeID, period.ID, in.TerminationType, in.TerminationDate, in.EffectiveDate,
		in.Reason, in.SettlementAmount, in.SettlementNotes, in.IsEligibleForRehire,
		in.ClearanceAsset, in.ClearanceFinance, in.ClearanceIT, in.ClearanceNotes,
		actor, previousStatus).Scan(&terminationID); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE employee_contracts
		SET status = 'terminated', updated_by = $1, updated_at = NOW()
		WHERE employee_id = $2 AND deleted_at IS NULL AND is_latest = TRUE`, actor, employeeID); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE employees
		SET is_active = FALSE, updated_by = $1, updated_at = NOW() WHERE id = $2`, actor, employeeID); err != nil {
		return 0, err
	}
	if err := h.record(r, tx, "create", "employee_termination", terminationID, nil, httpx.H{
		"employee_id": employeeID, "work_history_id": period.ID,
		"termination_type": in.TerminationType, "termination_date": in.TerminationDate,
		"effective_date": in.EffectiveDate, "previous_employment_status": previousStatus,
	}); err != nil {
		return 0, err
	}
	if err := h.record(r, tx, "update", "employee", employeeID,
		httpx.H{"is_active": true}, httpx.H{"is_active": false}); err != nil {
		return 0, err
	}
	return terminationID, nil
}

func (h *handler) terminationUpdate(w http.ResponseWriter, r *http.Request) {
	terminationID, ok := pathID(r, "tid")
	if !ok {
		httpx.NotFound(w, "Pengakhiran tidak ditemukan.")
		return
	}
	var body terminationBody
	if !decode(w, r, &body) {
		return
	}
	in, fields, err := h.validateTermination(r.Context(), &body)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa pengakhiran.")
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

	existing, err := scanTermination(tx.QueryRowContext(r.Context(), `SELECT `+terminationSelect+`
		WHERE t.id = $1 AND t.deleted_at IS NULL FOR UPDATE OF t`, terminationID))
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Pengakhiran tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat pengakhiran.")
		return
	}
	if _, err := lockEmployeeTx(r.Context(), tx, existing.EmployeeID); err != nil {
		h.respondWorkFailure(w, err, "Gagal mengunci karyawan.")
		return
	}
	actor := actorID(r)
	if existing.ApprovalStatus == "approved" && existing.WorkHistoryID.Valid {
		period, err := periodByIDTx(r.Context(), tx, existing.WorkHistoryID.Int64, true)
		if errors.Is(err, sql.ErrNoRows) {
			httpx.FieldError(w, map[string]string{
				"termination": "Periode kerja yang dirujuk pengakhiran tidak ditemukan.",
			})
			return
		}
		if err != nil {
			h.fail(w, err, "Gagal memuat periode kerja.")
			return
		}
		if existing.EffectiveDate != in.EffectiveDate || existing.TerminationType != in.TerminationType {
			var successorID int64
			err := tx.QueryRowContext(r.Context(), `SELECT id FROM employee_work_histories
				WHERE employee_id = $1 AND id <> $2 AND deleted_at IS NULL
				  AND (start_date > $3 OR (start_date = $3 AND id > $2))
				ORDER BY start_date ASC, id ASC LIMIT 1`,
				existing.EmployeeID, period.ID, period.StartDate).Scan(&successorID)
			if err == nil && successorID != 0 {
				httpx.FieldError(w, map[string]string{
					"effective_date": "Periode karyawan sudah punya periode penerus; tanggal/jenis pengakhiran tidak bisa diubah.",
				})
				return
			}
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				h.fail(w, err, "Gagal memeriksa periode penerus.")
				return
			}
			endDate, err := h.periodEndTx(r.Context(), tx, in.EffectiveDate)
			if err != nil {
				h.fail(w, err, "Gagal menghitung akhir periode.")
				return
			}
			notes := firstNonEmpty(deref(in.Reason), deref(in.SettlementNotes))
			var notesValue any
			if notes != "" {
				notesValue = notes
			}
			if _, err := tx.ExecContext(r.Context(), `UPDATE employee_work_histories
				SET end_date = $1, actual_end = $2, employment_status = $3, change_reason = $4,
				    notes = $5, updated_by = $6, updated_at = NOW()
				WHERE id = $7`, endDate, in.EffectiveDate, in.TerminationType, in.TerminationType,
				notesValue, actor, period.ID); err != nil {
				h.fail(w, err, "Gagal menyesuaikan periode kerja.")
				return
			}
		}
	}

	if _, err := tx.ExecContext(r.Context(), `UPDATE employee_terminations SET
		termination_type = $1, termination_date = $2, effective_date = $3, reason = $4,
		settlement_amount = $5, settlement_notes = $6, is_eligible_for_rehire = $7,
		clearance_asset = $8, clearance_finance = $9, clearance_it = $10, clearance_notes = $11,
		updated_by = $12, updated_at = NOW()
		WHERE id = $13`,
		in.TerminationType, in.TerminationDate, in.EffectiveDate, in.Reason,
		in.SettlementAmount, in.SettlementNotes, in.IsEligibleForRehire,
		in.ClearanceAsset, in.ClearanceFinance, in.ClearanceIT, in.ClearanceNotes,
		actor, terminationID); err != nil {
		h.fail(w, err, "Gagal memperbarui pengakhiran.")
		return
	}
	if err := h.record(r, tx, "update", "employee_termination", terminationID, existing, httpx.H{
		"termination_type": in.TerminationType, "termination_date": in.TerminationDate,
		"effective_date": in.EffectiveDate,
	}); err != nil {
		h.fail(w, err, "Gagal mencatat audit pengakhiran.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal memperbarui pengakhiran.")
		return
	}
	row, err := h.loadTermination(r.Context(), terminationID)
	if err != nil {
		h.fail(w, err, "Gagal memuat pengakhiran.")
		return
	}
	labels, err := h.referenceLabels(r.Context(), "termination_type")
	if err != nil {
		h.fail(w, err, "Gagal memuat referensi jenis pengakhiran.")
		return
	}
	httpx.JSON(w, http.StatusOK, httpx.H{
		"data": h.terminationDTO(row, labels), "message": "Pengakhiran berhasil diperbarui.",
	})
}

func (h *handler) terminationDestroy(w http.ResponseWriter, r *http.Request) {
	terminationID, ok := pathID(r, "tid")
	if !ok {
		httpx.NotFound(w, "Pengakhiran tidak ditemukan.")
		return
	}
	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	termination, err := scanTermination(tx.QueryRowContext(r.Context(), `SELECT `+terminationSelect+`
		WHERE t.id = $1 AND t.deleted_at IS NULL FOR UPDATE OF t`, terminationID))
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Pengakhiran tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat pengakhiran.")
		return
	}
	actor := actorID(r)
	employee, err := lockEmployeeTx(r.Context(), tx, termination.EmployeeID)
	if err != nil {
		h.respondWorkFailure(w, err, "Gagal mengunci karyawan.")
		return
	}
	var latestID int64
	if err := tx.QueryRowContext(r.Context(), `SELECT id FROM employee_terminations
		WHERE employee_id = $1 AND deleted_at IS NULL
		ORDER BY effective_date DESC, id DESC LIMIT 1 FOR UPDATE`, employee.ID).Scan(&latestID); err != nil {
		h.fail(w, err, "Gagal memeriksa pengakhiran terakhir.")
		return
	}
	if latestID != termination.ID {
		httpx.FieldError(w, map[string]string{
			"termination": "Hanya pengakhiran terakhir yang bisa dibatalkan. Ada pengakhiran yang lebih baru untuk karyawan ini.",
		})
		return
	}
	if !termination.WorkHistoryID.Valid {
		httpx.FieldError(w, map[string]string{
			"termination": "Pengakhiran ini tidak lagi menunjuk periode kerja yang ada, jadi tidak ada periode yang bisa dibuka kembali.",
		})
		return
	}
	period, err := periodByIDTx(r.Context(), tx, termination.WorkHistoryID.Int64, true)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.FieldError(w, map[string]string{
			"termination": "Pengakhiran ini tidak lagi menunjuk periode kerja yang ada, jadi tidak ada periode yang bisa dibuka kembali.",
		})
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat periode kerja.")
		return
	}
	var successorStart string
	err = tx.QueryRowContext(r.Context(), `SELECT to_char(start_date,'YYYY-MM-DD')
		FROM employee_work_histories
		WHERE employee_id = $1 AND id <> $2 AND deleted_at IS NULL
		  AND (start_date > $3 OR (start_date = $3 AND id > $2))
		ORDER BY start_date ASC, id ASC LIMIT 1`,
		employee.ID, period.ID, period.StartDate).Scan(&successorStart)
	if err == nil && successorStart != "" {
		httpx.FieldError(w, map[string]string{
			"termination": fmt.Sprintf(
				"Karyawan sudah punya periode kerja setelah pengakhiran (mulai %s). Membatalkan pengakhiran akan membuat periode bertumpang tindih.",
				humanDate(successorStart)),
		})
		return
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		h.fail(w, err, "Gagal memeriksa periode penerus.")
		return
	}
	recordedEnd := period.ActualEnd.String
	if recordedEnd == "" {
		recordedEnd = period.EndDate.String
	}
	if recordedEnd != "" && recordedEnd != termination.EffectiveDate {
		httpx.FieldError(w, map[string]string{
			"termination": fmt.Sprintf(
				"Periode terakhir berakhir pada %s, bukan pada tanggal efektif pengakhiran (%s). Periksa riwayat kerja sebelum membatalkan.",
				humanDate(recordedEnd), humanDate(termination.EffectiveDate)),
		})
		return
	}
	var overlapCount int
	if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM employee_work_histories
		WHERE employee_id = $1 AND id <> $2 AND deleted_at IS NULL
		  AND (end_date IS NULL OR end_date >= $3)`,
		employee.ID, period.ID, period.StartDate).Scan(&overlapCount); err != nil {
		h.fail(w, err, "Gagal memeriksa tumpang tindih periode.")
		return
	}
	if overlapCount > 0 {
		httpx.FieldError(w, map[string]string{
			"termination": "Membuka kembali periode ini akan membuatnya bertumpang tindih dengan periode lain.",
		})
		return
	}

	status := ""
	if termination.PreviousEmploymentStatus.Valid && termination.PreviousEmploymentStatus.String != "" {
		status = termination.PreviousEmploymentStatus.String
	} else if active, err := isActiveStatusWith(r.Context(), tx, period.EmploymentStatus.String); err == nil && active {
		status = period.EmploymentStatus.String
	} else {
		var prevStatus sql.NullString
		err := tx.QueryRowContext(r.Context(), `SELECT employment_status FROM employee_work_histories
			WHERE employee_id = $1 AND id <> $2 AND deleted_at IS NULL
			  AND (start_date < $3 OR (start_date = $3 AND id < $2))
			ORDER BY start_date DESC, id DESC LIMIT 1`,
			employee.ID, period.ID, period.StartDate).Scan(&prevStatus)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			h.fail(w, err, "Gagal memeriksa status periode sebelumnya.")
			return
		}
		if prevStatus.Valid && prevStatus.String != "" {
			if active, err := isActiveStatusWith(r.Context(), tx, prevStatus.String); err == nil && active {
				status = prevStatus.String
			}
		}
	}
	var statusValue any
	if status != "" {
		statusValue = status
	}
	if _, err := tx.ExecContext(r.Context(), `UPDATE employee_work_histories
		SET end_date = NULL, actual_end = NULL, employment_status = $1,
		    updated_by = $2, updated_at = NOW() WHERE id = $3`,
		statusValue, actor, period.ID); err != nil {
		h.fail(w, err, "Gagal membuka kembali periode kerja.")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `UPDATE employee_terminations
		SET deleted_at = NOW(), updated_by = $1, updated_at = NOW() WHERE id = $2`,
		actor, termination.ID); err != nil {
		h.fail(w, err, "Gagal membatalkan pengakhiran.")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `UPDATE employee_contracts
		SET status = CASE WHEN end_date IS NOT NULL AND end_date < CURRENT_DATE THEN 'expired' ELSE 'active' END,
		    updated_by = $1, updated_at = NOW()
		WHERE employee_id = $2 AND deleted_at IS NULL AND is_latest = TRUE AND status = 'terminated'`,
		actor, employee.ID); err != nil {
		h.fail(w, err, "Gagal memulihkan status kontrak.")
		return
	}
	if _, err := tx.ExecContext(r.Context(), `UPDATE employees
		SET is_active = TRUE, updated_by = $1, updated_at = NOW() WHERE id = $2`,
		actor, employee.ID); err != nil {
		h.fail(w, err, "Gagal mengaktifkan kembali karyawan.")
		return
	}
	if err := h.record(r, tx, "delete", "employee_termination", termination.ID, termination, nil); err != nil {
		h.fail(w, err, "Gagal mencatat audit pembatalan pengakhiran.")
		return
	}
	if err := h.record(r, tx, "update", "employee", employee.ID,
		httpx.H{"is_active": employee.IsActive}, httpx.H{"is_active": true}); err != nil {
		h.fail(w, err, "Gagal mencatat audit karyawan.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal membatalkan pengakhiran.")
		return
	}
	httpx.JSON(w, http.StatusOK, httpx.H{
		"data":    httpx.H{"employee_id": employee.ID, "is_active": true},
		"message": "Pengakhiran dibatalkan. Karyawan kembali aktif dan periode terakhirnya berjalan lagi.",
	})
}
