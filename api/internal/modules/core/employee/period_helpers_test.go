package employee

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestContractEndDateClampsToMonthEnd(t *testing.T) {
	cases := []struct {
		start  string
		months int
		want   string
	}{
		{"2026-01-31", 1, "2026-02-28"},
		{"2026-01-15", 3, "2026-04-15"},
		{"2024-02-29", 12, "2025-02-28"},
		{"2026-12-31", 2, "2027-02-28"},
	}
	for _, test := range cases {
		got, err := contractEndDate(test.start, test.months)
		if err != nil {
			t.Fatalf("%s + %d: %v", test.start, test.months, err)
		}
		if got != test.want {
			t.Errorf("%s + %d bulan = %s, mau %s", test.start, test.months, got, test.want)
		}
	}
	if _, err := contractEndDate("2026-01-01", 0); err == nil {
		t.Error("durasi 0 harus ditolak")
	}
}

func TestResolveTenureStart(t *testing.T) {
	if got := resolveTenureStart("2020-01-01", "2021-01-01", "promotion", "2027-01-01"); got != "2020-01-01" {
		t.Errorf("promosi harus meneruskan masa kerja, dapat %s", got)
	}
	if got := resolveTenureStart("2020-01-01", "2021-01-01", "rehire", "2027-01-01"); got != "2027-01-01" {
		t.Errorf("rehire harus mereset masa kerja, dapat %s", got)
	}
	if got := resolveTenureStart("", "2021-01-01", "rotation", "2027-01-01"); got != "2021-01-01" {
		t.Errorf("tenure kosong memakai start periode, dapat %s", got)
	}
}

func TestPeriodFitsEffective(t *testing.T) {
	if err := periodFitsEffective("2026-01-01", "", "2026-01-02", false); err != nil {
		t.Errorf("tanggal setelah mulai harus sah: %v", err)
	}
	if err := periodFitsEffective("2026-01-01", "", "2026-01-01", false); err == nil {
		t.Error("tanggal sama dengan mulai harus ditolak untuk pergerakan")
	}
	if err := periodFitsEffective("2026-01-01", "", "2026-01-01", true); err != nil {
		t.Errorf("tanggal sama dengan mulai boleh untuk pengakhiran: %v", err)
	}
	if err := periodFitsEffective("2026-01-01", "2026-12-31", "2027-01-01", false); err == nil {
		t.Error("tanggal setelah periode berakhir harus ditolak")
	}
	if err := periodFitsEffective("2026-01-01", "2026-12-31", "2025-12-31", true); err == nil {
		t.Error("tanggal sebelum mulai harus ditolak")
	}
	var fe *workFieldError
	if err := periodFitsEffective("2026-01-01", "", "2026-01-01", false); !errors.As(err, &fe) || fe.field != "effective_date" {
		t.Errorf("error harus menunjuk field effective_date, dapat %v", err)
	}
}

func TestEndOfMonthAndAddDays(t *testing.T) {
	if got := endOfMonth("2026-02-10"); got != "2026-02-28" {
		t.Errorf("endOfMonth = %s", got)
	}
	if got := endOfMonth("2024-02-01"); got != "2024-02-29" {
		t.Errorf("endOfMonth kabisat = %s", got)
	}
	if got := addDays("2026-03-01", -1); got != "2026-02-28" {
		t.Errorf("addDays = %s", got)
	}
}

func TestNullableStringDistinguishesUnsetAndNull(t *testing.T) {
	var body struct {
		A nullableString `json:"a"`
		B nullableString `json:"b"`
		C nullableString `json:"c"`
	}
	if err := json.Unmarshal([]byte(`{"a":null,"c":"  isi  "}`), &body); err != nil {
		t.Fatal(err)
	}
	if !body.A.Set || body.A.Value != nil || body.A.Any() != nil {
		t.Errorf("a harus null yang di-set: %+v", body.A)
	}
	if body.B.Set {
		t.Errorf("b tidak dikirim, Set harus false: %+v", body.B)
	}
	if body.C.Any() != "isi" {
		t.Errorf("c = %v", body.C.Any())
	}
}
