// Command mysql2pg memindahkan data dari database MySQL lama ke database
// PostgreSQL target. ID dipertahankan, seluruh salinan dilakukan dalam satu
// transaksi dengan foreign key ditunda, lalu diverifikasi jumlah baris dan
// checksum tabel users.
package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	_ "github.com/go-sql-driver/mysql"

	"github.com/hris-majalengka/api/internal/config"
	"github.com/hris-majalengka/api/internal/db"
)

func main() {
	cfg, cfgErr := config.Load()

	defSource := os.Getenv("MYSQL_SOURCE_DSN")
	defTarget := os.Getenv("DATABASE_DSN")
	if cfgErr == nil {
		defSource = cfg.MySQLSourceDSN
		defTarget = cfg.DSN
	}

	source := flag.String("source", defSource, "DSN MySQL sumber (default MYSQL_SOURCE_DSN)")
	target := flag.String("target", defTarget, "DSN PostgreSQL target (default DATABASE_DSN)")
	confirm := flag.Bool("confirm", false, "wajib untuk benar-benar menyalin dan menimpa data target")
	verifyOnly := flag.Bool("verify-only", false, "hanya verifikasi, tidak menyalin")
	flag.Parse()

	if *source == "" || *target == "" {
		log.Fatal("--source dan --target (atau MYSQL_SOURCE_DSN / DATABASE_DSN) wajib diisi")
	}
	if err := run(context.Background(), *source, *target, *confirm, *verifyOnly); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, sourceDSN, targetDSN string, confirm, verifyOnly bool) error {
	src, err := sql.Open("mysql", sourceDSN)
	if err != nil {
		return fmt.Errorf("buka mysql: %w", err)
	}
	defer src.Close()
	if err := src.PingContext(ctx); err != nil {
		return fmt.Errorf("ping mysql: %w", err)
	}

	dst, err := db.Open(targetDSN)
	if err != nil {
		return err
	}
	defer dst.Close()

	srcTables, err := mysqlTables(ctx, src)
	if err != nil {
		return err
	}
	dstTables, err := postgresTables(ctx, dst)
	if err != nil {
		return err
	}
	tables := tablesToCopy(srcTables, dstTables)
	if len(tables) == 0 {
		return errors.New("tidak ada tabel yang bisa disalin")
	}

	if !verifyOnly {
		if !confirm {
			return fmt.Errorf("akan menyalin %d tabel ke target dan mengosongkan isi target; jalankan lagi dengan --confirm", len(tables))
		}
		if err := copyAll(ctx, src, dst, tables, dstTables); err != nil {
			return err
		}
	}
	return verifyAll(ctx, src, dst, tables)
}

func mysqlTables(ctx context.Context, conn *sql.DB) ([]string, error) {
	rows, err := conn.QueryContext(ctx, "SHOW TABLES")
	if err != nil {
		return nil, fmt.Errorf("daftar tabel mysql: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func postgresTables(ctx context.Context, conn *sql.DB) ([]string, error) {
	rows, err := conn.QueryContext(ctx, `SELECT table_name FROM information_schema.tables
		WHERE table_schema = current_schema() AND table_type = 'BASE TABLE'
		ORDER BY table_name`)
	if err != nil {
		return nil, fmt.Errorf("daftar tabel postgresql: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

// tablesToCopy mengembalikan irisan nama tabel sumber & target secara terurut,
// tanpa schema_migrations.
func tablesToCopy(source, target []string) []string {
	targetSet := make(map[string]bool, len(target))
	for _, name := range target {
		targetSet[name] = true
	}
	seen := map[string]bool{}
	var out []string
	for _, name := range source {
		if name == "schema_migrations" || !targetSet[name] || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// convertValue menyesuaikan nilai hasil scan MySQL ke tipe kolom PostgreSQL.
func convertValue(targetType string, v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	switch targetType {
	case "boolean":
		switch t := v.(type) {
		case bool:
			return t, nil
		case int64:
			return t != 0, nil
		case int32:
			return t != 0, nil
		case uint64:
			return t != 0, nil
		case []byte:
			s := strings.TrimSpace(string(t))
			return s == "1" || strings.EqualFold(s, "true") || strings.EqualFold(s, "t"), nil
		case string:
			s := strings.TrimSpace(t)
			return s == "1" || strings.EqualFold(s, "true") || strings.EqualFold(s, "t"), nil
		default:
			return nil, fmt.Errorf("boolean dari %T tidak didukung", v)
		}
	case "jsonb", "json":
		switch t := v.(type) {
		case []byte:
			return string(t), nil
		case string:
			return t, nil
		default:
			return fmt.Sprint(t), nil
		}
	case "text", "character varying", "character", "uuid":
		switch t := v.(type) {
		case []byte:
			return string(t), nil
		case string:
			return t, nil
		default:
			return fmt.Sprint(t), nil
		}
	default:
		return v, nil
	}
}

type column struct {
	name     string
	dataType string
}

func tableColumns(ctx context.Context, conn queryer, table string) ([]column, error) {
	rows, err := conn.QueryContext(ctx, `SELECT column_name, data_type
		FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = $1
		ORDER BY ordinal_position`, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []column
	for rows.Next() {
		var c column
		if err := rows.Scan(&c.name, &c.dataType); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func mysqlColumns(ctx context.Context, conn *sql.DB, table string) (map[string]bool, error) {
	rows, err := conn.QueryContext(ctx, "SHOW COLUMNS FROM "+quoteMySQL(table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		cols, err := rows.Columns()
		if err != nil {
			return nil, err
		}
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		if name, ok := vals[0].(string); ok {
			out[name] = true
		} else if b, ok := vals[0].([]byte); ok {
			out[string(b)] = true
		}
	}
	return out, rows.Err()
}

func copyAll(ctx context.Context, src, dst *sql.DB, tables, dstTables []string) error {
	tx, err := dst.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("mulai transaksi target: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `SET CONSTRAINTS ALL DEFERRED`); err != nil {
		return fmt.Errorf("tunda foreign key: %w", err)
	}

	var truncTables []string
	for _, name := range dstTables {
		if name == "schema_migrations" {
			continue
		}
		truncTables = append(truncTables, quotePG(name))
	}
	if len(truncTables) > 0 {
		if _, err := tx.ExecContext(ctx, "TRUNCATE TABLE "+strings.Join(truncTables, ", ")+" RESTART IDENTITY CASCADE"); err != nil {
			return fmt.Errorf("kosongkan target: %w", err)
		}
	}

	for _, table := range tables {
		if err := copyTable(ctx, src, tx, table); err != nil {
			return fmt.Errorf("salin %s: %w", table, err)
		}
	}

	if err := resetSequences(ctx, tx, tables); err != nil {
		return fmt.Errorf("setel sequence: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit target: %w", err)
	}
	return nil
}

func copyTable(ctx context.Context, src *sql.DB, tx *sql.Tx, table string) error {
	dstCols, err := tableColumns(ctx, tx, table) // tx memenuhi interface query
	if err != nil {
		return err
	}
	srcCols, err := mysqlColumns(ctx, src, table)
	if err != nil {
		return err
	}
	var cols []column
	for _, c := range dstCols {
		if srcCols[c.name] {
			cols = append(cols, c)
		}
	}
	if len(cols) == 0 {
		return errors.New("tidak ada kolom yang cocok")
	}

	srcNames := make([]string, len(cols))
	placeholders := make([]string, len(cols))
	destNames := make([]string, len(cols))
	for i, c := range cols {
		srcNames[i] = quoteMySQL(c.name)
		destNames[i] = quotePG(c.name)
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}

	rows, err := src.QueryContext(ctx, "SELECT "+strings.Join(srcNames, ", ")+" FROM "+quoteMySQL(table))
	if err != nil {
		return err
	}
	defer rows.Close()

	insert := "INSERT INTO " + quotePG(table) + " (" + strings.Join(destNames, ", ") + ") VALUES (" + strings.Join(placeholders, ", ") + ")"
	stmt, err := tx.PrepareContext(ctx, insert)
	if err != nil {
		return err
	}
	defer stmt.Close()

	values := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range values {
		ptrs[i] = &values[i]
	}
	count := 0
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return err
		}
		converted := make([]any, len(cols))
		for i, c := range cols {
			v, err := convertValue(c.dataType, values[i])
			if err != nil {
				return fmt.Errorf("kolom %s: %w", c.name, err)
			}
			converted[i] = v
		}
		if _, err := stmt.ExecContext(ctx, converted...); err != nil {
			return fmt.Errorf("baris %d: %w", count+1, err)
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	fmt.Printf("salin %-30s %d baris\n", table, count)
	return nil
}

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func resetSequences(ctx context.Context, q queryer, tables []string) error {
	allowed := map[string]bool{}
	for _, t := range tables {
		allowed[t] = true
	}
	rows, err := q.QueryContext(ctx, `SELECT table_name, column_name FROM information_schema.columns
		WHERE table_schema = current_schema() AND is_identity = 'YES'
		ORDER BY table_name, ordinal_position`)
	if err != nil {
		return err
	}
	var targets [][2]string
	for rows.Next() {
		var table, col string
		if err := rows.Scan(&table, &col); err != nil {
			rows.Close()
			return err
		}
		if allowed[table] {
			targets = append(targets, [2]string{table, col})
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	for _, tc := range targets {
		table, col := tc[0], tc[1]
		var next int64
		if err := q.QueryRowContext(ctx, sequenceResetSQL(table, col), table, col).Scan(&next); err != nil {
			return fmt.Errorf("setval %s.%s: %w", table, col, err)
		}
	}
	return nil
}

// sequenceResetSQL menyetel sequence identity ke MAX(kolom). Nama tabel &
// kolom untuk pg_get_serial_sequence dikirim sebagai parameter bind ($1, $2)
// karena fungsi itu menerima teks, bukan identifier SQL.
func sequenceResetSQL(table, col string) string {
	return fmt.Sprintf(`SELECT setval(pg_get_serial_sequence($1, $2),
		COALESCE((SELECT MAX(%s) FROM %s), 1),
		(SELECT MAX(%s) IS NOT NULL FROM %s))`,
		quotePG(col), quotePG(table), quotePG(col), quotePG(table))
}

func verifyAll(ctx context.Context, src, dst *sql.DB, tables []string) error {
	failed := false
	for _, table := range tables {
		var srcCount, dstCount int64
		if err := src.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+quoteMySQL(table)).Scan(&srcCount); err != nil {
			return fmt.Errorf("hitung sumber %s: %w", table, err)
		}
		if err := dst.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+quotePG(table)).Scan(&dstCount); err != nil {
			return fmt.Errorf("hitung target %s: %w", table, err)
		}
		status := "OK"
		if srcCount != dstCount {
			status = "MISMATCH"
			failed = true
		}
		fmt.Printf("verifikasi %-26s sumber=%d target=%d %s\n", table, srcCount, dstCount, status)
	}

	srcHash, err := usersChecksum(ctx, src)
	if err != nil {
		return fmt.Errorf("checksum users sumber: %w", err)
	}
	dstHash, err := usersChecksum(ctx, dst)
	if err != nil {
		return fmt.Errorf("checksum users target: %w", err)
	}
	status := "MATCH"
	if srcHash != dstHash {
		status = "MISMATCH"
		failed = true
	}
	fmt.Printf("users_checksum source=%s target=%s %s\n", srcHash, dstHash, status)
	if failed {
		return errors.New("verifikasi gagal: ada tabel/checksum yang tidak cocok")
	}
	return nil
}

func usersChecksum(ctx context.Context, conn *sql.DB) (string, error) {
	rows, err := conn.QueryContext(ctx, "SELECT id, email, password_hash FROM users ORDER BY id")
	if err != nil {
		return "", err
	}
	defer rows.Close()
	h := sha256.New()
	for rows.Next() {
		var id int64
		var email, hash string
		if err := rows.Scan(&id, &email, &hash); err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%d|%s|%s\n", id, email, hash)
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func quotePG(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func quoteMySQL(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}
