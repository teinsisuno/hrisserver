package instancelock

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestAcquireReleaseAndSecondInstance(t *testing.T) {
	health := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/health" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(200)
	}))
	defer health.Close()

	path := filepath.Join(t.TempDir(), "client.lock")
	first, err := Acquire(path, health.URL)
	if err != nil {
		t.Fatalf("Acquire pertama: %v", err)
	}
	if first.URL() != health.URL {
		t.Fatalf("URL = %q", first.URL())
	}

	second, err := Acquire(path, "http://127.0.0.1:1")
	var running *AlreadyRunningError
	if !errors.As(err, &running) {
		t.Fatalf("Acquire kedua harus AlreadyRunningError, dapat %v (lock %v)", err, second)
	}
	if running.URL != health.URL {
		t.Fatalf("URL instance = %q, mau %q", running.URL, health.URL)
	}

	if err := first.Release(); err != nil {
		t.Fatal(err)
	}
	if err := first.Release(); err != nil {
		t.Fatalf("Release idempoten: %v", err)
	}
	again, err := Acquire(path, "http://127.0.0.1:2")
	if err != nil {
		t.Fatalf("Acquire setelah release: %v", err)
	}
	_ = again.Release()
}

func TestStaleLockIsReplaced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client.lock")
	writeLock(t, path, 999999, "http://127.0.0.1:1")
	fresh, err := Acquire(path, "http://127.0.0.1:54321")
	if err != nil {
		t.Fatalf("lock stale harus diganti: %v", err)
	}
	if fresh.URL() != "http://127.0.0.1:54321" {
		t.Fatalf("URL = %q", fresh.URL())
	}
	_ = fresh.Release()
}

func TestCorruptLockIsReplaced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client.lock")
	if err := os.WriteFile(path, []byte("{rusak"), 0o600); err != nil {
		t.Fatal(err)
	}
	fresh, err := Acquire(path, "http://127.0.0.1:54322")
	if err != nil {
		t.Fatalf("lock rusak harus diganti: %v", err)
	}
	_ = fresh.Release()
}

func writeLock(t *testing.T, path string, pid int, url string) {
	t.Helper()
	body, _ := json.Marshal(lockFile{PID: pid, URL: url})
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCheckReturnsRunningURL(t *testing.T) {
	health := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/health" {
			w.WriteHeader(200)
			return
		}
		http.NotFound(w, r)
	}))
	defer health.Close()
	path := filepath.Join(t.TempDir(), "client.lock")
	if _, ok := Check(path); ok {
		t.Fatal("tanpa lock Check harus false")
	}
	lock, err := Acquire(path, health.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Release()
	url, ok := Check(path)
	if !ok || url != health.URL {
		t.Fatalf("Check = %q/%v, mau %q/true", url, ok, health.URL)
	}
}
