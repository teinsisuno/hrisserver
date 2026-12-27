package pgrt

import (
	"context"
	"database/sql"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/hris-majalengka/api/internal/migrate"
)

func TestBuildDSNIsLoopback(t *testing.T) {
	dsn := BuildDSN(55432, "hris", "rahasia", "hris", "Asia/Jakarta")
	for _, want := range []string{"@127.0.0.1:55432/", "sslmode=disable", "TimeZone=Asia%2FJakarta"} {
		if !strings.Contains(dsn, want) {
			t.Fatalf("DSN %q tidak memuat %q", dsn, want)
		}
	}
}

func TestStartParametersRestrictToLoopback(t *testing.T) {
	params := StartParameters("Asia/Jakarta")
	if params["listen_addresses"] != "127.0.0.1" {
		t.Fatalf("listen_addresses = %q", params["listen_addresses"])
	}
	if params["timezone"] != "Asia/Jakarta" {
		t.Fatalf("timezone = %q", params["timezone"])
	}
}

func TestEmbeddedPostgresLifecycleAndMigrate(t *testing.T) {
	if os.Getenv("TEST_EMBEDDED_PG") != "1" {
		t.Skip("set TEST_EMBEDDED_PG=1 untuk uji PostgreSQL tertanam")
	}
	ctx := context.Background()
	dataDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dataDir, "pgdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "pgdata", "postmaster.pid"), []byte("100000000\nstale\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	rt, err := Start(ctx, Config{DataDir: dataDir, Port: 0, User: "hris", Password: "hris_embedded", Database: "hris", Timezone: "Asia/Jakarta"})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer rt.Stop()
	if rt.Port() == 0 {
		t.Fatal("port harus terisi")
	}
	conn, err := sql.Open("pgx", rt.DSN())
	if err != nil {
		t.Fatal(err)
	}
	var listen string
	if err := conn.QueryRowContext(ctx, "SHOW listen_addresses").Scan(&listen); err != nil {
		t.Fatal(err)
	}
	if listen != "127.0.0.1" {
		t.Fatalf("listen_addresses = %q, mau 127.0.0.1", listen)
	}

	dir := filepath.Join(repoRoot(t), "scripts", "db")
	res, err := migrate.Run(ctx, rt.DSN(), dir)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if res.Applied != 20 {
		t.Fatalf("migrasi terpasang = %d, mau 20", res.Applied)
	}
	var n int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil || n != 20 {
		t.Fatalf("schema_migrations = %d err %v", n, err)
	}
	_ = conn.Close()

	port := rt.Port()
	if err := rt.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if err := rt.Stop(); err != nil {
		t.Fatalf("Stop kedua harus idempoten: %v", err)
	}
	d := net.Dialer{Timeout: 500 * time.Millisecond}
	c, dialErr := d.DialContext(ctx, "tcp", "127.0.0.1:"+strconv.Itoa(port))
	if dialErr == nil {
		_ = c.Close()
		t.Fatal("port masih terbuka setelah Stop")
	}

	rt2, err := Start(ctx, Config{DataDir: dataDir, Port: 0, User: "hris", Password: "hris_embedded", Database: "hris", Timezone: "Asia/Jakarta"})
	if err != nil {
		t.Fatalf("Start kedua: %v", err)
	}
	defer rt2.Stop()
	conn2, err := sql.Open("pgx", rt2.DSN())
	if err != nil {
		t.Fatal(err)
	}
	defer conn2.Close()
	var n2 int
	if err := conn2.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&n2); err != nil || n2 != 20 {
		t.Fatalf("data dir tidak dipakai ulang: %d err %v", n2, err)
	}
	res2, err := migrate.Run(ctx, rt2.DSN(), dir)
	if err != nil || res2.Applied != 0 || res2.Skipped != 20 {
		t.Fatalf("migrasi kedua: %+v err %v", res2, err)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

func TestPostmasterPIDParse(t *testing.T) {
	dir := t.TempDir()
	if pid, err := postmasterPID(dir); err != nil || pid != 0 {
		t.Fatalf("tanpa file: %d err %v", pid, err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "pgdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pgdata", "postmaster.pid"), []byte("4321\n/data\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	pid, err := postmasterPID(dir)
	if err != nil || pid != 4321 {
		t.Fatalf("parse pid = %d err %v", pid, err)
	}
}

func TestStartRefusesLivePostmasterPID(t *testing.T) {
	if os.Getenv("TEST_EMBEDDED_PG") != "1" {
		t.Skip("set TEST_EMBEDDED_PG=1")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "pgdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	body := strconv.Itoa(os.Getpid()) + "\n" + dir + "\n"
	if err := os.WriteFile(filepath.Join(dir, "pgdata", "postmaster.pid"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Start(context.Background(), Config{DataDir: dir, Port: 0, User: "hris", Password: "hris_embedded", Database: "hris", Timezone: "Asia/Jakarta"})
	if err == nil || !strings.Contains(err.Error(), "masih berjalan") {
		t.Fatalf("Start dengan postmaster.pid hidup harus error jelas, dapat %v", err)
	}
}
