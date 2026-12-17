// Package setting menyajikan identitas cabang dan identitas instalasi.
//
// Modul ini sengaja kecil. Ia hanya membaca/menulis satu baris tabel `branch`
// dan menyusun informasi proses, database, serta folder yang dipakai halaman
// "Identitas Instalasi". Kebijakan kerja, cuti, dan payroll belum ada di sini:
// bentuk penyimpanannya diputuskan berversi per domain (lihat
// docs/rencana-setting.md §3, pilihan A) dan akan ditambahkan bersama modul
// yang memakainya.
package setting

import (
	"encoding/json"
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

// Mount memasang endpoint modul Setting pada engine core.
//
// Semua endpoint memakai resource katalog: `branch.profile` untuk profil
// cabang dan `instance` untuk identitas instalasi. Tidak ada endpoint yang
// hanya butuh sesi.
func Mount(r chi.Router, deps *core.Deps) {
	h := &handler{deps: deps}

	r.Route("/setting", func(sr chi.Router) {
		sr.With(auth.RequirePermission("branch.profile", auth.View)).Get("/branch", h.getBranch)
		sr.With(auth.RequirePermission("branch.profile", auth.Update)).Put("/branch", h.updateBranch)

		// Logo dan tanda tangan memakai endpoint sendiri karena multipart: satu
		// berkas, satu permintaan. Bit yang diperlukan tetap Update pada resource
		// yang sama.
		sr.With(auth.RequirePermission("branch.profile", auth.Update)).Post("/branch/logo", h.uploadLogo)
		sr.With(auth.RequirePermission("branch.profile", auth.Update)).Delete("/branch/logo", h.deleteLogo)
		sr.With(auth.RequirePermission("branch.profile", auth.Update)).Post("/branch/signature", h.uploadSignature)
		sr.With(auth.RequirePermission("branch.profile", auth.Update)).Delete("/branch/signature", h.deleteSignature)

		sr.With(auth.RequirePermission("instance", auth.View)).Get("/instance", h.getInstance)
	})
}

func (h *handler) fail(w http.ResponseWriter, err error, message string) {
	log.Printf("setting: %s: %v", message, err)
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

// actor adalah id pengguna yang sedang mengubah data, untuk jejak `updated_by`.
// Nol berarti tidak ada principal (tidak terjadi di balik RequirePermission).
func actor(r *http.Request) any {
	if principal := auth.PrincipalFrom(r.Context()); principal != nil && principal.User.ID > 0 {
		return principal.User.ID
	}
	return nil
}
