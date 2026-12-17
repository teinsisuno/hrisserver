// Command migrate membuat database (bila belum ada) lalu menjalankan file
// .sql di scripts/db secara berurutan. Setiap file dicatat di schema_migrations
// sehingga aman dijalankan berulang.
//
// Direktif opsional di baris awal file:
//
//	-- require-database: hris_go
//
// File dengan direktif itu dilewati bila database yang disebut tidak ada
// (mis. impor data aplikasi lama di mesin baru).
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/hris-majalengka/api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("konfigurasi: %v", err)
	}

	dir := flag.String("dir", cfg.MigrationsDir, "folder berisi file .sql")
	flag.Parse()

	parsed, err := mysql.ParseDSN(cfg.DSN)
	if err != nil {
		log.Fatalf("DSN tidak valid: %v", err)
	}
	databaseName := parsed.DBName
	if databaseName == "" {
		log.Fatal("DSN harus menyebut nama database, mis. /hris")
	}

	ctx := context.Background()
	ensureDatabase(ctx, *parsed, databaseName)

	runConfig := *parsed
	runConfig.MultiStatements = true
	conn, err := sql.Open("mysql", runConfig.FormatDSN())
	if err != nil {
		log.Fatalf("buka database: %v", err)
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version VARCHAR(190) NOT NULL PRIMARY KEY,
		applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		log.Fatalf("schema_migrations: %v", err)
	}

	files, err := filepath.Glob(filepath.Join(*dir, "*.sql"))
	if err != nil || len(files) == 0 {
		log.Fatalf("tidak ada file .sql di %s", *dir)
	}
	sort.Strings(files)

	applied, skipped := 0, 0
	for _, file := range files {
		version := filepath.Base(file)
		var exists int
		if err := conn.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, version).Scan(&exists); err != nil {
			log.Fatalf("cek migrasi: %v", err)
		}
		if exists > 0 {
			continue
		}

		body, err := os.ReadFile(file)
		if err != nil {
			log.Fatalf("%s: %v", version, err)
		}

		if required := requiredDatabase(string(body)); required != "" {
			if !databaseExists(ctx, conn, required) {
				log.Printf("lewati %s (database %q tidak ada)", version, required)
				skipped++
				continue
			}
		}

		start := time.Now()
		if _, err := conn.ExecContext(ctx, string(body)); err != nil {
			log.Fatalf("%s gagal: %v", version, err)
		}
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO schema_migrations (version) VALUES (?)`, version); err != nil {
			log.Fatalf("%s: catat migrasi: %v", version, err)
		}
		log.Printf("terpasang %s (%s)", version, time.Since(start).Round(time.Millisecond))
		applied++
	}

	fmt.Printf("\nselesai: %d migrasi baru, %d dilewati, database %q\n", applied, skipped, databaseName)
}

func ensureDatabase(ctx context.Context, parsed mysql.Config, name string) {
	serverConfig := parsed
	serverConfig.DBName = ""
	conn, err := sql.Open("mysql", serverConfig.FormatDSN())
	if err != nil {
		log.Fatalf("buka server mysql: %v", err)
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx,
		"CREATE DATABASE IF NOT EXISTS `"+name+"` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		log.Fatalf("buat database %s: %v", name, err)
	}
}

func databaseExists(ctx context.Context, conn *sql.DB, name string) bool {
	var total int
	err := conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.schemata WHERE schema_name = ?`, name).Scan(&total)
	return err == nil && total > 0
}

func requiredDatabase(body string) string {
	for _, line := range strings.Split(body, "\n")[:min(5, len(strings.Split(body, "\n")))] {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "-- require-database:") {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, "-- require-database:"))
		}
	}
	return ""
}
