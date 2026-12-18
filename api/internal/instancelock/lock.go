// Package instancelock menjaga satu instance klien hidup per komputer lewat
// file lock di folder data. Lock dibuat atomik (tulis file sementara lalu
// hard-link) dengan nonce milik pemilik; lock dianggap basi hanya bila PID
// pemiliknya sudah mati.
package instancelock

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hris-majalengka/api/internal/procutil"
)

type lockFile struct {
	PID   int    `json:"pid"`
	Nonce string `json:"nonce"`
	URL   string `json:"url"`
}

type Lock struct {
	path  string
	url   string
	nonce string
}

type AlreadyRunningError struct {
	URL string
}

func (e *AlreadyRunningError) Error() string {
	return "HRIS klien sudah berjalan di " + e.URL
}

func (l *Lock) URL() string { return l.url }

// startupWait adalah batas waktu menunggu instance lain yang PID-nya masih
// hidup tetapi HTTP-nya belum siap (mis. sedang initdb/migrasi/first-run).
var startupWait = 2 * time.Minute
var pollInterval = 200 * time.Millisecond

// Acquire membuat file lock berisi PID, nonce, dan URL instance. Bila lock
// sudah ada dan PID pemiliknya masih hidup, tunggu health-nya siap lalu
// kembalikan *AlreadyRunningError; bila PID mati/rusak, lock dianggap basi dan
// diganti.
func Acquire(path, url string) (*Lock, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("instancelock: siapkan folder: %w", err)
	}
	nonce, err := randomNonce()
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(lockFile{PID: os.Getpid(), Nonce: nonce, URL: url})
	if err != nil {
		return nil, err
	}
	tmp := fmt.Sprintf("%s.tmp-%s", path, nonce)
	if err := os.WriteFile(tmp, body, 0o600); err != nil {
		return nil, fmt.Errorf("instancelock: tulis lock sementara: %w", err)
	}
	defer os.Remove(tmp)

	for attempt := 0; attempt < 3; attempt++ {
		linkErr := os.Link(tmp, path)
		if linkErr == nil {
			return &Lock{path: path, url: url, nonce: nonce}, nil
		}
		if !errors.Is(linkErr, os.ErrExist) {
			return nil, fmt.Errorf("instancelock: buat lock: %w", linkErr)
		}

		existing, ok := readLock(path)
		if !ok {
			// File rusak/tidak lengkap: anggap basi.
			_ = os.Remove(path)
			continue
		}
		if !procutil.Alive(existing.PID) {
			// Pemilik sudah mati: basi, walaupun URL-nya kebetulan menjawab 200.
			_ = os.Remove(path)
			continue
		}
		if waitHealthy(existing.URL, startupWait) {
			return nil, &AlreadyRunningError{URL: existing.URL}
		}
		return nil, fmt.Errorf("instancelock: instance lain (PID %d) masih memulai di %s", existing.PID, existing.URL)
	}
	return nil, errors.New("instancelock: gagal membuat lock setelah membersihkan lock basi")
}

// Release menghapus file lock hanya bila masih milik instance ini (nonce sama).
func (l *Lock) Release() error {
	if l == nil || l.path == "" {
		return nil
	}
	existing, ok := readLock(l.path)
	if !ok {
		return nil
	}
	if l.nonce != "" && existing.Nonce != l.nonce {
		return nil
	}
	if err := os.Remove(l.path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Check mengembalikan URL instance yang berjalan bila lock ada, PID pemiliknya
// hidup, dan endpoint health-nya siap (menunggu sebentar bila masih start).
func Check(path string) (string, bool) {
	lf, ok := readLock(path)
	if !ok || lf.URL == "" {
		return "", false
	}
	if !procutil.Alive(lf.PID) {
		return "", false
	}
	if !waitHealthy(lf.URL, startupWait) {
		return "", false
	}
	return lf.URL, true
}

func readLock(path string) (lockFile, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return lockFile{}, false
	}
	var lf lockFile
	if err := json.Unmarshal(raw, &lf); err != nil {
		return lockFile{}, false
	}
	return lf, true
}

func randomNonce() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("instancelock: nonce: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

func healthOK(baseURL string) bool {
	client := &http.Client{Timeout: time.Second}
	resp, err := client.Get(strings.TrimRight(baseURL, "/") + "/api/v1/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func waitHealthy(url string, timeout time.Duration) bool {
	if url == "" {
		return false
	}
	deadline := time.Now().Add(timeout)
	for {
		if healthOK(url) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(pollInterval)
	}
}
