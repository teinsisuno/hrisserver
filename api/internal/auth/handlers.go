package auth

import (
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"github.com/hris-majalengka/api/internal/engine"
	"github.com/hris-majalengka/api/internal/httpx"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login memverifikasi email + password lalu memasang cookie sesi.
func (m *Manager) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		httpx.FieldError(w, map[string]string{"email": "Email atau password tidak valid."})
		return
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	fields := map[string]string{}
	if req.Email == "" {
		fields["email"] = "Email wajib diisi."
	}
	if req.Password == "" {
		fields["password"] = "Kata sandi wajib diisi."
	}
	if len(fields) > 0 {
		httpx.FieldError(w, fields)
		return
	}

	var (
		userID   int64
		hash     string
		isActive bool
	)
	err := m.db.QueryRowContext(r.Context(),
		`SELECT id, password_hash, is_active FROM users WHERE email = $1 AND deleted_at IS NULL`,
		req.Email).Scan(&userID, &hash, &isActive)
	if err == sql.ErrNoRows || (err == nil && !CheckPassword(hash, req.Password)) {
		httpx.Error(w, http.StatusUnauthorized, "invalid_credentials", "Email atau kata sandi salah.")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Gagal memeriksa akun.")
		return
	}
	if !isActive {
		httpx.Error(w, http.StatusForbidden, "account_inactive", "Akun Anda dinonaktifkan. Hubungi administrator.")
		return
	}

	principal, err := Load(r.Context(), m.db, userID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", "Gagal memuat hak akses.")
		return
	}
	if !principal.HasEngine(engine.Core) && !principal.HasEngine(engine.Supervisor) {
		httpx.Error(w, http.StatusForbidden, "no_engine_access",
			"Akun ini belum diberi akses ke ruang kerja mana pun.")
		return
	}

	if _, err := m.db.ExecContext(r.Context(),
		`UPDATE users SET last_login_at = NOW(), last_login_ip = $1 WHERE id = $2`,
		ClientIP(r), userID); err != nil {
		// Kegagalan mencatat jejak login tidak boleh menggagalkan login.
	}

	m.setCookie(w, m.issue(userID))
	httpx.Data(w, principal.DTO())
}

// Logout menghapus cookie sesi.
func (m *Manager) Logout(w http.ResponseWriter, r *http.Request) {
	m.clearCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// Me mengembalikan identitas, akses engine, dan matriks izin pengguna.
func (m *Manager) Me(w http.ResponseWriter, r *http.Request) {
	principal := PrincipalFrom(r.Context())
	if principal == nil {
		httpx.Error(w, http.StatusUnauthorized, "unauthenticated", "Sesi tidak ditemukan.")
		return
	}
	httpx.Data(w, principal.DTO())
}

// CheckPassword memverifikasi hash bcrypt Laravel ($2y$ → $2a$).
func CheckPassword(hash, password string) bool {
	if strings.HasPrefix(hash, "$2y$") {
		hash = "$2a$" + hash[4:]
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// HashPassword membuat hash bcrypt dengan format Laravel.
func HashPassword(password string) (string, error) {
	sum, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(sum), nil
}

// ClientIP membaca IP klien dari header proxy bila ada.
func ClientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		if first, _, ok := strings.Cut(forwarded, ","); ok {
			return strings.TrimSpace(first)
		}
		return strings.TrimSpace(forwarded)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
