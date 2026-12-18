package reference

import "testing"

func TestItemCodePatternAllowsLegacyShiftCodes(t *testing.T) {
	for _, code := range []string{"P", "P1", "ML4", "employment_status", "ref_01"} {
		if !itemCodePattern.MatchString(code) {
			t.Fatalf("%q seharusnya sah", code)
		}
	}
	for _, code := range []string{"", "a-b", "a b", "-awal"} {
		if itemCodePattern.MatchString(code) {
			t.Fatalf("%q seharusnya ditolak", code)
		}
	}
}

func TestItemColors(t *testing.T) {
	for _, color := range []string{"primary", "success", "warning", "danger", "info", "neutral"} {
		if !itemColors[color] {
			t.Fatalf("warna %q harus dikenal", color)
		}
	}
	if itemColors["ungu"] {
		t.Fatal("warna tak dikenal harus ditolak")
	}
}

func TestStatusClauseReferenceAlias(t *testing.T) {
	got, ok := statusClause("i", "active")
	if !ok || got != " AND i.is_active = TRUE" {
		t.Fatalf("status aktif salah: %q", got)
	}
	if _, ok := statusClause("i", "lain"); ok {
		t.Fatal("status tak dikenal harus ditolak")
	}
}
