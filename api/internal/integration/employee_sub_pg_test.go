package integration

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hris-majalengka/api/internal/testdb"
)

func TestEmployeeSubResourcesAndExportOnPostgres(t *testing.T) {
	env := testdb.New(t)
	admin := env.Cookie(1)
	empID := createEmployeeForTest(t, env, admin, "EMP-PG-2", "3201010101010002", "Siti Aminah")
	base := "/api/v1/core/employees/" + fmtID(empID)

	// Keluarga: child, spouse, parent → urutan tampil harus spouse, child, parent.
	for _, fam := range []map[string]any{
		{"relation": "child", "name": "Ani", "gender": "P"},
		{"relation": "spouse", "name": "Siti", "gender": "P"},
		{"relation": "parent", "name": "Joko", "gender": "L"},
	} {
		status, body := do(t, env, admin, "POST", base+"/families", fam)
		if status != 201 {
			t.Fatalf("buat keluarga status %d body %v", status, body)
		}
	}
	status, body := do(t, env, admin, "GET", base+"/families", nil)
	if status != 200 {
		t.Fatalf("daftar keluarga status %d body %v", status, body)
	}
	list := dataList(t, body)
	if len(list) != 3 {
		t.Fatalf("jumlah keluarga = %d, mau 3", len(list))
	}
	wantOrder := []string{"spouse", "child", "parent"}
	for i, want := range wantOrder {
		if got := list[i].(map[string]any)["relation"]; got != want {
			t.Fatalf("urutan keluarga[%d] = %v, mau %s", i, got, want)
		}
	}

	// Riwayat pekerjaan & papan penempatan.
	status, body = do(t, env, admin, "GET", base+"/work-histories", nil)
	if status != 200 || len(dataList(t, body)) == 0 {
		t.Fatalf("riwayat pekerjaan status %d body %v", status, body)
	}
	status, _ = do(t, env, admin, "GET", "/api/v1/core/employees/placement", nil)
	if status != 200 {
		t.Fatalf("papan penempatan status %d", status)
	}

	// Dokumen: tanam baris langsung untuk menguji pembacaan tanggal.
	if _, err := env.DB.Exec(`INSERT INTO employee_documents
		(uuid, employee_id, document_type, title, file_path, file_name, issue_date)
		VALUES (gen_random_uuid()::text, $1, 'ktp', 'KTP', 'employees/ktp.pdf', 'ktp.pdf', DATE '2026-01-15')`,
		int64(empID.(float64))); err != nil {
		t.Fatalf("seed dokumen: %v", err)
	}
	status, body = do(t, env, admin, "GET", base+"/documents", nil)
	if status != 200 {
		t.Fatalf("daftar dokumen status %d body %v", status, body)
	}
	docs := dataList(t, body)
	if len(docs) != 1 || docs[0].(map[string]any)["issue_date"] != "2026-01-15" {
		t.Fatalf("dokumen/tanggal salah: %v", docs)
	}

	// Detail karyawan memuat date_of_birth YYYY-MM-DD.
	status, body = do(t, env, admin, "GET", base, nil)
	if status != 200 {
		t.Fatalf("detail karyawan status %d", status)
	}
	profile, _ := dataMap(t, body)["profile"].(map[string]any)
	if profile["date_of_birth"] != "1990-05-17" {
		t.Fatalf("date_of_birth = %v, mau 1990-05-17", profile["date_of_birth"])
	}

	// Ekspor CSV memuat karyawan dan tanggal berformat YYYY-MM-DD.
	req := httptest.NewRequest("GET", "/api/v1/core/employees/export", nil)
	req.Header.Set("Cookie", "hris_session="+admin)
	rec := httptest.NewRecorder()
	env.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("ekspor status %d body %s", rec.Code, rec.Body.String())
	}
	csvBody := rec.Body.String()
	if !strings.Contains(csvBody, "EMP-PG-2") || !strings.Contains(csvBody, "1990-05-17") {
		t.Fatalf("isi ekspor tidak memuat data karyawan: %s", csvBody)
	}
}
