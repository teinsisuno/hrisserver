// Command migrate membuat database PostgreSQL (bila belum ada) lalu
// menjalankan file .sql di scripts/db secara berurutan. Setiap file dicatat
// di schema_migrations sehingga aman dijalankan berulang.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/hris-majalengka/api/internal/config"
	"github.com/hris-majalengka/api/internal/migrate"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("konfigurasi: %v", err)
	}

	dir := flag.String("dir", cfg.MigrationsDir, "folder berisi file .sql")
	flag.Parse()

	ctx := context.Background()
	if err := migrate.EnsureDatabase(ctx, cfg.DSN); err != nil {
		log.Fatalf("database: %v", err)
	}

	res, err := migrate.Run(ctx, cfg.DSN, *dir)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nselesai: %d migrasi baru, %d dilewati\n", res.Applied, res.Skipped)
}
