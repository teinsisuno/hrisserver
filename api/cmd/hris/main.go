// Command hris adalah binary utama HRIS dengan tiga subperintah:
//
//	hris server   layanan headless: HTTP di LAN, PostgreSQL tertanam, tanpa jendela
//	hris client   aplikasi desktop: HTTP 127.0.0.1 + jendela WebView, PG tertanam
//	hris migrate  jalankan migrasi database saja
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/hris-majalengka/api/internal/app"
	"github.com/hris-majalengka/api/internal/config"
	"github.com/hris-majalengka/api/internal/instancelock"
	"github.com/hris-majalengka/api/internal/migrate"
	"github.com/hris-majalengka/api/internal/pgrt"
)

func usage() {
	fmt.Fprintln(os.Stderr, "pemakaian: hris <server|client|migrate>")
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("hris: ")

	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	switch cmd {
	case "server", "client", "migrate":
	default:
		usage()
		os.Exit(2)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("konfigurasi: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch cmd {
	case "server", "client":
		mode := app.Mode(cmd)
		if err := app.Run(ctx, mode, cfg, app.DefaultDeps()); err != nil {
			log.Fatal(err)
		}
	case "migrate":
		if err := runMigrate(ctx, cfg); err != nil {
			log.Fatal(err)
		}
	}
}

func runMigrate(ctx context.Context, cfg config.Config) error {
	dsn := cfg.DSN
	var rt *pgrt.Runtime
	if cfg.PGEmbedded {
		if url, ok := instancelock.Check(filepath.Join(cfg.DataDir, "client.lock")); ok {
			return fmt.Errorf("instance klien sedang berjalan di %s; hentikan dulu sebelum migrate", url)
		}
		started, err := pgrt.Start(ctx, pgrt.Config{
			DataDir:     cfg.DataDir,
			BinariesDir: cfg.PGBinariesDir,
			Port:        cfg.PGPort,
			User:        cfg.PGUser,
			Password:    cfg.PGPassword,
			Database:    cfg.PGDatabase,
			Timezone:    cfg.Timezone,
		})
		if err != nil {
			return err
		}
		rt = started
		defer rt.Stop()
		dsn = rt.DSN()
	} else if err := migrate.EnsureDatabase(ctx, dsn); err != nil {
		return err
	}
	res, err := migrate.Run(ctx, dsn, cfg.MigrationsDir)
	if err != nil {
		return err
	}
	fmt.Printf("\nselesai: %d migrasi baru, %d dilewati\n", res.Applied, res.Skipped)
	return nil
}
