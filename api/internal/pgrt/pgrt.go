// Package pgrt menjalankan PostgreSQL tertanam (binary resmi PostgreSQL
// sebagai proses anak) yang hanya mendengarkan 127.0.0.1. Data, cache binary,
// dan runtime berada di bawah satu folder data aplikasi.
package pgrt

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"

	"github.com/hris-majalengka/api/internal/procutil"
)

type Config struct {
	DataDir     string
	BinariesDir string
	Port        int
	User        string
	Password    string
	Database    string
	Timezone    string
	Logger      io.Writer
}

type Runtime struct {
	db      *embeddedpostgres.EmbeddedPostgres
	dsn     string
	port    int
	logFile *os.File
	mu      sync.Mutex
	stopped bool
}

// Start menyalakan PostgreSQL tertanam. Data dir diinisialisasi otomatis oleh
// embedded-postgres bila belum ada; bila sudah ada, data dipakai ulang.
func Start(ctx context.Context, cfg Config) (*Runtime, error) {
	if cfg.DataDir == "" {
		return nil, fmt.Errorf("pgrt: DataDir wajib diisi")
	}
	if cfg.User == "" {
		cfg.User = "hris"
	}
	if cfg.Password == "" {
		cfg.Password = "hris_embedded"
	}
	if cfg.Database == "" {
		cfg.Database = "hris"
	}
	if cfg.Timezone == "" {
		cfg.Timezone = "Asia/Jakarta"
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	binariesDir := cfg.BinariesDir
	if binariesDir != "" {
		prepared, err := prepareBinariesDir(binariesDir)
		if err != nil {
			return nil, err
		}
		binariesDir = prepared
	}

	for _, dir := range []string{
		cfg.DataDir,
		filepath.Join(cfg.DataDir, "logs"),
		filepath.Join(cfg.DataDir, "pgcache"),
		filepath.Join(cfg.DataDir, "pgruntime"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("pgrt: siapkan folder %s: %w", dir, err)
		}
	}

	if pid, err := postmasterPID(cfg.DataDir); err != nil {
		return nil, err
	} else if pid > 0 {
		if procutil.Alive(pid) {
			return nil, fmt.Errorf("pgrt: PostgreSQL tertanam masih berjalan (postmaster.pid PID %d, data=%s); hentikan proses itu dulu", pid, cfg.DataDir)
		}
		if err := os.Remove(filepath.Join(cfg.DataDir, "pgdata", "postmaster.pid")); err != nil && !os.IsNotExist(err) {
			return nil, fmt.Errorf("pgrt: hapus postmaster.pid basi: %w", err)
		}
	}

	port := cfg.Port
	if port == 0 {
		free, err := FreePort()
		if err != nil {
			return nil, err
		}
		port = free
	}
	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("pgrt: port tidak valid: %d", port)
	}

	logger := cfg.Logger
	var logFile *os.File
	if logger == nil {
		f, err := os.OpenFile(filepath.Join(cfg.DataDir, "logs", "postgres.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return nil, fmt.Errorf("pgrt: buka log: %w", err)
		}
		logFile = f
		logger = f
	}

	ensureChildDiesWithProcess(logger)

	pgCfg := embeddedpostgres.DefaultConfig().
		Version(embeddedpostgres.V17).
		Port(uint32(port)).
		Database(cfg.Database).
		Username(cfg.User).
		Password(cfg.Password).
		DataPath(filepath.Join(cfg.DataDir, "pgdata")).
		CachePath(filepath.Join(cfg.DataDir, "pgcache")).
		RuntimePath(filepath.Join(cfg.DataDir, "pgruntime")).
		Encoding("UTF8").
		Locale("C").
		StartTimeout(90 * time.Second).
		StartParameters(StartParameters(cfg.Timezone)).
		Logger(logger)
	if binariesDir != "" {
		pgCfg = pgCfg.BinariesPath(binariesDir)
	}

	db := embeddedpostgres.NewDatabase(pgCfg)
	if err := db.Start(); err != nil {
		if logFile != nil {
			_ = logFile.Close()
		}
		return nil, fmt.Errorf("pgrt: nyalakan PostgreSQL tertanam (data=%s port=%d): %w", cfg.DataDir, port, err)
	}
	if err := ctx.Err(); err != nil {
		_ = db.Stop()
		if logFile != nil {
			_ = logFile.Close()
		}
		return nil, err
	}

	return &Runtime{
		db:      db,
		port:    port,
		dsn:     BuildDSN(port, cfg.User, cfg.Password, cfg.Database, cfg.Timezone),
		logFile: logFile,
	}, nil
}

func (r *Runtime) DSN() string { return r.dsn }

func (r *Runtime) Port() int { return r.port }

// Stop menghentikan PostgreSQL dengan bersih. Aman dipanggil berulang.
func (r *Runtime) Stop() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stopped {
		return nil
	}
	r.stopped = true
	var err error
	if r.db != nil {
		err = r.db.Stop()
	}
	if r.logFile != nil {
		_ = r.logFile.Close()
		r.logFile = nil
	}
	return err
}

// FreePort memilih port TCP bebas di 127.0.0.1.
func FreePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("pgrt: cari port bebas: %w", err)
	}
	defer ln.Close()
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		return 0, fmt.Errorf("pgrt: alamat tidak dikenal: %v", ln.Addr())
	}
	return addr.Port, nil
}

// BuildDSN menyusun DSN PostgreSQL yang selalu menunjuk 127.0.0.1.
func BuildDSN(port int, user, password, database, timezone string) string {
	if timezone == "" {
		timezone = "Asia/Jakarta"
	}
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, password),
		Host:   fmt.Sprintf("127.0.0.1:%d", port),
		Path:   "/" + database,
	}
	q := u.Query()
	q.Set("sslmode", "disable")
	q.Set("TimeZone", timezone)
	u.RawQuery = q.Encode()
	return u.String()
}

// StartParameters membatasi PostgreSQL hanya ke loopback dan menyetel zona
// waktu sesi agar fungsi tanggal/waktu konsisten dengan aplikasi.
func StartParameters(timezone string) map[string]string {
	if timezone == "" {
		timezone = "Asia/Jakarta"
	}
	return map[string]string{
		"listen_addresses": "127.0.0.1",
		"timezone":         timezone,
	}
}
