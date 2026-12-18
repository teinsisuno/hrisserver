// Package db menyediakan satu pool koneksi PostgreSQL untuk kedua engine.
//
// Aplikasi ini sengaja memakai satu database: tabel core tanpa prefix dan
// tabel supervisor berprefix sup_. Pemisahan ditegakkan di kode (Deps per
// engine) dan diuji, bukan lewat koneksi terpisah.
package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Open(dsn string) (*sql.DB, error) {
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("buka postgresql: %w", err)
	}
	conn.SetMaxOpenConns(20)
	conn.SetMaxIdleConns(10)
	conn.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := conn.PingContext(ctx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("ping postgresql: %w", err)
	}
	return conn, nil
}

// BranchID membaca kode cabang dari tabel `branch` (satu baris).
func BranchID(ctx context.Context, conn *sql.DB) (string, error) {
	var code string
	err := conn.QueryRowContext(ctx, "SELECT code FROM branch ORDER BY id LIMIT 1").Scan(&code)
	return code, err
}
