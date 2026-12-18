package employee

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestContractStatusFollowsDates(t *testing.T) {
	loc := time.FixedZone("WIB", 7*60*60)
	now := time.Now().In(loc)
	day := func(offset int) sql.NullTime {
		return sql.NullTime{Valid: true, Time: now.AddDate(0, 0, offset)}
	}
	cases := []struct {
		name   string
		end    sql.NullTime
		stored sql.NullString
		want   string
	}{
		{"aktif", day(200), sql.NullString{}, "active"},
		{"segera berakhir", day(30), sql.NullString{}, "expiring_soon"},
		{"berakhir", day(-1), sql.NullString{}, "expired"},
		{"tanpa akhir", sql.NullTime{}, sql.NullString{}, "active"},
		{"dihentikan menang", day(200), sql.NullString{Valid: true, String: "terminated"}, "terminated"},
	}
	for _, test := range cases {
		if got := contractStatus(test.end, test.stored, loc); got != test.want {
			t.Errorf("%s: dapat %q, ingin %q", test.name, got, test.want)
		}
	}
}

func TestNormalizeHeader(t *testing.T) {
	cases := map[string]string{
		"\ufeffEmployee Code": "employee_code",
		"  NIK  ":             "nik",
		"work_base_code":      "work_base_code",
	}
	for input, want := range cases {
		if got := normalizeHeader(input); got != want {
			t.Errorf("%q: dapat %q, ingin %q", input, got, want)
		}
	}
}

func TestPrivatePathRejectsOutside(t *testing.T) {
	h := &handler{}
	cases := map[string]bool{
		"private/employees/1/photo/a.jpg": true,
		"/private/employees/1/doc.pdf":    true,
		"public/logo.png":                 false,
		"private/../../etc/passwd":        false,
	}
	for input, ok := range cases {
		_, err := h.privatePath(input)
		if ok && err != nil {
			t.Errorf("%q seharusnya diterima: %v", input, err)
		}
		if !ok && err == nil {
			t.Errorf("%q seharusnya ditolak", input)
		}
	}
}

func TestSafeFileName(t *testing.T) {
	cases := map[string]string{
		`C:\fakepath\ktp.jpg`: "ktp.jpg",
		`"jahat".pdf`:         "jahat.pdf",
		"":                    "",
	}
	for input, want := range cases {
		if got := safeFileName(input); got != want {
			t.Errorf("%q: dapat %q, ingin %q", input, got, want)
		}
	}
}

func TestDuplicateField(t *testing.T) {
	cases := map[string]string{
		"employees_code_unique": "employee_code",
		"employees_nip_unique":  "nip",
		"employees_nik_unique":  "nik",
	}
	for constraint, want := range cases {
		err := &pgconn.PgError{Code: "23505", ConstraintName: constraint}
		field, ok := duplicateField(err)
		if !ok || field != want {
			t.Errorf("%s: dapat %q/%v, ingin %q", constraint, field, ok, want)
		}
	}
	if _, ok := duplicateField(errors.New("lainnya")); ok {
		t.Error("error lain tidak boleh dianggap duplikat")
	}
	if _, ok := duplicateField(&pgconn.PgError{Code: "23505", ConstraintName: "lain"}); ok {
		t.Error("constraint lain tidak boleh dianggap duplikat karyawan")
	}
}

func TestParseDate(t *testing.T) {
	if _, ok := parseDate("2026-12-01"); !ok {
		t.Error("tanggal sah ditolak")
	}
	if _, ok := parseDate("2026-13-01"); ok {
		t.Error("tanggal tidak sah diterima")
	}
	if _, ok := parseDate(""); ok {
		t.Error("tanggal kosong diterima")
	}
}
