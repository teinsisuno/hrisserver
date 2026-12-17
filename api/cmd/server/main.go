// Command server menjalankan API HRIS (dua engine dalam satu proses).
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/config"
	"github.com/hris-majalengka/api/internal/db"
	"github.com/hris-majalengka/api/internal/router"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("konfigurasi: %v", err)
	}

	conn, err := db.Open(cfg.DSN)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer conn.Close()

	// Identitas cabang: .env harus cocok dengan baris tunggal di tabel branch.
	code, err := db.BranchID(context.Background(), conn)
	if err != nil {
		log.Fatalf("branch: tabel belum siap — jalankan `go run ./cmd/migrate` dulu (%v)", err)
	}
	if code != cfg.BranchID {
		log.Fatalf("BRANCH_ID=%q tidak cocok dengan branch.code=%q", cfg.BranchID, code)
	}

	// Folder penyimpanan berkas publik (logo cabang, lampiran) harus ada sejak
	// awal supaya halaman yang mengunggah berkas tidak gagal karena folder.
	if err := os.MkdirAll(cfg.StorageDir, 0o755); err != nil {
		log.Printf("storage: folder %q tidak dapat dibuat: %v", cfg.StorageDir, err)
	}

	manager := auth.New(conn, cfg)
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router.New(cfg, conn, manager),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	go func() {
		log.Printf("api: http://127.0.0.1:%s (env=%s branch=%s)", cfg.Port, cfg.Env, cfg.BranchID)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("api: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("api: shutdown: %v", err)
	}
	log.Println("api: berhenti")
}
