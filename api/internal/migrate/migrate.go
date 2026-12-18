// Package migrate menjalankan file .sql di folder migrasi secara berurutan
// pada PostgreSQL. Setiap file dicatat di schema_migrations sehingga aman
// dijalankan berulang.
package migrate

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Result struct {
	Applied int
	Skipped int
}

// Run menjalankan semua file *.sql yang belum tercatat di schema_migrations.
// Satu file dijalankan dalam satu transaksi dengan simple-protocol agar banyak
// statement dalam satu file dapat dieksekusi sekaligus.
func Run(ctx context.Context, dsn, dir string) (Result, error) {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return Result{}, fmt.Errorf("DSN tidak valid: %w", err)
	}
	cfg.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	if cfg.RuntimeParams == nil {
		cfg.RuntimeParams = map[string]string{}
	}
	cfg.RuntimeParams["client_encoding"] = "UTF8"

	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return Result{}, fmt.Errorf("buka database: %w", err)
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    VARCHAR(190) PRIMARY KEY,
		applied_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
	)`); err != nil {
		return Result{}, fmt.Errorf("schema_migrations: %w", err)
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil || len(files) == 0 {
		return Result{}, fmt.Errorf("tidak ada file .sql di %s", dir)
	}
	sort.Strings(files)

	var res Result
	for _, file := range files {
		version := filepath.Base(file)
		var exists bool
		if err := conn.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`, version).Scan(&exists); err != nil {
			return res, fmt.Errorf("cek migrasi %s: %w", version, err)
		}
		if exists {
			res.Skipped++
			continue
		}

		body, err := os.ReadFile(file)
		if err != nil {
			return res, fmt.Errorf("%s: %w", version, err)
		}

		start := time.Now()
		tx, err := conn.Begin(ctx)
		if err != nil {
			return res, fmt.Errorf("%s: mulai transaksi: %w", version, err)
		}
		if _, err := tx.Exec(ctx, string(body)); err != nil {
			_ = tx.Rollback(ctx)
			return res, fmt.Errorf("%s gagal: %w", version, err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO schema_migrations (version) VALUES ($1)`, version); err != nil {
			_ = tx.Rollback(ctx)
			return res, fmt.Errorf("%s: catat migrasi: %w", version, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return res, fmt.Errorf("%s: commit: %w", version, err)
		}
		fmt.Printf("terpasang %s (%s)\n", version, time.Since(start).Round(time.Millisecond))
		res.Applied++
	}
	return res, nil
}

// EnsureDatabase membuat database target bila belum ada dengan menyambung ke
// database "postgres" pada server yang sama.
func EnsureDatabase(ctx context.Context, dsn string) error {
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return fmt.Errorf("DSN tidak valid: %w", err)
	}
	if cfg.Database == "" {
		return errors.New("DSN harus menyebut nama database, mis. /hris")
	}

	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err == nil {
		return conn.Close(ctx)
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "3D000" {
		return fmt.Errorf("buka database: %w", err)
	}

	adminCfg := cfg.Copy()
	adminCfg.Database = "postgres"
	admin, err := pgx.ConnectConfig(ctx, adminCfg)
	if err != nil {
		return fmt.Errorf("buka server postgresql: %w", err)
	}
	defer admin.Close(ctx)

	if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{cfg.Database}.Sanitize()); err != nil {
		return fmt.Errorf("buat database %s: %w", cfg.Database, err)
	}
	return nil
}
