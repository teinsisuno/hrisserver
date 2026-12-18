//go:build windows

package desktop

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	webview2 "github.com/jchv/go-webview2"
)

// webviewDataPath memberi folder user-data WebView2 unik per proses. Dua
// proses klien (instance kedua membuka jendela ke URL yang sama) tidak boleh
// berbagi user data folder WebView2.
func webviewDataPath(pid int, localAppData string) string {
	base := localAppData
	if base == "" {
		base = os.TempDir()
	}
	return filepath.Join(base, "HRIS", "webview", strconv.Itoa(pid))
}

func openWindow(ctx context.Context, url string) error {
	if ctx.Err() != nil {
		return nil
	}
	dataPath := webviewDataPath(os.Getpid(), os.Getenv("LOCALAPPDATA"))
	_ = os.MkdirAll(dataPath, 0o755)
	wv := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath: dataPath,
		WindowOptions: webview2.WindowOptions{
			Title:  "HRIS",
			Width:  1280,
			Height: 800,
			Center: true,
		},
	})
	if wv == nil {
		return ErrUnavailable
	}

	var destroyOnce sync.Once
	destroy := func() { destroyOnce.Do(wv.Destroy) }

	// Terminate memanggil PostQuitMessage pada thread pemanggil; harus lewat
	// Dispatch agar berjalan di thread UI (loop wv.Run), bukan goroutine lain.
	var mu sync.Mutex
	closed := false
	stop := func() {
		mu.Lock()
		defer mu.Unlock()
		if closed {
			return
		}
		wv.Dispatch(destroy)
	}
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			stop()
		case <-done:
		}
	}()

	wv.Navigate(url)
	wv.Run()

	mu.Lock()
	closed = true
	mu.Unlock()
	close(done)
	destroy()
	return nil
}
