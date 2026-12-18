//go:build linux && cgo

package desktop

import (
	"context"

	webview "github.com/webview/webview_go"
)

func openWindow(ctx context.Context, url string) error {
	w := webview.New(false)
	if w == nil {
		return ErrUnavailable
	}
	defer w.Destroy()
	w.SetTitle("HRIS")
	w.SetSize(1280, 800, webview.HintNone)
	w.Navigate(url)
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			w.Terminate()
		case <-done:
		}
	}()
	w.Run()
	close(done)
	return nil
}
