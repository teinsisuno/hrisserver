package instancelock

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func healthServer(t *testing.T, healthy *atomic.Bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/health" || (healthy != nil && !healthy.Load()) {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(200)
	}))
}

func TestAcquireReleaseAndSecondInstance(t *testing.T) {
	health := healthServer(t, nil)
	defer health.Close()
	path := filepath.Join(t.TempDir(), "client.lock")
	first, err := Acquire(path, health.URL)
	if err != nil {
		t.Fatalf("Acquire pertama: %v", err)
	}
	second, err := Acquire(path, "http://127.0.0.1:1")
	var running *AlreadyRunningError
	if !errors.As(err, &running) || running.URL != health.URL {
		t.Fatalf("Acquire kedua harus AlreadyRunning %q, dapat %v (lock %v)", health.URL, err, second)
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

func TestDeadPIDLockIsStaleEvenIfURLHealthy(t *testing.T) {
	health := healthServer(t, nil)
	defer health.Close()
	path := filepath.Join(t.TempDir(), "client.lock")
	writeLock(t, path, 100000001, "nonce-lama", health.URL)
	fresh, err := Acquire(path, "http://127.0.0.1:54321")
	if err != nil {
		t.Fatalf("lock PID mati harus dianggap basi: %v", err)
	}
	if fresh.URL() != "http://127.0.0.1:54321" {
		t.Fatalf("URL = %q", fresh.URL())
	}
	_ = fresh.Release()
}

func TestAliveStartingInstanceIsWaitedFor(t *testing.T) {
	oldWait, oldPoll := startupWait, pollInterval
	startupWait, pollInterval = 2*time.Second, 20*time.Millisecond
	defer func() { startupWait, pollInterval = oldWait, oldPoll }()

	var healthy atomic.Bool
	health := healthServer(t, &healthy)
	defer health.Close()
	go func() {
		time.Sleep(80 * time.Millisecond)
		healthy.Store(true)
	}()

	path := filepath.Join(t.TempDir(), "client.lock")
	writeLock(t, path, os.Getpid(), "nonce-live", health.URL)
	_, err := Acquire(path, "http://127.0.0.1:9999")
	var running *AlreadyRunningError
	if !errors.As(err, &running) || running.URL != health.URL {
		t.Fatalf("instance starting harus ditunggu lalu AlreadyRunning, dapat %v", err)
	}
	if _, ok := Check(path); !ok {
		t.Fatal("Check harus menemukan lock hidup")
	}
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

func TestReleaseDoesNotDeleteOtherOwnersLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client.lock")
	first, err := Acquire(path, "http://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	writeLock(t, path, os.Getpid(), "nonce-lain", "http://127.0.0.1:2")
	if err := first.Release(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("Release tidak boleh menghapus lock milik owner lain: %v", err)
	}
}

func TestCheckReturnsRunningURL(t *testing.T) {
	health := healthServer(t, nil)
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

func writeLock(t *testing.T, path string, pid int, nonce, url string) {
	t.Helper()
	body, _ := json.Marshal(lockFile{PID: pid, Nonce: nonce, URL: url})
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
}
