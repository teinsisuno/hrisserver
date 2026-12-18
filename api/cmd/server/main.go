// Command server adalah alias kompatibel untuk `hris server` (mode server
// headless dengan PostgreSQL tertanam). Binary utama ada di cmd/hris.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/hris-majalengka/api/internal/app"
	"github.com/hris-majalengka/api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("konfigurasi: %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, app.ModeServer, cfg, app.DefaultDeps()); err != nil {
		log.Fatal(err)
	}
}
