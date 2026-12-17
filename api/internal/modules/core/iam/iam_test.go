package iam

import "testing"

func TestNormalizeEngines(t *testing.T) {
	if _, ok := normalizeEngines(nil); ok {
		t.Fatal("daftar engine kosong harus ditolak")
	}
	if _, ok := normalizeEngines([]string{"core", "mobile"}); ok {
		t.Fatal("engine tidak dikenal harus ditolak")
	}
	got, ok := normalizeEngines([]string{"Core", "core", " supervisor "})
	if !ok {
		t.Fatal("engine sah harus diterima")
	}
	if len(got) != 2 || got[0] != "core" || got[1] != "supervisor" {
		t.Fatalf("engine harus dinormalkan dan diunikkan, dapat %v", got)
	}
}

func TestRoleCodePattern(t *testing.T) {
	valid := []string{"hrmanager", "sup.setting", "kasbon_2", "ab"}
	for _, code := range valid {
		if !roleCodePattern.MatchString(code) {
			t.Fatalf("kode %q seharusnya sah", code)
		}
	}
	invalid := []string{"", "a", "HRManager", "1kasbon", "kas bon", "kasbon!"}
	for _, code := range invalid {
		if roleCodePattern.MatchString(code) {
			t.Fatalf("kode %q seharusnya ditolak", code)
		}
	}
}

func TestNormalizeMatrixKeepsActionRule(t *testing.T) {
	catalog := map[string]catalogItem{
		"employee":         {Resource: "employee", Mode: "full"},
		"employee.import":  {Resource: "employee.import", Mode: "action", ActionBit: "create"},
		"payroll.run.lock": {Resource: "payroll.run.lock", Mode: "action", ActionBit: "update"},
	}

	items, unknown := normalizeMatrix(catalog, []matrixItem{
		{Resource: "employee", V: true, C: true, U: false, D: false},
		// Klien mengirim V=false + C/U sembarang; server wajib memperbaikinya.
		{Resource: "employee.import", V: false, C: true, U: true, D: true},
		{Resource: "payroll.run.lock", V: false, C: false, U: false, D: false},
		{Resource: "employee.import", V: true, C: true}, // duplikat: yang terakhir menang
		{Resource: "tidak.ada"},
	})
	if len(unknown) != 1 || unknown[0] != "tidak.ada" {
		t.Fatalf("resource tak dikenal harus dilaporkan, dapat %v", unknown)
	}
	if len(items) != 3 {
		t.Fatalf("duplikat harus digabung, dapat %d item", len(items))
	}

	byID := map[string]matrixItem{}
	for _, item := range items {
		byID[item.Resource] = item
	}

	employee := byID["employee"]
	if !employee.V || !employee.C || employee.U || employee.D {
		t.Fatalf("resource data harus disimpan apa adanya, dapat %+v", employee)
	}

	impor := byID["employee.import"]
	if !impor.V || !impor.C || impor.U || impor.D {
		t.Fatalf("resource aksi harus V=1 dan hanya bit aksinya, dapat %+v", impor)
	}

	lock := byID["payroll.run.lock"]
	if !lock.V || lock.C || !lock.U || lock.D {
		t.Fatalf("aksi update harus menjadi U saja, dapat %+v", lock)
	}
}

func TestPaginationMeta(t *testing.T) {
	page := pagination{Page: 2, PerPage: 20, Offset: 20}
	meta := page.meta(45)
	if meta["last_page"] != 3 || meta["total"] != 45 || meta["page"] != 2 {
		t.Fatalf("meta paginasi salah: %+v", meta)
	}
	if got := (pagination{Page: 1, PerPage: 20}).meta(0); got["last_page"] != 1 {
		t.Fatalf("total 0 harus tetap 1 halaman, dapat %+v", got)
	}
}
