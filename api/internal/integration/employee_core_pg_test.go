package integration

import (
	"fmt"
	"testing"

	"github.com/hris-majalengka/api/internal/testdb"
)

// employeeFixture membuat work base, bagian, jabatan lewat API dan
// mengembalikan id-idnya untuk uji karyawan.
func employeeFixture(t *testing.T, env *testdb.Env, admin, suffix string) (workBaseID, deptID, posID any) {
	t.Helper()
	status, body := do(t, env, admin, "GET", "/api/v1/core/organization/work-bases", nil)
	if status != 200 {
		t.Fatalf("ambil work base status %d", status)
	}
	list := dataList(t, body)
	if len(list) == 0 {
		t.Fatal("work base bawaan tidak ada")
	}
	workBaseID = list[0].(map[string]any)["id"]

	status, body = do(t, env, admin, "POST", "/api/v1/core/organization/departments", map[string]any{
		"code": "DIV-EMP-" + suffix, "name": "Divisi Karyawan " + suffix,
	})
	if status != 201 {
		t.Fatalf("buat bagian fixture status %d body %v", status, body)
	}
	deptID = dataMap(t, body)["id"]

	status, body = do(t, env, admin, "POST", "/api/v1/core/organization/positions", map[string]any{
		"code": "POS-EMP-" + suffix, "name": "Posisi Karyawan " + suffix, "department_id": deptID,
	})
	if status != 201 {
		t.Fatalf("buat jabatan fixture status %d body %v", status, body)
	}
	posID = dataMap(t, body)["id"]
	return workBaseID, deptID, posID
}

func createEmployeeForTest(t *testing.T, env *testdb.Env, admin, code, nik, name string) any {
	t.Helper()
	workBaseID, deptID, posID := employeeFixture(t, env, admin, code)
	status, body := do(t, env, admin, "POST", "/api/v1/core/employees", map[string]any{
		"employee": map[string]any{
			"employee_code": code, "nip": "NIP-" + code, "nik": nik, "name": name,
		},
		"profile": map[string]any{
			"gender": "L", "place_of_birth": "Majalengka", "date_of_birth": "1990-05-17",
			"religion": "islam", "marital_status": "single", "ptkp": "K0", "bank_name": "BCA",
		},
		"placement": map[string]any{
			"work_base_id": workBaseID, "department_id": deptID, "position_id": posID,
			"employment_status": "contract", "contract_type": "pkwt", "payroll_cycle": "monthly",
			"start_date": "2026-12-01",
		},
	})
	if status != 201 {
		t.Fatalf("buat karyawan status %d body %v", status, body)
	}
	return dataMap(t, body)["id"]
}

func TestEmployeeCoreOnPostgres(t *testing.T) {
	env := testdb.New(t)
	admin := env.Cookie(1)

	empID := createEmployeeForTest(t, env, admin, "EMP-PG-1", "3201010101010001", "Budi Santoso")

	status, body := do(t, env, admin, "GET", "/api/v1/core/employees?search=budi", nil)
	if status != 200 {
		t.Fatalf("cari karyawan status %d body %v", status, body)
	}
	found := false
	for _, item := range dataList(t, body) {
		if item.(map[string]any)["employee_code"] == "EMP-PG-1" {
			found = true
		}
	}
	if !found {
		t.Fatal("pencarian huruf kecil tidak menemukan EMP-PG-1")
	}

	status, body = do(t, env, admin, "GET", "/api/v1/core/employees/"+fmtID(empID), nil)
	if status != 200 {
		t.Fatalf("detail karyawan status %d body %v", status, body)
	}
	if dataMap(t, body)["name"] != "Budi Santoso" {
		t.Fatalf("nama salah: %v", dataMap(t, body)["name"])
	}

	// NIK ganda → 422 fields.nik, bukan 500
	workBaseID, deptID, posID := employeeFixture(t, env, admin, "DUP")
	status, body = do(t, env, admin, "POST", "/api/v1/core/employees", map[string]any{
		"employee": map[string]any{"name": "Duplikat NIK", "nik": "3201010101010001"},
		"placement": map[string]any{
			"work_base_id": workBaseID, "department_id": deptID, "position_id": posID,
			"employment_status": "contract", "contract_type": "pkwt", "payroll_cycle": "monthly",
			"start_date": "2026-12-01",
		},
	})
	if status != 422 {
		t.Fatalf("NIK ganda harus 422, dapat %d body %v", status, body)
	}
	errObj, _ := body["error"].(map[string]any)
	fields, _ := errObj["fields"].(map[string]any)
	if fields["nik"] == nil {
		t.Fatalf("error.fields.nik tidak ada: %v", body)
	}

	status, body = do(t, env, admin, "GET", "/api/v1/core/employees/stats", nil)
	if status != 200 {
		t.Fatalf("stats status %d body %v", status, body)
	}
	stats := dataMap(t, body)
	if total, _ := stats["total"].(float64); total < 1 {
		t.Fatalf("stats.total = %v, mau >= 1", stats["total"])
	}

	status, body = do(t, env, admin, "PATCH", fmt.Sprintf("/api/v1/core/employees/%s/status", fmtID(empID)), map[string]any{
		"is_active": false,
	})
	if status != 200 {
		t.Fatalf("ubah status karyawan %d body %v", status, body)
	}
}
