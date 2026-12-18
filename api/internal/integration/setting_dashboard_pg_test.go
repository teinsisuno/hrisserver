package integration

import (
	"strings"
	"testing"

	"github.com/hris-majalengka/api/internal/testdb"
)

func TestSettingAndDashboardOnPostgres(t *testing.T) {
	env := testdb.New(t)
	admin := env.Cookie(1)

	status, body := do(t, env, admin, "GET", "/api/v1/core/setting/instance", nil)
	if status != 200 {
		t.Fatalf("instance status %d body %v", status, body)
	}
	data := dataMap(t, body)
	inst, _ := data["instance"].(map[string]any)
	if inst["branch_code"] != "KSM" || inst["branch_match"] != true {
		t.Fatalf("identitas cabang salah: %v", inst)
	}
	dbInfo, _ := data["database"].(map[string]any)
	if name, _ := dbInfo["name"].(string); name == "" {
		t.Fatalf("database.name kosong: %v", dbInfo)
	}
	if server, _ := dbInfo["server"].(string); !strings.Contains(server, "PostgreSQL") {
		t.Fatalf("database.server bukan PostgreSQL: %v", dbInfo["server"])
	}
	if migrations, _ := dbInfo["migrations"].(float64); int(migrations) != 19 {
		t.Fatalf("database.migrations = %v, mau 19", dbInfo["migrations"])
	}

	status, body = do(t, env, admin, "PUT", "/api/v1/core/setting/branch", map[string]any{
		"phone": "0260-0001",
	})
	if status != 200 {
		t.Fatalf("ubah cabang status %d body %v", status, body)
	}
	status, body = do(t, env, admin, "GET", "/api/v1/core/setting/branch", nil)
	if status != 200 {
		t.Fatalf("baca cabang status %d", status)
	}
	if dataMap(t, body)["phone"] != "0260-0001" {
		t.Fatalf("phone cabang tidak tersimpan: %v", dataMap(t, body)["phone"])
	}

	status, body = do(t, env, admin, "GET", "/api/v1/core/dashboard", nil)
	if status != 200 {
		t.Fatalf("dashboard status %d body %v", status, body)
	}
	stats, _ := dataMap(t, body)["stats"].(map[string]any)
	if total, _ := stats["total_karyawan"].(float64); total != 0 {
		t.Fatalf("total_karyawan pada skema kosong harus 0, dapat %v", stats["total_karyawan"])
	}
}
