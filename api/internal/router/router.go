// Package router merakit middleware dan dua engine dalam satu proses.
package router

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/config"
	"github.com/hris-majalengka/api/internal/engine"
	coreCtx "github.com/hris-majalengka/api/internal/engine/core"
	supCtx "github.com/hris-majalengka/api/internal/engine/supervisor"
	"github.com/hris-majalengka/api/internal/httpx"
	"github.com/hris-majalengka/api/internal/modules/core/dashboard"
	"github.com/hris-majalengka/api/internal/modules/core/employee"
	"github.com/hris-majalengka/api/internal/modules/core/iam"
	"github.com/hris-majalengka/api/internal/modules/core/organization"
	"github.com/hris-majalengka/api/internal/modules/core/pagesetting"
	"github.com/hris-majalengka/api/internal/modules/core/reference"
	"github.com/hris-majalengka/api/internal/modules/core/schedule"
	"github.com/hris-majalengka/api/internal/modules/core/setting"
)

func New(cfg config.Config, db *sql.DB, manager *auth.Manager) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(requestLog)
	r.Use(securityHeaders)
	r.Use(cors(cfg.AllowedOrigins))

	r.Get("/api/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		httpx.Data(w, httpx.H{"status": "ok", "time": time.Now().In(cfg.Location()).Format(time.RFC3339)})
	})

	r.Route("/api/v1/auth", func(ar chi.Router) {
		ar.Post("/login", manager.Login)
		ar.Group(func(pr chi.Router) {
			pr.Use(manager.Require)
			pr.Post("/logout", manager.Logout)
			pr.Get("/me", manager.Me)
		})
	})

	// ---- Engine core ----
	coreDeps := &coreCtx.Deps{DB: db, Cfg: cfg, Auth: manager}
	r.Route("/api/v1/core", func(cr chi.Router) {
		cr.Use(engine.Middleware(engine.Core))
		cr.Use(manager.Require)
		cr.Use(manager.RequireEngine(engine.Core))
		// Selector work base: isinya sudah dibatasi kepemilikan akun, jadi tidak
		// memakai resource izin (lihat auth.WorkBases).
		cr.Get("/work-bases", auth.WorkBases(db))
		dashboard.Mount(cr, coreDeps)
		employee.Mount(cr, coreDeps)
		iam.Mount(cr, coreDeps)
		organization.Mount(cr, coreDeps)
		reference.Mount(cr, coreDeps)
		schedule.Mount(cr, coreDeps)
		setting.Mount(cr, coreDeps)
		pagesetting.Mount(cr, coreDeps)
	})

	// ---- Engine supervisor ----
	// Modul audit dipasang pada fase F5. Guard engine sudah aktif agar akses
	// tidak bisa ditembus saat modulnya menyusul.
	supDeps := &supCtx.Deps{DB: db, Cfg: cfg, Auth: manager}
	r.Route("/api/v1/supervisor", func(sr chi.Router) {
		sr.Use(engine.Middleware(engine.Supervisor))
		sr.Use(manager.Require)
		sr.Use(manager.RequireEngine(engine.Supervisor))
		_ = supDeps
	})

	// Berkas publik (logo cabang, nanti lampiran) disajikan langsung dari
	// STORAGE_DIR. Tidak ada daftar folder, dan berkas tidak boleh menjalankan
	// skrip bila dibuka langsung di browser.
	if cfg.StorageDir != "" {
		r.Handle("/storage/*", publicFiles(cfg.StorageDir))
	}

	if cfg.WebDir != "" {
		r.NotFound(spa(cfg.WebDir))
	} else {
		r.NotFound(func(w http.ResponseWriter, r *http.Request) {
			httpx.NotFound(w, "Endpoint tidak ditemukan.")
		})
	}
	return r
}

/* --------------------------------------------------------- middleware --- */

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(body)
}

func requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(recorder, r)
		if strings.HasPrefix(r.URL.Path, "/api") || recorder.status >= 500 {
			log.Printf("%s %s %d %s", r.Method, r.URL.Path, recorder.status,
				time.Since(start).Round(time.Millisecond))
		}
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

func cors(origins []string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(origins))
	for _, origin := range origins {
		allowed[origin] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && allowed[origin] {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept")
				w.Header().Set("Vary", "Origin")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

/* ------------------------------------------------------------- statis --- */

// publicFiles menyajikan isi STORAGE_DIR apa adanya. Path di luar folder itu
// ditolak lewat path.Clean, dan folder (bukan berkas) selalu 404.
func publicFiles(dir string) http.HandlerFunc {
	root := filepath.Clean(dir)
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		clean := path.Clean("/" + strings.TrimPrefix(r.URL.Path, "/storage"))
		// Berkas privat (foto/dokumen karyawan) tidak boleh disajikan tanpa
		// sesi; aksesnya lewat endpoint ber-izin di modul masing-masing.
		if clean == "/private" || strings.HasPrefix(clean, "/private/") {
			httpx.NotFound(w, "Berkas tidak ditemukan.")
			return
		}
		file := filepath.Join(root, filepath.FromSlash(clean))
		info, err := os.Stat(file)
		if err != nil || info.IsDir() {
			httpx.NotFound(w, "Berkas tidak ditemukan.")
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'none'")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		http.ServeFile(w, r, file)
	}
}

func spa(webDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api") {
			httpx.NotFound(w, "Endpoint tidak ditemukan.")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		clean := path.Clean("/" + r.URL.Path)
		file := filepath.Join(webDir, filepath.FromSlash(clean))
		if info, err := os.Stat(file); err == nil && !info.IsDir() {
			http.ServeFile(w, r, file)
			return
		}
		if path.Ext(clean) != "" {
			http.NotFound(w, r)
			return
		}

		index := filepath.Join(webDir, "index.html")
		if _, err := os.Stat(index); err != nil {
			httpx.Error(w, http.StatusNotFound, "frontend_missing",
				"Frontend belum dibangun. Jalankan: cd web && npm run build")
			return
		}
		http.ServeFile(w, r, index)
	}
}
