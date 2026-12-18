package pgrt

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// postmasterPID membaca PID dari pgdata/postmaster.pid bila ada. Mengembalikan
// 0 tanpa error bila file tidak ada.
func postmasterPID(dataDir string) (int, error) {
	path := filepath.Join(dataDir, "pgdata", "postmaster.pid")
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("pgrt: baca postmaster.pid: %w", err)
	}
	first := strings.SplitN(string(raw), "\n", 2)[0]
	pid, err := strconv.Atoi(strings.TrimSpace(first))
	if err != nil || pid <= 0 {
		return 0, fmt.Errorf("pgrt: postmaster.pid tidak valid: %q", first)
	}
	return pid, nil
}
