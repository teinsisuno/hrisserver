//go:build linux && !cgo

package desktop

import (
	"context"
	"os/exec"
)

// Fallback tanpa CGO/WebKitGTK: buka URL di browser default lalu tetap hidup
// sampai ctx selesai (pengguna menutup aplikasi lewat Ctrl+C / sinyal).
func openWindow(ctx context.Context, url string) error {
	cmd := exec.Command("xdg-open", url)
	if err := cmd.Start(); err != nil {
		return ErrUnavailable
	}
	<-ctx.Done()
	return nil
}
