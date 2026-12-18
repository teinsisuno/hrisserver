package organization

import (
	"encoding/json"
	"testing"
)

func TestWorkBaseCodePattern(t *testing.T) {
	valid := []string{"BASE-01", "A1", "GUDANG-TIMUR"}
	for _, code := range valid {
		if !workBaseCodePattern.MatchString(code) {
			t.Fatalf("%q seharusnya sah", code)
		}
	}
	invalid := []string{"", "A", "base-01", "BASE 01", "-BASE", "BASE_01"}
	for _, code := range invalid {
		if workBaseCodePattern.MatchString(code) {
			t.Fatalf("%q seharusnya ditolak", code)
		}
	}
}

func TestDepartmentAndPositionCodePattern(t *testing.T) {
	if !departmentCodePattern.MatchString("HRD") || !departmentCodePattern.MatchString("QA_CTRL") {
		t.Fatal("kode bagian sah harus diterima")
	}
	if departmentCodePattern.MatchString("hrd") || departmentCodePattern.MatchString("HRD!") {
		t.Fatal("kode bagian tidak sah harus ditolak")
	}
	if !positionCodePattern.MatchString("POS-MANAGER") {
		t.Fatal("kode jabatan sah harus diterima")
	}
	if positionCodePattern.MatchString("pos manager") {
		t.Fatal("kode jabatan tidak sah harus ditolak")
	}
	if !salaryGradeCodePattern.MatchString("G1") {
		t.Fatal("kode golongan sah harus diterima")
	}
	if salaryGradeCodePattern.MatchString("g1") {
		t.Fatal("kode golongan huruf kecil harus ditolak")
	}
}

func TestStatusClauseUsesAlias(t *testing.T) {
	got, ok := statusClause("w", "active")
	if !ok || got != " AND w.is_active = TRUE" {
		t.Fatalf("status aktif salah: %q", got)
	}
	got, ok = statusClause("d", " INACTIVE ")
	if !ok || got != " AND d.is_active = FALSE" {
		t.Fatalf("status nonaktif salah: %q", got)
	}
	if _, ok := statusClause("w", "semua"); ok {
		t.Fatal("status tak dikenal harus ditolak")
	}
}

func TestLikePatternEscapesWildcards(t *testing.T) {
	got := likePattern(`a%b_c\d`)
	want := `%a\%b\_c\\d%`
	if got != want {
		t.Fatalf("escape LIKE salah: dapat %q, mau %q", got, want)
	}
}

func TestNullableIntDistinguishesAbsentAndNull(t *testing.T) {
	var absent struct {
		ParentID nullableInt `json:"parent_id"`
	}
	if err := json.Unmarshal([]byte(`{}`), &absent); err != nil {
		t.Fatal(err)
	}
	if absent.ParentID.Set {
		t.Fatal("field yang tidak dikirim tidak boleh dianggap diisi")
	}

	var body struct {
		ParentID nullableInt `json:"parent_id"`
	}
	if err := json.Unmarshal([]byte(`{"parent_id":null}`), &body); err != nil {
		t.Fatal(err)
	}
	if !body.ParentID.Set || body.ParentID.Value != nil {
		t.Fatal("null harus dianggap dikirim dan kosong")
	}

	var value struct {
		ParentID nullableInt `json:"parent_id"`
	}
	if err := json.Unmarshal([]byte(`{"parent_id":7}`), &value); err != nil {
		t.Fatal(err)
	}
	if !value.ParentID.Set || value.ParentID.Value == nil || *value.ParentID.Value != 7 {
		t.Fatal("angka harus tersimpan")
	}
}

func TestNullableFloatParsesNumbersAndNull(t *testing.T) {
	var body struct {
		Latitude nullableFloat `json:"latitude"`
	}
	if err := json.Unmarshal([]byte(`{"latitude":-6.8}`), &body); err != nil {
		t.Fatal(err)
	}
	if !body.Latitude.Set || body.Latitude.Value == nil || *body.Latitude.Value != -6.8 {
		t.Fatal("lintang tidak terbaca")
	}
	if err := json.Unmarshal([]byte(`{"latitude":null}`), &body); err != nil {
		t.Fatal(err)
	}
	if !body.Latitude.Set || body.Latitude.Value != nil {
		t.Fatal("null harus menghasilkan nilai kosong yang eksplisit")
	}
}

func TestWorkBaseTypes(t *testing.T) {
	for _, kind := range []string{"plant", "office", "warehouse", "client", "other"} {
		if !workBaseTypes[kind] {
			t.Fatalf("tipe %q harus dikenal", kind)
		}
	}
	if workBaseTypes["rumah"] {
		t.Fatal("tipe tak dikenal harus ditolak")
	}
}
