package app

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hris-majalengka/api/internal/config"
	"github.com/hris-majalengka/api/internal/desktop"
	"github.com/hris-majalengka/api/internal/pgrt"
)

func TestClientListenerIsLoopback(t *testing.T) {
	cfg := config.Config{Port: "0"}
	ln, err := net.Listen("tcp", cfg.ListenAddress("client"))
	if err != nil {
		t.Skip("tidak bisa listen:", err)
	}
	defer ln.Close()
	addr := ln.Addr().(*net.TCPAddr)
	if !addr.IP.IsLoopback() {
		t.Fatalf("client harus loopback, dapat %v", addr.IP)
	}
}

func testConfig(t *testing.T, port string) config.Config {
	t.Helper()
	dir := t.TempDir()
	return config.Config{
		Env: "test", Port: port, Timezone: "Asia/Jakarta", BranchID: "KSM",
		DataDir: dir, PGEmbedded: true, PGPort: 0,
		PGUser: "hris", PGPassword: "hris_embedded", PGDatabase: "hris",
		SessionSecret: []byte("0123456789abcdef0123456789abcdef"),
		SessionTTL:    time.Hour, CookieName: "hris_session",
		MigrationsDir: repoMigrationsDir(t),
		StorageDir:    filepath.Join(dir, "storage"), WebDir: "",
	}
}

func TestRunClientWithEmbeddedPostgres(t *testing.T) {
	if os.Getenv("TEST_EMBEDDED_PG") != "1" {
		t.Skip("set TEST_EMBEDDED_PG=1")
	}
	port, _ := pgrt.FreePort()
	cfg := testConfig(t, strconv.Itoa(port))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	windowURL := make(chan string, 1)
	deps := Deps{
		OpenWindow: func(ctx context.Context, url string) error {
			windowURL <- url
			<-ctx.Done()
			return nil
		},
	}
	done := make(chan error, 1)
	go func() { done <- Run(ctx, ModeClient, cfg, deps) }()

	var gotURL string
	select {
	case gotURL = <-windowURL:
	case err := <-done:
		t.Fatalf("Run berhenti sebelum jendela dibuka: %v", err)
	case <-time.After(3 * time.Minute):
		t.Fatal("timeout menunggu jendela")
	}
	wantURL := "http://127.0.0.1:" + strconv.Itoa(port)
	if gotURL != wantURL {
		t.Fatalf("URL jendela = %q, mau %q", gotURL, wantURL)
	}
	waitHealth(t, wantURL+"/api/v1/health")

	// Instance kedua: lock harus mengembalikan URL yang sama, tanpa menyalakan PG.
	secondURL := make(chan string, 1)
	secondDone := make(chan error, 1)
	secondCfg := testConfig(t, strconv.Itoa(port))
	secondCfg.DataDir = cfg.DataDir
	go func() {
		secondDone <- Run(ctx, ModeClient, secondCfg, Deps{
			OpenWindow: func(ctx context.Context, url string) error {
				secondURL <- url
				return nil
			},
		})
	}()
	select {
	case u := <-secondURL:
		if u != wantURL {
			t.Fatalf("client kedua membuka %q, mau %q", u, wantURL)
		}
	case err := <-secondDone:
		t.Fatalf("client kedua berhenti tanpa membuka jendela: %v", err)
	case <-time.After(30 * time.Second):
		t.Fatal("timeout client kedua")
	}
	if err := <-secondDone; err != nil {
		t.Fatalf("client kedua error: %v", err)
	}

	if _, err := os.Stat(filepath.Join(cfg.DataDir, "client.lock")); err != nil {
		t.Fatalf("lock harus ada saat berjalan: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cfg.DataDir, "pgdata")); err != nil {
		t.Fatalf("pgdata harus ada: %v", err)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run client: %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("timeout shutdown client")
	}
	if _, err := os.Stat(filepath.Join(cfg.DataDir, "client.lock")); !os.IsNotExist(err) {
		t.Fatalf("lock harus dihapus setelah stop, err=%v", err)
	}
}

func TestRunServerWithEmbeddedPostgres(t *testing.T) {
	if os.Getenv("TEST_EMBEDDED_PG") != "1" {
		t.Skip("set TEST_EMBEDDED_PG=1")
	}
	port, _ := pgrt.FreePort()
	cfg := testConfig(t, strconv.Itoa(port))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- Run(ctx, ModeServer, cfg, Deps{}) }()
	base := "http://127.0.0.1:" + strconv.Itoa(port)
	waitHealth(t, base+"/api/v1/health")
	resp, err := http.Get(base + "/api/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), `"status":"ok"`) {
		t.Fatalf("health = %d %s", resp.StatusCode, body)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run server: %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("timeout shutdown server")
	}
}

func TestRunFailsCleanlyWithBadMigrationsDir(t *testing.T) {
	if os.Getenv("TEST_EMBEDDED_PG") != "1" {
		t.Skip("set TEST_EMBEDDED_PG=1")
	}
	port, _ := pgrt.FreePort()
	cfg := testConfig(t, strconv.Itoa(port))
	cfg.MigrationsDir = filepath.Join(t.TempDir(), "tidak-ada")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	err := Run(ctx, ModeClient, cfg, Deps{
		OpenWindow: func(ctx context.Context, url string) error {
			t.Fatal("jendela tidak boleh dibuka bila migrasi gagal")
			return nil
		},
	})
	if err == nil {
		t.Fatal("Run harus error dengan MigrationsDir salah")
	}
	if _, statErr := os.Stat(filepath.Join(cfg.DataDir, "client.lock")); !os.IsNotExist(statErr) {
		t.Fatalf("lock harus dibersihkan saat gagal, err=%v", statErr)
	}
}

func waitHealth(t *testing.T, url string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == 200 {
				return
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Fatalf("tidak sehat dalam batas waktu: %s", url)
}

func repoMigrationsDir(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
	return filepath.Join(root, "scripts", "db")
}

func TestRunClientFallsBackToBrowserWhenWindowUnavailable(t *testing.T) {
	if os.Getenv("TEST_EMBEDDED_PG") != "1" {
		t.Skip("set TEST_EMBEDDED_PG=1")
	}
	port, _ := pgrt.FreePort()
	cfg := testConfig(t, strconv.Itoa(port))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	browserURL := make(chan string, 1)
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, ModeClient, cfg, Deps{
			OpenWindow: func(ctx context.Context, url string) error {
				return desktop.ErrUnavailable
			},
			OpenBrowser: func(url string) error {
				browserURL <- url
				cancel()
				return nil
			},
		})
	}()
	select {
	case got := <-browserURL:
		want := "http://127.0.0.1:" + strconv.Itoa(port)
		if got != want {
			t.Fatalf("browser URL = %q, mau %q", got, want)
		}
	case err := <-done:
		t.Fatalf("Run selesai sebelum fallback browser: %v", err)
	case <-time.After(3 * time.Minute):
		t.Fatal("timeout fallback browser")
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run fallback: %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("timeout shutdown fallback")
	}
}
