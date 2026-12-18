// Package organization mengelola data induk organisasi untuk engine core:
// work base, titik absen, bagian, jabatan, dan golongan gaji.
//
// Semua endpoint memakai resource katalog V/C/U/D. Tabel yang disentuh hanya
// tabel organisasi; modul karyawan tidak diimpor dan tidak diubah.
package organization

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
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

type handler struct {
	deps *core.Deps
}

// Mount memasang endpoint Data Master organisasi pada engine core.
func Mount(r chi.Router, deps *core.Deps) {
	h := &handler{deps: deps}

	r.Route("/organization", func(or chi.Router) {
		// Work base.
		or.With(auth.RequirePermission("work_base", auth.View)).Get("/work-bases", h.listWorkBases)
		or.With(auth.RequirePermission("work_base", auth.Create)).Post("/work-bases", h.createWorkBase)
		or.With(auth.RequirePermission("work_base", auth.View)).Get("/work-bases/{id}", h.getWorkBase)
		or.With(auth.RequirePermission("work_base", auth.Update)).Put("/work-bases/{id}", h.updateWorkBase)
		or.With(auth.RequirePermission("work_base", auth.Delete)).Delete("/work-bases/{id}", h.deleteWorkBase)

		// Titik absen.
		or.With(auth.RequirePermission("work_base.point", auth.View)).Get("/work-bases/{id}/points", h.listPoints)
		or.With(auth.RequirePermission("work_base.point", auth.Create)).Post("/work-bases/{id}/points", h.createPoint)
		or.With(auth.RequirePermission("work_base.point", auth.Update)).Put("/work-bases/{id}/points/{pointId}", h.updatePoint)
		or.With(auth.RequirePermission("work_base.point", auth.Delete)).Delete("/work-bases/{id}/points/{pointId}", h.deletePoint)

		// Bagian.
		or.With(auth.RequirePermission("department", auth.View)).Get("/departments", h.listDepartments)
		or.With(auth.RequirePermission("department", auth.Create)).Post("/departments", h.createDepartment)
		or.With(auth.RequirePermission("department", auth.View)).Get("/departments/{id}", h.getDepartment)
		or.With(auth.RequirePermission("department", auth.Update)).Put("/departments/{id}", h.updateDepartment)
		or.With(auth.RequirePermission("department", auth.Delete)).Delete("/departments/{id}", h.deleteDepartment)

		// Jabatan.
		or.With(auth.RequirePermission("position", auth.View)).Get("/positions", h.listPositions)
		or.With(auth.RequirePermission("position", auth.Create)).Post("/positions", h.createPosition)
		or.With(auth.RequirePermission("position", auth.View)).Get("/positions/{id}", h.getPosition)
		or.With(auth.RequirePermission("position", auth.Update)).Put("/positions/{id}", h.updatePosition)
		or.With(auth.RequirePermission("position", auth.Delete)).Delete("/positions/{id}", h.deletePosition)

		// Golongan gaji.
		or.With(auth.RequirePermission("salary_grade", auth.View)).Get("/salary-grades", h.listSalaryGrades)
		or.With(auth.RequirePermission("salary_grade", auth.Create)).Post("/salary-grades", h.createSalaryGrade)
		or.With(auth.RequirePermission("salary_grade", auth.View)).Get("/salary-grades/{id}", h.getSalaryGrade)
		or.With(auth.RequirePermission("salary_grade", auth.Update)).Put("/salary-grades/{id}", h.updateSalaryGrade)
		or.With(auth.RequirePermission("salary_grade", auth.Delete)).Delete("/salary-grades/{id}", h.deleteSalaryGrade)
	})
}

/* --------------------------------------------------------------- util -- */

func (h *handler) fail(w http.ResponseWriter, err error, message string) {
	log.Printf("organization: %s: %v", message, err)
	httpx.Error(w, http.StatusInternalServerError, "internal_error", message)
}

// decode membaca body JSON ke dst. Body rusak atau field asing dibalas 422.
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
		Module:    "Organization",
		ModelType: model,
		ModelID:   id,
		OldValues: oldValues,
		NewValues: newValues,
		IP:        ip,
		UserAgent: userAgent,
	})
}

// likePattern meng-escape wildcard user agar pencarian tidak melebar.
func likePattern(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `%`, `\%`)
	value = strings.ReplaceAll(value, `_`, `\_`)
	return "%" + value + "%"
}

// nextMark menambah argumen ke args dan mengembalikan placeholder PostgreSQL-nya.
func nextMark(args *[]any, v any) string {
	*args = append(*args, v)
	return "$" + strconv.Itoa(len(*args))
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

func trimmedMax(value string, max int) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", false
	}
	return value, utf8.RuneCountInString(value) <= max
}

func nullString(value sql.NullString) any {
	if !value.Valid || value.String == "" {
		return nil
	}
	return value.String
}

func nullInt(value sql.NullInt64) any {
	if !value.Valid {
		return nil
	}
	return value.Int64
}

func nullTime(value sql.NullTime, loc *time.Location) any {
	if !value.Valid {
		return nil
	}
	return value.Time.In(loc).Format("2006-01-02 15:04")
}

// nullableInt adalah field JSON yang bisa dibedakan antara "tidak dikirim"
// dan "dikirim null". Dipakai untuk parent_id dan relasi opsional lain.
type nullableInt struct {
	Set   bool
	Value *int64
}

func (n *nullableInt) UnmarshalJSON(body []byte) error {
	n.Set = true
	if string(body) == "null" {
		n.Value = nil
		return nil
	}
	var value int64
	if err := json.Unmarshal(body, &value); err != nil {
		return err
	}
	n.Value = &value
	return nil
}

func (n nullableInt) Any() any {
	if n.Value == nil {
		return nil
	}
	return *n.Value
}

func cleanNullable(value *string, max int) (any, string) {
	if value == nil {
		return nil, ""
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil, ""
	}
	if utf8.RuneCountInString(trimmed) > max {
		return nil, "Teks terlalu panjang."
	}
	return trimmed, ""
}
