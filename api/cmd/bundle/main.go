// Command bundle menyusun folder distribusi siap-pakai untuk mode client
// (desktop) maupun server: binary hris, frontend hasil build, migrasi, dan
// runtime PostgreSQL lengkap di api/pgsql — sehingga instalasi klien tidak
// perlu mengunduh PostgreSQL dari internet.
//
// Pemakaian (dari folder api):
//
//	go run ./cmd/bundle [-out ../bundle] [-skip-web-build]
//
// Struktur hasil:
//
//	bundle/
//	├── api/        hris.exe, .env, .env.example, pgsql/ (runtime PostgreSQL)
//	├── web/dist/   frontend hasil build
//	└── scripts/db/ 19 migrasi PostgreSQL
//
// Jalankan dari folder bundle/api: `hris.exe client` atau `hris.exe server`.
// Folder pgsql di samping binary terdeteksi otomatis oleh aplikasi.
package main

import (
	"archive/tar"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/xi2/xz"

	"github.com/hris-majalengka/api/internal/config"
)

func main() {
	root := repoRoot()
	out := flag.String("out", filepath.Join(root, "bundle"), "folder output bundel")
	skipWeb := flag.Bool("skip-web-build", false, "lewati npm run build (pakai web/dist yang ada)")
	flag.Parse()

	outDir, err := filepath.Abs(*out)
	if err != nil {
		fail("path output: %v", err)
	}
	if outDir == root || outDir == filepath.Dir(root) {
		fail("folder output tidak boleh sama dengan root proyek: %s", outDir)
	}

	if !*skipWeb {
		step("build frontend: npm run build")
		run(filepath.Join(root, "web"), npmCommand(), "run", "build")
	}
	if info, err := os.Stat(filepath.Join(root, "web", "dist", "index.html")); err != nil || info.IsDir() {
		fail("web/dist/index.html tidak ada; jalankan `npm run build` di web/ terlebih dahulu")
	}

	if err := os.RemoveAll(outDir); err != nil {
		fail("bersihkan %s: %v", outDir, err)
	}
	for _, dir := range []string{
		filepath.Join(outDir, "api"),
		filepath.Join(outDir, "web"),
		filepath.Join(outDir, "scripts"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fail("buat folder %s: %v", dir, err)
		}
	}

	binName := "hris"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(outDir, "api", binName)
	step("build backend: go build -o %s ./cmd/hris", binPath)
	run(filepath.Join(root, "api"), "go", "build", "-o", binPath, "./cmd/hris")

	step("salin frontend hasil build")
	must(copyDir(filepath.Join(root, "web", "dist"), filepath.Join(outDir, "web", "dist")))

	step("salin migrasi scripts/db")
	must(copyDir(filepath.Join(root, "scripts", "db"), filepath.Join(outDir, "scripts", "db")))

	step("siapkan runtime PostgreSQL bundel")
	pgDir := filepath.Join(outDir, "api", "pgsql")
	if srcDir, archive := findPGRuntime(root); srcDir != "" {
		fmt.Printf("    sumber: %s\n", srcDir)
		must(copyDir(srcDir, pgDir))
	} else {
		fmt.Printf("    sumber: %s (ekstrak)\n", archive)
		must(extractTarXz(archive, pgDir))
	}
	if runtime.GOOS == "windows" {
		// embedded-postgres memeriksa "bin/pg_ctl" tanpa ekstensi.
		marker := filepath.Join(pgDir, "bin", "pg_ctl")
		if _, err := os.Stat(marker); os.IsNotExist(err) {
			must(os.WriteFile(marker, nil, 0o644))
		}
	}
	if !config.IsPGRuntimeDir(pgDir) {
		fail("runtime PostgreSQL bundel tidak lengkap di %s", pgDir)
	}

	step("tulis konfigurasi contoh")
	envExample, err := os.ReadFile(filepath.Join(root, "api", ".env.example"))
	if err == nil {
		content := strings.ReplaceAll(string(envExample), "STORAGE_DIR=../storage", "STORAGE_DIR=")
		must(os.WriteFile(filepath.Join(outDir, "api", ".env.example"), []byte(content), 0o644))
		must(os.WriteFile(filepath.Join(outDir, "api", ".env"), []byte(content), 0o644))
	}

	fmt.Printf("\n[OK] Bundel siap: %s\n", outDir)
	fmt.Printf("     - %s\n", binPath)
	fmt.Printf("     - %s (runtime PostgreSQL, dipakai otomatis oleh client & server)\n", pgDir)
	fmt.Printf("     - %s\n", filepath.Join(outDir, "web", "dist"))
	fmt.Printf("     - %s\n", filepath.Join(outDir, "scripts", "db"))
	fmt.Println("     Edit api/.env (SESSION_SECRET, BRANCH_ID) sebelum dipakai.")
}

func repoRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		fail("tidak bisa menentukan lokasi source")
	}
	// api/cmd/bundle/main.go → root proyek
	return filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(file))))
}

func npmCommand() string {
	if runtime.GOOS == "windows" {
		return "npm.cmd"
	}
	return "npm"
}

func findPGRuntime(root string) (dir, archive string) {
	runtimeDir := filepath.Join(root, "tmp", "data", "pgruntime")
	if config.IsPGRuntimeDir(runtimeDir) {
		return runtimeDir, ""
	}
	cacheDir := filepath.Join(root, "tmp", "data", "pgcache")
	matches, _ := filepath.Glob(filepath.Join(cacheDir, "embedded-postgres-binaries-*.txz"))
	if len(matches) == 0 {
		fail("runtime PostgreSQL belum tersedia: folder %s tidak ada dan tidak ada arsip di %s.\n"+
			"Jalankan aplikasi sekali (mis. `go run ./cmd/hris server`) agar PostgreSQL diunduh, atau sediakan PG_BINARIES_DIR.", runtimeDir, cacheDir)
	}
	want := runtime.GOOS + "-" + runtime.GOARCH
	for _, m := range matches {
		if strings.Contains(filepath.Base(m), want) {
			return "", m
		}
	}
	if len(matches) == 1 {
		return "", matches[0]
	}
	fail("tidak ada arsip PostgreSQL yang cocok untuk %s di %s", want, cacheDir)
	return "", ""
}

func extractTarXz(archive, dest string) error {
	src, err := os.Open(archive)
	if err != nil {
		return err
	}
	defer src.Close()
	xzReader, err := xz.NewReader(src, 0)
	if err != nil {
		return fmt.Errorf("baca arsip %s: %w", archive, err)
	}
	cleanDest := filepath.Clean(dest)
	if err := os.MkdirAll(cleanDest, 0o755); err != nil {
		return err
	}
	tr := tar.NewReader(xzReader)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("ekstrak %s: %w", archive, err)
		}
		name := filepath.Clean(filepath.FromSlash(header.Name))
		if name == "." || name == ".." || strings.HasPrefix(name, ".."+string(filepath.Separator)) || filepath.IsAbs(name) {
			continue
		}
		target := filepath.Join(cleanDest, name)
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			mode := os.FileMode(header.Mode).Perm()
			if mode == 0 {
				mode = 0o644
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(out, tr)
			closeErr := out.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
		case tar.TypeSymlink:
			if runtime.GOOS == "windows" {
				continue
			}
			_ = os.Remove(target)
			if err := os.Symlink(header.Linkname, target); err != nil {
				return err
			}
		}
	}
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			if runtime.GOOS == "windows" {
				return nil
			}
			_ = os.Remove(target)
			return os.Symlink(link, target)
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		return copyFile(path, target, info.Mode().Perm())
	})
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func run(dir, name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fail("%s %s: %v", name, strings.Join(args, " "), err)
	}
}

func step(format string, args ...any) {
	fmt.Printf("[*] "+format+"\n", args...)
}

func must(err error) {
	if err != nil {
		fail("%v", err)
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "[X] "+format+"\n", args...)
	os.Exit(1)
}
