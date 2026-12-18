// Package instancelock menjaga satu instance klien hidup per komputer lewat
// file lock di folder data. Bila instance lain masih sehat, pemanggil kedua
// menerima URL-nya sehingga cukup membuka jendela ke sana.
package instancelock

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type lockFile struct {
	PID int    `json:"pid"`
	URL string `json:"url"`
}

type Lock struct {
	path string
	url  string
}

type AlreadyRunningError struct {
	URL string
}

func (e *AlreadyRunningError) Error() string {
	return "HRIS klien sudah berjalan di " + e.URL
}

func (l *Lock) URL() string { return l.url }

// Acquire membuat file lock berisi PID dan URL instance. Bila file sudah ada
// dan URL-nya menjawab GET /api/v1/health dengan 200, kembalikan
// *AlreadyRunningError; selain itu anggap lock basi, hapus, dan coba lagi.
func Acquire(path, url string) (*Lock, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("instancelock: siapkan folder: %w", err)
	}
	body, err := json.Marshal(lockFile{PID: os.Getpid(), URL: url})
	if err != nil {
		return nil, err
	}

	for attempt := 0; attempt < 2; attempt++ {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_, werr := f.Write(body)
			cerr := f.Close()
			if werr != nil {
				_ = os.Remove(path)
				return nil, fmt.Errorf("instancelock: tulis lock: %w", werr)
			}
			if cerr != nil {
				_ = os.Remove(path)
				return nil, fmt.Errorf("instancelock: tutup lock: %w", cerr)
			}
			return &Lock{path: path, url: url}, nil
		}
		if !os.IsExist(err) {
			return nil, fmt.Errorf("instancelock: buat lock: %w", err)
		}

		existing, ok := readLock(path)
		if ok && existing.URL != "" && healthOK(existing.URL) {
			return nil, &AlreadyRunningError{URL: existing.URL}
		}
		// Lock basi atau rusak: hapus lalu coba dibuat lagi.
		if removeErr := os.Remove(path); removeErr != nil && !os.IsNotExist(removeErr) {
			return nil, fmt.Errorf("instancelock: hapus lock basi: %w", removeErr)
		}
	}
	return nil, errors.New("instancelock: gagal membuat lock setelah membersihkan lock basi")
}

// Release menghapus file lock. Aman dipanggil berulang.
func (l *Lock) Release() error {
	if l == nil || l.path == "" {
		return nil
	}
	if err := os.Remove(l.path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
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

func healthOK(baseURL string) bool {
	client := &http.Client{Timeout: time.Second}
	resp, err := client.Get(strings.TrimRight(baseURL, "/") + "/api/v1/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// Check mengembalikan URL instance yang berjalan bila file lock ada dan
// endpoint health-nya menjawab 200. Lock basi/rusak menghasilkan false.
func Check(path string) (string, bool) {
	lf, ok := readLock(path)
	if !ok || lf.URL == "" {
		return "", false
	}
	if !healthOK(lf.URL) {
		return "", false
	}
	return lf.URL, true
}
