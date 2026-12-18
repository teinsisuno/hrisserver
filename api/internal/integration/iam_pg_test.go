package integration

import (
	"testing"

	"github.com/hris-majalengka/api/internal/testdb"
)

func TestIAMOnPostgres(t *testing.T) {
	env := testdb.New(t)
	admin := env.Cookie(1)

	// 1) buat role engine core
	status, body := do(t, env, admin, "POST", "/api/v1/core/roles", map[string]any{
		"code": "uji_pg", "name": "Uji PG", "engine_access": []string{"core"}, "all_permissions": false,
	})
	if status != 201 {
		t.Fatalf("buat role status %d body %v", status, body)
	}
	created := dataMap(t, body)
	roleID, ok := created["id"].(float64)
	if !ok || roleID == 0 {
		t.Fatalf("id role tidak ada: %v", created)
	}

	// 2) daftar role memuat role baru + engine_access array
	status, body = do(t, env, admin, "GET", "/api/v1/core/roles", nil)
	if status != 200 {
		t.Fatalf("daftar role status %d", status)
	}
	found := false
	for _, item := range dataList(t, body) {
		row := item.(map[string]any)
		if row["code"] == "uji_pg" {
			found = true
			engines, _ := row["engine_access"].([]any)
			if len(engines) != 1 || engines[0] != "core" {
				t.Fatalf("engine_access awal salah: %v", row["engine_access"])
			}
		}
	}
	if !found {
		t.Fatal("role uji_pg tidak ada di daftar")
	}

	// 3) ubah engine_access ke dua engine → JSONB roundtrip
	status, body = do(t, env, admin, "PUT", "/api/v1/core/roles/"+fmtID(roleID), map[string]any{
		"code": "uji_pg", "name": "Uji PG", "engine_access": []string{"core", "supervisor"}, "all_permissions": false,
	})
	if status != 200 {
		t.Fatalf("ubah role status %d body %v", status, body)
	}
	status, body = do(t, env, admin, "GET", "/api/v1/core/roles/"+fmtID(roleID), nil)
	if status != 200 {
		t.Fatalf("detail role status %d", status)
	}
	engines, _ := dataMap(t, body)["engine_access"].([]any)
	if len(engines) != 2 {
		t.Fatalf("engine_access setelah ubah harus 2 engine: %v", engines)
	}

	// 4) buat user dengan role di atas
	status, body = do(t, env, admin, "POST", "/api/v1/core/users", map[string]any{
		"name": "Budi PG", "email": "Budi.PG@contoh.id", "password": "rahasia123",
		"work_base_scope_all": true, "role_ids": []int64{int64(roleID)},
	})
	if status != 201 {
		t.Fatalf("buat user status %d body %v", status, body)
	}
	userID := dataMap(t, body)["id"].(float64)

	// 5) cari user huruf kecil (ILIKE) dan is_active boolean
	status, body = do(t, env, admin, "GET", "/api/v1/core/users?search=budi.pg", nil)
	if status != 200 {
		t.Fatalf("cari user status %d body %v", status, body)
	}
	matched := false
	for _, item := range dataList(t, body) {
		row := item.(map[string]any)
		if row["email"] == "budi.pg@contoh.id" {
			matched = true
		}
	}
	if !matched {
		t.Fatal("pencarian user huruf kecil tidak menemukan email")
	}
	status, body = do(t, env, admin, "GET", "/api/v1/core/users/"+fmtID(userID), nil)
	if status != 200 {
		t.Fatalf("detail user status %d", status)
	}
	if active, _ := dataMap(t, body)["is_active"].(bool); !active {
		t.Fatalf("is_active user baru harus true: %v", dataMap(t, body)["is_active"])
	}
}
