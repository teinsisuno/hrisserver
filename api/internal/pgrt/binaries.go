package pgrt

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// prepareBinariesDir memvalidasi folder runtime PostgreSQL siap pakai (mis.
// dari bundel/installer) sebelum diserahkan ke embedded-postgres.
//
// embedded-postgres memeriksa keberadaan "bin/pg_ctl" tanpa ekstensi di semua
// OS; di Windows binernya pg_ctl.exe, sehingga penanda tanpa ekstensi itu harus
// ada agar runtime tidak mencoba mengunduh ulang arsip dari internet.
func prepareBinariesDir(dir string) (string, error) {
	dir = filepath.Clean(dir)
	if !hasPGBinary(dir, "postgres") || !hasPGBinary(dir, "pg_ctl") {
		return "", fmt.Errorf("pgrt: folder PostgreSQL bundel tidak lengkap: %s (butuh bin/postgres dan bin/pg_ctl)", dir)
	}
	if runtime.GOOS == "windows" {
		marker := filepath.Join(dir, "bin", "pg_ctl")
		if _, err := os.Stat(marker); os.IsNotExist(err) {
			file, createErr := os.OpenFile(marker, os.O_CREATE|os.O_WRONLY, 0o644)
			if createErr != nil {
				return "", fmt.Errorf("pgrt: penanda %s tidak bisa dibuat: %w (sertakan bin/pg_ctl di bundel atau pastikan folder dapat ditulis)", marker, createErr)
			}
			_ = file.Close()
		} else if err != nil {
			return "", fmt.Errorf("pgrt: periksa %s: %w", marker, err)
		}
	}
	return dir, nil
}

func hasPGBinary(dir, name string) bool {
	for _, candidate := range []string{name, name + ".exe"} {
		if info, err := os.Stat(filepath.Join(dir, "bin", candidate)); err == nil && !info.IsDir() {
			return true
		}
	}
	return false
}
