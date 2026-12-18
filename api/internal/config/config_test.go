package config

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestListenAddressByMode(t *testing.T) {
	cfg := Config{Port: "8091"}
	if got := cfg.ListenAddress("server"); got != "0.0.0.0:8091" {
		t.Fatalf("server = %q", got)
	}
	if got := cfg.ListenAddress("client"); got != "127.0.0.1:8091" {
		t.Fatalf("client = %q", got)
	}
	cfg.HTTPAddr = "127.0.0.1:9000"
	if got := cfg.ListenAddress("server"); got != "127.0.0.1:9000" {
		t.Fatalf("override = %q", got)
	}
	if got := cfg.ListenAddress("client"); got != "127.0.0.1:9000" {
		t.Fatalf("override loopback client = %q", got)
	}
	cfg.HTTPAddr = "0.0.0.0:9100"
	if got := cfg.ListenAddress("client"); got != "127.0.0.1:9100" {
		t.Fatalf("client tidak boleh bind LAN via HTTP_ADDR: %q", got)
	}
	cfg.HTTPAddr = ":9200"
	if got := cfg.ListenAddress("client"); got != "127.0.0.1:9200" {
		t.Fatalf("client wildcard harus dipaksa loopback: %q", got)
	}
}

func TestLoadEmbeddedDoesNotRequireDSN(t *testing.T) {
	t.Setenv("SESSION_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("BRANCH_ID", "KSM")
	t.Setenv("DATABASE_DSN", "")
	t.Setenv("PG_EMBEDDED", "")
	t.Setenv("DATA_DIR", t.TempDir())
	t.Setenv("STORAGE_DIR", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.PGEmbedded {
		t.Fatal("PG_EMBEDDED default harus true")
	}
	if cfg.StorageDir != filepath.Join(cfg.DataDir, "storage") {
		t.Fatalf("storage default = %q", cfg.StorageDir)
	}
	if cfg.PgDataDir() != filepath.Join(cfg.DataDir, "pgdata") {
		t.Fatalf("PgDataDir = %q", cfg.PgDataDir())
	}
	if cfg.PGUser != "hris" || cfg.PGDatabase != "hris" || cfg.PGPassword == "" {
		t.Fatalf("default PG tidak lengkap: %+v", cfg)
	}
}

func TestLoadExternalRequiresDSN(t *testing.T) {
	t.Setenv("SESSION_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("BRANCH_ID", "KSM")
	t.Setenv("PG_EMBEDDED", "false")
	t.Setenv("DATABASE_DSN", "")
	t.Setenv("DATA_DIR", t.TempDir())
	if _, err := Load(); err == nil {
		t.Fatal("PG_EMBEDDED=false tanpa DATABASE_DSN harus error")
	}
}

func TestLoadRejectsInvalidEmbeddedValues(t *testing.T) {
	t.Setenv("SESSION_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("BRANCH_ID", "KSM")
	t.Setenv("DATA_DIR", t.TempDir())
	t.Setenv("PG_EMBEDDED", "mungkin")
	if _, err := Load(); err == nil {
		t.Fatal("PG_EMBEDDED tidak valid harus error")
	}
	t.Setenv("PG_EMBEDDED", "true")
	t.Setenv("PG_PORT", "-1")
	if _, err := Load(); err == nil {
		t.Fatal("PG_PORT negatif harus error")
	}
}

func TestDefaultDataDirUsesEnvOrOS(t *testing.T) {
	custom := t.TempDir()
	t.Setenv("DATA_DIR", custom)
	if got := DefaultDataDir(); got != custom {
		t.Fatalf("DATA_DIR env = %q, mau %q", got, custom)
	}
	t.Setenv("DATA_DIR", "")
	if runtime.GOOS == "windows" {
		t.Setenv("ProgramData", `C:\ProgramData`)
		got := DefaultDataDir()
		if filepath.Base(got) != "HRIS" {
			t.Fatalf("windows data dir = %q", got)
		}
	}
}
