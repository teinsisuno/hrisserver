// Package config memuat konfigurasi dari .env dan environment.
package config

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env      string
	Port     string
	Timezone string
	BranchID string

	DSN            string
	MySQLSourceDSN string

	MigrationsDir string

	SessionSecret []byte
	SessionTTL    time.Duration
	CookieName    string
	CookieSecure  bool

	AllowedOrigins []string
	WebDir         string
	StorageDir     string

	DataDir       string
	PGEmbedded    bool
	PGPort        int
	PGBinariesDir string
	PGUser        string
	PGPassword    string
	PGDatabase    string
	HTTPAddr      string
}

func Load() (Config, error) {
	loadDotEnv(".env")

	dataDir := DefaultDataDir()
	storageDir := os.Getenv("STORAGE_DIR")
	if storageDir == "" {
		storageDir = filepath.Join(dataDir, "storage")
	}

	embedded := true
	if raw := strings.TrimSpace(os.Getenv("PG_EMBEDDED")); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("PG_EMBEDDED harus true/false: %q", raw)
		}
		embedded = parsed
	}
	pgPort := 0
	if raw := strings.TrimSpace(os.Getenv("PG_PORT")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 || parsed > 65535 {
			return Config{}, fmt.Errorf("PG_PORT harus 0–65535: %q", raw)
		}
		pgPort = parsed
	}

	binariesDir := strings.TrimSpace(os.Getenv("PG_BINARIES_DIR"))
	if binariesDir == "" {
		binariesDir = bundledPGBinariesDir(dataDir)
	}

	cfg := Config{
		Env:            env("APP_ENV", "local"),
		Port:           env("APP_PORT", "8070"),
		Timezone:       env("APP_TIMEZONE", "Asia/Jakarta"),
		BranchID:       env("BRANCH_ID", ""),
		DSN:            env("DATABASE_DSN", ""),
		MySQLSourceDSN: env("MYSQL_SOURCE_DSN", ""),
		MigrationsDir:  env("MIGRATIONS_DIR", "../scripts/db"),
		CookieName:     env("SESSION_COOKIE", "hris_session"),
		CookieSecure:   env("SESSION_SECURE", "false") == "true",
		WebDir:         env("WEB_DIR", "../web/dist"),
		StorageDir:     storageDir,
		DataDir:        dataDir,
		PGEmbedded:     embedded,
		PGPort:         pgPort,
		PGBinariesDir:  binariesDir,
		PGUser:         env("PG_USER", "hris"),
		PGPassword:     env("PG_PASSWORD", "hris_embedded"),
		PGDatabase:     env("PG_DATABASE", "hris"),
		HTTPAddr:       strings.TrimSpace(os.Getenv("HTTP_ADDR")),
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

	if !cfg.PGEmbedded && cfg.DSN == "" {
		return Config{}, fmt.Errorf("DATABASE_DSN wajib diisi bila PG_EMBEDDED=false (URL PostgreSQL, mis. postgres://user:pass@127.0.0.1:5432/hris?sslmode=disable)")
	}
	if cfg.BranchID == "" {
		return Config{}, fmt.Errorf("BRANCH_ID wajib diisi")
	}
	return cfg, nil
}

// DefaultDataDir mengembalikan folder data per komputer. DATA_DIR menang;
// selain itu Windows memakai %ProgramData%\HRIS dan Linux /var/lib/hris.
func DefaultDataDir() string {
	if custom := strings.TrimSpace(os.Getenv("DATA_DIR")); custom != "" {
		return custom
	}
	switch runtime.GOOS {
	case "windows":
		if programData := strings.TrimSpace(os.Getenv("ProgramData")); programData != "" {
			return filepath.Join(programData, "HRIS")
		}
		return filepath.Join(".", "data")
	case "linux":
		return "/var/lib/hris"
	default:
		return filepath.Join(".", "data")
	}
}

// bundledPGBinariesDir mencari runtime PostgreSQL yang ikut dalam bundel:
// folder `pgsql` di samping binary aplikasi (mis. bundle/api/pgsql) atau di
// dalam DATA_DIR (pgsql yang dipasang installer terpisah). Kosong berarti
// aplikasi memakai cache/unduhan otomatis seperti sebelumnya.
func bundledPGBinariesDir(dataDir string) string {
	var candidates []string
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		if resolved, err := filepath.EvalSymlinks(exeDir); err == nil {
			exeDir = resolved
		}
		candidates = append(candidates, filepath.Join(exeDir, "pgsql"))
	}
	if dataDir != "" {
		candidates = append(candidates, filepath.Join(dataDir, "pgsql"))
	}
	for _, dir := range candidates {
		if IsPGRuntimeDir(dir) {
			return dir
		}
	}
	return ""
}

// IsPGRuntimeDir melaporkan apakah dir berisi runtime PostgreSQL hasil
// ekstraksi yang siap dipakai (bin/postgres dan bin/pg_ctl).
func IsPGRuntimeDir(dir string) bool {
	if dir == "" {
		return false
	}
	has := func(names ...string) bool {
		for _, name := range names {
			if info, err := os.Stat(filepath.Join(dir, "bin", name)); err == nil && !info.IsDir() {
				return true
			}
		}
		return false
	}
	return has("postgres", "postgres.exe") && has("pg_ctl", "pg_ctl.exe")
}

// ListenAddress menentukan alamat dengar HTTP sesuai mode. HTTP_ADDR (bila
// diisi) menang; server terbuka ke LAN, klien hanya loopback.
func (c Config) ListenAddress(mode string) string {
	if mode == "client" {
		if c.HTTPAddr != "" {
			if host, port, err := net.SplitHostPort(c.HTTPAddr); err == nil {
				if host == "127.0.0.1" || host == "localhost" || host == "::1" {
					return c.HTTPAddr
				}
				if host == "" && port != "" {
					return "127.0.0.1:" + port
				}
				if port != "" {
					// HTTP_ADDR non-loopback tidak diizinkan untuk klien.
					return "127.0.0.1:" + port
				}
			}
		}
		return "127.0.0.1:" + c.Port
	}
	if c.HTTPAddr != "" {
		return c.HTTPAddr
	}
	return "0.0.0.0:" + c.Port
}

func (c Config) PgDataDir() string {
	return filepath.Join(c.DataDir, "pgdata")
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
