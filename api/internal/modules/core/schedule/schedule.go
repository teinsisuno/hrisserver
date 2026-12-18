// Package schedule mengelola kalender kerja dan hari libur.
//
// Kalender adalah data induk untuk kehadiran, lembur, roster, dan payroll:
// pola akhir pekan dan tanggal libur menentukan hari kerja. Modul ini sengaja
// hanya memuat kalender/libur; pola kerja, shift, dan roster menyusul.
package schedule

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/hris-majalengka/api/internal/audit"
	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/engine/core"
	"github.com/hris-majalengka/api/internal/httpx"
)

// argMark menambah argumen ke args dan mengembalikan placeholder PostgreSQL-nya.
func argMark(args *[]any, v any) string {
	*args = append(*args, v)
	return "$" + strconv.Itoa(len(*args))
}

type handler struct {
	deps *core.Deps
}

// Mount memasang endpoint kalender & hari libur pada engine core.
func Mount(r chi.Router, deps *core.Deps) {
	h := &handler{deps: deps}

	r.Route("/schedule", func(sr chi.Router) {
		sr.With(auth.RequirePermission("schedule.calendar", auth.View)).Get("/calendars", h.listCalendars)
		sr.With(auth.RequirePermission("schedule.calendar", auth.Create)).Post("/calendars", h.createCalendar)
		sr.With(auth.RequirePermission("schedule.calendar", auth.View)).Get("/calendars/{id}", h.getCalendar)
		sr.With(auth.RequirePermission("schedule.calendar", auth.Update)).Put("/calendars/{id}", h.updateCalendar)
		sr.With(auth.RequirePermission("schedule.calendar", auth.Delete)).Delete("/calendars/{id}", h.deleteCalendar)

		sr.With(auth.RequirePermission("schedule.calendar", auth.View)).Get("/calendars/{id}/holidays", h.listHolidays)
		sr.With(auth.RequirePermission("schedule.calendar", auth.Create)).Post("/calendars/{id}/holidays", h.createHoliday)
		sr.With(auth.RequirePermission("schedule.calendar", auth.Update)).Put("/calendars/{id}/holidays/{holidayId}", h.updateHoliday)
		sr.With(auth.RequirePermission("schedule.calendar", auth.Delete)).Delete("/calendars/{id}/holidays/{holidayId}", h.deleteHoliday)
	})
}

/* --------------------------------------------------------------- util -- */

func (h *handler) fail(w http.ResponseWriter, err error, message string) {
	log.Printf("schedule: %s: %v", message, err)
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

type pagination struct {
	Page    int
	PerPage int
	Offset  int
}

func readPagination(r *http.Request) pagination {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	return pagination{Page: page, PerPage: perPage, Offset: (page - 1) * perPage}
}

func (p pagination) meta(total int) httpx.H {
	lastPage := 1
	if total > 0 {
		lastPage = (total + p.PerPage - 1) / p.PerPage
	}
	return httpx.H{"page": p.Page, "per_page": p.PerPage, "total": total, "last_page": lastPage}
}

func actorID(r *http.Request) int64 {
	if principal := auth.PrincipalFrom(r.Context()); principal != nil {
		return principal.User.ID
	}
	return 0
}

func (h *handler) record(r *http.Request, tx *sql.Tx, action, model string, id int64, oldValues, newValues any) error {
	ip, userAgent := audit.FromRequest(r)
	return audit.Record(r.Context(), tx, audit.Entry{
		UserID:    actorID(r),
		Action:    action,
		Module:    "Schedule",
		ModelType: model,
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

func nullTime(value sql.NullTime, loc *time.Location) any {
	if !value.Valid {
		return nil
	}
	return value.Time.In(loc).Format("2006-01-02 15:04")
}
