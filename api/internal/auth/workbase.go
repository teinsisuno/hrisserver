package auth

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/hris-majalengka/api/internal/httpx"
)

// WorkBase adalah satu unit pengelolaan karyawan di dalam cabang (K3).
type WorkBase struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

var (
	// ErrNoWorkBase: akun tidak punya satu pun work base yang boleh diakses.
	ErrNoWorkBase = errors.New("akun belum diberi work base")
	// ErrWorkBaseInvalid: work base yang diminta di luar akses akun.
	ErrWorkBaseInvalid = errors.New("work base di luar akses akun")
)

// AllowedWorkBases membaca work base yang boleh diakses satu user.
//
// Aturan scope (docs/arsitektur.md K3):
//   - work_base_scope_all = 1 → seluruh work base aktif di cabang ini;
//   - selain itu → hanya yang tercatat di user_work_bases.
//
// Daftar kosong bukan "berarti semua": akun tanpa penugasan memang tidak boleh
// melihat data work base mana pun. Itu sebabnya penanda scope_all dipisah dari
// daftar penugasan.
func AllowedWorkBases(ctx context.Context, db *sql.DB, p *Principal) ([]WorkBase, error) {
	if p == nil {
		return nil, ErrNoWorkBase
	}

	query := `SELECT w.id, w.code, w.name
		FROM work_bases w
		WHERE w.deleted_at IS NULL AND w.is_active = TRUE`
	args := []any{}
	if !p.User.WorkBaseScopeAll {
		query += ` AND EXISTS (
			SELECT 1 FROM user_work_bases uwb
			WHERE uwb.work_base_id = w.id AND uwb.user_id = $1)`
		args = append(args, p.User.ID)
	}
	query += ` ORDER BY w.sort_order, w.name`

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bases := make([]WorkBase, 0, 4)
	for rows.Next() {
		var base WorkBase
		if err := rows.Scan(&base.ID, &base.Code, &base.Name); err != nil {
			return nil, err
		}
		bases = append(bases, base)
	}
	return bases, rows.Err()
}

// resolveWorkBase memilih work base untuk satu request.
//
// Mengembalikan (nil, nil) bila akun punya lebih dari satu work base dan tidak
// memilih salah satu: endpoint yang benar-benar butuh satu work base wajib
// meminta user memilih, bukan menebak.
func resolveWorkBase(bases []WorkBase, raw string) (*WorkBase, error) {
	if len(bases) == 0 {
		return nil, ErrNoWorkBase
	}
	if raw == "" {
		if len(bases) == 1 {
			return &bases[0], nil
		}
		return nil, nil
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, ErrWorkBaseInvalid
	}
	for i := range bases {
		if bases[i].ID == id {
			return &bases[i], nil
		}
	}
	return nil, ErrWorkBaseInvalid
}

type workBaseKey struct{}

// WithWorkBase menaruh work base aktif di context.
func WithWorkBase(ctx context.Context, base *WorkBase) context.Context {
	return context.WithValue(ctx, workBaseKey{}, base)
}

// WorkBaseFrom membaca work base aktif. Nil berarti belum/tidak dipilih.
func WorkBaseFrom(ctx context.Context) *WorkBase {
	base, _ := ctx.Value(workBaseKey{}).(*WorkBase)
	return base
}

// WorkBaseID mengembalikan id work base aktif, atau 0 bila tidak ada.
func WorkBaseID(ctx context.Context) int64 {
	if base := WorkBaseFrom(ctx); base != nil {
		return base.ID
	}
	return 0
}

// RequireWorkBase memvalidasi ?work_base_id= terhadap akses akun lalu menaruh
// work base aktif di context.
//
// Middleware ini dipasang pada kelompok route yang membaca data per work base,
// bukan global: route seperti dashboard cabang tidak memfilternya.
func RequireWorkBase(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal := PrincipalFrom(r.Context())
			bases, err := AllowedWorkBases(r.Context(), db, principal)
			if err != nil {
				httpx.Error(w, http.StatusInternalServerError, "internal_error",
					"Gagal membaca daftar work base.")
				return
			}

			base, err := resolveWorkBase(bases, r.URL.Query().Get("work_base_id"))
			if errors.Is(err, ErrNoWorkBase) {
				httpx.Error(w, http.StatusForbidden, "no_work_base",
					"Akun Anda belum diberi work base. Hubungi administrator.")
				return
			}
			if errors.Is(err, ErrWorkBaseInvalid) {
				httpx.Error(w, http.StatusForbidden, "work_base_forbidden",
					"Work base yang diminta di luar akses akun Anda.")
				return
			}
			next.ServeHTTP(w, r.WithContext(WithWorkBase(r.Context(), base)))
		})
	}
}

// WorkBases membalas daftar work base yang boleh diakses akun yang sedang login.
//
// Endpoint ini sengaja tidak memakai resource izin: isinya sudah dibatasi oleh
// kepemilikan akun itu sendiri, dan selector work base dibutuhkan halaman mana
// pun (termasuk halaman yang tidak memberi izin `work_base`).
func WorkBases(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		principal := PrincipalFrom(r.Context())
		bases, err := AllowedWorkBases(r.Context(), db, principal)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "internal_error",
				"Gagal membaca daftar work base.")
			return
		}
		httpx.Data(w, httpx.H{
			"scope_all": principal.User.WorkBaseScopeAll,
			"items":     bases,
		})
	}
}
