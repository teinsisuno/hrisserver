package audit

import (
	"net/http/httptest"
	"testing"
)

func TestFromRequestPrefersForwardedFor(t *testing.T) {
	req := httptest.NewRequest("POST", "/x", nil)
	req.RemoteAddr = "10.0.0.5:54321"
	req.Header.Set("X-Forwarded-For", "203.0.113.7, 10.0.0.1")
	req.Header.Set("User-Agent", "uji/1.0")
	ip, agent := FromRequest(req)
	if ip != "203.0.113.7" {
		t.Fatalf("IP salah: %q", ip)
	}
	if agent != "uji/1.0" {
		t.Fatalf("user agent salah: %q", agent)
	}
}

func TestFromRequestStripsPort(t *testing.T) {
	req := httptest.NewRequest("POST", "/x", nil)
	req.RemoteAddr = "127.0.0.1:1234"
	ip, _ := FromRequest(req)
	if ip != "127.0.0.1" {
		t.Fatalf("port tidak dibuang: %q", ip)
	}
}

func TestMarshalNilAndObject(t *testing.T) {
	value, err := marshal(nil)
	if err != nil || value != nil {
		t.Fatalf("nil harus menjadi NULL: %v %v", value, err)
	}
	value, err = marshal(map[string]any{"code": "A"})
	if err != nil {
		t.Fatal(err)
	}
	if value != `{"code":"A"}` {
		t.Fatalf("JSON tidak sesuai: %v", value)
	}
}

func TestNullableText(t *testing.T) {
	if got := nullableText("   ", 10); got != nil {
		t.Fatalf("teks kosong harus NULL: %v", got)
	}
	if got := nullableText("abcdef", 3); got != "abc" {
		t.Fatalf("teks harus dipotong: %v", got)
	}
}
