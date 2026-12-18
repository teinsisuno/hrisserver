// Package app memegang siklus hidup bersama kedua mode aplikasi: server
// (headless, HTTP LAN, melayani web) dan client (HTTP 127.0.0.1 + jendela
// WebView desktop). PostgreSQL tertanam dinyalakan otomatis, migrasi dijalankan
// sebelum HTTP melayani permintaan, dan semua sumber daya dimatikan bersih.
package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/config"
	"github.com/hris-majalengka/api/internal/db"
	"github.com/hris-majalengka/api/internal/desktop"
	"github.com/hris-majalengka/api/internal/instancelock"
	"github.com/hris-majalengka/api/internal/migrate"
	"github.com/hris-majalengka/api/internal/pgrt"
	"github.com/hris-majalengka/api/internal/router"
)

type Mode string

const (
	ModeServer Mode = "server"
	ModeClient Mode = "client"
)

type DBHandle interface {
	DSN() string
	Stop() error
}

type Deps struct {
	StartDB     func(ctx context.Context, mode Mode, cfg config.Config) (DBHandle, error)
	OpenWindow  func(ctx context.Context, url string) error
	OpenBrowser func(url string) error
}

type pgHandle struct{ rt *pgrt.Runtime }

func (h pgHandle) DSN() string { return h.rt.DSN() }
func (h pgHandle) Stop() error { return h.rt.Stop() }

type staticHandle struct{ dsn string }

func (h staticHandle) DSN() string { return h.dsn }
func (h staticHandle) Stop() error { return nil }

// DefaultDeps memakai PostgreSQL tertanam dan jendela WebView OS.
func DefaultDeps() Deps {
	return Deps{
		StartDB:     defaultStartDB,
		OpenWindow:  desktop.Open,
		OpenBrowser: desktop.OpenBrowser,
	}
}

func defaultStartDB(ctx context.Context, mode Mode, cfg config.Config) (DBHandle, error) {
	if mode == ModeClient && !cfg.PGEmbedded {
		return nil, errors.New("mode klien selalu memakai PostgreSQL tertanam (PG_EMBEDDED harus true)")
	}
	if mode == ModeServer && !cfg.PGEmbedded {
		if cfg.DSN == "" {
			return nil, errors.New("DATABASE_DSN wajib diisi bila PG_EMBEDDED=false")
		}
		return staticHandle{dsn: cfg.DSN}, nil
	}
	rt, err := pgrt.Start(ctx, pgrt.Config{
		DataDir:     cfg.DataDir,
		BinariesDir: cfg.PGBinariesDir,
		Port:        cfg.PGPort,
		User:        cfg.PGUser,
		Password:    cfg.PGPassword,
		Database:    cfg.PGDatabase,
		Timezone:    cfg.Timezone,
	})
	if err != nil {
		return nil, err
	}
	return pgHandle{rt: rt}, nil
}

// Run menjalankan aplikasi sesuai mode sampai ctx dibatalkan (server) atau
// jendela WebView ditutup (client).
func Run(ctx context.Context, mode Mode, cfg config.Config, deps Deps) error {
	if mode != ModeServer && mode != ModeClient {
		return fmt.Errorf("mode tidak dikenal: %q", mode)
	}
	defaults := DefaultDeps()
	if deps.StartDB == nil {
		deps.StartDB = defaults.StartDB
	}
	if deps.OpenWindow == nil {
		deps.OpenWindow = defaults.OpenWindow
	}
	if deps.OpenBrowser == nil {
		deps.OpenBrowser = defaults.OpenBrowser
	}
	if err := os.MkdirAll(filepath.Join(cfg.DataDir, "logs"), 0o755); err != nil {
		return fmt.Errorf("siapkan folder data: %w", err)
	}

	lockPath := filepath.Join(cfg.DataDir, "client.lock")
	if mode == ModeClient {
		if runningURL, ok := instancelock.Check(lockPath); ok {
			return openExistingWindow(ctx, deps, runningURL)
		}
	}

	ln, err := net.Listen("tcp", cfg.ListenAddress(string(mode)))
	if err != nil {
		return fmt.Errorf("listen %s: %w", cfg.ListenAddress(string(mode)), err)
	}

	var lock *instancelock.Lock
	baseURL := ""
	if mode == ModeClient {
		host, port, splitErr := net.SplitHostPort(ln.Addr().String())
		if splitErr != nil {
			_ = ln.Close()
			return fmt.Errorf("alamat listener: %w", splitErr)
		}
		if host == "" || host == "0.0.0.0" || host == "::" {
			host = "127.0.0.1"
		}
		baseURL = "http://" + net.JoinHostPort(host, port)
		lock, err = instancelock.Acquire(lockPath, baseURL)
		if err != nil {
			_ = ln.Close()
			var running *instancelock.AlreadyRunningError
			if errors.As(err, &running) {
				return openExistingWindow(ctx, deps, running.URL)
			}
			return err
		}
	}

	cleanup := func() {
		if lock != nil {
			_ = lock.Release()
			lock = nil
		}
		_ = ln.Close()
	}

	handle, err := deps.StartDB(ctx, mode, cfg)
	if err != nil {
		cleanup()
		return fmt.Errorf("database: %w", err)
	}
	stopDB := func() {
		if handle != nil {
			if err := handle.Stop(); err != nil {
				log.Printf("app: hentikan database: %v", err)
			}
			handle = nil
		}
	}

	conn, err := db.Open(handle.DSN())
	if err != nil {
		stopDB()
		cleanup()
		return fmt.Errorf("database: %w", err)
	}
	if _, err := migrate.Run(ctx, handle.DSN(), cfg.MigrationsDir); err != nil {
		_ = conn.Close()
		stopDB()
		cleanup()
		return fmt.Errorf("migrasi: %w", err)
	}
	code, err := db.BranchID(ctx, conn)
	if err != nil {
		_ = conn.Close()
		stopDB()
		cleanup()
		return fmt.Errorf("identitas cabang: %w", err)
	}
	if code != cfg.BranchID {
		_ = conn.Close()
		stopDB()
		cleanup()
		return fmt.Errorf("BRANCH_ID=%q tidak cocok dengan branch.code=%q", cfg.BranchID, code)
	}
	if cfg.StorageDir != "" {
		if err := os.MkdirAll(cfg.StorageDir, 0o755); err != nil {
			_ = conn.Close()
			stopDB()
			cleanup()
			return fmt.Errorf("folder storage %q tidak dapat dibuat: %w", cfg.StorageDir, err)
		}
	}

	server := &http.Server{
		Addr:              ln.Addr().String(),
		Handler:           router.New(cfg, conn, auth.New(conn, cfg)),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       90 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() {
		err := server.Serve(ln)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		serveErr <- err
	}()

	shutdown := func() {
		shCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shCtx); err != nil {
			log.Printf("app: shutdown http: %v", err)
		}
		_ = conn.Close()
		stopDB()
		cleanup()
	}

	if mode == ModeClient {
		log.Printf("hris client: %s (data=%s)", baseURL, cfg.DataDir)
		winErr := deps.OpenWindow(ctx, baseURL)
		if winErr == nil {
			shutdown()
			return nil
		}
		// WebView gagal (mis. runtime belum ada): tetap layani dan tawarkan browser.
		log.Printf("app: jendela WebView gagal (%v); membuka %s di browser default", winErr, baseURL)
		if bErr := deps.OpenBrowser(baseURL); bErr != nil {
			log.Printf("app: browser default juga gagal (%v); buka %s secara manual; tekan Ctrl+C untuk berhenti", bErr, baseURL)
		}
		<-ctx.Done()
		shutdown()
		return nil
	}

	log.Printf("hris server: http://%s (data=%s)", ln.Addr().String(), cfg.DataDir)
	select {
	case <-ctx.Done():
		shutdown()
		return nil
	case err := <-serveErr:
		shutdown()
		if err != nil {
			return fmt.Errorf("http server: %w", err)
		}
		return nil
	}
}

func openExistingWindow(ctx context.Context, deps Deps, url string) error {
	if err := deps.OpenWindow(ctx, url); err == nil {
		return nil
	}
	if err := deps.OpenBrowser(url); err == nil {
		return nil
	}
	return fmt.Errorf("jendela WebView dan browser default gagal dibuka; buka %s secara manual", url)
}
