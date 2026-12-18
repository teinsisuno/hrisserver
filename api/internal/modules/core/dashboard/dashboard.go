// Package dashboard menyajikan ringkasan halaman awal engine core.
package dashboard

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/engine/core"
	"github.com/hris-majalengka/api/internal/httpx"
)

type handler struct {
	deps *core.Deps
}

func Mount(r chi.Router, deps *core.Deps) {
	h := &handler{deps: deps}
	r.With(auth.RequirePermission("dashboard", auth.View)).Get("/dashboard", h.index)
}

func (h *handler) now() time.Time {
	return time.Now().In(h.deps.Cfg.Location())
}

// index mengikuti susunan dashboard aplikasi lama: 4 KPI, chart payroll
// 6 periode, kontrak berakhir, audit log terbaru, dan ultah bulan ini.
func (h *handler) index(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := h.now()
	today := now.Format("2006-01-02")

	payload := httpx.H{
		"stats": httpx.H{
			"total_karyawan":     h.count(ctx, `SELECT COUNT(*) FROM employees WHERE is_active = TRUE AND deleted_at IS NULL`),
			"cuti_periode_ini":   h.leaveCount(ctx, "CT", now),
			"izin_periode_ini":   h.leaveCount(ctx, "ITM", now),
			"total_payroll":      h.totalPayroll(ctx, today, now),
			"total_payroll_mode": "on_record",
		},
		"payroll_chart":      h.payrollChart(ctx, today),
		"contracts_expiring": h.contractsExpiring(ctx, today, now),
		"recent_audit_logs":  h.recentAuditLogs(ctx),
		"birthdays":          h.birthdays(ctx, now),
	}
	httpx.Data(w, payload)
}

func (h *handler) count(ctx context.Context, query string, args ...any) int {
	var total int
	if err := h.deps.DB.QueryRowContext(ctx, query, args...).Scan(&total); err != nil {
		return 0
	}
	return total
}

func (h *handler) leaveCount(ctx context.Context, code string, now time.Time) int {
	return h.count(ctx, `SELECT COUNT(*) FROM leave_requests lr
		JOIN leave_types lt ON lt.id = lr.leave_type_id
		WHERE lt.code = $1 AND lr.deleted_at IS NULL
		  AND EXTRACT(YEAR FROM lr.end_date)::int = $2 AND EXTRACT(MONTH FROM lr.end_date)::int = $3`,
		code, now.Year(), int(now.Month()))
}

// totalPayroll memakai realisasi pay_records pada periode yang memuat hari ini.
func (h *handler) totalPayroll(ctx context.Context, today string, _ time.Time) float64 {
	var periodID int64
	err := h.deps.DB.QueryRowContext(ctx, `SELECT id FROM pay_periods
		WHERE deleted_at IS NULL AND start_date <= $1 AND end_date >= $2
		ORDER BY start_date DESC LIMIT 1`, today, today).Scan(&periodID)
	if err != nil {
		err = h.deps.DB.QueryRowContext(ctx, `SELECT id FROM pay_periods
			WHERE deleted_at IS NULL AND status = 'active'
			ORDER BY start_date DESC LIMIT 1`).Scan(&periodID)
	}
	if err != nil {
		return 0
	}
	var total sql.NullFloat64
	if err := h.deps.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM(gaji_kotor),0) FROM pay_records
		WHERE deleted_at IS NULL AND pay_period_id = $1`, periodID).Scan(&total); err != nil {
		return 0
	}
	return math.Round(total.Float64)
}

func (h *handler) payrollChart(ctx context.Context, today string) []httpx.H {
	rows, err := h.deps.DB.QueryContext(ctx, `SELECT id, name, period_year, period_month,
			to_char(start_date,'YYYY-MM-DD')
		FROM pay_periods
		WHERE deleted_at IS NULL AND start_date <= $1
		ORDER BY start_date DESC, id DESC LIMIT 6`, today)
	if err != nil {
		return []httpx.H{}
	}
	defer rows.Close()

	type period struct {
		ID      int64
		Name    string
		Year    sql.NullInt64
		Month   sql.NullInt64
		StartAt string
	}
	var periods []period
	for rows.Next() {
		var p period
		if err := rows.Scan(&p.ID, &p.Name, &p.Year, &p.Month, &p.StartAt); err != nil {
			continue
		}
		periods = append(periods, p)
	}

	type sum struct {
		Count  int
		Kotor  float64
		Bersih float64
	}
	sums := map[int64]sum{}
	if len(periods) > 0 {
		ids := make([]any, 0, len(periods))
		placeholders := make([]string, 0, len(periods))
		for i, p := range periods {
			ids = append(ids, p.ID)
			placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
		}
		sumRows, err := h.deps.DB.QueryContext(ctx, `SELECT pay_period_id, COUNT(*),
				COALESCE(SUM(gaji_kotor),0), COALESCE(SUM(gaji_bersih),0)
			FROM pay_records
			WHERE deleted_at IS NULL AND pay_period_id IN (`+strings.Join(placeholders, ",")+`)
			GROUP BY pay_period_id`, ids...)
		if err == nil {
			defer sumRows.Close()
			for sumRows.Next() {
				var periodID int64
				var s sum
				if err := sumRows.Scan(&periodID, &s.Count, &s.Kotor, &s.Bersih); err == nil {
					sums[periodID] = s
				}
			}
		}
	}

	// urutkan naik (kronologis) seperti dashboard lama
	out := make([]httpx.H, 0, len(periods))
	for i := len(periods) - 1; i >= 0; i-- {
		p := periods[i]
		label := p.Name
		switch {
		case p.Year.Valid && p.Month.Valid:
			label = monthShortID(int(p.Month.Int64)) + " " + twoDigit(int(p.Year.Int64)%100)
		case p.StartAt != "":
			if parsed, err := time.Parse("2006-01-02", p.StartAt); err == nil {
				label = monthShortID(int(parsed.Month())) + " " + twoDigit(parsed.Year()%100)
			}
		}
		s := sums[p.ID]
		out = append(out, httpx.H{
			"period_id":    p.ID,
			"period_name":  p.Name,
			"label":        label,
			"total_kotor":  s.Kotor,
			"total_bersih": s.Bersih,
			"count":        s.Count,
		})
	}
	return out
}

func (h *handler) contractsExpiring(ctx context.Context, today string, now time.Time) []httpx.H {
	limit := now.AddDate(0, 0, 30).Format("2006-01-02")

	labels := map[string]string{}
	if rows, err := h.deps.DB.QueryContext(ctx,
		`SELECT code, label FROM reference_items
		 WHERE group_code = 'contract_type' AND deleted_at IS NULL`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var code, label string
			if err := rows.Scan(&code, &label); err == nil {
				labels[code] = label
			}
		}
	}

	rows, err := h.deps.DB.QueryContext(ctx, `SELECT c.id, COALESCE(e.name,'-'),
			COALESCE(d.name,'-'), c.contract_type, c.end_date
		FROM employee_contracts c
		JOIN employees e ON e.id = c.employee_id
		LEFT JOIN employee_work_histories wh ON wh.id = c.work_history_id
		LEFT JOIN departments d ON d.id = wh.department_id
		WHERE c.deleted_at IS NULL AND c.is_latest = TRUE AND c.end_date IS NOT NULL
		  AND c.end_date >= $1 AND c.end_date <= $2
		ORDER BY c.end_date ASC, c.id ASC LIMIT 10`, today, limit)
	if err != nil {
		return []httpx.H{}
	}
	defer rows.Close()

	out := make([]httpx.H, 0, 10)
	for rows.Next() {
		var (
			id                       int64
			employeeName, department string
			contractType             string
			endDate                  time.Time
		)
		if err := rows.Scan(&id, &employeeName, &department, &contractType, &endDate); err != nil {
			continue
		}
		endDateStr := endDate.Format("02 Jan 2006")
		endRaw := endDate.Format("2006-01-02")
		label := labels[contractType]
		if label == "" {
			label = contractType
		}
		daysLeft := 0
		if parsed, err := time.Parse("2006-01-02", endRaw); err == nil {
			base := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
			daysLeft = int(math.Round(parsed.Sub(base).Hours() / 24))
		}
		out = append(out, httpx.H{
			"id":            id,
			"employee_name": employeeName,
			"department":    department,
			"contract_type": label,
			"end_date":      endDateStr,
			"days_left":     daysLeft,
		})
	}
	return out
}

func (h *handler) recentAuditLogs(ctx context.Context) []httpx.H {
	rows, err := h.deps.DB.QueryContext(ctx, `SELECT a.id, COALESCE(u.name,'System'), a.action,
			a.module, a.model_type, a.created_at
		FROM audit_logs a
		LEFT JOIN users u ON u.id = a.user_id
		ORDER BY a.created_at DESC, a.id DESC LIMIT 15`)
	if err != nil {
		return []httpx.H{}
	}
	defer rows.Close()

	out := make([]httpx.H, 0, 15)
	for rows.Next() {
		var (
			id                int64
			userName, action  string
			module, modelType sql.NullString
			at                sql.NullTime
		)
		if err := rows.Scan(&id, &userName, &action, &module, &modelType, &at); err != nil {
			continue
		}
		atText := ""
		if at.Valid {
			atText = at.Time.In(h.deps.Cfg.Location()).Format("02 Jan 2006 15:04")
		}
		var model any
		if modelType.Valid && modelType.String != "" {
			parts := strings.Split(modelType.String, `\`)
			model = parts[len(parts)-1]
		}
		out = append(out, httpx.H{
			"id":         id,
			"user_name":  userName,
			"action":     action,
			"module":     module.String,
			"model_type": model,
			"created_at": atText,
		})
	}
	return out
}

func (h *handler) birthdays(ctx context.Context, now time.Time) []httpx.H {
	rows, err := h.deps.DB.QueryContext(ctx, `SELECT e.id, e.name, COALESCE(d.name,'-'),
			p.date_of_birth
		FROM employees e
		JOIN employee_profiles p ON p.employee_id = e.id AND p.deleted_at IS NULL
		LEFT JOIN employee_work_histories wh ON wh.id = (
			SELECT wh2.id FROM employee_work_histories wh2
			WHERE wh2.employee_id = e.id AND wh2.deleted_at IS NULL
			ORDER BY wh2.start_date DESC, wh2.id DESC LIMIT 1)
		LEFT JOIN departments d ON d.id = wh.department_id
		WHERE e.is_active = TRUE AND e.deleted_at IS NULL AND EXTRACT(MONTH FROM p.date_of_birth)::int = $1
		ORDER BY EXTRACT(DAY FROM p.date_of_birth)::int ASC, e.name ASC`, int(now.Month()))
	if err != nil {
		return []httpx.H{}
	}
	defer rows.Close()

	out := make([]httpx.H, 0, 8)
	for rows.Next() {
		var (
			id   int64
			name string
			dept sql.NullString
			dob  sql.NullTime
		)
		if err := rows.Scan(&id, &name, &dept, &dob); err != nil {
			continue
		}
		dobText := ""
		if dob.Valid {
			dobText = dob.Time.Format("02 Jan")
		}
		out = append(out, httpx.H{
			"id":         id,
			"name":       name,
			"department": dept.String,
			"dob":        dobText,
		})
	}
	return out
}

func monthShortID(month int) string {
	names := []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
	if month < 1 || month > 12 {
		return ""
	}
	return names[month-1]
}

func twoDigit(value int) string {
	if value < 10 {
		return "0" + string(rune('0'+value))
	}
	return string(rune('0'+value/10)) + string(rune('0'+value%10))
}
