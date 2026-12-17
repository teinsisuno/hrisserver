package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hris-majalengka/api/internal/config"
	"github.com/hris-majalengka/api/internal/engine"
	"github.com/hris-majalengka/api/internal/httpx"
)

var (
	ErrNoSession     = errors.New("sesi tidak ada")
	ErrBadSignature  = errors.New("tanda tangan sesi tidak sah")
	ErrSessionExpiry = errors.New("sesi kedaluwarsa")
)

// Manager mengurus sesi berbasis cookie HttpOnly bertanda tangan HMAC.
// Tidak ada token yang bisa dibaca JavaScript.
type Manager struct {
	db         *sql.DB
	secret     []byte
	ttl        time.Duration
	cookieName string
	secure     bool
	loc        *time.Location
}

func New(db *sql.DB, cfg config.Config) *Manager {
	return &Manager{
		db:         db,
		secret:     cfg.SessionSecret,
		ttl:        cfg.SessionTTL,
		cookieName: cfg.CookieName,
		secure:     cfg.CookieSecure,
		loc:        cfg.Location(),
	}
}

func (m *Manager) DB() *sql.DB { return m.db }

func (m *Manager) sign(payload string) string {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (m *Manager) issue(userID int64) string {
	expires := time.Now().Add(m.ttl).Unix()
	payload := fmt.Sprintf("v1|%d|%d", userID, expires)
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + m.sign(payload)
}

func (m *Manager) parse(token string) (int64, error) {
	if token == "" {
		return 0, ErrNoSession
	}
	encoded, signature, ok := strings.Cut(token, ".")
	if !ok {
		return 0, ErrBadSignature
	}
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return 0, ErrBadSignature
	}
	payload := string(raw)
	if !hmac.Equal([]byte(signature), []byte(m.sign(payload))) {
		return 0, ErrBadSignature
	}
	parts := strings.Split(payload, "|")
	if len(parts) != 3 || parts[0] != "v1" {
		return 0, ErrBadSignature
	}
	userID, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, ErrBadSignature
	}
	expires, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return 0, ErrBadSignature
	}
	if time.Now().Unix() > expires {
		return 0, ErrSessionExpiry
	}
	return userID, nil
}

func (m *Manager) setCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     m.cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   m.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(m.ttl.Seconds()),
		Expires:  time.Now().Add(m.ttl),
	})
}

func (m *Manager) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     m.cookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   m.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

// Require memvalidasi sesi lalu menaruh Principal di context.
// Matriks izin dimuat satu kali per request.
func (m *Manager) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(m.cookieName)
		if err != nil {
			m.reject(w, r, http.StatusUnauthorized, "unauthenticated", "Sesi tidak ditemukan. Silakan masuk.")
			return
		}
		userID, err := m.parse(cookie.Value)
		if err != nil {
			m.reject(w, r, http.StatusUnauthorized, "unauthenticated", "Sesi sudah tidak berlaku. Silakan masuk kembali.")
			return
		}
		principal, err := Load(r.Context(), m.db, userID)
		if err != nil {
			m.reject(w, r, http.StatusUnauthorized, "unauthenticated", "Sesi tidak valid.")
			return
		}
		if !principal.User.IsActive {
			m.reject(w, r, http.StatusForbidden, "account_inactive", "Akun Anda dinonaktifkan.")
			return
		}
		next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), principal)))
	})
}

func (m *Manager) reject(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	m.clearCookie(w)
	httpx.Error(w, status, code, message)
}

// RequireEngine menolak request yang masuk ke engine di luar akses user.
func (m *Manager) RequireEngine(target engine.Engine) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal := PrincipalFrom(r.Context())
			if principal == nil {
				httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Sesi tidak ditemukan.")
				return
			}
			if !principal.HasEngine(target) {
				httpx.Error(w, http.StatusForbidden, "engine_forbidden",
					"Anda tidak memiliki akses ke ruang kerja ini.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
