package db

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func TestNoUpdateOrderByLimitInSQL(t *testing.T) {
	root := repoRoot(t)
	// ORDER BY / LIMIT di subquery (diawali "(") sah di PostgreSQL; yang salah
	// adalah UPDATE yang langsung memakai ORDER BY/LIMIT pada level statement.
	pattern := regexp.MustCompile(`(?is)UPDATE\b[^` + "`" + `()]*ORDER BY[^` + "`" + `()]*LIMIT`)
	scanRoots := []string{
		filepath.Join(root, "api", "internal"),
		filepath.Join(root, "api", "cmd"),
	}
	var violations []string
	for _, dir := range scanRoots {
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if filepath.Base(path) == "mysql2pg" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			body, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			content := stripLineComments(string(body))
			for _, lit := range rawStringLiterals(content) {
				if pattern.MatchString(lit) {
					violations = append(violations, path+": "+strings.TrimSpace(lit))
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(violations) > 0 {
		t.Fatalf("UPDATE ... ORDER BY ... LIMIT tidak didukung PostgreSQL:\n%s", strings.Join(violations, "\n"))
	}
}

func rawStringLiterals(content string) []string {
	var out []string
	for {
		start := strings.IndexByte(content, '`')
		if start < 0 {
			return out
		}
		rest := content[start+1:]
		end := strings.IndexByte(rest, '`')
		if end < 0 {
			return out
		}
		out = append(out, rest[:end])
		content = rest[end+1:]
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("tidak bisa menemukan lokasi repo")
	}
	// api/internal/db/dialect_test.go → tiga tingkat ke atas = root repo.
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

func stripLineComments(content string) string {
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if idx := strings.Index(line, "//"); idx >= 0 {
			lines[i] = line[:idx]
		}
	}
	return strings.Join(lines, "\n")
}

func TestNoMySQLDialectInServerCode(t *testing.T) {
	root := repoRoot(t)
	banned := []string{
		"go-sql-driver/mysql",
		"mysql.ParseDSN",
		"DATE_FORMAT(",
		"JSON_ARRAY(",
		"IFNULL(",
		"INSERT IGNORE",
		"ON DUPLICATE KEY",
		"DATABASE()",
		"CURDATE",
		"UUID()",
	}
	scanRoots := []string{
		filepath.Join(root, "api", "internal"),
		filepath.Join(root, "api", "cmd"),
	}
	var violations []string
	for _, dir := range scanRoots {
		err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if filepath.Base(path) == "mysql2pg" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			body, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			content := stripLineComments(string(body))
			for _, pattern := range banned {
				if strings.Contains(content, pattern) {
					violations = append(violations, path+": "+pattern)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(violations) > 0 {
		t.Fatalf("masih ada dialek MySQL di kode server:\n%s", strings.Join(violations, "\n"))
	}
}

func TestMigrationsArePostgreSQL(t *testing.T) {
	root := repoRoot(t)
	dir := filepath.Join(root, "scripts", "db")
	if _, err := os.Stat(filepath.Join(dir, "0010_import_legacy.sql")); err == nil {
		t.Fatal("0010_import_legacy.sql seharusnya sudah dihapus")
	}
	banned := []string{
		"ENGINE=",
		"AUTO_INCREMENT",
		"TINYINT",
		"UNSIGNED",
		"JSON_ARRAY(",
		"ON DUPLICATE KEY",
		"INSERT IGNORE",
		"PREPARE ",
		"DELIMITER",
		"ON UPDATE CURRENT_TIMESTAMP",
		"CHANGE COLUMN",
		"LIKE hris_go",
		"DATABASE()",
		"SET @",
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	scanned := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		scanned++
		body, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var lines []string
		for _, line := range strings.Split(string(body), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "--") {
				continue
			}
			lines = append(lines, line)
		}
		content := strings.Join(lines, "\n")
		for _, pattern := range banned {
			if strings.Contains(content, pattern) {
				t.Errorf("%s: masih ada pola MySQL %q", entry.Name(), pattern)
			}
		}
	}
	if scanned != 19 {
		t.Errorf("jumlah migrasi = %d, mau 19", scanned)
	}
}
