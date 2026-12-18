// Package desktop membuka jendela WebView yang menunjuk UI HRIS lokal.
// Implementasi berbeda per OS (lihat file window_*.go).
package desktop

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
)

var ErrUnavailable = errors.New("jendela WebView tidak tersedia")

// ValidateURL menerima hanya URL http/https dengan host.
func ValidateURL(raw string) error {
	if raw == "" {
		return errors.New("URL kosong")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("URL tidak valid: %w", err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("URL harus http/https dengan host: %q", raw)
	}
	return nil
}

// Open membuka jendela WebView menunjuk url dan menunggu sampai jendela
// ditutup atau ctx selesai. Mengembalikan ErrUnavailable bila runtime tidak ada.
func Open(ctx context.Context, url string) error {
	if err := ValidateURL(url); err != nil {
		return err
	}
	return openWindow(ctx, url)
}

// OpenBrowser membuka URL di browser default tanpa menunggu jendela ditutup.
func OpenBrowser(url string) error {
	if err := ValidateURL(url); err != nil {
		return err
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	} else {
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		return ErrUnavailable
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
