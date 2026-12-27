package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDetectsBundledPGSQLInDataDir(t *testing.T) {
	dataDir := t.TempDir()
	binDir := filepath.Join(dataDir, "pgsql", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"postgres.exe", "pg_ctl.exe"} {
		if err := os.WriteFile(filepath.Join(binDir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	t.Setenv("SESSION_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("BRANCH_ID", "KSM")
	t.Setenv("DATA_DIR", dataDir)
	t.Setenv("PG_BINARIES_DIR", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := filepath.Join(dataDir, "pgsql")
	if cfg.PGBinariesDir != want {
		t.Fatalf("PGBinariesDir = %q, mau %q", cfg.PGBinariesDir, want)
	}

	t.Setenv("PG_BINARIES_DIR", filepath.Join(t.TempDir(), "custom"))
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load explicit: %v", err)
	}
	if cfg.PGBinariesDir == want {
		t.Fatalf("PG_BINARIES_DIR eksplisit harus menang, dapat %q", cfg.PGBinariesDir)
	}
}

func TestIsPGRuntimeDir(t *testing.T) {
	if IsPGRuntimeDir("") {
		t.Fatal("path kosong bukan runtime PostgreSQL")
	}
	dir := t.TempDir()
	if IsPGRuntimeDir(dir) {
		t.Fatal("folder kosong bukan runtime PostgreSQL")
	}
	binDir := filepath.Join(dir, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "postgres.exe"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if IsPGRuntimeDir(dir) {
		t.Fatal("tanpa pg_ctl harus ditolak")
	}
	if err := os.WriteFile(filepath.Join(binDir, "pg_ctl.exe"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !IsPGRuntimeDir(dir) {
		t.Fatal("postgres + pg_ctl harus terdeteksi")
	}
}
