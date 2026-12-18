// Package config memuat konfigurasi dari .env dan environment.
package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env      string
	Port     string
	Timezone string
	BranchID string

	DSN             string
	MySQLSourceDSN  string

	MigrationsDir string

	SessionSecret []byte
	SessionTTL    time.Duration
	CookieName    string
	CookieSecure  bool

	AllowedOrigins []string
	WebDir         string
	StorageDir     string
}

func Load() (Config, error) {
	loadDotEnv(".env")

	cfg := Config{
		Env:           env("APP_ENV", "local"),
		Port:          env("APP_PORT", "8070"),
		Timezone:      env("APP_TIMEZONE", "Asia/Jakarta"),
		BranchID:      env("BRANCH_ID", ""),
		DSN:            env("DATABASE_DSN", ""),
		MySQLSourceDSN: env("MYSQL_SOURCE_DSN", ""),
		MigrationsDir: env("MIGRATIONS_DIR", "../scripts/db"),
		CookieName:    env("SESSION_COOKIE", "hris_session"),
		CookieSecure:  env("SESSION_SECURE", "false") == "true",
		WebDir:        env("WEB_DIR", "../web/dist"),
		StorageDir:    env("STORAGE_DIR", "../storage"),
	}

	secret := env("SESSION_SECRET", "")
	if len(secret) < 16 {
		return Config{}, fmt.Errorf("SESSION_SECRET wajib diisi minimal 16 karakter")
	}
	cfg.SessionSecret = []byte(secret)

	hours, err := strconv.Atoi(env("SESSION_TTL_HOURS", "12"))
	if err != nil || hours <= 0 {
		hours = 12
	}
	cfg.SessionTTL = time.Duration(hours) * time.Hour

	for _, origin := range strings.Split(env("ALLOWED_ORIGINS", ""), ",") {
		if trimmed := strings.TrimSpace(origin); trimmed != "" {
			cfg.AllowedOrigins = append(cfg.AllowedOrigins, trimmed)
		}
	}

	if cfg.DSN == "" {
		return Config{}, fmt.Errorf("DATABASE_DSN wajib diisi (URL PostgreSQL, mis. postgres://user:pass@127.0.0.1:5432/hris?sslmode=disable)")
	}
	if cfg.BranchID == "" {
		return Config{}, fmt.Errorf("BRANCH_ID wajib diisi")
	}
	return cfg, nil
}

// Location mengembalikan zona waktu aplikasi; jatuh ke lokal bila tidak valid.
func (c Config) Location() *time.Location {
	loc, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return time.Local
	}
	return loc
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// loadDotEnv membaca .env sederhana (KEY=VALUE) tanpa menimpa environment
// yang sudah diisi dari luar.
func loadDotEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}
}

// Reload memuat ulang .env relatif terhadap direktori kerja saat ini.
func Reload() (Config, error) {
	return Load()
}

// Abs memudahkan pemanggil mendapatkan path absolut relatif terhadap cwd.
func Abs(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	wd, err := os.Getwd()
	if err != nil {
		return path
	}
	return filepath.Join(wd, path)
}
