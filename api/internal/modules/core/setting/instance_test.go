package setting

import (
	"testing"

	"github.com/hris-majalengka/api/internal/config"
)

func TestInstanceKeyUsesPostgresURL(t *testing.T) {
	cfg := config.Config{BranchID: "KSM", DSN: "postgres://u:p@db.local:5432/hris?sslmode=disable"}
	if got := instanceKey(cfg); got != "KSM@db.local:5432/hris" {
		t.Fatalf("dapat %q", got)
	}
	cfg.DSN = "postgresql://u@10.0.0.5/hris"
	if got := instanceKey(cfg); got != "KSM@10.0.0.5/hris" {
		t.Fatalf("dapat %q", got)
	}
	cfg.DSN = "bukan-url"
	if got := instanceKey(cfg); got != "KSM" {
		t.Fatalf("fallback harus BRANCH_ID, dapat %q", got)
	}
}
