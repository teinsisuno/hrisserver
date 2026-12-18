// Package pagesetting menyimpan pengaturan tampilan per halaman.
//
// Satu instalasi = satu cabang, jadi pengaturan di sini berlaku untuk seluruh
// cabang dan hanya boleh diubah oleh pemegang izin `page.setting`. Nilai default
// tidak disimpan: halaman mendeklarasikan defaultnya sendiri, tabel ini hanya
// menyimpan penyimpangan. Karena itu endpoint GET selalu menjawab — dengan
// `is_default = true` bila belum ada baris.
package pagesetting

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/engine/core"
	"github.com/hris-majalengka/api/internal/httpx"
)

type handler struct {
	deps *core.Deps
}

// Mount memasang endpoint pengaturan halaman pada engine core.
func Mount(r chi.Router, deps *core.Deps) {
	h := &handler{deps: deps}

	r.With(auth.RequirePermission("page.setting", auth.View)).Get("/page-settings", h.list)
	r.With(auth.RequirePermission("page.setting", auth.View)).Get("/page-settings/{pageKey}", h.get)
	r.With(auth.RequirePermission("page.setting", auth.Update)).Put("/page-settings/{pageKey}", h.put)
	r.With(auth.RequirePermission("page.setting", auth.Delete)).Delete("/page-settings/{pageKey}", h.remove)
}

// pageSetting adalah satu baris tabel `page_settings` beserta pengubah terakhir.
type pageSetting struct {
	Key       string
	Settings  []byte
	UpdatedAt sql.NullTime
	UpdatedBy sql.NullInt64
	ByName    sql.NullString
}

const pageSettingSelect = `SELECT ps.page_key, ps.settings, ps.updated_at, ps.updated_by, u.name
	FROM page_settings ps
	LEFT JOIN users u ON u.id = ps.updated_by`

func (h *handler) fail(w http.ResponseWriter, err error, message string) {
	log.Printf("pagesetting: %s: %v", message, err)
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

// actorFrom membaca id pengguna dari context request, untuk jejak `updated_by`.
func actorFrom(ctx context.Context) any {
	if principal := auth.PrincipalFrom(ctx); principal != nil && principal.User.ID > 0 {
		return principal.User.ID
	}
	return nil
}

// dto menyusun bentuk JSON satu baris. Baris kosong (belum pernah diubah)
// diwakili `is_default = true` dengan `settings` objek kosong, sehingga klien
// tidak perlu membedakan 404 dan "belum diatur".
func (h *handler) dto(row *pageSetting, key string) httpx.H {
	payload := httpx.H{
		"page_key":   key,
		"settings":   json.RawMessage(`{}`),
		"is_default": true,
		"updated_at": nil,
		"updated_by": nil,
	}
	if row == nil {
		return payload
	}

	settings := json.RawMessage(row.Settings)
	if len(settings) == 0 {
		settings = json.RawMessage(`{}`)
	}
	payload["settings"] = settings
	payload["is_default"] = false

	if row.UpdatedAt.Valid {
		payload["updated_at"] = row.UpdatedAt.Time.In(h.deps.Cfg.Location()).Format("2006-01-02 15:04")
	}
	if row.UpdatedBy.Valid {
		payload["updated_by"] = httpx.H{"id": row.UpdatedBy.Int64, "name": row.ByName.String}
	}
	return payload
}

func (h *handler) read(ctx context.Context, key string) (*pageSetting, error) {
	row := &pageSetting{}
	err := h.deps.DB.QueryRowContext(ctx, pageSettingSelect+` WHERE ps.page_key = $1`, key).
		Scan(&row.Key, &row.Settings, &row.UpdatedAt, &row.UpdatedBy, &row.ByName)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return row, nil
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	rows, err := h.deps.DB.QueryContext(r.Context(),
		pageSettingSelect+` ORDER BY ps.page_key`)
	if err != nil {
		h.fail(w, err, "Gagal memuat pengaturan halaman.")
		return
	}
	defer rows.Close()

	items := make([]httpx.H, 0, 16)
	for rows.Next() {
		var row pageSetting
		if err := rows.Scan(&row.Key, &row.Settings, &row.UpdatedAt, &row.UpdatedBy, &row.ByName); err != nil {
			h.fail(w, err, "Gagal membaca pengaturan halaman.")
			return
		}
		items = append(items, h.dto(&row, row.Key))
	}
	if err := rows.Err(); err != nil {
		h.fail(w, err, "Gagal membaca pengaturan halaman.")
		return
	}
	httpx.Data(w, items)
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	key, ok := h.keyOrFail(w, r)
	if !ok {
		return
	}
	row, err := h.read(r.Context(), key)
	if err != nil {
		h.fail(w, err, "Gagal memuat pengaturan halaman.")
		return
	}
	httpx.Data(w, h.dto(row, key))
}

// putBody hanya menerima satu field: klien tidak boleh mengubah kunci halaman
// lewat body (kunci ada di URL).
type putBody struct {
	Settings json.RawMessage `json:"settings"`
}

func (h *handler) put(w http.ResponseWriter, r *http.Request) {
	key, ok := h.keyOrFail(w, r)
	if !ok {
		return
	}

	var body putBody
	if !decode(w, r, &body) {
		return
	}
	settings, message := validateSettings(body.Settings)
	if message != "" {
		httpx.FieldError(w, map[string]string{"settings": message})
		return
	}

	if err := h.upsert(r.Context(), key, settings); err != nil {
		h.fail(w, err, "Gagal menyimpan pengaturan halaman.")
		return
	}

	row, err := h.read(r.Context(), key)
	if err != nil {
		h.fail(w, err, "Gagal memuat pengaturan halaman.")
		return
	}
	httpx.Data(w, h.dto(row, key))
}

func (h *handler) remove(w http.ResponseWriter, r *http.Request) {
	key, ok := h.keyOrFail(w, r)
	if !ok {
		return
	}
	if _, err := h.deps.DB.ExecContext(r.Context(),
		`DELETE FROM page_settings WHERE page_key = $1`, key); err != nil {
		h.fail(w, err, "Gagal menghapus pengaturan halaman.")
		return
	}
	httpx.Data(w, h.dto(nil, key))
}

// keyOrFail memvalidasi `pageKey` dari URL dan sudah membalas sendiri bila salah.
func (h *handler) keyOrFail(w http.ResponseWriter, r *http.Request) (string, bool) {
	raw := chi.URLParam(r, "pageKey")
	key, ok := normalizePageKey(raw)
	if !ok {
		httpx.FieldError(w, map[string]string{
			"page_key": "Kunci halaman hanya boleh huruf kecil, angka, titik, garis bawah, dan tanda hubung (maksimal 150).",
		})
		return "", false
	}
	return key, true
}

// upsert menulis satu baris per halaman: insert bila belum ada, update bila sudah.
// Dilakukan dalam transaksi supaya dua permintaan bersamaan tidak menghasilkan
// baris ganda saat UNIQUE (page_key) diperiksa.
func (h *handler) upsert(ctx context.Context, key string, settings json.RawMessage) error {
	tx, err := h.deps.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var id int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM page_settings WHERE page_key = $1 FOR UPDATE`, key).Scan(&id)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		_, err = tx.ExecContext(ctx,
			`INSERT INTO page_settings (page_key, settings, updated_by) VALUES ($1, $2::jsonb, $3)`,
			key, string(settings), actorFrom(ctx))
	case err != nil:
		return err
	default:
		_, err = tx.ExecContext(ctx,
			`UPDATE page_settings SET settings = $1::jsonb, updated_by = $2, updated_at = NOW() WHERE id = $3`,
			string(settings), actorFrom(ctx), id)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}
