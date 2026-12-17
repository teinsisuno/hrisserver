package pagesetting

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNormalizePageKey(t *testing.T) {
	valid := map[string]string{
		"core.platform.pengguna":   "core.platform.pengguna",
		"admin.dashboard":          "admin.dashboard",
		"a":                        "a",
		"x-y_z.1":                  "x-y_z.1",
		"  core.setting.instalasi": "core.setting.instalasi",
		"core.platform.pengguna\n": "core.platform.pengguna",
	}
	for input, want := range valid {
		got, ok := normalizePageKey(input)
		if !ok || got != want {
			t.Errorf("normalizePageKey(%q) = %q,%v; ingin %q,true", input, got, ok, want)
		}
	}

	invalid := []string{
		"",
		"   ",
		"Core.Platform",          // huruf besar
		"-abc",                   // diawali tanda hubung
		".abc",                   // diawali titik
		"a b",                    // spasi
		"core/../lain",           // garis miring
		strings.Repeat("a", 151), // kepanjangan
	}
	for _, input := range invalid {
		if _, ok := normalizePageKey(input); ok {
			t.Errorf("normalizePageKey(%q) harus ditolak", input)
		}
	}
}

func TestValidateSettingsAcceptsObject(t *testing.T) {
	got, message := validateSettings(json.RawMessage(`{"columns":["nama","email"],"per_page":25}`))
	if message != "" {
		t.Fatalf("tidak boleh ada error, dapat %q", message)
	}
	if string(got) != `{"columns":["nama","email"],"per_page":25}` {
		t.Errorf("nilai berubah: %s", got)
	}
}

func TestValidateSettingsCompactsWhitespace(t *testing.T) {
	got, message := validateSettings(json.RawMessage("{\n  \"a\": 1,\n  \"b\": [2, 3]\n}"))
	if message != "" {
		t.Fatalf("tidak boleh ada error, dapat %q", message)
	}
	if string(got) != `{"a":1,"b":[2,3]}` {
		t.Errorf("tidak dipadatkan: %s", got)
	}
}

func TestValidateSettingsRejectsNonObject(t *testing.T) {
	cases := []string{
		``,
		`   `,
		`[]`,
		`[1,2]`,
		`null`,
		`"teks"`,
		`123`,
		`true`,
		`{"a":1`,
	}
	for _, input := range cases {
		if _, message := validateSettings(json.RawMessage(input)); message == "" {
			t.Errorf("validateSettings(%q) harus ditolak", input)
		}
	}
}

func TestValidateSettingsSizeLimit(t *testing.T) {
	// Objek sah yang melewati batas harus ditolak.
	big := `{"catatan":"` + strings.Repeat("a", maxSettingsBytes) + `"}`
	if _, message := validateSettings(json.RawMessage(big)); !strings.Contains(message, "16 KB") {
		t.Errorf("harus ditolak karena ukuran, dapat %q", message)
	}

	// Tepat di bawah batas harus lolos.
	fits := `{"catatan":"` + strings.Repeat("a", maxSettingsBytes-20) + `"}`
	if _, message := validateSettings(json.RawMessage(fits)); message != "" {
		t.Errorf("nilai di bawah batas harus lolos, dapat %q", message)
	}
}
