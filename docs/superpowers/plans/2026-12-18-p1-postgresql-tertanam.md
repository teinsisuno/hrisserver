# P1 — PostgreSQL Tertanam & Satu Binary Dua Mode Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Menjalankan aplikasi dengan PostgreSQL tertanam dan satu binary Go berperan `server` (headless, HTTP LAN, melayani web) atau `client` (HTTP `127.0.0.1` + jendela WebView desktop), dengan migrasi otomatis saat start, folder data yang benar, dan instance klien tunggal.

**Architecture:** `cmd/hris` menjadi binary utama dengan subperintah `server`, `client`, dan `migrate`. Paket `internal/app` memegang siklus hidup bersama: siapkan folder data → kunci instance (client) → nyalakan PostgreSQL tertanam atau pakai DSN eksternal (server saja) → `migrate.Run` otomatis → buka HTTP di alamat sesuai mode → (client) buka jendela WebView ke URL lokal → matikan HTTP/Postgres dengan bersih. `internal/pgrt` membungkus `fergusstrange/embedded-postgres` (binary resmi PostgreSQL, `listen_addresses=127.0.0.1`, versi V17), `internal/instancelock` menjaga satu instance klien per komputer, dan `internal/desktop` membuka jendela WebView per OS (Windows: `jchv/go-webview2` pure-Go tanpa CGO; Linux: `webview_go` bila CGO/WebKitGTK tersedia, fallback `xdg-open`). `cmd/server` dipertahankan sebagai alias tipis mode server.

**Tech Stack:** Go 1.27, `github.com/fergusstrange/embedded-postgres` v1.34.0 (PostgreSQL 17.5.0), `github.com/jchv/go-webview2` (Windows, CGO-free), `github.com/webview/webview_go` (Linux + CGO), `chi`, `pgx/v5`.

**Spec:** `docs/desain-klien-server.md` §5.1, §5.2, §6 (P1); `docs/arsitektur.md`.

## Global Constraints

- Cakupan hanya P1. Di luar cakupan: sinkronisasi/pairing (P2), backup/restore, installer `.exe`/`install.sh` (P5), updater (P6), TLS/pairing. Web masih UI yang sama (`web/dist`) — tidak ada perubahan Vue di P1.
- **Mode klien selalu memakai PostgreSQL tertanam.** `PG_EMBEDDED=false` di mode klien adalah error. Mode server boleh memakai PostgreSQL eksternal lewat `DATABASE_DSN` bila `PG_EMBEDDED=false`.
- PostgreSQL tertanam hanya boleh mendengarkan `127.0.0.1` (`listen_addresses=127.0.0.1`), tidak pernah `*`/LAN. Password/username lokal default: user `hris`, password `hris_embedded`, database `hris` (boleh dioverrride env `PG_USER`, `PG_PASSWORD`, `PG_DATABASE`).
- Folder data (`DATA_DIR`): `pgdata/`, `pgcache/`, `pgruntime/`, `logs/`, `storage/` (bila `STORAGE_DIR` tidak diset), `client.lock` (klien). Default OS: Windows `%ProgramData%\HRIS`, Linux `/var/lib/hris`; dev/test wajib mengarahkan `DATA_DIR` ke folder yang bisa ditulis.
- Binary utama: `hris server`, `hris client`, `hris migrate`. `cmd/server` tetap bisa dibangun dan berjalan sebagai mode server (kompatibilitas `build-go.bat`/`start.bat` yang ada).
- Jangan mengubah perilaku API/UI, tabel, atau file migrasi (`scripts/db/*.sql`) kecuali perbaikan bug P0 yang ditemukan saat menjalankan uji terhadap PostgreSQL nyata.
- Uji yang menyalakan PostgreSQL tertanam/download binary Maven di-gate dengan `TEST_EMBEDDED_PG=1` agar `go test ./...` biasa tetap cepat; jaringan ke `repo1.maven.org` tersedia. Uji tanpa gate harus murni unit.
- Windows: WebView2 lewat `jchv/go-webview2` harus bisa dibangun dengan `CGO_ENABLED=0`. Linux: build `linux && cgo` memakai `webview_go`; build `linux && !cgo` memakai fallback `xdg-open`. Mesin ini tidak dapat membuka jendela GUI otomatis — verifikasi jendela nyata dicatat sebagai manual.
- Setiap tugas diakhiri satu commit dengan pesan yang disebut.

## Review Focus

Lima hal yang paling mungkin membuat pengguna merasakan kegagalan P1, masing-masing distandarkan lewat uji di tugas pemiliknya:

1. **PostgreSQL tertanam ternyata mendengarkan di luar loopback.** `listen_addresses` harus `127.0.0.1` dan DSN memakai host `127.0.0.1`. Diuji Task 2 (`TestStartParameters` + DSN loopback + gated `SHOW listen_addresses` = `127.0.0.1`).
2. **Klien kedua menyalakan PostgreSQL/HTTP kedua** di komputer yang sama. Lock file harus mengembalikan URL instance yang berjalan dan klien kedua hanya membuka jendela ke URL itu. Diuji Task 3 (unit lock + `httptest` health) dan Task 5 (gated dua `Run` client).
3. **Server mendengarkan LAN sedangkan klien hanya loopback** (kebalikannya membocorkan layanan). `ListenAddress("server")` → `0.0.0.0:<port>`, `ListenAddress("client")` → `127.0.0.1:<port>`; port `0` menghasilkan port aktual yang ditulis ke URL lock. Diuji Task 1 & Task 5 (`net.TCPAddr.IP.IsLoopback`).
4. **Aplikasi melayani HTTP sebelum migrasi selesai, atau meninggalkan PostgreSQL/lock hidup saat gagal start.** Urutan: PG → migrasi → HTTP; error di tengah wajib membersihkan listener, lock, dan PG. Diuji Task 5 gated (data dir baru → `schema_migrations` 19; `MigrationsDir` salah → error, lock hilang, port bebas).
5. **Start/stop PostgreSQL tertanam tidak bersih** (proses yatim, data dir tidak bisa dipakai ulang, stop tidak melepas port). Diuji Task 2 gated: Stop melepas port; Start kedua pada data dir sama memakai data yang sudah ada dan migrasi 0 baru/19 dilewati.

## Task 1: Konfigurasi mode, folder data, dan alamat dengar

**Files:**
- Modify: `api/internal/config/config.go`
- Create: `api/internal/config/config_test.go`
- Modify: `api/.env.example`

**Interfaces:**
- Consumes: `Config` yang ada.
- Produces:
  ```go
  // Field baru di Config:
  //   DataDir string; PGEmbedded bool; PGPort int; PGBinariesDir string;
  //   HTTPAddr string; PGUser, PGPassword, PGDatabase string
  func DefaultDataDir() string                 // DATA_DIR atau %ProgramData%\HRIS / /var/lib/hris
  func (c Config) ListenAddress(mode string) string // HTTPAddr menang; server 0.0.0.0:Port; client 127.0.0.1:Port
  func (c Config) PgDataDir() string           // DataDir/pgdata
  ```
  Env baru: `DATA_DIR`, `PG_EMBEDDED` (default `true`), `PG_PORT` (default `0` = port bebas), `PG_BINARIES_DIR`, `PG_USER` (`hris`), `PG_PASSWORD` (`hris_embedded`), `PG_DATABASE` (`hris`), `HTTP_ADDR` (override alamat dengar). `DATABASE_DSN` hanya wajib bila `PG_EMBEDDED=false`. `STORAGE_DIR` default menjadi `DataDir/storage` bila env kosong (tetap `../storage` bila DataDir kosong).

- [ ] **Step 1: Tulis uji yang gagal** — `api/internal/config/config_test.go`

```go
package config

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestListenAddressByMode(t *testing.T) {
	cfg := Config{Port: "8091"}
	if got := cfg.ListenAddress("server"); got != "0.0.0.0:8091" {
		t.Fatalf("server = %q", got)
	}
	if got := cfg.ListenAddress("client"); got != "127.0.0.1:8091" {
		t.Fatalf("client = %q", got)
	}
	cfg.HTTPAddr = "127.0.0.1:9000"
	if got := cfg.ListenAddress("server"); got != "127.0.0.1:9000" {
		t.Fatalf("override = %q", got)
	}
}

func TestLoadEmbeddedDoesNotRequireDSN(t *testing.T) {
	t.Setenv("SESSION_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("BRANCH_ID", "KSM")
	t.Setenv("DATABASE_DSN", "")
	t.Setenv("DATA_DIR", t.TempDir())
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.PGEmbedded {
		t.Fatal("PG_EMBEDDED default harus true")
	}
	if cfg.StorageDir != filepath.Join(cfg.DataDir, "storage") {
		t.Fatalf("storage default = %q", cfg.StorageDir)
	}
}

func TestLoadExternalRequiresDSN(t *testing.T) {
	t.Setenv("SESSION_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("BRANCH_ID", "KSM")
	t.Setenv("PG_EMBEDDED", "false")
	t.Setenv("DATABASE_DSN", "")
	t.Setenv("DATA_DIR", t.TempDir())
	if _, err := Load(); err == nil {
		t.Fatal("PG_EMBEDDED=false tanpa DATABASE_DSN harus error")
	}
}

func TestDefaultDataDirUsesEnvOrOS(t *testing.T) {
	t.Setenv("DATA_DIR", "")
	got := DefaultDataDir()
	if runtime.GOOS == "windows" {
		if got == "" || filepath.Base(got) != "HRIS" {
			t.Fatalf("windows data dir = %q", got)
		}
	}
}
```

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && go test ./internal/config -v`
Expected: FAIL — `ListenAddress`, field baru, dan `DefaultDataDir` belum ada.

- [ ] **Step 3: Implementasi**
  - Tambah field baru ke `Config`, parsing di `Load()`: `DATA_DIR` (default `DefaultDataDir()`), `PG_EMBEDDED` via `strconv.ParseBool` default `true` (nilai tak valid → error jelas), `PG_PORT` via `strconv.Atoi` default 0 (negatif/ >65535 → error), `PG_BINARIES_DIR`, `HTTP_ADDR`, `PG_USER`/`PG_PASSWORD`/`PG_DATABASE`.
  - `STORAGE_DIR`: baca `os.Getenv("STORAGE_DIR")`; kalau kosong dan `DataDir` ada → `filepath.Join(DataDir,"storage")`, selain itu `../storage`.
  - Validasi DSN: `if !cfg.PGEmbedded && cfg.DSN == ""` → error `DATABASE_DSN wajib diisi bila PG_EMBEDDED=false`.
  - `DefaultDataDir`: `os.Getenv("DATA_DIR")` → bila kosong: windows `filepath.Join(os.Getenv("ProgramData"), "HRIS")` (fallback `./data` bila ProgramData kosong), linux `/var/lib/hris`, lain `./data`.
  - `ListenAddress(mode)`: `HTTPAddr` bila non-kosong; `if mode == "client" { "127.0.0.1:"+Port } else { "0.0.0.0:"+Port }`.
  - `PgDataDir() string { return filepath.Join(c.DataDir, "pgdata") }`.
  - Perbarui `api/.env.example`: tambah `DATA_DIR`, `PG_EMBEDDED=true`, `PG_PORT=0`, `PG_BINARIES_DIR`, `PG_USER`, `PG_PASSWORD`, `PG_DATABASE`, `HTTP_ADDR`; komentar `DATABASE_DSN` hanya untuk `PG_EMBEDDED=false`.
  - Pertahankan `MySQLSourceDSN` (dipakai `cmd/mysql2pg`).

- [ ] **Step 4: Jalankan uji, pastikan lulus**

Run: `cd api && go test ./internal/config ./...`
Expected: PASS semua; tidak ada file migrasi berubah.

- [ ] **Step 5: Commit**

```bash
git add api/internal/config api/.env.example
git commit -m "P1: konfigurasi mode, data dir, dan alamat dengar server/client"
```

---

### Task 2: Runtime PostgreSQL tertanam (`internal/pgrt`)

**Files:**
- Modify: `api/go.mod`, `api/go.sum` (`go get github.com/fergusstrange/embedded-postgres@v1.34.0`)
- Create: `api/internal/pgrt/pgrt.go`, `api/internal/pgrt/pgrt_test.go`

**Interfaces:**
- Consumes: `config.DefaultDataDir`/path helpers (tidak wajib impor config), `migrate.Run` (uji gated).
- Produces:
  ```go
  package pgrt

  type Config struct {
      DataDir    string // wajib; diturunkan pgdata/, pgcache/, pgruntime/ di dalamnya
      BinariesDir string // opsional; bila diisi (bundle installer) tidak mengunduh
      Port       int    // 0 = pilih port bebas di 127.0.0.1
      User, Password, Database string
      Timezone   string // default "Asia/Jakarta"
      Logger     io.Writer
  }
  type Runtime struct{ ... }
  func Start(ctx context.Context, cfg Config) (*Runtime, error) // start saja; data dir diinisialisasi otomatis oleh embedded-postgres
  func (r *Runtime) DSN() string // postgres://user:pass@127.0.0.1:<port>/<db>?sslmode=disable&TimeZone=...
  func (r *Runtime) Port() int
  func (r *Runtime) Stop() error // idempoten
  func FreePort() (int, error)
  func BuildDSN(port int, user, password, database, timezone string) string
  func StartParameters(timezone string) map[string]string
  ```

- [ ] **Step 1: Tulis uji yang gagal** — `api/internal/pgrt/pgrt_test.go`

```go
package pgrt

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/hris-majalengka/api/internal/migrate"
)

func TestBuildDSNIsLoopback(t *testing.T) {
	dsn := BuildDSN(55432, "hris", "rahasia", "hris", "Asia/Jakarta")
	for _, want := range []string{"@127.0.0.1:55432/", "sslmode=disable", "TimeZone=Asia%2FJakarta"} {
		if !strings.Contains(dsn, want) {
			t.Fatalf("DSN %q tidak memuat %q", dsn, want)
		}
	}
}

func TestStartParametersRestrictToLoopback(t *testing.T) {
	params := StartParameters("Asia/Jakarta")
	if params["listen_addresses"] != "127.0.0.1" {
		t.Fatalf("listen_addresses = %q", params["listen_addresses"])
	}
	if params["timezone"] != "Asia/Jakarta" {
		t.Fatalf("timezone = %q", params["timezone"])
	}
}

func TestEmbeddedPostgresLifecycleAndMigrate(t *testing.T) {
	if os.Getenv("TEST_EMBEDDED_PG") != "1" {
		t.Skip("set TEST_EMBEDDED_PG=1 untuk uji PostgreSQL tertanam")
	}
	ctx := context.Background()
	dataDir := t.TempDir()

	rt, err := Start(ctx, Config{DataDir: dataDir, Port: 0, User: "hris", Password: "hris_embedded", Database: "hris", Timezone: "Asia/Jakarta"})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if rt.Port() == 0 {
		t.Fatal("port harus terisi")
	}
	conn, err := sql.Open("pgx", rt.DSN())
	if err != nil {
		t.Fatal(err)
	}
	var listen string
	if err := conn.QueryRowContext(ctx, "SHOW listen_addresses").Scan(&listen); err != nil {
		t.Fatal(err)
	}
	if listen != "127.0.0.1" {
		t.Fatalf("listen_addresses = %q, mau 127.0.0.1", listen)
	}

	dir := filepath.Join(repoRoot(t), "scripts", "db")
	res, err := migrate.Run(ctx, rt.DSN(), dir)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if res.Applied != 19 {
		t.Fatalf("migrasi terpasang = %d, mau 19", res.Applied)
	}
	var n int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil || n != 19 {
		t.Fatalf("schema_migrations = %d err %v", n, err)
	}
	_ = conn.Close()

	port := rt.Port()
	if err := rt.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if err := rt.Stop(); err != nil {
		t.Fatalf("Stop kedua harus idempoten: %v", err)
	}
	// Port harus lepas setelah Stop.
	d := net.Dialer{Timeout: 500 * time.Millisecond}
	c, dialErr := d.DialContext(ctx, "tcp", "127.0.0.1:"+strconv.Itoa(port))
	if dialErr == nil {
		_ = c.Close()
		t.Fatal("port masih terbuka setelah Stop")
	}

	// Start kedua pada data dir yang sama: data & migrasi sudah ada.
	rt2, err := Start(ctx, Config{DataDir: dataDir, Port: 0, User: "hris", Password: "hris_embedded", Database: "hris", Timezone: "Asia/Jakarta"})
	if err != nil {
		t.Fatalf("Start kedua: %v", err)
	}
	defer rt2.Stop()
	conn2, err := sql.Open("pgx", rt2.DSN())
	if err != nil {
		t.Fatal(err)
	}
	defer conn2.Close()
	var n2 int
	if err := conn2.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&n2); err != nil || n2 != 19 {
		t.Fatalf("data dir tidak dipakai ulang: %d err %v", n2, err)
	}
	res2, err := migrate.Run(ctx, rt2.DSN(), dir)
	if err != nil || res2.Applied != 0 || res2.Skipped != 19 {
		t.Fatalf("migrasi kedua: %+v err %v", res2, err)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..")) // api/internal/pgrt -> root repo
}
```
(Tambahkan import `net`, `strconv` di file uji.)

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && go test ./internal/pgrt -v`
Expected: FAIL — paket `pgrt` belum ada.

- [ ] **Step 3: Implementasi**
  - `go get github.com/fergusstrange/embedded-postgres@v1.34.0`.
  - `pgrt.go`:
    - `BuildDSN` memakai `net/url` (`Scheme: "postgres"`, `User`, `Host: fmt.Sprintf("127.0.0.1:%d", port)`, `Path: "/"+database`, query `sslmode=disable`, `TimeZone=<timezone>`).
    - `StartParameters(tz)` → map `{"listen_addresses":"127.0.0.1","timezone":tz}` (tz kosong → `Asia/Jakarta`).
    - `FreePort`: `net.Listen("tcp","127.0.0.1:0")`, ambil port, tutup.
    - `Start`: default User/Password/Database/Timezone; `os.MkdirAll` untuk `DataDir`, `logs` (bila Logger nil: buka/append `DataDir/logs/postgres.log` bila bisa, fallback `io.Discard`); `port := cfg.Port`; bila 0 → `FreePort()`.
      `embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().Version(embeddedpostgres.V17).Port(uint32(port)).Database(cfg.Database).Username(cfg.User).Password(cfg.Password).DataPath(filepath.Join(cfg.DataDir,"pgdata")).CachePath(filepath.Join(cfg.DataDir,"pgcache")).RuntimePath(filepath.Join(cfg.DataDir,"pgruntime")).StartTimeout(90*time.Second).StartParameters(StartParameters(tz)).Logger(logger))`; bila `cfg.BinariesDir != ""` tambah `.BinariesPath(cfg.BinariesDir)`; cek `ctx.Err()` sebelum Start; `db.Start()`; sukses → `&Runtime{db, port, dsn}`. Gagal → bungkus error dengan pesan jelas (data dir, port, log path).
    - `Stop`: mutex/flag idempoten; panggil `db.Stop()` sekali; error pertama dikembalikan, panggilan berikut `nil`.
  - Catatan jika `Version(V17)` tersedia di library (ada konstanta `V17 = 17.5.0`); bila `Start` gagal karena Maven, catat pesan error aslinya.

- [ ] **Step 4: Jalankan uji unit lalu uji tertanam**

Run 1: `cd api && go test ./internal/pgrt -run 'TestBuildDSN|TestStartParameters' -v` → PASS.
Run 2 (mengunduh binary PG sekali, ±1–2 menit): `cd api && TEST_EMBEDDED_PG=1 go test ./internal/pgrt -v`
Expected: PASS termasuk migrasi 19 file berhasil di PostgreSQL nyata. **Bila migrasi P0 gagal di sini** (syntax/semantik), perbaiki file migrasi yang gagal mengikuti pesan PostgreSQL, catat di ledger sebagai ruling/bugfix P0, jalankan ulang sampai lulus.

- [ ] **Step 5: Commit**

```bash
git add api/go.mod api/go.sum api/internal/pgrt
git commit -m "P1: runtime PostgreSQL tertanam (embedded-postgres, loopback)"
```

---

### Task 3: Kunci instance klien (`internal/instancelock`)

**Files:**
- Create: `api/internal/instancelock/lock.go`, `api/internal/instancelock/lock_test.go`

**Interfaces:**
- Consumes: HTTP health endpoint `/api/v1/health` (server yang sudah berjalan).
- Produces:
  ```go
  package instancelock

  type Lock struct{ ... }
  type AlreadyRunningError struct{ URL string }
  func (e *AlreadyRunningError) Error() string
  // Acquire mencoba membuat lock file berisi {"pid":…,"url":…}.
  // Bila file ada: GET <url>/api/v1/health (timeout 1 dtk); status 200 →
  // *AlreadyRunningError{URL}; gagal/tak sehat → file stale dihapus, coba buat lagi.
  func Acquire(path, url string) (*Lock, error)
  func (l *Lock) Release() error   // hapus file; idempoten
  func (l *Lock) URL() string
  ```

- [ ] **Step 1: Tulis uji yang gagal** — `api/internal/instancelock/lock_test.go`

```go
package instancelock

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestAcquireReleaseAndSecondInstance(t *testing.T) {
	health := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/health" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(200)
	}))
	defer health.Close()

	path := filepath.Join(t.TempDir(), "client.lock")
	first, err := Acquire(path, health.URL)
	if err != nil {
		t.Fatalf("Acquire pertama: %v", err)
	}
	if first.URL() != health.URL {
		t.Fatalf("URL = %q", first.URL())
	}

	second, err := Acquire(path, "http://127.0.0.1:1")
	var running *AlreadyRunningError
	if !errors.As(err, &running) {
		t.Fatalf("Acquire kedua harus AlreadyRunningError, dapat %v (lock %v)", err, second)
	}
	if running.URL != health.URL {
		t.Fatalf("URL instance = %q, mau %q", running.URL, health.URL)
	}

	if err := first.Release(); err != nil {
		t.Fatal(err)
	}
	if err := first.Release(); err != nil {
		t.Fatalf("Release idempoten: %v", err)
	}
	again, err := Acquire(path, "http://127.0.0.1:2")
	if err != nil {
		t.Fatalf("Acquire setelah release: %v", err)
	}
	_ = again.Release()
}

func TestStaleLockIsReplaced(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client.lock")
	dead, err := Acquire(path, "http://127.0.0.1:1") // tidak ada server → stale
	if err != nil {
		t.Fatal(err)
	}
	_ = dead.Release()

	// Tulis lock manual yang menunjuk server mati.
	writeLock(t, path, 999999, "http://127.0.0.1:1")
	fresh, err := Acquire(path, "http://127.0.0.1:54321")
	if err != nil {
		t.Fatalf("lock stale harus diganti: %v", err)
	}
	if fresh.URL() != "http://127.0.0.1:54321" {
		t.Fatalf("URL = %q", fresh.URL())
	}
	_ = fresh.Release()
}
```
(`writeLock` helper kecil di file uji menulis JSON `{"pid":..,"url":..}` ke path.)

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && go test ./internal/instancelock -v`
Expected: FAIL — paket belum ada.

- [ ] **Step 3: Implementasi**
  - File JSON `{"pid": <os.Getpid()>, "url": "<url>"}` dengan izin 0600; `os.MkdirAll(filepath.Dir(path), 0755)`.
  - Acquire: coba `os.OpenFile(path, O_CREATE|O_EXCL|O_WRONLY, 0600)`; bila `os.IsExist`: baca & parse JSON; bila URL valid, HTTP GET `strings.TrimRight(url,"/")+"/api/v1/health"` dengan client timeout 1 dtk; bila status 200 → `&AlreadyRunningError{URL: url}`; selain itu hapus file (abaikan error NotExist) dan ulangi maksimal 2 kali. Bila semua gagal, error.
  - Release: `os.Remove`; NotExist dianggap sukses.
  - `Lock.URL()`.

- [ ] **Step 4: Jalankan uji, pastikan lulus**

Run: `cd api && go test ./internal/instancelock -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/instancelock
git commit -m "P1: kunci instance tunggal klien dengan deteksi lock stale"
```

---

### Task 4: Jendela desktop WebView (`internal/desktop`)

**Files:**
- Modify: `api/go.mod`, `api/go.sum` (`go get github.com/jchv/go-webview2@latest`; `github.com/webview/webview_go@latest` hanya dipakai build linux+cgo — tetap catat di go.mod)
- Create: `api/internal/desktop/desktop.go`, `desktop_test.go`, `window_windows.go`, `window_linux.go`, `window_linux_nocgo.go`

**Interfaces:**
- Consumes: tidak ada.
- Produces:
  ```go
  package desktop

  var ErrUnavailable = errors.New("jendela WebView tidak tersedia")
  // Open membuka jendela WebView menunjuk url dan menunggu sampai jendela
  // ditutup atau ctx selesai. Mengembalikan ErrUnavailable bila runtime tidak ada.
  func Open(ctx context.Context, url string) error
  func ValidateURL(raw string) error // hanya http:// atau https:// dengan host
  ```

- [ ] **Step 1: Tulis uji yang gagal** — `api/internal/desktop/desktop_test.go`

```go
package desktop

import "testing"

func TestValidateURL(t *testing.T) {
	for _, ok := range []string{"http://127.0.0.1:8091/", "https://hris.local/"} {
		if err := ValidateURL(ok); err != nil {
			t.Fatalf("%q harus sah: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "file:///etc/passwd", "javascript:alert(1)", "127.0.0.1:8091"} {
		if err := ValidateURL(bad); err == nil {
			t.Fatalf("%q harus ditolak", bad)
		}
	}
}
```

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && go test ./internal/desktop -v`
Expected: FAIL — paket belum ada.

- [ ] **Step 3: Implementasi**
  - `desktop.go`: `ValidateURL` parse `url.Parse`, scheme `http`/`https`, `Host != ""`; `Open` memvalidasi lalu memanggil `openWindow(ctx, url)` yang diimplementasikan per build tag.
  - `window_windows.go` (`//go:build windows`): pakai `github.com/jchv/go-webview2`:
    ```go
    wv := webview2.NewWithOptions(webview2.WebViewOptions{
        WindowOptions: webview2.WindowOptions{Title: "HRIS", Width: 1280, Height: 800, Center: true},
    })
    if wv == nil { return ErrUnavailable }
    defer wv.Destroy()
    wv.Navigate(url)
    go func() { <-ctx.Done(); wv.Terminate() }()
    wv.Run()
    return nil
    ```
    (Pastikan API `NewWithOptions`/`Terminate`/`Destroy`/`Run` sesuai versi modul yang diunduh; `CGO_ENABLED=0` harus berhasil dikompilasi.)
  - `window_linux.go` (`//go:build linux && cgo`): pakai `github.com/webview/webview_go`: `w := webview.New(false)`; defer Destroy; SetTitle("HRIS"); SetSize(1280,800, webview.HintNone); Navigate(url); goroutine `<-ctx.Done(); w.Terminate()`; w.Run(); return nil.
  - `window_linux_nocgo.go` (`//go:build linux && !cgo`): `exec.Command("xdg-open", url).Start()`, tunggu `<-ctx.Done()` (bila gagal start → `ErrUnavailable`), return nil.
  - Tambahkan dependensi via `go get`; pastikan `go mod tidy` tidak menghapus modul linux karena file build tag tetap dikenal `go mod tidy` lintas platform.

- [ ] **Step 4: Jalankan uji & kompilasi**

Run: `cd api && go test ./internal/desktop -v && go build ./internal/desktop`
Expected: PASS dan kompilasi Windows CGO-free berhasil.
Manual (dicatat di verifikasi, tidak otomatis): jalankan client di Windows dan pastikan jendela WebView2 terbuka menampilkan halaman login.

- [ ] **Step 5: Commit**

```bash
git add api/go.mod api/go.sum api/internal/desktop
git commit -m "P1: pembuka jendela WebView desktop per OS"
```

---

### Task 5: Siklus hidup aplikasi & CLI `hris server|client|migrate`

**Files:**
- Create: `api/internal/app/app.go`, `api/internal/app/app_test.go`
- Create: `api/cmd/hris/main.go`
- Modify: `api/cmd/server/main.go` (jadi alias tipis mode server)

**Interfaces:**
- Consumes: `config.Config` (Task 1), `pgrt.Start`/`Runtime` (Task 2), `instancelock.Acquire` (Task 3), `desktop.Open` (Task 4), `migrate.Run`, `db.Open`, `db.BranchID`, `router.New`, `auth.New`.
- Produces:
  ```go
  package app

  type Mode string
  const (ModeServer Mode = "server"; ModeClient Mode = "client")

  type DBHandle interface { DSN() string; Stop() error }
  type Deps struct {
      StartDB    func(ctx context.Context, mode Mode, cfg config.Config) (DBHandle, error) // nil → default (pgrt / external DSN)
      OpenWindow func(ctx context.Context, url string) error                              // nil → desktop.Open
  }
  func Run(ctx context.Context, mode Mode, cfg config.Config, deps Deps) error
  func DefaultDeps() Deps
  func AttachRoute(ctx context.Context, mode Mode, cfg config.Config, deps Deps) error // internal helper tidak wajib diekspor
  ```
  Perilaku `Run`:
  1. `os.MkdirAll(cfg.DataDir)` dan folder `logs/`; untuk client siapkan path lock `filepath.Join(cfg.DataDir,"client.lock")`.
  2. Mode client: bind listener HTTP dulu (`net.Listen("tcp", cfg.ListenAddress("client"))`), hitung URL `http://127.0.0.1:<port>`; `instancelock.Acquire(lockPath, url)`: bila `*AlreadyRunningError` → tutup listener, panggil `deps.OpenWindow(ctx, running.URL)`, return nil (tanpa menyalakan PG). Error lain → tutup listener, return.
  3. Mode server: `net.Listen("tcp", cfg.ListenAddress("server"))`; URL info dari addr aktual.
  4. `deps.StartDB(ctx, mode, cfg)`; gagal → cleanup listener/lock.
  5. `conn, err := db.Open(handle.DSN())`; `migrate.Run(ctx, handle.DSN(), cfg.MigrationsDir)` (gagal → tutup conn, stop DB, cleanup); cek `db.BranchID` == `cfg.BranchID`; `os.MkdirAll(cfg.StorageDir, 0755)`.
  6. `server := &http.Server{Addr: listener.Addr().String(), Handler: router.New(cfg, conn, auth.New(conn, cfg)), ...timeout sama seperti cmd/server lama}`; `go server.Serve(listener)`.
  7. Client: `log.Printf("hris client: %s", url)`; `err := deps.OpenWindow(ctx, url)` (blocking sampai jendela ditutup); setelah itu (atau error) shutdown ctx dengan timeout 10 dtk, `server.Shutdown`, `conn.Close`, `handle.Stop`, `lock.Release`. Bila `OpenWindow` mengembalikan error → wrap dengan pesan jelas termasuk URL (`"WebView gagal; buka %s di browser: %w"`).
  8. Server: tunggu ctx.Done atau error Serve; shutdown dan bersihkan yang sama.
  - `DefaultDeps().StartDB`: bila embedded (atau client): mode client + `!cfg.PGEmbedded` → error; `pgrt.Start(ctx, pgrt.Config{DataDir: cfg.DataDir, BinariesDir: cfg.PGBinariesDir, Port: cfg.PGPort, User: cfg.PGUser, Password: cfg.PGPassword, Database: cfg.PGDatabase, Timezone: cfg.Timezone})` → handle adapter; bila server + `!cfg.PGEmbedded` → handle DSN tetap (`Stop` no-op). `OpenWindow`: `desktop.Open`.
  - `cmd/hris/main.go`: `os.Args[1]` wajib `server|client|migrate` (usage + exit 2); untuk `server`/`client`: `cfg, err := config.Load()`; `ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)`; `app.Run(ctx, app.Mode(cmd), cfg, app.DefaultDeps())`. Untuk `migrate`: muat config; bila embedded → default StartDB lalu `migrate.Run` lalu Stop (bila eksternal → `migrate.EnsureDatabase` + `migrate.Run`); cetak ringkasan.
  - `cmd/server/main.go`: tetap log konfigurasi/database? Cukup load config, signal ctx, `app.Run(ctx, app.Server, cfg, app.DefaultDeps())`; error → log.Fatal. Perbarui komentar.

- [ ] **Step 1: Tulis uji yang gagal** — `api/internal/app/app_test.go`

```go
package app

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hris-majalengka/api/internal/config"
	"github.com/hris-majalengka/api/internal/pgrt"
)

func TestClientListenerIsLoopback(t *testing.T) {
	cfg := config.Config{Port: "0"}
	ln, err := net.Listen("tcp", cfg.ListenAddress("client"))
	if err != nil {
		t.Skip("tidak bisa listen:", err)
	}
	defer ln.Close()
	addr := ln.Addr().(*net.TCPAddr)
	if !addr.IP.IsLoopback() {
		t.Fatalf("client harus loopback, dapat %v", addr.IP)
	}
}

func testConfig(t *testing.T, port string) config.Config {
	t.Helper()
	dir := t.TempDir()
	return config.Config{
		Env: "test", Port: port, Timezone: "Asia/Jakarta", BranchID: "KSM",
		DataDir: dir, PGEmbedded: true, PGPort: 0,
		PGUser: "hris", PGPassword: "hris_embedded", PGDatabase: "hris",
		SessionSecret: []byte("0123456789abcdef0123456789abcdef"),
		SessionTTL: time.Hour, CookieName: "hris_session",
		MigrationsDir: repoMigrationsDir(t),
		StorageDir: filepath.Join(dir, "storage"), WebDir: "",
	}
}

func TestRunClientWithEmbeddedPostgres(t *testing.T) {
	if os.Getenv("TEST_EMBEDDED_PG") != "1" {
		t.Skip("set TEST_EMBEDDED_PG=1")
	}
	port, _ := pgrt.FreePort()
	cfg := testConfig(t, strconv.Itoa(port))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	windowURL := make(chan string, 1)
	deps := Deps{
		OpenWindow: func(ctx context.Context, url string) error {
			windowURL <- url
			// tunggu health siap lalu biarkan test membatalkan ctx
			<-ctx.Done()
			return nil
		},
	}
	done := make(chan error, 1)
	go func() { done <- Run(ctx, ModeClient, cfg, deps) }()

	var gotURL string
	select {
	case gotURL = <-windowURL:
	case err := <-done:
		t.Fatalf("Run berhenti sebelum jendela dibuka: %v", err)
	case <-time.After(3 * time.Minute):
		t.Fatal("timeout menunggu jendela")
	}
	wantURL := "http://127.0.0.1:" + strconv.Itoa(port)
	if gotURL != wantURL {
		t.Fatalf("URL jendela = %q, mau %q", gotURL, wantURL)
	}
	waitHealth(t, wantURL+"/api/v1/health")

	// Instance kedua: lock harus mengembalikan URL yang sama, tanpa menyalakan PG.
	secondURL := make(chan string, 1)
	secondDone := make(chan error, 1)
	secondCfg := testConfig(t, strconv.Itoa(port))
	secondCfg.DataDir = cfg.DataDir // komputer/data dir yang sama
	go func() {
		secondDone <- Run(ctx, ModeClient, secondCfg, Deps{
			OpenWindow: func(ctx context.Context, url string) error { secondURL <- url; return nil },
		})
	}()
	select {
	case u := <-secondURL:
		if u != wantURL {
			t.Fatalf("client kedua membuka %q, mau %q", u, wantURL)
		}
	case err := <-secondDone:
		t.Fatalf("client kedua berhenti tanpa membuka jendela: %v", err)
	case <-time.After(30 * time.Second):
		t.Fatal("timeout client kedua")
	}
	if err := <-secondDone; err != nil {
		t.Fatalf("client kedua error: %v", err)
	}

	if _, err := os.Stat(filepath.Join(cfg.DataDir, "client.lock")); err != nil {
		t.Fatalf("lock harus ada saat berjalan: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cfg.DataDir, "pgdata")); err != nil {
		t.Fatalf("pgdata harus ada: %v", err)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run client: %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("timeout shutdown client")
	}
	if _, err := os.Stat(filepath.Join(cfg.DataDir, "client.lock")); !os.IsNotExist(err) {
		t.Fatalf("lock harus dihapus setelah stop, err=%v", err)
	}
}

func TestRunServerWithEmbeddedPostgres(t *testing.T) {
	if os.Getenv("TEST_EMBEDDED_PG") != "1" {
		t.Skip("set TEST_EMBEDDED_PG=1")
	}
	port, _ := pgrt.FreePort()
	cfg := testConfig(t, strconv.Itoa(port))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, ModeServer, cfg, Deps{}) }()
	base := "http://127.0.0.1:" + strconv.Itoa(port)
	waitHealth(t, base+"/api/v1/health")
	resp, err := http.Get(base + "/api/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), `"status":"ok"`) {
		t.Fatalf("health = %d %s", resp.StatusCode, body)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run server: %v", err)
	}
}

func waitHealth(t *testing.T, url string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == 200 {
				return
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	t.Fatalf("tidak sehat dalam batas waktu: %s", url)
}

func repoMigrationsDir(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
	return filepath.Join(root, "scripts", "db")
}
```
(Tambahkan import `runtime`; `test_` schema tidak dipakai — `DATA_DIR` baru tiap test.)

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && go test ./internal/app -v`
Expected: FAIL — paket `app` belum ada.

- [ ] **Step 3: Implementasi** sesuai Interfaces di atas.
  - Perhatikan: `net.Listen("tcp", cfg.ListenAddress("client"))` dengan `Port=0` menghasilkan port acak — ambil dari `ln.Addr().(*net.TCPAddr).Port`. Untuk server `ListenAddress("server")` = `0.0.0.0:Port`.
  - Timeout `http.Server` disamakan dengan `cmd/server` lama (ReadHeader 10s, Read 60s, Write 120s, Idle 90s).
  - Cleanup dibungkus agar tidak ada kebocoran: helper `cleanup()` menutup conn, Stop DB, Release lock, Close listener; dipanggil di semua jalur error dan shutdown.
  - Log jelas per mode: server `hris server: http://<addr> (data=%s)`, client `hris client: <url> (jendela WebView)`.
  - `cmd/server/main.go` lama tidak lagi memuat logika sendiri; panggil `app.Run`.
  - Pastikan `go build ./cmd/hris ./cmd/server ./cmd/migrate` sukses.

- [ ] **Step 4: Jalankan uji**

Run 1 (unit): `cd api && go test ./internal/app -run TestClientListenerIsLoopback -v` → PASS.
Run 2 (gated): `cd api && TEST_EMBEDDED_PG=1 go test ./internal/app -v` → PASS (server & client dengan PostgreSQL tertanam, klien kedua memakai lock).
Run 3: `cd api && go test ./... && go vet ./...` → PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/app api/cmd/hris api/cmd/server
git commit -m "P1: siklus hidup aplikasi dan binary hris server/client/migrate"
```

---

### Task 6: Dokumentasi, `.env.example`, dan verifikasi akhir P1

**Files:**
- Modify: `README.md`
- Modify: `docs/arsitektur.md` (status P1, struktur folder `internal/pgrt`, `instancelock`, `desktop`, `app`, `cmd/hris`)
- Modify: `docs/verifikasi.md` (bagian P1)
- Modify: `api/.env.example` bila ada sisa yang belum dari Task 1

**Interfaces:**
- Consumes: seluruh tugas 1–5.
- Produces: dokumentasi mode server/klien + bukti P1 + hasil bila mungkin menjalankan uji integrasi P0 terhadap PostgreSQL tertanam.

- [ ] **Step 1: Perbarui dokumentasi**
  - `README.md`: prasyarat tidak lagi wajib PostgreSQL eksternal untuk dev (default tertanam); cara menjalankan `go run ./cmd/hris server`, `go run ./cmd/hris client`; `go run ./cmd/hris migrate`; `cmd/server` alias; env baru (`DATA_DIR`, `PG_EMBEDDED`, `PG_PORT`, `PG_BINARIES_DIR`, `HTTP_ADDR`); catatan folder data & unduhan binary PostgreSQL otomatis (Maven) saat pertama kali; catatan Linux klien butuh WebKitGTK untuk build CGO atau fallback `xdg-open`.
  - `docs/arsitektur.md`: status fase P1; tambahkan paket baru di pohon struktur.
  - `docs/verifikasi.md`: bagian 17 P1 — catat hasil nyata `go test`, gated `TEST_EMBEDDED_PG=1` untuk `internal/pgrt` dan `internal/app`, build `cmd/hris`, dan status verifikasi jendela WebView nyata (manual) + catatan bila uji integrasi P0 dijalankan terhadap PostgreSQL tertanam.

- [ ] **Step 2: Verifikasi akhir P1 (bukti nyata)**
  1. `cd api && go test ./... -count=1 && go vet ./... && go build ./...`
  2. `cd api && TEST_EMBEDDED_PG=1 go test ./internal/pgrt ./internal/app -v -count=1` → lulus (server+client menyala dengan PG tertanam, migrasi 19 file jalan, lock client kedua bekerja, stop bersih).
  3. `cd api && go build -o ..\hris.exe ./cmd/hris` (atau `go build -o hris.exe ./cmd/hris`) lalu uji manual singkat dengan `DATA_DIR` temp: `hris server` → `GET /api/v1/health` 200 via PowerShell, hentikan proses; catat output. (Jendela WebView nyata tidak bisa diotomatisasi di lingkungan tanpa desktop interaktif — catat manual.)
  4. **Bonus validasi P0**: bila memungkinkan, nyalakan PostgreSQL tertanam (lewat tes/harness sementara `pgrt`) dan jalankan `TEST_DATABASE_DSN=<dsn> go test ./...` untuk menjalankan seluruh uji integrasi P0 terhadap PostgreSQL nyata; perbaiki bug SQL/migrasi yang ditemukan dengan commit perbaikan tercatat. Bila tidak sempat/tidak jalan, catat apa adanya di verifikasi.
  5. Pastikan tidak ada file sementara/pgdata yang ter-commit; `git status` bersih untuk file yang ditugaskan.

- [ ] **Step 3: Commit**

```bash
git add README.md docs/arsitektur.md docs/verifikasi.md api/.env.example
git commit -m "P1: dokumentasi dan bukti verifikasi PostgreSQL tertanam"
```
