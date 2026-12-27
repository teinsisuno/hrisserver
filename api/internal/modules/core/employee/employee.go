// Package employee mengelola data induk karyawan untuk engine core.
//
// Item 1 (Daftar Karyawan) mencakup identitas, profil, keluarga, dokumen,
// penempatan awal, impor/ekspor CSV, dan profil karyawan. Pergerakan, kontrak,
// kompensasi, dan gaji menyusul pada item berikutnya dan tinggal menambah
// berkas di paket yang sama.
//
// Semua endpoint memakai resource katalog V/C/U/D. Tabel yang disentuh hanya
// tabel karyawan; modul lain tidak diimpor.
package employee

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/hris-majalengka/api/internal/audit"
	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/engine/core"
	"github.com/hris-majalengka/api/internal/httpx"
)

type handler struct {
	deps *core.Deps
}

// Mount memasang endpoint modul karyawan pada engine core.
func Mount(r chi.Router, deps *core.Deps) {
	h := &handler{deps: deps}

	// Daftar & alat bantu halaman.
	r.With(auth.RequirePermission("employee", auth.View)).Get("/employees", h.list)
	r.With(auth.RequirePermission("employee", auth.View)).Get("/employees/stats", h.stats)
	r.With(auth.RequirePermission("employee", auth.View)).Get("/employees/options", h.options)
	r.With(auth.RequirePermission("employee", auth.View)).Get("/employees/form-options", h.formOptions)

	// Pengelolaan Karyawan: daftar manajemen per work base.
	r.With(auth.RequirePermission("employee.movement", auth.View)).Get("/employees/management", h.managementIndex)

	// Papan penempatan awal: dibaca dengan V, disimpan dengan C movement.
	r.With(auth.RequirePermission("employee", auth.View)).Get("/employees/placement", h.placement)
	r.With(auth.RequirePermission("employee.movement", auth.Create)).Post("/employees/placement", h.savePlacement)

	// Impor/ekspor CSV.
	r.With(auth.RequirePermission("employee.import", auth.View)).Get("/employees/import/template", h.importTemplate)
	r.With(auth.RequirePermission("employee.import", auth.Create)).Post("/employees/import/preview", h.importPreview)
	r.With(auth.RequirePermission("employee.import", auth.Create)).Post("/employees/import", h.importCommit)
	r.With(auth.RequirePermission("employee.export", auth.View)).Get("/employees/export", h.export)

	// Karyawan.
	r.With(auth.RequirePermission("employee", auth.Create)).Post("/employees", h.create)
	r.With(auth.RequirePermission("employee", auth.View)).Get("/employees/{id}", h.get)
	r.With(auth.RequirePermission("employee", auth.Update)).Put("/employees/{id}", h.update)
	r.With(auth.RequirePermission("employee", auth.Delete)).Delete("/employees/{id}", h.remove)
	r.With(auth.RequirePermission("employee", auth.Update)).Patch("/employees/{id}/status", h.toggleStatus)

	// Foto (privat; diunduh lewat sesi).
	r.With(auth.RequirePermission("employee", auth.View)).Get("/employees/{id}/photo", h.showPhoto)
	r.With(auth.RequirePermission("employee", auth.Update)).Post("/employees/{id}/photo", h.uploadPhoto)
	r.With(auth.RequirePermission("employee", auth.Update)).Delete("/employees/{id}/photo", h.deletePhoto)

	// Periode kerja: baca + tulis (pergerakan, koreksi, hapus).
	r.With(auth.RequirePermission("employee", auth.View)).Get("/employees/{id}/work-histories", h.workHistories)
	r.With(auth.RequirePermission("employee.movement", auth.Update)).Put("/employees/{id}/work-histories/{hid}", h.workHistoryUpdate)
	r.With(auth.RequirePermission("employee.movement", auth.Delete)).Delete("/employees/{id}/work-histories/{hid}", h.workHistoryDestroy)

	// Pergerakan & rekrut ulang.
	r.With(auth.RequirePermission("employee.movement", auth.Create)).Post("/employees/{id}/movements", h.movementStore)
	r.With(auth.RequirePermission("employee.movement", auth.Create)).Post("/employees/{id}/rehire", h.rehireStore)

	// Pengakhiran.
	r.With(auth.RequirePermission("employee.termination", auth.View)).Get("/employees/{id}/terminations", h.terminationIndex)
	r.With(auth.RequirePermission("employee.termination", auth.View)).Get("/employee-terminations", h.terminationAll)
	r.With(auth.RequirePermission("employee.termination", auth.Create)).Post("/employees/{id}/terminations", h.terminationStore)
	r.With(auth.RequirePermission("employee.termination", auth.Update)).Put("/employee-terminations/{tid}", h.terminationUpdate)
	r.With(auth.RequirePermission("employee.termination", auth.Delete)).Delete("/employee-terminations/{tid}", h.terminationDestroy)

	// Keluarga.
	r.With(auth.RequirePermission("employee.family", auth.View)).Get("/employees/{id}/families", h.listFamilies)
	r.With(auth.RequirePermission("employee.family", auth.Create)).Post("/employees/{id}/families", h.createFamily)
	r.With(auth.RequirePermission("employee.family", auth.Update)).Put("/employees/{id}/families/{fid}", h.updateFamily)
	r.With(auth.RequirePermission("employee.family", auth.Delete)).Delete("/employees/{id}/families/{fid}", h.deleteFamily)

	// Dokumen.
	r.With(auth.RequirePermission("employee.document", auth.View)).Get("/employees/{id}/documents", h.listDocuments)
	r.With(auth.RequirePermission("employee.document", auth.Create)).Post("/employees/{id}/documents", h.createDocument)
	r.With(auth.RequirePermission("employee.document", auth.Update)).Put("/employees/{id}/documents/{did}", h.updateDocument)
	r.With(auth.RequirePermission("employee.document", auth.Delete)).Delete("/employees/{id}/documents/{did}", h.deleteDocument)
	r.With(auth.RequirePermission("employee.document", auth.View)).Get("/employees/{id}/documents/{did}/berkas", h.downloadDocument)
}

/* --------------------------------------------------------------- util -- */

func (h *handler) fail(w http.ResponseWriter, err error, message string) {
	log.Printf("employee: %s: %v", message, err)
	httpx.Error(w, http.StatusInternalServerError, "internal_error", message)
}

// decode membaca body JSON ke dst. Body rusak atau field asing dibalas 422.
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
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
		Module:    "Employee",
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

func nullDate(value sql.NullTime) any {
	if !value.Valid {
		return nil
	}
	return value.Time.Format("2006-01-02")
}

func nullTime(value sql.NullTime, loc *time.Location) any {
	if !value.Valid {
		return nil
	}
	return value.Time.In(loc).Format("2006-01-02 15:04")
}

// nullableInt membedakan "tidak dikirim" dan "dikirim null".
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

func parseDate(raw string) (time.Time, bool) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return time.Time{}, false
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, false
	}
	return parsed, true
}

func today(loc *time.Location) time.Time {
	now := time.Now().In(loc)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
}

// ensureWorkBase memastikan work base ada di antara yang boleh diakses akun.
func (h *handler) ensureWorkBase(r *http.Request, id int64) error {
	principal := auth.PrincipalFrom(r.Context())
	bases, err := auth.AllowedWorkBases(r.Context(), h.deps.DB, principal)
	if err != nil {
		return err
	}
	for _, base := range bases {
		if base.ID == id {
			return nil
		}
	}
	return auth.ErrWorkBaseInvalid
}

func (h *handler) workBaseID(r *http.Request) (int64, bool) {
	raw := strings.TrimSpace(r.URL.Query().Get("work_base_id"))
	if raw == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	if err := h.ensureWorkBase(r, id); err != nil {
		return 0, false
	}
	return id, true
}

// activeReference memeriksa kode referensi aktif pada grup tertentu.
func (h *handler) activeReference(ctx context.Context, group, code string) (bool, error) {
	var total int
	err := h.deps.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM reference_items
		 WHERE group_code = $1 AND code = $2 AND is_active = TRUE AND deleted_at IS NULL`,
		group, code).Scan(&total)
	return total > 0, err
}

// errDuplicate memetakan pelanggaran indeks unik PostgreSQL ke field formulir.
func duplicateField(err error) (string, bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "employees_code_unique":
			return "employee_code", true
		case "employees_nip_unique":
			return "nip", true
		case "employees_nik_unique":
			return "nik", true
		}
	}
	return "", false
}
