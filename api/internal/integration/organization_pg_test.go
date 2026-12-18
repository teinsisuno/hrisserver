package integration

import (
	"testing"

	"github.com/hris-majalengka/api/internal/testdb"
)

func TestOrganizationOnPostgres(t *testing.T) {
	env := testdb.New(t)
	admin := env.Cookie(1)

	status, body := do(t, env, admin, "POST", "/api/v1/core/organization/work-bases", map[string]any{
		"code": "WB-PG", "name": "Work Base PG", "type": "plant", "timezone": "Asia/Jakarta",
		"is_primary": false, "is_active": true, "sort_order": 2,
	})
	if status != 201 {
		t.Fatalf("buat work base status %d body %v", status, body)
	}

	status, body = do(t, env, admin, "GET", "/api/v1/core/organization/work-bases?status=active", nil)
	if status != 200 {
		t.Fatalf("daftar work base status %d", status)
	}
	found := false
	for _, item := range dataList(t, body) {
		if item.(map[string]any)["code"] == "WB-PG" {
			found = true
		}
	}
	if !found {
		t.Fatal("work base WB-PG tidak ada di daftar status active")
	}

	status, _ = do(t, env, admin, "POST", "/api/v1/core/organization/work-bases", map[string]any{
		"code": "WB-PG", "name": "Duplikat", "type": "plant", "timezone": "Asia/Jakarta",
	})
	if status != 409 && status != 422 {
		t.Fatalf("work base duplikat harus 409/422, dapat %d", status)
	}

	status, body = do(t, env, admin, "POST", "/api/v1/core/organization/departments", map[string]any{
		"code": "DIV-PG", "name": "Divisi PG",
	})
	if status != 201 {
		t.Fatalf("buat bagian status %d body %v", status, body)
	}
	parentID := dataMap(t, body)["id"]

	status, body = do(t, env, admin, "POST", "/api/v1/core/organization/departments", map[string]any{
		"code": "SUB-PG", "name": "Sub PG", "parent_id": parentID,
	})
	if status != 201 {
		t.Fatalf("buat sub bagian status %d body %v", status, body)
	}
	childID := dataMap(t, body)["id"]

	status, body = do(t, env, admin, "GET", "/api/v1/core/organization/departments/"+fmtID(childID), nil)
	if status != 200 {
		t.Fatalf("detail bagian status %d", status)
	}
	child := dataMap(t, body)
	if lvl, _ := child["level"].(float64); lvl != 2 {
		t.Fatalf("level anak harus 2, dapat %v", child["level"])
	}
	wantPath := "/" + fmtID(parentID) + "/" + fmtID(childID) + "/"
	if child["path"] != wantPath {
		t.Fatalf("path anak = %v, mau %s", child["path"], wantPath)
	}

	status, body = do(t, env, admin, "POST", "/api/v1/core/organization/positions", map[string]any{
		"code": "POS-PG", "name": "Posisi PG", "department_id": parentID,
	})
	if status != 201 {
		t.Fatalf("buat jabatan status %d body %v", status, body)
	}
	status, body = do(t, env, admin, "POST", "/api/v1/core/organization/salary-grades", map[string]any{
		"code": "G-PG", "name": "Grade PG", "min_salary": 0, "max_salary": 0,
	})
	if status != 201 {
		t.Fatalf("buat golongan status %d body %v", status, body)
	}
	status, _ = do(t, env, admin, "GET", "/api/v1/core/organization/positions", nil)
	if status != 200 {
		t.Fatalf("daftar jabatan status %d", status)
	}
}
