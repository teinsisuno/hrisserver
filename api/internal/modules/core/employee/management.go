package employee

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/hris-majalengka/api/internal/httpx"
)

type refLabel struct {
	Label string
	Color string
}

// referenceLabels memuat label dan warna satu grup referensi. Item nonaktif
// ikut dimuat karena data lama bisa menunjuk kode yang sudah dinonaktifkan.
func (h *handler) referenceLabels(ctx context.Context, group string) (map[string]refLabel, error) {
	rows, err := h.deps.DB.QueryContext(ctx, `SELECT code, label, COALESCE(color, '')
		FROM reference_items WHERE group_code = $1 AND deleted_at IS NULL`, group)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]refLabel{}
	for rows.Next() {
		var code, label, color string
		if err := rows.Scan(&code, &label, &color); err != nil {
			return nil, err
		}
		out[code] = refLabel{Label: label, Color: color}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func labelFrom(labels map[string]refLabel, code sql.NullString) (any, any) {
	if !code.Valid || code.String == "" {
		return nil, nil
	}
	item, ok := labels[code.String]
	if !ok || item.Label == "" {
		return code.String, nil
	}
	return item.Label, item.Color
}

// managementIndex menyajikan daftar Pengelolaan Karyawan satu work base:
// periode terakhir karyawan harus berada di work base itu, pencarian di server,
// urut whitelist, dan status kontrak/terminasi terakhir.
func (h *handler) managementIndex(w http.ResponseWriter, r *http.Request) {
	baseID, hasBase := h.workBaseID(r)
	fields := map[string]string{}
	if !hasBase {
		if strings.TrimSpace(r.URL.Query().Get("work_base_id")) == "" {
			fields["work_base_id"] = "Pilih work base terlebih dahulu — daftar karyawan selalu dibaca per buku."
		} else {
			fields["work_base_id"] = "Work base tidak dikenal atau di luar akses akun."
		}
	}
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if utf8.RuneCountInString(search) > 100 {
		fields["search"] = "Pencarian maksimal 100 karakter."
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	sortKey := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("sort")))
	if sortKey != "employee_code" && sortKey != "name" && sortKey != "employment_status_label" {
		sortKey = ""
	}
	direction := "ASC"
	if strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("direction")), "desc") {
		direction = "DESC"
	}

	args := []any{baseID}
	where := []string{"e.deleted_at IS NULL", "w.work_base_id = $1"}
	if search != "" {
		mark := argMark(&args, likePattern(search))
		where = append(where, "(e.name ILIKE "+mark+" OR e.employee_code ILIKE "+mark+
			" OR e.nip ILIKE "+mark+" OR e.nik ILIKE "+mark+")")
	}
	whereSQL := strings.Join(where, " AND ")

	fromSQL := ` FROM employees e
		JOIN LATERAL (
			SELECT w2.* FROM employee_work_histories w2
			WHERE w2.employee_id = e.id AND w2.deleted_at IS NULL
			ORDER BY (w2.end_date IS NULL) DESC, w2.start_date DESC, w2.id DESC
			LIMIT 1
		) w ON TRUE`

	var total int
	if err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*)`+fromSQL+` WHERE `+whereSQL, args...).Scan(&total); err != nil {
		h.fail(w, err, "Gagal menghitung daftar karyawan.")
		return
	}

	statusLabelExpr := `COALESCE((SELECT ri.label FROM reference_items ri
		WHERE ri.group_code = 'employment_status' AND ri.code = w.employment_status
		  AND ri.deleted_at IS NULL ORDER BY ri.sort_order, ri.id LIMIT 1), w.employment_status)`
	order := `e.name ASC, e.id ASC`
	switch sortKey {
	case "employee_code":
		order = `(e.employee_code IS NULL OR e.employee_code = '') ASC, e.employee_code ` +
			direction + `, e.id ASC`
	case "name":
		order = `e.name ` + direction + `, e.id ASC`
	case "employment_status_label":
		order = statusLabelExpr + ` IS NULL ASC, ` + statusLabelExpr + ` ` + direction + `, e.id ASC`
	}

	page := readPagination(r)
	limitMark := argMark(&args, page.PerPage)
	offsetMark := argMark(&args, page.Offset)

	query := `SELECT e.id, e.employee_code, e.nip, e.name, e.is_active,
			w.employment_status, w.contract_type,
			d.name, p.name, w.work_base_id, wb.code, wb.name,
			c.id, c.contract_number, c.contract_type, c.start_date, c.end_date, c.status,
			t.id, t.termination_type, t.termination_date, t.effective_date, t.reason` +
		fromSQL + `
		LEFT JOIN departments d ON d.id = w.department_id
		LEFT JOIN positions p ON p.id = w.position_id
		LEFT JOIN work_bases wb ON wb.id = w.work_base_id
		LEFT JOIN LATERAL (
			SELECT c2.* FROM employee_contracts c2
			WHERE c2.employee_id = e.id AND c2.deleted_at IS NULL AND c2.is_latest = TRUE
			ORDER BY c2.start_date DESC NULLS LAST, c2.id DESC
			LIMIT 1
		) c ON TRUE
		LEFT JOIN LATERAL (
			SELECT t2.* FROM employee_terminations t2
			WHERE t2.employee_id = e.id AND t2.deleted_at IS NULL AND e.is_active = FALSE
			ORDER BY t2.effective_date DESC, t2.id DESC
			LIMIT 1
		) t ON TRUE
		WHERE ` + whereSQL + ` ORDER BY ` + order + ` LIMIT ` + limitMark + ` OFFSET ` + offsetMark

	rows, err := h.deps.DB.QueryContext(r.Context(), query, args...)
	if err != nil {
		h.fail(w, err, "Gagal memuat daftar karyawan.")
		return
	}
	defer rows.Close()

	empLabels, err := h.referenceLabels(r.Context(), "employment_status")
	if err != nil {
		h.fail(w, err, "Gagal memuat referensi status kepegawaian.")
		return
	}
	contractLabels, err := h.referenceLabels(r.Context(), "contract_type")
	if err != nil {
		h.fail(w, err, "Gagal memuat referensi tipe kontrak.")
		return
	}
	termLabels, err := h.referenceLabels(r.Context(), "termination_type")
	if err != nil {
		h.fail(w, err, "Gagal memuat referensi jenis pengakhiran.")
		return
	}
	loc := h.deps.Cfg.Location()

	items := make([]httpx.H, 0, page.PerPage)
	for rows.Next() {
		var (
			id                                    int64
			code, name                            string
			nip                                   sql.NullString
			isActive                              bool
			empStatus, periodContractType         sql.NullString
			deptName, posName                     sql.NullString
			wbID                                  sql.NullInt64
			wbCode, wbName                        sql.NullString
			contractID                            sql.NullInt64
			contractNumber, contractKind, cStatus sql.NullString
			cStart, cEnd                          sql.NullTime
			termID                                sql.NullInt64
			termType                              sql.NullString
			termDate, effectiveDate               sql.NullTime
			termReason                            sql.NullString
		)
		if err := rows.Scan(&id, &code, &nip, &name, &isActive,
			&empStatus, &periodContractType,
			&deptName, &posName, &wbID, &wbCode, &wbName,
			&contractID, &contractNumber, &contractKind, &cStart, &cEnd, &cStatus,
			&termID, &termType, &termDate, &effectiveDate, &termReason); err != nil {
			h.fail(w, err, "Gagal membaca daftar karyawan.")
			return
		}

		empLabel, empColor := labelFrom(empLabels, empStatus)
		contractTypeLabel, contractTypeColor := labelFrom(contractLabels, periodContractType)

		var workBase any
		if wbID.Valid {
			workBase = httpx.H{
				"id": wbID.Int64, "code": nullString(wbCode), "name": nullString(wbName),
			}
		}

		var contract any
		if contractID.Valid {
			status := contractStatus(cEnd, cStatus, loc)
			var daysLeft any
			isExpired := false
			if cEnd.Valid {
				diff := int(cEnd.Time.Sub(today(loc)).Hours() / 24)
				daysLeft = diff
				isExpired = cEnd.Time.Before(today(loc))
			}
			kindLabel, kindColor := labelFrom(contractLabels, contractKind)
			contract = httpx.H{
				"id":              contractID.Int64,
				"contract_number": nullString(contractNumber),
				"contract_type":   nullString(contractKind),
				"type_label":      kindLabel,
				"type_warna":      kindColor,
				"start_date":      nullDate(cStart),
				"end_date":        nullDate(cEnd),
				"status":          status,
				"status_label":    contractStatusLabel(status),
				"status_warna":    contractStatusColor(status),
				"is_expired":      isExpired,
				"days_left":       daysLeft,
			}
		}

		var termination any
		if termID.Valid {
			tLabel, tColor := labelFrom(termLabels, termType)
			termination = httpx.H{
				"id":                     termID.Int64,
				"termination_type":       nullString(termType),
				"termination_type_label": tLabel,
				"termination_type_warna": tColor,
				"termination_date":       nullDate(termDate),
				"effective_date":         nullDate(effectiveDate),
				"reason":                 nullString(termReason),
			}
		}

		items = append(items, httpx.H{
			"id":                      id,
			"employee_code":           code,
			"nip":                     nullString(nip),
			"name":                    name,
			"is_active":               isActive,
			"employment_status":       nullString(empStatus),
			"employment_status_label": empLabel,
			"employment_status_warna": empColor,
			"position":                nullString(posName),
			"department":              nullString(deptName),
			"work_base":               workBase,
			"contract_type":           nullString(periodContractType),
			"contract_type_label":     contractTypeLabel,
			"contract_type_warna":     contractTypeColor,
			"contract":                contract,
			"termination":             termination,
		})
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca daftar karyawan.")
		return
	}
	httpx.Page(w, items, page.meta(total))
}
