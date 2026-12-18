//go:build windows

package desktop

import "testing"

func TestWebViewDataPathUniquePerProcess(t *testing.T) {
	a := webviewDataPath(100, `C:\Users\U\AppData\Local`)
	b := webviewDataPath(200, `C:\Users\U\AppData\Local`)
	if a == b || a == "" || b == "" {
		t.Fatalf("data path harus unik per PID: %q vs %q", a, b)
	}
}
