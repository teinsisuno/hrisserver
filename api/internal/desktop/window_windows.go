//go:build windows

package desktop

import (
	"context"

	webview2 "github.com/jchv/go-webview2"
)

func openWindow(ctx context.Context, url string) error {
	wv := webview2.NewWithOptions(webview2.WebViewOptions{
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
	defer wv.Destroy()
	wv.Navigate(url)
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			wv.Terminate()
		case <-done:
		}
	}()
	wv.Run()
	close(done)
	return nil
}
