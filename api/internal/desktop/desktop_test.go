package desktop

import "testing"

func TestValidateURL(t *testing.T) {
	for _, ok := range []string{"http://127.0.0.1:8091/", "https://hris.local/"} {
		if err := ValidateURL(ok); err != nil {
			t.Fatalf("%q harus sah: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "file:///etc/passwd", "javascript:alert(1)", "127.0.0.1:8091"} {
		if err := ValidateURL(bad); err == nil {
			t.Fatalf("%q harus ditolak", bad)
		}
	}
}
