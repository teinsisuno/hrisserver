// Package reference mengelola katalog referensi (pengganti tabel `konstanta`).
//
// Grup bersifat sistem dan hanya dibaca; item boleh dikelola. Kode item adalah
// nilai yang disimpan di tabel karyawan/kontrak, jadi kode tidak dapat diubah
// setelah dibuat. Label dan warna boleh berubah.
package reference

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/hris-majalengka/api/internal/audit"
	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/engine/core"
	"github.com/hris-majalengka/api/internal/httpx"
)

var itemCodePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_]{0,49}$`)

var itemColors = map[string]bool{
	"primary": true, "success": true, "warning": true,
	"danger": true, "info": true, "neutral": true,
}

type handler struct {
	deps *core.Deps
}

// Mount memasang endpoint katalog referensi pada engine core.
func Mount(r chi.Router, deps *core.Deps) {
	h := &handler{deps: deps}

	r.With(auth.RequirePermission("reference", auth.View)).Get("/reference-groups", h.listGroups)
	r.With(auth.RequirePermission("reference", auth.View)).Get("/references", h.listItems)
	r.With(auth.RequirePermission("reference", auth.Create)).Post("/references", h.createItem)
	r.With(auth.RequirePermission("reference", auth.Update)).Put("/references/{id}", h.updateItem)
	r.With(auth.RequirePermission("reference", auth.Delete)).Delete("/references/{id}", h.deleteItem)
}

/* --------------------------------------------------------------- util -- */

func (h *handler) fail(w http.ResponseWriter, err error, message string) {
	log.Printf("reference: %s: %v", message, err)
	httpx.Error(w, http.StatusInternalServerError, "internal_error", message)
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		httpx.FieldError(w, map[string]string{"body": "Data yang dikirim tidak dapat dibaca."})
		return false
	}
	return true
}

func pathID(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	return id, err == nil && id > 0
}

func actorID(r *http.Request) int64 {
	if principal := auth.PrincipalFrom(r.Context()); principal != nil {
		return principal.User.ID
	}
	return 0
}

func (h *handler) record(r *http.Request, tx *sql.Tx, action string, id int64, oldValues, newValues any) error {
	ip, userAgent := audit.FromRequest(r)
	return audit.Record(r.Context(), tx, audit.Entry{
		UserID:    actorID(r),
		Action:    action,
		Module:    "Reference",
		ModelType: "reference_item",
		ModelID:   id,
		OldValues: oldValues,
		NewValues: newValues,
		IP:        ip,
		UserAgent: userAgent,
	})
}

func likePattern(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `%`, `\%`)
	value = strings.ReplaceAll(value, `_`, `\_`)
	return "%" + value + "%"
}

func statusClause(alias, raw string) (string, bool) {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case "":
		return "", true
	case "active":
		return " AND " + alias + ".is_active = TRUE", true
	case "inactive":
		return " AND " + alias + ".is_active = FALSE", true
	default:
		return "", false
	}
}

func nullString(value sql.NullString) any {
	if !value.Valid || value.String == "" {
		return nil
	}
	return value.String
}

// argMark menambah argumen ke args dan mengembalikan placeholder PostgreSQL-nya.
func argMark(args *[]any, v any) string {
	*args = append(*args, v)
	return "$" + strconv.Itoa(len(*args))
}

func nullTime(value sql.NullTime, loc *time.Location) any {
	if !value.Valid {
		return nil
	}
	return value.Time.In(loc).Format("2006-01-02 15:04")
}

/* --------------------------------------------------------------- grup -- */

type groupRow struct {
	Code        string
	Name        string
	Description sql.NullString
	IsSystem    bool
	SortOrder   int
	ItemCount   int
}

func (h *handler) listGroups(w http.ResponseWriter, r *http.Request) {
	rows, err := h.deps.DB.QueryContext(r.Context(), `SELECT g.code, g.name, g.description,
			g.is_system, g.sort_order,
			(SELECT COUNT(*) FROM reference_items i
			 WHERE i.group_code = g.code AND i.deleted_at IS NULL) AS item_count
		FROM reference_groups g
		ORDER BY g.sort_order, g.name, g.code`)
	if err != nil {
		h.fail(w, err, "Gagal memuat grup referensi.")
		return
	}
	defer rows.Close()

	items := make([]httpx.H, 0, 8)
	for rows.Next() {
		row := groupRow{}
		if err := rows.Scan(&row.Code, &row.Name, &row.Description, &row.IsSystem,
			&row.SortOrder, &row.ItemCount); err != nil {
			h.fail(w, err, "Gagal membaca grup referensi.")
			return
		}
		items = append(items, httpx.H{
			"code":        row.Code,
			"name":        row.Name,
			"description": nullString(row.Description),
			"is_system":   row.IsSystem,
			"sort_order":  row.SortOrder,
			"item_count":  row.ItemCount,
		})
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca grup referensi.")
		return
	}
	httpx.Data(w, items)
}

/* --------------------------------------------------------------- item -- */

type itemRow struct {
	ID            int64
	GroupCode     string
	Code          string
	Label         string
	Description   sql.NullString
	Color         string
	SortOrder     int
	IsActive      bool
	CreatedAt     sql.NullTime
	UpdatedAt     sql.NullTime
	UpdatedBy     sql.NullInt64
	UpdatedByName sql.NullString
}

type itemPayload struct {
	GroupCode   *string `json:"group_code"`
	Code        *string `json:"code"`
	Label       *string `json:"label"`
	Description *string `json:"description"`
	Color       *string `json:"color"`
	SortOrder   *int    `json:"sort_order"`
	IsActive    *bool   `json:"is_active"`
}

type itemInput struct {
	GroupCode   string
	Code        string
	Label       string
	Description *string
	Color       string
	SortOrder   int
	IsActive    bool
}

const itemSelect = `SELECT i.id, i.group_code, i.code, i.label, i.description, i.color,
		i.sort_order, i.is_active, i.created_at, i.updated_at, i.updated_by, u.name
	FROM reference_items i
	LEFT JOIN users u ON u.id = i.updated_by`

func (h *handler) readItem(ctx context.Context, id int64) (*itemRow, error) {
	row := &itemRow{}
	err := h.deps.DB.QueryRowContext(ctx, itemSelect+` WHERE i.id = $1 AND i.deleted_at IS NULL`, id).
		Scan(&row.ID, &row.GroupCode, &row.Code, &row.Label, &row.Description, &row.Color,
			&row.SortOrder, &row.IsActive, &row.CreatedAt, &row.UpdatedAt, &row.UpdatedBy,
			&row.UpdatedByName)
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (h *handler) itemDTO(row *itemRow) httpx.H {
	var updatedBy any
	if row.UpdatedBy.Valid {
		updatedBy = httpx.H{"id": row.UpdatedBy.Int64, "name": row.UpdatedByName.String}
	}
	return httpx.H{
		"id":          row.ID,
		"group_code":  row.GroupCode,
		"code":        row.Code,
		"label":       row.Label,
		"description": nullString(row.Description),
		"color":       row.Color,
		"sort_order":  row.SortOrder,
		"is_active":   row.IsActive,
		"created_at":  nullTime(row.CreatedAt, h.deps.Cfg.Location()),
		"updated_at":  nullTime(row.UpdatedAt, h.deps.Cfg.Location()),
		"updated_by":  updatedBy,
	}
}

func (h *handler) listItems(w http.ResponseWriter, r *http.Request) {
	group := strings.TrimSpace(r.URL.Query().Get("group"))
	if group == "" {
		httpx.FieldError(w, map[string]string{"group": "Grup referensi wajib dipilih."})
		return
	}
	var groupCount int
	if err := h.deps.DB.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM reference_groups WHERE code = $1`, group).Scan(&groupCount); err != nil {
		h.fail(w, err, "Gagal memeriksa grup referensi.")
		return
	}
	if groupCount == 0 {
		httpx.NotFound(w, "Grup referensi tidak ditemukan.")
		return
	}

	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if utf8.RuneCountInString(search) > 100 {
		httpx.FieldError(w, map[string]string{"search": "Pencarian maksimal 100 karakter."})
		return
	}
	status, ok := statusClause("i", r.URL.Query().Get("status"))
	if !ok {
		httpx.FieldError(w, map[string]string{"status": "Status hanya active atau inactive."})
		return
	}

	where := `i.group_code = $1 AND i.deleted_at IS NULL` + status
	args := []any{group}
	if search != "" {
		mark := argMark(&args, likePattern(search))
		where += ` AND (i.code ILIKE ` + mark + ` OR i.label ILIKE ` + mark + `)`
	}

	rows, err := h.deps.DB.QueryContext(r.Context(), itemSelect+` WHERE `+where+
		` ORDER BY i.sort_order, i.label, i.code`, args...)
	if err != nil {
		h.fail(w, err, "Gagal memuat referensi.")
		return
	}
	defer rows.Close()

	items := make([]httpx.H, 0, 16)
	for rows.Next() {
		row := &itemRow{}
		if err := rows.Scan(&row.ID, &row.GroupCode, &row.Code, &row.Label, &row.Description,
			&row.Color, &row.SortOrder, &row.IsActive, &row.CreatedAt, &row.UpdatedAt,
			&row.UpdatedBy, &row.UpdatedByName); err != nil {
			h.fail(w, err, "Gagal membaca referensi.")
			return
		}
		items = append(items, h.itemDTO(row))
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca referensi.")
		return
	}
	httpx.Data(w, items)
}

func (h *handler) groupExists(ctx context.Context, code string) (bool, error) {
	var count int
	err := h.deps.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM reference_groups WHERE code = $1`, code).Scan(&count)
	return count > 0, err
}

func (h *handler) validateItem(ctx context.Context, raw itemPayload, existing *itemRow, create bool) (itemInput, map[string]string, error) {
	fields := map[string]string{}
	in := itemInput{Color: "neutral", IsActive: true}
	if existing != nil {
		in = itemInput{
			GroupCode: existing.GroupCode,
			Code:      existing.Code,
			Label:     existing.Label,
			Color:     existing.Color,
			SortOrder: existing.SortOrder,
			IsActive:  existing.IsActive,
		}
		if existing.Description.Valid {
			value := existing.Description.String
			in.Description = &value
		}
	}

	if raw.GroupCode != nil {
		group := strings.TrimSpace(*raw.GroupCode)
		if existing != nil && group != existing.GroupCode {
			fields["group_code"] = "Grup tidak dapat diubah."
		} else {
			in.GroupCode = group
		}
	} else if create {
		fields["group_code"] = "Grup wajib dipilih."
	}
	if in.GroupCode != "" && len(fields) == 0 {
		exists, err := h.groupExists(ctx, in.GroupCode)
		if err != nil {
			return in, nil, err
		}
		if !exists {
			fields["group_code"] = "Grup referensi tidak ditemukan."
		}
	}

	if raw.Code != nil {
		code := strings.TrimSpace(*raw.Code)
		switch {
		case !itemCodePattern.MatchString(code):
			fields["code"] = "Kode 1–50 karakter: huruf, angka, dan garis bawah."
		case existing != nil && code != existing.Code:
			fields["code"] = "Kode tidak dapat diubah."
		default:
			in.Code = code
		}
	} else if create {
		fields["code"] = "Kode wajib diisi."
	}

	if raw.Label != nil {
		label := strings.TrimSpace(*raw.Label)
		switch {
		case label == "":
			fields["label"] = "Label wajib diisi."
		case utf8.RuneCountInString(label) > 150:
			fields["label"] = "Label maksimal 150 karakter."
		default:
			in.Label = label
		}
	} else if create {
		fields["label"] = "Label wajib diisi."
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

	if raw.Color != nil {
		color := strings.ToLower(strings.TrimSpace(*raw.Color))
		if !itemColors[color] {
			fields["color"] = "Warna harus primary, success, warning, danger, info, atau neutral."
		} else {
			in.Color = color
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

	if in.GroupCode != "" && in.Code != "" && len(fields) == 0 {
		var used int
		query := `SELECT COUNT(*) FROM reference_items
			WHERE group_code = $1 AND code = $2 AND deleted_at IS NULL`
		args := []any{in.GroupCode, in.Code}
		if existing != nil {
			query += ` AND id <> ` + argMark(&args, existing.ID)
		}
		if err := h.deps.DB.QueryRowContext(ctx, query, args...).Scan(&used); err != nil {
			return in, nil, err
		}
		if used > 0 {
			fields["code"] = "Kode sudah dipakai pada grup ini."
		}
	}

	if len(fields) > 0 {
		return in, fields, nil
	}
	return in, nil, nil
}

func (h *handler) createItem(w http.ResponseWriter, r *http.Request) {
	var raw itemPayload
	if !decode(w, r, &raw) {
		return
	}
	in, fields, err := h.validateItem(r.Context(), raw, nil, true)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa referensi.")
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
	err = tx.QueryRowContext(r.Context(), `INSERT INTO reference_items
		(group_code, code, label, description, color, sort_order, is_active, created_by, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
		in.GroupCode, in.Code, in.Label, in.Description, in.Color, in.SortOrder, in.IsActive,
		actorID(r), actorID(r)).Scan(&id)
	if err != nil {
		h.fail(w, err, "Gagal menyimpan referensi.")
		return
	}
	if err := h.record(r, tx, "create", id, nil, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit referensi.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan referensi.")
		return
	}

	row, err := h.readItem(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat referensi.")
		return
	}
	httpx.Created(w, h.itemDTO(row))
}

func (h *handler) updateItem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Referensi tidak ditemukan.")
		return
	}
	existing, err := h.readItem(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Referensi tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat referensi.")
		return
	}

	var raw itemPayload
	if !decode(w, r, &raw) {
		return
	}
	in, fields, err := h.validateItem(r.Context(), raw, existing, false)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa referensi.")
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

	if _, err := tx.ExecContext(r.Context(), `UPDATE reference_items SET
		label = $1, description = $2, color = $3, sort_order = $4, is_active = $5,
		updated_by = $6, updated_at = NOW()
		WHERE id = $7 AND deleted_at IS NULL`,
		in.Label, in.Description, in.Color, in.SortOrder, in.IsActive, actorID(r), id); err != nil {
		h.fail(w, err, "Gagal menyimpan referensi.")
		return
	}
	if err := h.record(r, tx, "update", id, existing, in); err != nil {
		h.fail(w, err, "Gagal mencatat audit referensi.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menyimpan referensi.")
		return
	}

	row, err := h.readItem(r.Context(), id)
	if err != nil {
		h.fail(w, err, "Gagal memuat referensi.")
		return
	}
	httpx.Data(w, h.itemDTO(row))
}

// usageCount mencari kode referensi di tabel yang memakainya. Tabel yang belum
// ada di instalasi ini dilewati, bukan dianggap error.
func (h *handler) usageCount(ctx context.Context, group, code string) (int, error) {
	type target struct{ table, column string }
	var targets []target
	switch group {
	case "employment_status":
		targets = []target{{"employee_work_histories", "employment_status"}}
	case "contract_type":
		targets = []target{
			{"employee_work_histories", "contract_type"},
			{"employee_contracts", "contract_type"},
		}
	case "contract_status":
		targets = []target{{"employee_contracts", "status"}}
	case "payroll_cycle":
		targets = []target{{"employee_work_histories", "payroll_cycle"}}
	case "change_reason":
		targets = []target{{"employee_work_histories", "change_reason"}}
	case "salary_change_type":
		targets = []target{{"employee_salaries", "change_type"}}
	case "termination_type":
		targets = []target{{"employee_terminations", "termination_type"}}
	case "shift_external_code":
		targets = []target{{"sch_shifts", "external_code"}}
	default:
		return 0, nil
	}

	total := 0
	for _, item := range targets {
		exists, err := h.columnExists(ctx, item.table, item.column)
		if err != nil {
			return 0, err
		}
		if !exists {
			continue
		}
		var count int
		query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s = $1", item.table, item.column)
		if err := h.deps.DB.QueryRowContext(ctx, query, code).Scan(&count); err != nil {
			return 0, err
		}
		total += count
	}
	return total, nil
}

func (h *handler) columnExists(ctx context.Context, table, column string) (bool, error) {
	var count int
	err := h.deps.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = $1 AND column_name = $2`,
		table, column).Scan(&count)
	return count > 0, err
}

func (h *handler) deleteItem(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		httpx.NotFound(w, "Referensi tidak ditemukan.")
		return
	}
	existing, err := h.readItem(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.NotFound(w, "Referensi tidak ditemukan.")
		return
	}
	if err != nil {
		h.fail(w, err, "Gagal memuat referensi.")
		return
	}

	used, err := h.usageCount(r.Context(), existing.GroupCode, existing.Code)
	if err != nil {
		h.fail(w, err, "Gagal memeriksa pemakaian referensi.")
		return
	}
	if used > 0 {
		httpx.Error(w, http.StatusConflict, "in_use",
			"Kode referensi masih dipakai data lain. Nonaktifkan saja.")
		return
	}

	tx, err := h.deps.DB.BeginTx(r.Context(), nil)
	if err != nil {
		h.fail(w, err, "Gagal memulai transaksi.")
		return
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(r.Context(),
		`UPDATE reference_items SET deleted_at = NOW(), is_active = FALSE, updated_by = $1, updated_at = NOW()
		 WHERE id = $2`, actorID(r), id); err != nil {
		h.fail(w, err, "Gagal menghapus referensi.")
		return
	}
	if err := h.record(r, tx, "delete", id, existing, nil); err != nil {
		h.fail(w, err, "Gagal mencatat audit referensi.")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(w, err, "Gagal menghapus referensi.")
		return
	}
	httpx.OK(w, "Referensi dihapus.")
}
