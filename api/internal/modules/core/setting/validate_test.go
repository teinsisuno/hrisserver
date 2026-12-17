package setting

import (
	"strings"
	"testing"
)

func strptr(value string) *string { return &value }

// columnsToMap menyederhanakan pemeriksaan hasil normalisasi.
func columnsToMap(cols []column) map[string]any {
	out := make(map[string]any, len(cols))
	for _, col := range cols {
		out[col.Name] = col.Value
	}
	return out
}

func TestNormalizeBranchValid(t *testing.T) {
	cols, fields := normalizeBranch(branchUpdate{
		Name:     strptr("  Cabang Majalengka  "),
		Timezone: strptr("Asia/Jakarta"),
		Address:  strptr("Jl. Raya No. 1"),
		Phone:    strptr("(0233) 123-456"),
		Email:    strptr("hr@contoh.co.id"),
		Website:  strptr("https://contoh.co.id"),
		NPWP:     strptr("01.234.567.8-901.000"),
	})
	if len(fields) != 0 {
		t.Fatalf("tidak boleh ada error, dapat %v", fields)
	}
	if len(cols) != 7 {
		t.Fatalf("harus 7 kolom, dapat %d", len(cols))
	}
	got := columnsToMap(cols)
	if got["name"] != "Cabang Majalengka" {
		t.Errorf("nama tidak dipangkas: %v", got["name"])
	}
	if got["npwp"] != "012345678901000" {
		t.Errorf("NPWP harus angka saja, dapat %v", got["npwp"])
	}
	if got["email"] != "hr@contoh.co.id" {
		t.Errorf("email berubah: %v", got["email"])
	}
}

func TestNormalizeBranchOnlySentFields(t *testing.T) {
	cols, fields := normalizeBranch(branchUpdate{Name: strptr("Cabang")})
	if len(fields) != 0 {
		t.Fatalf("tidak boleh ada error, dapat %v", fields)
	}
	if len(cols) != 1 || cols[0].Name != "name" {
		t.Fatalf("hanya name yang boleh berubah, dapat %v", cols)
	}
}

func TestNormalizeBranchEmptyToNull(t *testing.T) {
	cols, fields := normalizeBranch(branchUpdate{Address: strptr("   "), Email: strptr(""), NPWP: strptr("")})
	if len(fields) != 0 {
		t.Fatalf("tidak boleh ada error, dapat %v", fields)
	}
	for _, col := range cols {
		if col.Value != nil {
			t.Errorf("%s harus NULL, dapat %#v", col.Name, col.Value)
		}
	}
}

func TestNormalizeBranchRejectsBadValues(t *testing.T) {
	cases := []struct {
		name  string
		input branchUpdate
		field string
	}{
		{"nama kosong", branchUpdate{Name: strptr("   ")}, "name"},
		{"nama perusahaan kosong", branchUpdate{CompanyName: strptr("   ")}, "company_name"},
		{"zona waktu asing", branchUpdate{Timezone: strptr("Mars/Olympus")}, "timezone"},
		{"zona waktu kosong", branchUpdate{Timezone: strptr("")}, "timezone"},
		{"email salah", branchUpdate{Email: strptr("bukan-email")}, "email"},
		{"email dengan nama", branchUpdate{Email: strptr("Budi <budi@contoh.id>")}, "email"},
		{"situs tanpa skema", branchUpdate{Website: strptr("contoh.co.id")}, "website"},
		{"situs bukan http", branchUpdate{Website: strptr("ftp://contoh.co.id")}, "website"},
		{"telepon berhuruf", branchUpdate{Phone: strptr("0233-abc")}, "phone"},
		{"npwp terlalu pendek", branchUpdate{NPWP: strptr("1234")}, "npwp"},
		{"npwp berhuruf", branchUpdate{NPWP: strptr("01234567890100A")}, "npwp"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			_, fields := normalizeBranch(test.input)
			if fields[test.field] == "" {
				t.Fatalf("field %q harus dilaporkan, dapat %v", test.field, fields)
			}
		})
	}
}

func TestNormalizeBranchLengthLimits(t *testing.T) {
	_, fields := normalizeBranch(branchUpdate{
		Name:          strptr(strings.Repeat("a", maxNameLen+1)),
		CompanyName:   strptr(strings.Repeat("a", maxNameLen+1)),
		Address:       strptr(strings.Repeat("a", maxAddressLen+1)),
		Phone:         strptr(strings.Repeat("1", maxPhoneLen+1)),
		PicName:       strptr(strings.Repeat("a", maxNameLen+1)),
		HRManagerName: strptr(strings.Repeat("a", maxNameLen+1)),
	})
	for _, field := range []string{"name", "company_name", "address", "phone", "pic_name", "hr_manager_name"} {
		if fields[field] == "" {
			t.Errorf("field %q harus ditolak karena kepanjangan", field)
		}
	}
}

func TestNormalizeBranchSignatories(t *testing.T) {
	cols, fields := normalizeBranch(branchUpdate{
		PicName:       strptr("  Budi Santoso  "),
		HRManagerName: strptr("   "),
	})
	if len(fields) != 0 {
		t.Fatalf("tidak boleh ada error, dapat %v", fields)
	}
	got := columnsToMap(cols)
	if got["pic_name"] != "Budi Santoso" {
		t.Errorf("nama PIC harus dipangkas, dapat %#v", got["pic_name"])
	}
	if got["hr_manager_name"] != nil {
		t.Errorf("nama HR Manager kosong harus NULL, dapat %#v", got["hr_manager_name"])
	}
}

func TestNormalizeNPWP(t *testing.T) {
	cases := []struct {
		input string
		want  string
		ok    bool
	}{
		{"01.234.567.8-901.000", "012345678901000", true},
		{"0123456789010000", "0123456789010000", true},
		{" 01 234 567 8 901 000 ", "012345678901000", true},
		{"01234567890100", "", false},
		{"01234567890100000", "", false},
		{"0123/4567", "", false},
	}
	for _, test := range cases {
		got, ok := normalizeNPWP(test.input)
		if ok != test.ok || got != test.want {
			t.Errorf("normalizeNPWP(%q) = %q,%v; ingin %q,%v", test.input, got, ok, test.want, test.ok)
		}
	}
}

func TestStoredURL(t *testing.T) {
	cases := map[string]string{
		"":                    "",
		"branch/logo-1.png":   "/storage/branch/logo-1.png",
		"/branch/logo-2.jpg":  "/storage/branch/logo-2.jpg",
		"branch\\logo-3.webp": "/storage/branch/logo-3.webp",
	}
	for input, want := range cases {
		if got := storedURL(input); got != want {
			t.Errorf("storedURL(%q) = %q; ingin %q", input, got, want)
		}
	}
}

func TestBuildInfoFallback(t *testing.T) {
	// Tanpa riwayat VCS versi harus "dev", bukan string kosong.
	version, _, _ := buildInfo()
	if version == "" {
		t.Fatal("versi tidak boleh kosong")
	}
}
