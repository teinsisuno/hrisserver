// Package testdb menyiapkan lingkungan uji integrasi: schema PostgreSQL baru
// yang sudah dimigrasi penuh, satu akun superadmin id 1, dan http.Handler
// router lengkap. Semua uji integrasi dilewati bila TEST_DATABASE_DSN kosong.
package testdb

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/hris-majalengka/api/internal/auth"
	"github.com/hris-majalengka/api/internal/config"
	"github.com/hris-majalengka/api/internal/db"
	"github.com/hris-majalengka/api/internal/migrate"
	"github.com/hris-majalengka/api/internal/router"
)

type Env struct {
	DB      *sql.DB
	Handler http.Handler
	Config  config.Config
}

const testSecret = "0123456789abcdef0123456789abcdef"

var schemaSeq uint64

// New membuat schema uji baru pada TEST_DATABASE_DSN, menjalankan seluruh
// migrasi, menanam akun superadmin id 1, lalu mengembalikan Env. Schema
// dihapus otomatis saat uji selesai.
func New(t *testing.T) *Env {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_DSN")
	if strings.TrimSpace(dsn) == "" {
		t.Skip("TEST_DATABASE_DSN tidak diisi; uji integrasi dilewati")
	}

	ctx := context.Background()
	schema := fmt.Sprintf("test_%d_%d", time.Now().UnixNano(), atomic.AddUint64(&schemaSeq, 1))

	adminCfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("TEST_DATABASE_DSN tidak valid: %v", err)
	}
	admin, err := pgx.ConnectConfig(ctx, adminCfg)
	if err != nil {
		t.Fatalf("konek TEST_DATABASE_DSN: %v", err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
		_ = admin.Close(ctx)
		t.Fatalf("buat schema uji: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		conn, err := pgx.ConnectConfig(cleanupCtx, adminCfg)
		if err == nil {
			_, _ = conn.Exec(cleanupCtx, "DROP SCHEMA IF EXISTS "+pgx.Identifier{schema}.Sanitize()+" CASCADE")
			_ = conn.Close(cleanupCtx)
		}
	})
	_ = admin.Close(ctx)

	dsnUji, err := withSearchPath(dsn, schema)
	if err != nil {
		t.Fatalf("DSN uji: %v", err)
	}
	if _, err := migrate.Run(ctx, dsnUji, migrationsDir(t)); err != nil {
		t.Fatalf("migrasi schema uji: %v", err)
	}

	conn, err := db.Open(dsnUji)
	if err != nil {
		t.Fatalf("buka db uji: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	seed := []string{
		`INSERT INTO users (id, name, email, password_hash, is_active, work_base_scope_all)
		 VALUES (1, 'Super Admin', 'superadmin@test.local', 'x', TRUE, TRUE)`,
		`INSERT INTO user_roles (user_id, role_id)
		 SELECT 1, id FROM roles WHERE code = 'superadmin'`,
		`SELECT setval(pg_get_serial_sequence('users', 'id'), 2, false)`,
	}
	for _, q := range seed {
		if _, err := conn.ExecContext(ctx, q); err != nil {
			t.Fatalf("seed uji: %v", err)
		}
	}

	cfg := config.Config{
		Env:           "test",
		Port:          "0",
		Timezone:      "Asia/Jakarta",
		BranchID:      "KSM",
		DSN:           dsnUji,
		SessionSecret: []byte(testSecret),
		SessionTTL:    time.Hour,
		CookieName:    "hris_session",
		StorageDir:    t.TempDir(),
		WebDir:        "",
	}

	return &Env{
		DB:      conn,
		Handler: router.New(cfg, conn, auth.New(conn, cfg)),
		Config:  cfg,
	}
}

// Cookie membuat nilai cookie sesi hris_session untuk userID, memakai format
// dan rahasia yang sama dengan auth.Manager.
func (e *Env) Cookie(userID int64) string {
	expires := time.Now().Add(time.Hour).Unix()
	payload := fmt.Sprintf("v1|%d|%d", userID, expires)
	mac := hmac.New(sha256.New, e.Config.SessionSecret)
	mac.Write([]byte(payload))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + sig
}

func withSearchPath(dsn, schema string) (string, error) {
	parsed, err := url.Parse(dsn)
	if err != nil {
		return "", err
	}
	if parsed.Scheme != "postgres" && parsed.Scheme != "postgresql" {
		return "", fmt.Errorf("TEST_DATABASE_DSN harus berupa URL postgres://")
	}
	q := parsed.Query()
	q.Set("search_path", schema)
	parsed.RawQuery = q.Encode()
	return parsed.String(), nil
}

func migrationsDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("tidak bisa menemukan lokasi repo")
	}
	// file ini: api/internal/testdb/testdb.go
	repo := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
	return filepath.Join(repo, "scripts", "db")
}

// runMigrationsForTest menjalankan migrasi pada schema env yang sudah ada dan
// mengembalikan hasilnya (dipakai uji idempotensi).
func runMigrationsForTest(t *testing.T, e *Env) (migrate.Result, error) {
	t.Helper()
	return migrate.Run(context.Background(), e.Config.DSN, migrationsDir(t))
}
