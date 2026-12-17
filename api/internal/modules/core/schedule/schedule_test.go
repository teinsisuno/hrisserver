package schedule

import "testing"

func TestCalendarCodePattern(t *testing.T) {
	for _, code := range []string{"CAL-2025", "CAL-2026", "KERJA_2026"} {
		if !calendarCodePattern.MatchString(code) {
			t.Fatalf("%q seharusnya sah", code)
		}
	}
	for _, code := range []string{"", "C", "cal-2026", "CAL 2026", "-CAL"} {
		if calendarCodePattern.MatchString(code) {
			t.Fatalf("%q seharusnya ditolak", code)
		}
	}
}

func TestNormalizeWeekendDays(t *testing.T) {
	got, message := normalizeWeekendDays([]int{7, 6})
	if message != "" {
		t.Fatalf("hari sah harus diterima: %q", message)
	}
	if len(got) != 2 || got[0] != 6 || got[1] != 7 {
		t.Fatalf("hari harus diurutkan: %v", got)
	}

	if _, message := normalizeWeekendDays([]int{6, 6}); message == "" {
		t.Fatal("duplikat harus ditolak")
	}
	if _, message := normalizeWeekendDays([]int{0}); message == "" {
		t.Fatal("hari 0 harus ditolak")
	}
	if _, message := normalizeWeekendDays([]int{8}); message == "" {
		t.Fatal("hari 8 harus ditolak")
	}
	if _, message := normalizeWeekendDays([]int{1, 2, 3, 4, 5, 6, 7, 1}); message == "" {
		t.Fatal("lebih dari 7 hari harus ditolak")
	}
	if days, message := normalizeWeekendDays([]int{}); message != "" || len(days) != 0 {
		t.Fatalf("daftar kosong harus sah: %v %q", days, message)
	}
}

func TestDecodeDaysFallsBackToSunday(t *testing.T) {
	if got := decodeDays(nil, []int{7}); len(got) != 1 || got[0] != 7 {
		t.Fatalf("nilai kosong harus jatuh ke Minggu: %v", got)
	}
	if got := decodeDays([]byte(`bukan-json`), []int{7}); len(got) != 1 || got[0] != 7 {
		t.Fatalf("JSON rusak harus jatuh ke Minggu: %v", got)
	}
	if got := decodeDays([]byte(`[5]`), []int{7}); len(got) != 1 || got[0] != 5 {
		t.Fatalf("JSON sah harus dibaca: %v", got)
	}
	if got := decodeDays([]byte(`[]`), []int{}); len(got) != 0 {
		t.Fatalf("daftar kosong harus tetap kosong: %v", got)
	}
}

func TestHolidayTypes(t *testing.T) {
	for _, kind := range []string{"nasional", "cuti_bersama", "perusahaan", "lainnya"} {
		if !holidayTypes[kind] {
			t.Fatalf("jenis %q harus dikenal", kind)
		}
	}
	if holidayTypes["libur"] {
		t.Fatal("jenis tak dikenal harus ditolak")
	}
}
