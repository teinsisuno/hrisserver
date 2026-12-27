package pgrt

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPrepareBinariesDir(t *testing.T) {
	dir := t.TempDir()
	if _, err := prepareBinariesDir(dir); err == nil {
		t.Fatal("folder tanpa bin/postgres dan bin/pg_ctl harus error")
	}

	binDir := filepath.Join(dir, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"postgres.exe", "pg_ctl.exe"} {
		if err := os.WriteFile(filepath.Join(binDir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	got, err := prepareBinariesDir(dir)
	if err != nil {
		t.Fatalf("prepareBinariesDir: %v", err)
	}
	if got != filepath.Clean(dir) {
		t.Fatalf("path = %q, mau %q", got, filepath.Clean(dir))
	}
	if runtime.GOOS == "windows" {
		if _, err := os.Stat(filepath.Join(binDir, "pg_ctl")); err != nil {
			t.Fatalf("penanda bin/pg_ctl harus dibuat di Windows: %v", err)
		}
	}
	// Idempoten saat penanda sudah ada.
	if _, err := prepareBinariesDir(dir); err != nil {
		t.Fatalf("prepareBinariesDir kedua: %v", err)
	}
}
