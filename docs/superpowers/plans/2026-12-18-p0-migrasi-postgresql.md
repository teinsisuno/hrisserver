# P0 — Migrasi MySQL ke PostgreSQL Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Memindahkan seluruh backend HRIS v2 (driver, 19 migrasi, semua query modul, alat pemindah data) dari MySQL ke PostgreSQL dengan perilaku API/UI yang sama dan data lama pindah utuh.

**Architecture:** Ganti driver `database/sql` ke `pgx/v5` stdlib; tulis ulang file migrasi di `scripts/db` menjadi PostgreSQL murni (skema bersih + seed, tanpa blok impor lintas-database MySQL); pindahkan data dari MySQL `hris` yang ada lewat alat sekali jalan `cmd/mysql2pg` (ID dipertahankan, constraint FK `DEFERRABLE`). Paket `internal/migrate` menjadi runner yang dipakai `cmd/migrate` dan test harness `internal/testdb`; tiap modul di-port query-nya satu per satu dengan uji integrasi HTTP terhadap PostgreSQL.

**Tech Stack:** Go 1.27, `github.com/jackc/pgx/v5` (stdlib), PostgreSQL 15+ (test memakai `gen_random_uuid()` bawaan ≥13), `chi`, `go-sql-driver/mysql` **hanya** untuk `cmd/mysql2pg`.

**Spec:** `docs/desain-klien-server.md` §5.2, §6 (P0) dan `docs/arsitektur.md` §2–§4, §6.

## Global Constraints

- Semua SQL di kode server (`api/internal/**`, `api/cmd/server`, `api/cmd/migrate`, `api/cmd/routedump`) harus PostgreSQL. Satu-satunya kode yang boleh mengimpor `github.com/go-sql-driver/mysql` adalah `api/cmd/mysql2pg`.
- Tidak mengubah kontrak API/UI: path, nama field JSON, status code, dan teks pesan tetap sama kecuali perubahan yang disebut eksplisit di tugas.
- Tetap satu database, dua engine; tabel core tanpa prefix, tabel supervisor `sup_*`; tes kemandirian supervisor tetap lulus.
- Migrasi PostgreSQL adalah baseline bersih yang setara dengan kondisi akhir ke-19 file MySQL di `scripts/db/` (dihitung ulang dari kode yang ada: 19 file, bukan 21 seperti angka di dokumen desain). File `0010_import_legacy.sql` dihapus; perannya diganti `scripts/db/0005_legacy_tables.sql` (definisi skema tabel legacy, tanpa data) dan `cmd/mysql2pg` (data).
- ID dan hash bcrypt 7 akun lama tidak boleh berubah; verifikasi lewat perbandingan hash di `mysql2pg`.
- Seed di migrasi PostgreSQL harus berjalan pada database kosong (tabel `users` boleh kosong) dan tidak boleh memakai SQL prosedural MySQL (`SET @…`, `PREPARE`, `EXECUTE`).
- Di luar cakupan P0: PostgreSQL tertanam, mode server/klien, sinkronisasi, installer, updater (fase P1+). P0 memakai PostgreSQL eksternal lewat `DATABASE_DSN` (format URL `postgres://user:pass@host:5432/hris?sslmode=disable`).
- Uji: `cd api && go test ./...` harus lulus di akhir setiap tugas. Uji integrasi memakai `TEST_DATABASE_DSN` (database PostgreSQL kosong khusus uji) dan `t.Skip` bila env kosong. Bukti akhir P0 juga menjalankan skrip smoke `scripts/verify/*-smoke.ps1` terhadap server yang berjalan.
- `.env`: `DATABASE_DSN` = URL PostgreSQL; `MYSQL_SOURCE_DSN` = DSN MySQL sumber untuk `mysql2pg` (mis. `root:@tcp(127.0.0.1:3306)/hris?charset=utf8mb4&parseTime=true&loc=Local`); `LEGACY_DATABASE_DSN` dihapus.
- Setiap tugas diakhiri satu commit dengan pesan yang disebut di langkah terakhirnya.

## Review Focus

Lima hal yang paling mungkin membuat pengguna aplikasi merasakan perbedaan setelah pindah engine, masing-masing distandarkan lewat uji di tugas pemilik kodenya:

1. **Pencarian huruf besar/kecil.** MySQL `LIKE` dengan collation `utf8mb4_unicode_ci` tidak peka huruf; `LIKE` PostgreSQL peka huruf. Semua pencarian harus `ILIKE`. Diuji di Task 4 (`GET /api/v1/core/users?search=…`) dan Task 8 (`GET /api/v1/core/employees?search=budi` menemukan `Budi Santoso`).
2. **Format tanggal/waktu & zona waktu tampil bergeser atau berubah bentuk** (`18 Dec 2026` jadi `2026-12-18` atau tanggal mundur sehari). Uji eksak ada di Task 4 (kolom waktu daftar user), Task 7 (dashboard) dan Task 9 (tanggal karyawan/dokumen/ekspor CSV).
3. **Flag boolean dan agregatnya** (`is_active`, `is_primary`, `is_default`, `SUM(is_active = 1)`) salah saring/hitung setelah `TINYINT(1)` jadi `BOOLEAN`; `MAX(boolean)` tidak ada di PostgreSQL (pakai `bool_or`). Uji di Task 4 (izin role), Task 5 (`?status=active`), Task 7 (instance & dashboard), Task 8 (stats karyawan).
4. **Pelanggaran unik tidak lagi dipetakan ke field formulir 422** (NIK/kode karyawan ganda jadi 500 karena pendeteksi masih mencari teks `Error 1062`). Uji di Task 8: karyawan kedua dengan NIK sama → 422 dengan `fields.nik`.
5. **Kolom JSON (engine_access, weekend_days/half_day_days, page_settings) rusak/ditolak** setelah `JSON`→`JSONB` (parameter tanpa cast, atau pembacaan `[]byte`). Uji roundtrip di Task 4 (role dua engine) dan Task 6 (page settings + kalender).

## Aturan Porting SQL (berlaku untuk semua tugas di bawah)

| MySQL (kode/migrasi saat ini) | PostgreSQL |
|---|---|
| placeholder `?` | `$1`, `$2`, … berurutan per query (renumber ulang saat klausa/fragmen dinamis ditambah) |
| `BIGINT UNSIGNED NOT NULL AUTO_INCREMENT` | `BIGINT GENERATED BY DEFAULT AS IDENTITY` (+ `PRIMARY KEY`) |
| `TINYINT(1)` untuk flag | `BOOLEAN`; default `1/0` → `TRUE/FALSE` |
| `col = 1`, `col = 0`, `SUM(col = 1)` | `col = TRUE`, `col = FALSE`, `COUNT(*) FILTER (WHERE col)` |
| `TINYINT`/`SMALLINT UNSIGNED` bukan flag (mis. `year`, `level`) | `SMALLINT`/`INTEGER` |
| `ENUM(...)` | `VARCHAR(n)` + `CONSTRAINT nama CHECK (col IN (...))` (pertahankan nama constraint lama bila ada) |
| `JSON` | `JSONB` (parameter insert/update selalu `$n::jsonb` dengan nilai string/`[]byte`; scan tetap `[]byte`/`json.RawMessage`) |
| `JSON_ARRAY('a','b')` di migrasi | `'["a","b"]'::jsonb` |
| `TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP` | `TIMESTAMPTZ NULL DEFAULT CURRENT_TIMESTAMP`; hapus `ON UPDATE`, pastikan setiap `UPDATE` menyetel `updated_at = NOW()` |
| `UUID()` | `gen_random_uuid()::text` (kolom `CHAR(36)` tetap) |
| `IF(a,b,c)` | `CASE WHEN a THEN b ELSE c END` |
| `FIELD(x, 'a','b','c')` | `array_position(ARRAY['a','b','c']::text[], x)` |
| `ON DUPLICATE KEY UPDATE k = VALUES(k)` | `ON CONFLICT (<kolom unik>) DO UPDATE SET k = EXCLUDED.k` |
| `INSERT IGNORE` | `… ON CONFLICT DO NOTHING` |
| `DELETE t FROM t JOIN j ON … WHERE …` | `DELETE FROM t USING j WHERE …` |
| `UPDATE t JOIN j ON … SET … WHERE …` | `UPDATE t SET … FROM j WHERE …` |
| `DATE_FORMAT(x,'%Y-%m-%d')` | `to_char(x,'YYYY-MM-DD')` |
| `DATE_FORMAT(x,'%d %b %Y')`, `'… %H:%i'` | pilih nilai mentah, scan `time.Time`/`sql.NullTime`, format di Go: `.In(cfg.Location()).Format("02 Jan 2006")` / `"02 Jan 2006 15:04"` |
| `YEAR(x)`, `MONTH(x)`, `DAY(x)` | `EXTRACT(YEAR FROM x)::int` dst. |
| `LIKE ?` pencarian | `ILIKE $n` (escape `likePattern` yang ada tetap dipakai) |
| `MAX(can_view)` boolean | `bool_or(can_view)` |
| `SELECT DATABASE(), VERSION()` | `SELECT current_database(), version()` |
| `table_schema = DATABASE()` | `table_schema = current_schema()` |
| `SELECT … FROM DUAL WHERE …` | hapus `FROM DUAL` (`SELECT … WHERE …` valid di PostgreSQL) |
| kolom generated `open_key`/`approved_key` (0120) | hapus kolom; ganti `CREATE UNIQUE INDEX … ON tabel (employee_id) WHERE <kondisi>;` |
| pelanggaran unik | `errors.As(err, &pgErr)` dengan `pgErr.Code == "23505"`; pakai `pgErr.ConstraintName` |
| semua FK | `… DEFERRABLE INITIALLY IMMEDIATE` (agar `mysql2pg` bisa `SET CONSTRAINTS ALL DEFERRED` dalam satu transaksi) |
| khusus migrasi: blok `SET @…`, `PREPARE/EXECUTE`, cek `information_schema` | dihapus; migrasi PostgreSQL hanya DDL/seed murni |

---

### Task 1: Fondasi — driver pgx, konfigurasi, query auth/audit/identity

**Files:**
- Modify: `api/go.mod`, `api/go.sum` (tambah `github.com/jackc/pgx/v5`; driver MySQL tetap ada sampai Task 10)
- Modify: `api/internal/db/db.go`
- Modify: `api/internal/config/config.go`
- Modify: `api/internal/auth/handlers.go`, `api/internal/auth/principal.go`, `api/internal/auth/workbase.go`
- Modify: `api/internal/audit/audit.go`
- Modify: `api/internal/modules/core/setting/instance.go`
- Create: `api/internal/modules/core/setting/instance_test.go`
- Modify: `api/.env.example`

**Interfaces:**
- Consumes: tidak ada (tugas fondasi).
- Produces: `db.Open(dsn string) (*sql.DB, error)` (driver `"pgx"`), `config.Config.DSN` (PostgreSQL URL), `config.Config.MySQLSourceDSN string` dari env `MYSQL_SOURCE_DSN` (menggantikan `LegacyDSN`), `setting.instanceKey(cfg config.Config) string`.

- [ ] **Step 1: Tulis uji yang gagal** — `api/internal/modules/core/setting/instance_test.go`

```go
package setting

import (
	"testing"
	"github.com/hris-majalengka/api/internal/config"
)

func TestInstanceKeyUsesPostgresURL(t *testing.T) {
	cfg := config.Config{BranchID: "KSM", DSN: "postgres://u:p@db.local:5432/hris?sslmode=disable"}
	if got := instanceKey(cfg); got != "KSM@db.local:5432/hris" {
		t.Fatalf("dapat %q", got)
	}
	cfg.DSN = "postgresql://u@10.0.0.5/hris"
	if got := instanceKey(cfg); got != "KSM@10.0.0.5/hris" {
		t.Fatalf("dapat %q", got)
	}
	cfg.DSN = "bukan-url"
	if got := instanceKey(cfg); got != "KSM" {
		t.Fatalf("fallback harus BRANCH_ID, dapat %q", got)
	}
}
```

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && go test ./internal/modules/core/setting -run TestInstanceKeyUsesPostgresURL -v`
Expected: FAIL — `undefined: instanceKey`.

- [ ] **Step 3: Implementasi**

1. `api/go.mod`: `go get github.com/jackc/pgx/v5@latest`; pakai `pgx/v5/stdlib`.
2. `internal/db/db.go`: `_ "github.com/jackc/pgx/v5/stdlib"`, `sql.Open("pgx", dsn)`; pertahankan `SetMaxOpenConns(20)`, `SetMaxIdleConns(10)`, `SetConnMaxLifetime(30*time.Minute)`, ping 5 dtk; perbarui komentar/pesan error menjadi PostgreSQL. `BranchID` tidak berubah selain tetap valid di PG.
3. `internal/config/config.go`: field `LegacyDSN` → `MySQLSourceDSN`, env `MYSQL_SOURCE_DSN`; pesan error menjadi `DATABASE_DSN wajib diisi (URL PostgreSQL, mis. postgres://…)`.
4. `setting/instance.go`: tambah `instanceKey(cfg)`: parse `cfg.DSN` dengan `net/url`, bila `Scheme` `postgres`/`postgresql` dan `Host` ada → `cfg.BranchID + "@" + Host + "/" + strings.TrimPrefix(Path, "/")`, selain itu `cfg.BranchID`. Hapus import `go-sql-driver/mysql`. `databaseIdentity`: `SELECT current_database(), version()`; query tabel `WHERE table_schema = current_schema()`.
5. `auth/handlers.go`: `$1`/`$2`, `is_active` dibaca sebagai `BOOLEAN` (tetap `bool`); `UPDATE users SET last_login_at = NOW(), last_login_ip = $1 WHERE id = $2`.
6. `auth/principal.go`: placeholder `$1`; `MAX(rp.can_view|create|update|delete)` → `bool_or(rp.can_view)` dst.; `engine_access` tetap di-scan `[]byte` (JSONB); `all_permissions` boolean.
7. `auth/workbase.go`: `w.is_active = TRUE`; placeholder `$1`.
8. `audit/audit.go`: placeholder `$1`–`$9`; `old_values`/`new_values` dikirim sebagai `string(...)` dengan `$7::jsonb`, `$8::jsonb`; `NOW()` tetap.
9. `api/.env.example`: ganti `DATABASE_DSN` ke contoh URL PostgreSQL; tambah `MYSQL_SOURCE_DSN` dengan komentar "hanya untuk cmd/mysql2pg"; hapus `LEGACY_DATABASE_DSN`.

- [ ] **Step 4: Jalankan uji, pastikan lulus**

Run: `cd api && go test ./...`
Expected: PASS seluruh paket (tidak ada uji yang butuh DB di tugas ini); `go vet ./...` bersih.

- [ ] **Step 5: Commit**

```bash
git add api/go.mod api/go.sum api/internal/db/db.go api/internal/config/config.go api/internal/auth api/internal/audit api/internal/modules/core/setting api/.env.example
git commit -m "port driver database dan query inti ke pgx/PostgreSQL"
```

---

### Task 2: Runner migrasi PostgreSQL, test harness, dan migrasi 0001–0100

**Files:**
- Create: `api/internal/migrate/migrate.go`
- Create: `api/internal/testdb/testdb.go`, `api/internal/testdb/testdb_test.go`
- Modify: `api/cmd/migrate/main.go`
- Delete: `scripts/db/0010_import_legacy.sql`
- Create: `scripts/db/0005_legacy_tables.sql`
- Rewrite (PostgreSQL): `scripts/db/0001_schema_core.sql`, `0020_seed_rbac.sql`, `0030_seed_branch.sql`, `0040_indexes.sql`, `0050_iam.sql`, `0060_seed_akun.sql`, `0070_users_email_tombstone.sql`, `0080_branch_profile.sql`, `0090_branch_identity.sql`, `0100_page_settings.sql`

**Interfaces:**
- Consumes: `config.Config`, `db.Open`, `router.New`.
- Produces:
  ```go
  package migrate
  type Result struct { Applied, Skipped int }
  func Run(ctx context.Context, dsn, dir string) (Result, error) // konek simple-protocol, transaksi per file, catat schema_migrations, idempotent
  func EnsureDatabase(ctx context.Context, dsn string) error      // buat database dari URL bila belum ada (konek ke db "postgres")

  package testdb
  type Env struct { DB *sql.DB; Handler http.Handler; Config config.Config }
  func New(t *testing.T) *Env        // skip bila TEST_DATABASE_DSN kosong; schema unik + migrasi + superadmin id 1; cleanup drop schema
  func (e *Env) Cookie(userID int64) string // cookie hris_session bertanda tangan, format sama dengan auth.Manager
  ```

- [ ] **Step 1: Tulis uji yang gagal** — `api/internal/testdb/testdb_test.go`

```go
package testdb

import "testing"

func TestMigrationsApplyAndAreIdempotent(t *testing.T) {
	env := New(t) // schema baru di TEST_DATABASE_DSN; skip bila env kosong
	var n int
	if err := env.DB.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 11 { // 0001,0005,0020,0030,0040,0050,0060,0070,0080,0090,0100 (Task 3 menaikkan ke 19)
		t.Fatalf("migrasi terpasang = %d, mau 11", n)
	}
	res, err := runMigrationsForTest(t)
	if err != nil {
		t.Fatal(err)
	}
	if res.Applied != 0 || res.Skipped != 11 {
		t.Fatalf("jalan kedua harus melewati semua: %+v", res)
	}
}
```
(`runMigrationsForTest` ada di file uji yang sama: memanggil `migrate.Run` dengan DSN schema uji; `testdb.New` juga diuji tidak membuat tabel ganda.)

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && TEST_DATABASE_DSN='postgres://postgres:secret@127.0.0.1:5432/hris_test?sslmode=disable' go test ./internal/testdb -v`
Expected: FAIL — paket `migrate`/`testdb` belum ada.

- [ ] **Step 3: Implementasi**

1. `internal/migrate/migrate.go`:
   - `Run`: buka koneksi sendiri via `pgx.ParseConfig(dsn)` dengan `DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol` (agar banyak statement per file jalan), `CREATE TABLE IF NOT EXISTS schema_migrations (version VARCHAR(190) PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW())`; baca `filepath.Glob(dir/*.sql)` terurut; lewati yang sudah tercatat (`Skipped++`); untuk yang belum: `BEGIN`, `Exec(string(body))`, `INSERT INTO schema_migrations(version)`, `COMMIT` (rollback saat error); `Applied++`. Direktif `-- require-database` dihapus dari format.
   - `EnsureDatabase`: parse URL; bila gagal konek karena `invalid_catalog_name` (SQLSTATE `3D000`), sambung ke database `postgres` di host yang sama dan jalankan `CREATE DATABASE "<nama>"` memakai `pgx.Identifier{name}.Sanitize()`.
2. `cmd/migrate/main.go`: flag `--dir` (default `cfg.MigrationsDir`), panggil `migrate.EnsureDatabase(ctx, cfg.DSN)` lalu `migrate.Run(ctx, cfg.DSN, *dir)`, cetak ringkasan `selesai: N migrasi baru, M dilewati`. Hapus seluruh import `mysql`.
3. `internal/testdb/testdb.go`: `New(t)` — `t.Helper()`; `dsn := os.Getenv("TEST_DATABASE_DSN")`; bila kosong `t.Skip`. Buat schema `test_<angka unik>` dengan koneksi admin; DSN uji = DSN dengan runtime param tambahan `search_path=<schema>` (gabung ke query URL, mis. `?sslmode=disable&search_path=test_…`); panggil `migrate.Run(ctx, dsnUji, dirMigrasi)` (`dirMigrasi` = `<repo>/scripts/db` dari `runtime.Caller`). Buka `env.DB, err = db.Open(dsnUji)`. Seed: `INSERT INTO users (id, name, email, password_hash, is_active, work_base_scope_all) VALUES (1,'Super Admin','superadmin@test.local','x',TRUE,TRUE)`; `INSERT INTO user_roles (user_id, role_id) SELECT 1, id FROM roles WHERE code='superadmin'`; `SELECT setval(pg_get_serial_sequence('users','id'), 2, false)`. `env.Config = config.Config{Env:"test", Port:"0", Timezone:"Asia/Jakarta", BranchID:"KSM", DSN: dsnUji, SessionSecret: []byte("0123456789abcdef0123456789abcdef"), SessionTTL: time.Hour, CookieName: "hris_session", StorageDir: t.TempDir(), WebDir: ""}`. `env.Handler = router.New(env.Config, env.DB, auth.New(env.DB, env.Config))`. `t.Cleanup` tutup DB lalu `DROP SCHEMA <schema> CASCADE`. `Cookie(userID)`: payload `v1|<id>|<unix exp 1 jam>` base64url tanpa padding + "." + HMAC-SHA256 base64url dengan `Config.SessionSecret` (sama persis dengan `auth.Manager.issue`).
4. Migrasi PostgreSQL (patuhi Aturan Porting):
   - `0001_schema_core.sql`: tabel `users`, `branch`, `roles`, `role_permissions`, `user_roles` dengan tipe PG; `users.password VARCHAR(255) NOT NULL` (0050 mengganti nama ke `password_hash`), `branch` kolom sama dengan versi MySQL; FK `DEFERRABLE INITIALLY IMMEDIATE`; index/unique dengan nama sama.
   - `0005_legacy_tables.sql`: definisi skema (tanpa data) untuk tabel yang dulu hanya dibuat `0010` lewat `CREATE TABLE … LIKE hris_go.*` dan **tidak** dibuat ulang oleh migrasi lain: `employee_contracts`, `leave_types`, `leave_requests`, `pay_periods`, `pay_records`, `audit_logs`, `konstanta`, `companies`. Ambil kolom persis dari MySQL yang berjalan: `SHOW CREATE TABLE hris.<tabel>` untuk tiap tabel; terjemahkan tiap kolom/indeks menurut Aturan Porting (ID identity, enum→varchar+CHECK, JSON→JSONB, dsb.). Jangan menebak kolom.
   - `0020_seed_rbac.sql`, `0060_seed_akun.sql`, `0112`(Task 3): `JSON_ARRAY(...)` → literal JSONB; `ON DUPLICATE KEY UPDATE` → `ON CONFLICT (code) DO UPDATE SET …=EXCLUDED.…`; `INSERT IGNORE INTO user_roles … SELECT` → `… ON CONFLICT DO NOTHING`; `DELETE rp FROM role_permissions rp JOIN roles r …` → `DELETE FROM role_permissions rp USING roles r WHERE …`; `DELETE ur FROM user_roles ur JOIN users u …` bentuk `USING`.
   - `0030_seed_branch.sql`: `INSERT INTO branch (code, name, timezone) SELECT 'KSM', 'PT KEMILAU SURYA MANDIRI', 'Asia/Jakarta' WHERE NOT EXISTS (SELECT 1 FROM branch);`.
   - `0040_indexes.sql`: tetap `CREATE INDEX audit_logs_created_at_index ON audit_logs (created_at);` (audit_logs kini dari 0005).
   - `0050_iam.sql`: semua `ALTER TABLE`/`CHANGE COLUMN` ditulis ulang PG (`RENAME COLUMN password TO password_hash`, `DROP COLUMN`, `ADD COLUMN` tanpa `AFTER`, `ALTER COLUMN TYPE`); hapus blok `SET @ada_employees/PREPARE/EXECUTE` tautkan user↔employee (data lama dipindah `mysql2pg`, tidak perlu saat migrasi); `permissions` pakai `engine VARCHAR(20)+CHECK`, `mode VARCHAR(10)+CHECK`, `action_bit VARCHAR(10)+CHECK`; seed katalog 100+ baris dipertahankan apa adanya nilainya.
   - `0070`: `ADD COLUMN deleted_from_email VARCHAR(255)`; `UPDATE … SET email = CONCAT('dihapus+', id, '+', LEFT(email,180))` tetap (fungsi ada di PG); `AFTER` dibuang.
   - `0080`: buang `AFTER`; tambah kolom lalu `ALTER TABLE branch ADD CONSTRAINT branch_updated_by_fk FOREIGN KEY (updated_by) REFERENCES users (id) ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE;`.
   - `0090`: buang `AFTER`; update data tetap.
   - `0100`: `page_settings` dengan `settings JSONB NOT NULL`; FK `page_settings_updated_by_fk`.
5. Hapus file `scripts/db/0010_import_legacy.sql`.

- [ ] **Step 4: Jalankan uji, pastikan lulus**

Run: `cd api && TEST_DATABASE_DSN='postgres://…/hris_test?sslmode=disable' go test ./internal/testdb ./internal/migrate ./... -v`
Expected: PASS; uji integrasi lain belum ada; tanpa `TEST_DATABASE_DSN` uji `testdb` ter-skip dan `go test ./...` tetap PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/migrate api/internal/testdb api/cmd/migrate scripts/db
git commit -m "runner migrasi PostgreSQL dan baseline skema IAM/cabang/legacy"
```

---

### Task 3: Migrasi master organisasi, referensi, kalender, karyawan (0110–0121)

**Files:**
- Rewrite (PostgreSQL): `scripts/db/0110_master_organization.sql`, `0111_master_reference.sql`, `0112_master_permissions.sql`, `0113_schedule_calendar.sql`, `0114_employee_references.sql`, `0115_calendar_half_day.sql`, `0120_employee_master.sql`, `0121_employee_groups.sql`
- Modify: `api/internal/testdb/testdb_test.go` (jumlah migrasi 11 → 19, tambah uji seed)

**Interfaces:**
- Consumes: `migrate.Run`, `testdb.New` (Task 2).
- Produces: skema PG lengkap setara hasil akhir 19 migrasi MySQL; seed fresh-install: 7 role, 1 branch `KSM`, 1 work base `BASE-01`, 1 kalender default tahun berjalan, katalog `permissions`, `reference_groups`/`reference_items`.

- [ ] **Step 1: Tulis uji yang gagal** — tambah di `api/internal/testdb/testdb_test.go`

```go
func TestFreshSchemaSeeds(t *testing.T) {
	env := New(t)
	exact := []struct{ query string; want int }{
		{`SELECT COUNT(*) FROM roles`, 7},
		{`SELECT COUNT(*) FROM branch WHERE code = 'KSM'`, 1},
		{`SELECT COUNT(*) FROM work_bases WHERE code = 'BASE-01'`, 1},
		{`SELECT COUNT(*) FROM work_calendars WHERE is_default = TRUE`, 1},
		{`SELECT COUNT(*) FROM reference_items WHERE group_code = 'gender'`, 2},
	}
	for _, c := range exact {
		var got int
		if err := env.DB.QueryRow(c.query).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Fatalf("%s = %d, mau %d", c.query, got, c.want)
		}
	}
	var perms int
	if err := env.DB.QueryRow(`SELECT COUNT(*) FROM permissions`).Scan(&perms); err != nil {
		t.Fatal(err)
	}
	if perms != 103 { // jumlah baris katalog di 0050_iam.sql + 0112_master_permissions.sql
		t.Fatalf("katalog permissions = %d, mau 103", perms)
	}
}
```
(Saat menulis uji, sesuaikan `n != 11` di `TestMigrationsApplyAndAreIdempotent` menjadi 19 dan `Skipped != 19`.)

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && TEST_DATABASE_DSN='postgres://…' go test ./internal/testdb -run TestFreshSchemaSeeds -v`
Expected: FAIL — file 0110+ masih MySQL, `migrate.Run` error pada migrasi 0110.

- [ ] **Step 3: Implementasi (semua mengikuti Aturan Porting)**

- `0110_master_organization.sql`: 5 `CREATE TABLE` (salary_grades, work_bases, work_base_points, departments, positions) tipe PG; FK self `departments_parent_fk` & `positions_reports_to_position_fk` ditulis langsung di `CREATE TABLE` (`DEFERRABLE INITIALLY IMMEDIATE`); hapus blok `SET @…`/`PREPARE` arsip & salin data lama; seed baru tetap: `INSERT INTO work_bases (uuid, branch_id, code, name, type, timezone, is_primary, is_active, sort_order) SELECT gen_random_uuid()::text, b.id, 'BASE-01', 'Utama', 'plant', COALESCE(NULLIF(b.timezone,''),'Asia/Jakarta'), TRUE, TRUE, 0 FROM branch b WHERE NOT EXISTS (SELECT 1 FROM work_bases) ORDER BY b.id LIMIT 1;`; update `is_primary` pakai subquery yang sama (tanpa `IF`); `path = CONCAT('/', id, '/')`; tambah `ALTER TABLE user_work_bases ADD CONSTRAINT user_work_bases_work_base_fk FOREIGN KEY (work_base_id) REFERENCES work_bases (id) ON DELETE RESTRICT ON UPDATE CASCADE DEFERRABLE INITIALLY IMMEDIATE;` (menggantikan blok `@fk`).
- `0111_master_reference.sql`: buat `reference_groups`, `reference_items` PG; hapus blok `@…` impor `konstanta`; pertahankan seluruh seed `reference_groups`/`reference_items` (konversi `ON DUPLICATE KEY` → `ON CONFLICT (code) DO UPDATE SET …=EXCLUDED.…` untuk groups dan `ON CONFLICT (group_code, code)` / sesuai unique item; `INSERT IGNORE` → `ON CONFLICT DO NOTHING`).
- `0112_master_permissions.sql`: `ON DUPLICATE KEY` → `ON CONFLICT (resource) DO NOTHING`; `INSERT IGNORE` role_permissions → `ON CONFLICT (role_id, resource) DO NOTHING`.
- `0113_schedule_calendar.sql`: `work_calendars` (`weekend_days JSONB NOT NULL`, flag boolean), `holidays` (`type VARCHAR(20) NOT NULL DEFAULT 'nasional'` + CHECK nilai enum, flag boolean); FK `DEFERRABLE`; hapus blok `@…` impor `sch_working_calendars`/`sch_holidays`; bootstrap: `INSERT INTO work_calendars (uuid, code, name, year, description, weekend_days, is_default, is_active) SELECT gen_random_uuid()::text, 'CAL-' || yr, 'Kalender Kerja ' || yr, yr, 'Dibuat otomatis saat migrasi Data Master.', '[7]'::jsonb, TRUE, TRUE FROM (SELECT EXTRACT(YEAR FROM CURRENT_DATE)::int AS yr) y WHERE NOT EXISTS (SELECT 1 FROM work_calendars);`; dedup default: `UPDATE work_calendars w SET is_default = FALSE FROM (SELECT year, MIN(id) AS keep_id FROM work_calendars WHERE is_default = TRUE AND deleted_at IS NULL GROUP BY year HAVING COUNT(*) > 1) d WHERE d.year = w.year AND w.id <> d.keep_id;`.
- `0114_employee_references.sql`: `ON DUPLICATE KEY` → `ON CONFLICT (code) DO UPDATE SET …=EXCLUDED.…` (groups); items → `ON CONFLICT (code) DO UPDATE`/`ON CONFLICT DO NOTHING` sesuai unique constraint `reference_items`; semua nilai seed tetap.
- `0115_calendar_half_day.sql`: `ADD COLUMN half_day_days JSONB`; `UPDATE work_calendars SET half_day_days = '[]'::jsonb WHERE half_day_days IS NULL;`; `ALTER TABLE work_calendars ALTER COLUMN half_day_days SET NOT NULL;`; `UPDATE work_calendars SET weekend_days = '[7]'::jsonb WHERE code IN ('CAL-2025','CAL-2026') AND weekend_days = '[6,7]'::jsonb;`.
- `0120_employee_master.sql`: tabel `employees`, `employee_profiles`, `employee_work_histories`, `employee_families`, `employee_documents`, `employee_terminations` PG; buang kolom `open_key`/`approved_key`, ganti:
  ```sql
  CREATE UNIQUE INDEX employee_work_histories_open_unique ON employee_work_histories (employee_id) WHERE end_date IS NULL AND deleted_at IS NULL;
  CREATE UNIQUE INDEX employee_terminations_approved_unique ON employee_terminations (employee_id) WHERE approval_status = 'approved' AND deleted_at IS NULL;
  ```
  Hapus blok `@…` impor legacy; FK `users_employee_id_fk` (`ALTER TABLE users ADD CONSTRAINT … REFERENCES employees(id) ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE`) dan FK lain semua `DEFERRABLE INITIALLY IMMEDIATE`.
- `0121_employee_groups.sql`: kedua tabel group dengan tipe PG, FK `DEFERRABLE`, nama constraint dipertahankan.

- [ ] **Step 4: Jalankan uji, pastikan lulus**

Run: `cd api && TEST_DATABASE_DSN='postgres://…' go test ./internal/testdb -v`
Expected: PASS — 19 migrasi terpasang, seed fresh-install sesuai; jalan kedua Applied 0.

- [ ] **Step 5: Commit**

```bash
git add scripts/db api/internal/testdb
git commit -m "tulis ulang migrasi master, kalender, dan karyawan ke PostgreSQL"
```

---

### Task 4: Modul IAM (user, role, matriks izin)

**Files:**
- Modify: `api/internal/modules/core/iam/roles.go`, `api/internal/modules/core/iam/users.go`, `api/internal/modules/core/iam/iam.go` (bila ada query), `api/internal/modules/core/iam/catalog.go` (bila ada query)
- Modify: `api/internal/modules/core/iam/iam_test.go` bila ada assert SQL
- Create: `api/internal/integration/helpers_test.go` (helper bersama `do` + helper membuat fixture, dipakai semua uji integrasi Task 4–9)
- Create: `api/internal/integration/iam_pg_test.go`

**Interfaces:**
- Consumes: `testdb.New`, `Env.Handler`, `Env.Cookie`, `Env.DB` (Task 2); skema & seed (Task 3).
- Produces: seluruh query IAM berjalan di PostgreSQL; `engine_access` JSONB roundtrip; pencarian user case-insensitive; `roles.all_permissions` boolean. Di `package integration`: `do(t *testing.T, env *testdb.Env, cookie, method, path string, body any) (int, map[string]any)`.

- [ ] **Step 1: Tulis uji yang gagal** — `api/internal/integration/helpers_test.go` (`package integration`, `do` memakai `httptest.NewRequest`, marshal body non-nil sebagai JSON dengan `Content-Type: application/json`, tambah header `Cookie: hris_session=<cookie>` bila cookie tidak kosong, panggil `env.Handler.ServeHTTP`, decode respons JSON ke `map[string]any` bila ada body) dan `api/internal/integration/iam_pg_test.go`:

```go
func TestIAMOnPostgres(t *testing.T) {
	env := testdb.New(t)
	admin := env.Cookie(1)
	// 1) buat role engine core → 201
	// 2) GET /api/v1/core/roles → 200, data memuat code "uji_pg" dengan engine_access == ["core"]
	// 3) PUT role {id} dengan engine_access ["core","supervisor"] → 200;
	//    GET /api/v1/core/roles/{id} → engine_access berisi dua engine (JSONB roundtrip)
	// 4) buat user lewat POST /api/v1/core/users (payload lihat struct handler createUser: name,email,password,role_ids)
	//    email "Budi.PG@contoh.id" → 201
	// 5) GET /api/v1/core/users?search=budi.pg → 200 dan data memuat email tsb (ILIKE);
	//    GET /api/v1/core/users/{id} → is_active true (boolean)
	// 6) GET /api/v1/auth/me dengan cookie user baru (setelah role diberi izin) tetap 200 & engine_access benar
}
```
(Pakai `do` dari `helpers_test.go`; presisi bentuk payload mengikuti struct handler di `users.go`/`roles.go`.)

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && TEST_DATABASE_DSN='postgres://…' go test ./internal/integration -run TestIAMOnPostgres -v`
Expected: FAIL — query masih `?`/sintaks MySQL di PostgreSQL.

- [ ] **Step 3: Implementasi** — konversi seluruh query di `roles.go`, `users.go`, `iam.go`, `catalog.go` mengikuti Aturan Porting:
  - Placeholder `$n`; `DATE_FORMAT(u.last_login_at,'%Y-%m-%d %H:%i')` dan `DATE_FORMAT(u.created_at,…)` → scan `sql.NullTime` lalu format di Go `"2006-01-02 15:04"` setelah `.In(cfg.Location())` (atau helper format yang sama dipakai respons API sekarang; jangan ubah bentuk output).
  - `is_active = 1/0`, `is_system`, `all_permissions`, `work_base_scope_all` → boolean; `UPDATE … SET is_active = FALSE`.
  - `engine_access` insert/update: `$3::jsonb` (string hasil `json.Marshal`); scan tetap `[]byte`.
  - `DELETE` email tombstone: `CONCAT`/`LEFT` tetap; `$n`; `is_active = FALSE`.
  - Query cari user (bila ada `LIKE ?`) → `ILIKE`.
  - `NOW()` tetap.
  - Tambahkan `BOOL` literals pada klausa EXCEPTION di `iam_test.go` bila ada assert string SQL.

- [ ] **Step 4: Jalankan uji, pastikan lulus**

Run: `cd api && TEST_DATABASE_DSN='postgres://…' go test ./internal/integration ./internal/modules/core/iam ./... -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/modules/core/iam api/internal/integration/iam_pg_test.go
git commit -m "port query modul IAM ke PostgreSQL"
```

---

### Task 5: Modul Organisasi (work base, titik absen, bagian, jabatan, golongan gaji)

**Files:**
- Modify: `api/internal/modules/core/organization/workbases.go`, `points.go`, `departments.go`, `positions.go`, `salarygrades.go`, `organization.go`
- Modify: `api/internal/modules/core/organization/organization_test.go`
- Create: `api/internal/integration/organization_pg_test.go`

**Interfaces:**
- Consumes: `testdb.New`, `Env.Handler`, `Env.Cookie`; endpoint `/api/v1/core/organization/*`.
- Produces: seluruh query organisasi berjalan di PostgreSQL; `statusClause` mengembalikan persis `" AND w.is_active = TRUE"` untuk `"active"` dan `" AND w.is_active = FALSE"` untuk `" INACTIVE "` (selain itu `ok=false`); path/level bagian benar; `user_work_bases.work_base_id` FK baru tetap menerima insert.

- [ ] **Step 1: Tulis uji yang gagal**
  - Ubah `TestStatusClauseUsesAlias` di `organization_test.go`: expect `" AND w.is_active = TRUE"` untuk `"active"` dan `" AND w.is_active = FALSE"` untuk `" INACTIVE "`.
  - `api/internal/integration/organization_pg_test.go`:

```go
func TestOrganizationOnPostgres(t *testing.T) {
	env := testdb.New(t)
	admin := env.Cookie(1)
	// POST /api/v1/core/organization/work-bases
	//   {code:"WB-PG", name:"Work Base PG", type:"plant", timezone:"Asia/Jakarta",
	//    is_primary:false, is_active:true, sort_order:2} → 201; simpan id
	// GET /api/v1/core/organization/work-bases?status=active → 200, data memuat WB-PG
	// POST work-bases lagi dengan code sama → status sama seperti perilaku sekarang (409/422) & pesan field code
	// POST /departments {code:"DIV-PG", name:"Divisi PG"} → 201 (id induk);
	//   POST /departments {code:"SUB-PG", name:"Sub PG", parent_id: induk} → 201;
	//   GET /departments/{child} → level == 2 dan path == "/<induk>/<child>/"
	// POST /positions {code:"POS-PG", name:"Posisi PG", department_id: induk} → 201
	// POST /salary-grades {code:"G-PG", name:"Grade PG"} → 201
	// GET daftar tiap resource → 200; hapus induk yang punya anak → 409/400 sama seperti sekarang
}
```

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && TEST_DATABASE_DSN='postgres://…' go test ./internal/integration -run TestOrganizationOnPostgres -v && go test ./internal/modules/core/organization -run TestStatusClauseUsesAlias -v`
(Pakai `do` & `env` dari `helpers_test.go`; jangan mendefinisikan ulang `do`.)
Expected: FAIL — `?`/`= 1`/`IF(` MySQL ditolak PostgreSQL; assert lama `= 1`.

- [ ] **Step 3: Implementasi**
  - `organization.go`: `statusClause` → persis `" AND " + alias + ".is_active = TRUE"` / `" AND " + alias + ".is_active = FALSE"`.
  - Semua file: placeholder `$n`, flag boolean, `DATE_FORMAT` bukan di pakai; `NOW()` tetap.
  - `workbases.go`: `COALESCE(NULLIF(timezone,''),'Asia/Jakarta')` tetap; `UUID()` → `gen_random_uuid()::text`; hitung/agregat boolean pakai `COUNT(*) FILTER` bila ada `SUM(...=1)`.
  - `departments.go`: `path`/`level` update memakai `CONCAT` tetap; query parent/child `JOIN` tetap; placeholder `$n`.
  - `positions.go`, `salarygrades.go`, `points.go`: placeholder `$n`; `LIMIT $n OFFSET $n`; boolean; `gen_random_uuid()::text`.
  - Perbarui `organization_test.go` sesuai implementasi `statusClause` (nama uji tetap).

- [ ] **Step 4: Jalankan uji, pastikan lulus**

Run: `cd api && TEST_DATABASE_DSN='postgres://…' go test ./internal/modules/core/organization ./internal/integration -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/modules/core/organization api/internal/integration/organization_pg_test.go
git commit -m "port query modul organisasi ke PostgreSQL"
```

---

### Task 6: Referensi, page settings, jadwal/kalender

**Files:**
- Modify: `api/internal/modules/core/reference/reference.go`, `api/internal/modules/core/pagesetting/pagesetting.go`, `api/internal/modules/core/schedule/calendars.go`, `holidays.go`, `schedule.go`
- Modify tests bila assert SQL: `reference_test.go`, `pagesetting_test.go`, `schedule_test.go`
- Create: `api/internal/integration/reference_schedule_pg_test.go`

**Interfaces:**
- Consumes: `testdb.New`, endpoint `/api/v1/core/references`, `/page-settings`, `/schedule/calendars`.
- Produces: query referensi/page-settings/kalender di PostgreSQL; JSONB `page_settings.settings`, `work_calendars.weekend_days`, `half_day_days` roundtrip; duplikat hari libur tetap `409 duplicate_holiday`.

- [ ] **Step 1: Tulis uji yang gagal** — `api/internal/integration/reference_schedule_pg_test.go`

```go
func TestReferenceScheduleSettingsOnPostgres(t *testing.T) {
	env := testdb.New(t)
	admin := env.Cookie(1)
	// GET /api/v1/core/references?group=gender → 200, 2 item (seed)
	// POST /api/v1/core/references {group_code:"gender", code:"X", label:"X", sort_order:99, is_active:true} → 201;
	//   GET list → memuat X; is_active true
	// PUT /api/v1/core/page-settings/core.test.pg {"settings":{"page_size":25}} → 200;
	//   GET .../core.test.pg → settings.page_size == 25 (JSONB roundtrip, angka tetap angka)
	// POST /api/v1/core/schedule/calendars
	//   {code:"CAL-PG", name:"Kalender PG", year:2026, description:"", weekend_days:[6,7],
	//    half_day_days:[6], is_default:false, is_active:true} → 201; simpan id
	// GET /api/v1/core/schedule/calendars/{id} → weekend_days == [6,7], half_day_days == [6]
	// POST /calendars/{id}/holidays {date:"2026-12-25", name:"Natal", type:"nasional",
	//    is_national_holiday:true, is_company_holiday:false, is_active:true} → 201;
	// POST ulang payload sama → 409 dengan error.code == "duplicate_holiday"
	// GET /calendars/{id}/holidays → date == "2026-12-25" (format tanggal tetap YYYY-MM-DD)
}
```

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && TEST_DATABASE_DSN='postgres://…' go test ./internal/integration -run TestReferenceScheduleSettingsOnPostgres -v`
Expected: FAIL — query belum PostgreSQL.

- [ ] **Step 3: Implementasi**
  - `reference.go`: placeholder `$n`; `columnExists` → `WHERE table_schema = current_schema() AND table_name = $1 AND column_name = $2`; boolean flag; `information_schema` tetap.
  - `pagesetting.go`: `$n`; insert/update `settings` kirim `string(settings)` dengan `$n::jsonb`; `SELECT ps.settings` scan `[]byte`/`json.RawMessage`; `FOR UPDATE` tetap; `updated_at = NOW()`.
  - `schedule/calendars.go`: `$n`; `weekend_days`/`half_day_days` kirim `string(weekend)` dengan `$n::jsonb`; scan `[]byte`; boolean `is_default`/`is_active`; `gen_random_uuid()::text`.
  - `schedule/holidays.go`: `$n`; `date` dikirim `"YYYY-MM-DD"` sebagai `$n::date` bila perlu; `type` varchar+CHECK; boolean flag; `SELECT` tanggal → scan `time.Time`/`string`, pastikan JSON tetap `"YYYY-MM-DD"` seperti sekarang (lihat cara DTO saat ini); duplikat pre-check tetap.
  - `schedule.go`: query list/statistik `$n`, boolean.
  - Sesuaikan uji unit yang mengassert string SQL bila ada.

- [ ] **Step 4: Jalankan uji, pastikan lulus**

Run: `cd api && TEST_DATABASE_DSN='postgres://…' go test ./internal/modules/core/reference ./internal/modules/core/pagesetting ./internal/modules/core/schedule ./internal/integration -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/modules/core/reference api/internal/modules/core/pagesetting api/internal/modules/core/schedule api/internal/integration/reference_schedule_pg_test.go
git commit -m "port query referensi, page settings, dan jadwal ke PostgreSQL"
```

---

### Task 7: Setting cabang/instance dan dashboard

**Files:**
- Modify: `api/internal/modules/core/setting/branch.go`, `api/internal/modules/core/setting/instance.go` (sisa query)
- Modify: `api/internal/modules/core/dashboard/dashboard.go`
- Modify tests bila perlu: `api/internal/modules/core/setting/validate_test.go`
- Create: `api/internal/integration/setting_dashboard_pg_test.go`

**Interfaces:**
- Consumes: `testdb.New`; endpoint `/api/v1/core/setting/instance`, `/branch`, `/dashboard`.
- Produces: query setting & dashboard PostgreSQL; dashboard 200 pada skema kosong; format waktu dashboard tidak berubah (`"02 Jan 2006"`, `"02 Jan 2006 15:04"`); identitas DB memakai `current_database()`/`version()`.

- [ ] **Step 1: Tulis uji yang gagal** — `api/internal/integration/setting_dashboard_pg_test.go`

```go
func TestSettingAndDashboardOnPostgres(t *testing.T) {
	env := testdb.New(t)
	admin := env.Cookie(1)
	// GET /api/v1/core/setting/instance → 200;
	//   instance.branch_code == "KSM"; instance.branch_match == true;
	//   database.name tidak kosong; database.server memuat "PostgreSQL";
	//   database.migrations == 19; database.tables > 0
	// PUT /api/v1/core/setting/branch {phone:"0260-0001"} (payload lihat branch.go; field lain sesuai)
	//   → 200; GET /branch → phone == "0260-0001"
	// GET /api/v1/core/dashboard → 200 dengan data kosong (tanpa error 500);
	//   total_karyawan == 0 (boolean count di dashboard bekerja)
}
```

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && TEST_DATABASE_DSN='postgres://…' go test ./internal/integration -run TestSettingAndDashboardOnPostgres -v`
Expected: FAIL — `DATE_FORMAT`/`YEAR`/`MONTH`/`DAY`/`?` masih MySQL.

- [ ] **Step 3: Implementasi**
  - `setting/branch.go`: `$n`; boolean maksudnya (bila ada `is_*`), `gen_random_uuid` tak ada; `SELECT … JOIN users u` tetap; `updated_at = NOW()`; lookup branch/logo.
  - `setting/instance.go`: query sisa sudah PostgreSQL dari Task 1; pastikan `schema_migrations.applied_at` discan `sql.NullTime` benar.
  - `dashboard.go`:
    - `is_active = 1` → `is_active = TRUE`.
    - `YEAR(lr.end_date) = ?`/`MONTH(...)` → `EXTRACT(YEAR FROM lr.end_date)::int = $1 AND EXTRACT(MONTH FROM lr.end_date)::int = $2`; `MONTH(p.date_of_birth) = ?`/`DAY(...)` sama.
    - `DATE_FORMAT(start_date,'%Y-%m-%d')` → `to_char(start_date,'YYYY-MM-DD')`.
    - `DATE_FORMAT(c.end_date,'%d %b %Y')` dan `DATE_FORMAT(a.created_at,'%d %b %Y %H:%i')` dan `DATE_FORMAT(p.date_of_birth,'%d %b')`: pilih nilai mentah (`c.end_date`, `a.created_at`, `p.date_of_birth`), scan `sql.NullTime`/`time.Time`, format di Go `.In(cfg.Location()).Format("02 Jan 2006")`, `"02 Jan 2006 15:04"`, `"02 Jan"` — pertahankan nama field JSON dan bentuk hasil (string kosong bila NULL).
    - placeholder `$n`; `gen_random_uuid()::text` tak ada; urutan/limit tetap.
  - `setting/validate_test.go` tidak berubah kecuali ada assert SQL.

- [ ] **Step 4: Jalankan uji, pastikan lulus**

Run: `cd api && TEST_DATABASE_DSN='postgres://…' go test ./internal/modules/core/setting ./internal/modules/core/dashboard ./internal/integration -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/modules/core/setting api/internal/modules/core/dashboard api/internal/integration/setting_dashboard_pg_test.go
git commit -m "port query setting dan dashboard ke PostgreSQL"
```

---

### Task 8: Modul Karyawan inti (create/list/detail/update/status/delete)

**Files:**
- Modify: `api/internal/modules/core/employee/employee.go`, `employees.go`, `employees_write.go`
- Modify: `api/internal/modules/core/employee/employee_test.go`
- Create: `api/internal/integration/employee_core_pg_test.go`

**Interfaces:**
- Consumes: `testdb.New`; endpoint `/api/v1/core/employees` (payload mengikuti `scripts/verify/employee-smoke.ps1`).
- Produces: query inti karyawan PostgreSQL; `duplicateField(err)` membaca `*pgconn.PgError` Code `"23505"` + `ConstraintName` (`employees_code_unique` → `employee_code`, `employees_nip_unique` → `nip`, `employees_nik_unique` → `nik`); pencarian `ILIKE`; `stats` menghitung boolean dengan `COUNT(*) FILTER`.

- [ ] **Step 1: Tulis uji yang gagal**
  - Ubah `TestDuplicateField` di `employee_test.go`: input error berupa `&pgconn.PgError{Code:"23505", ConstraintName:"employees_nik_unique"}` (dst. untuk code/nip) → field sesuai; error lain → false. Hapus string `"Error 1062: …"`.
  - `api/internal/integration/employee_core_pg_test.go`:

```go
func TestEmployeeCoreOnPostgres(t *testing.T) {
	env := testdb.New(t)
	admin := env.Cookie(1)
	// Ambil id work base (GET /api/v1/core/organization/work-bases), buat dept+position via API
	// (pakai helper dari uji organisasi atau raw POST seperti organization_pg_test.go).
	// POST /api/v1/core/employees dengan body employee-smoke.ps1:
	//   employee_code "EMP-PG-1", nip "NIP-PG-1", nik "3201010101010001",
	//   name "Budi Santoso", work_base_id, department_id, position_id → 201; simpan id
	// GET /api/v1/core/employees?search=budi → 200, hasil memuat EMP-PG-1 (ILIKE)
	// GET /api/v1/core/employees/{id} → 200, name == "Budi Santoso"
	// POST karyawan kedua dengan nik sama "3201010101010001" → 422;
	//   error.fields.nik ada (bukan 500)
	// GET /api/v1/core/employees/stats → 200, total_karyawan/aktif konsisten (minimal total >= 1)
	// PUT /api/v1/core/employees/{id} ubah name → 200; PATCH /{id}/status is_active:false → 200;
	//   GET detail is_active false
	// DELETE /{id} → 204; GET detail → 404
}
```
(Sesuaikan nama field stats dengan respons yang ada; assertion intinya: request 200 dan nilai aktif/nonaktif benar.)

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && TEST_DATABASE_DSN='postgres://…' go test ./internal/integration -run TestEmployeeCoreOnPostgres -v && go test ./internal/modules/core/employee -run TestDuplicateField -v`
Expected: FAIL — query MySQL / `duplicateField` belum membaca `pgconn.PgError`.

- [ ] **Step 3: Implementasi**
  - `employee.go`: `activeReference`, `options`, `formOptions`, `stats` query → `$n`, boolean `is_active`, `reference_items.is_active = TRUE`; `duplicateField`:
    ```go
    var pgErr *pgconn.PgError
    if errors.As(err, &pgErr) && pgErr.Code == "23505" { switch pgErr.ConstraintName { … } }
    ```
    import `github.com/jackc/pgx/v5/pgconn`.
  - `employees.go`: placeholder `$n`; semua `is_active = 1/0` → boolean; `LIKE ?` di search → `ILIKE $n` (4 kolom: name, employee_code, nip, nik); `SUM(e.is_active = 1), SUM(e.is_active = 0)` → `COUNT(*) FILTER (WHERE e.is_active)`, `COUNT(*) FILTER (WHERE NOT e.is_active)`; `LIMIT $n OFFSET $n`; query detail/filter join tetap; `gen_random_uuid` tak ada.
  - `employees_write.go`: `$n`; `NOW()` tetap; `UUID()` → `gen_random_uuid()::text`; `FOR UPDATE` tetap; insert/update kolom boolean; query validasi `is_active = TRUE`; tombol status `is_active = $1` sebagai bool; `UPDATE … deleted_at = NOW()`; `duplicateField` error path tetap.
  - Interface/response JSON tidak berubah.

- [ ] **Step 4: Jalankan uji, pastikan lulus**

Run: `cd api && TEST_DATABASE_DSN='postgres://…' go test ./internal/modules/core/employee ./internal/integration -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/modules/core/employee api/internal/integration/employee_core_pg_test.go
git commit -m "port query inti modul karyawan ke PostgreSQL"
```

---

### Task 9: Sub-resource karyawan, berkas, ekspor/impor

**Files:**
- Modify: `api/internal/modules/core/employee/profiles.go`, `families.go`, `workhistories.go`, `placements.go`, `files.go`, `importexport.go`
- Modify: `api/internal/modules/core/employee/employee_test.go` (uji unit header/tanggal bila perlu)
- Create: `api/internal/integration/employee_sub_pg_test.go`

**Interfaces:**
- Consumes: `testdb.New`; endpoint karyawan + sub-resource.
- Produces: query profil/keluarga/riwayat/penempatan/berkas/impor-ekspor PostgreSQL; urutan keluarga memakai `array_position`; tanggal tampil/ekspor tetap `YYYY-MM-DD`; dokumen/berkas memakai `gen_random_uuid()::text` & boolean/status.

- [ ] **Step 1: Tulis uji yang gagal** — `api/internal/integration/employee_sub_pg_test.go`

```go
func TestEmployeeSubResourcesAndExportOnPostgres(t *testing.T) {
	env := testdb.New(t)
	admin := env.Cookie(1)
	// Buat karyawan seperti employee_core_pg_test.go (helper bersama di file uji integration).
	// (Pakai helper bersama `do` dari helpers_test.go dan fixture karyawan dari employee_core_pg_test.go.)
	// POST /api/v1/core/employees/{id}/families:
	//   child "Ani" relation child; spouse "Siti" relation spouse; parent "Joko" relation parent → 201 semua
	// GET  /api/v1/core/employees/{id}/families → urutan relation: spouse, child, parent (array_position)
	// GET  /api/v1/core/employees/{id}/work-histories → 200; entri awal tanggal "YYYY-MM-DD"
	// GET  /api/v1/core/employees/placement → 200
	// POST /api/v1/core/employees/{id}/documents (metadata; payload lihat createDocument di files.go:
	//   document_type, document_number, issue_date "2026-01-15", expiry_date NULL, dll.) → 201
	// GET  /api/v1/core/employees/{id}/documents → 200; issue_date == "2026-01-15"
	// GET  /api/v1/core/employees/{id} → 200; date_of_birth (bila diisi lewat PUT employee) == "1990-05-17"
	// GET  /api/v1/core/employees/export → 200 CSV; header & baris memuat EMP-PG-1; kolom tanggal berformat YYYY-MM-DD
}
```

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && TEST_DATABASE_DSN='postgres://…' go test ./internal/integration -run TestEmployeeSubResourcesAndExportOnPostgres -v`
Expected: FAIL — query MySQL tersisa (`DATE_FORMAT`, `FIELD(`, `UUID()`, `?`, boolean).

- [ ] **Step 3: Implementasi**
  - `profiles.go`: `DATE_FORMAT(date_of_birth,'%Y-%m-%d')` → `to_char(date_of_birth,'YYYY-MM-DD')` atau scan tanggal & format; placeholder `$n`; boolean `has_npwp`.
  - `families.go`: `DATE_FORMAT` seperti di atas; `ORDER BY FIELD(relation,'spouse','child','parent','sibling','other'), name` → `ORDER BY array_position(ARRAY['spouse','child','parent','sibling','other']::text[], relation), name`; `$n`; `NOW()`.
  - `workhistories.go`: `$n`; join tetap; kolom tanggal dikembalikan `"YYYY-MM-DD"` seperti sekarang (cek scan/DTO; pakai `to_char`/format Go).
  - `placements.go`: `$n`; `UUID()` → `gen_random_uuid()::text`; boolean `is_latest` (nilai true/false); `NOW()`.
  - `files.go`: `DATE_FORMAT(issue_date,'%Y-%m-%d')`/`expiry_date` → `to_char(...)`; `UUID()` → `gen_random_uuid()::text`; `$n`; boolean status/verifikasi; `updated_at = NOW()`; path/berkas tidak berubah.
  - `importexport.go`: `UUID()` → `gen_random_uuid()::text`; `DATE_FORMAT` tanggal → `to_char(x,'YYYY-MM-DD')`; `is_active = TRUE`; join tetap; `COALESCE(...,'')` di PG: pastikan tipe argumen sama (`COALESCE(to_char(...),'')` sudah teks; `COALESCE(w.payroll_cycle,'')` teks ok); placeholder `$n`.
  - Perbarui uji unit bila ada ekspektasi tanggal/jumlah.

- [ ] **Step 4: Jalankan uji, pastikan lulus**

Run: `cd api && TEST_DATABASE_DSN='postgres://…' go test ./internal/modules/core/employee ./internal/integration -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/modules/core/employee api/internal/integration/employee_sub_pg_test.go
git commit -m "port sub-resource, berkas, dan ekspor/impor karyawan ke PostgreSQL"
```

---

### Task 10: Alat `cmd/mysql2pg` — pindah data MySQL ke PostgreSQL + verifikasi

**Files:**
- Create: `api/cmd/mysql2pg/main.go`, `api/cmd/mysql2pg/main_test.go`
- Modify: `api/go.mod` (pastikan `github.com/go-sql-driver/mysql` tetap ada; tidak dipakai di luar folder ini)

**Interfaces:**
- Consumes: `config.Load()` (`DATABASE_DSN` PostgreSQL target, `MySQLSourceDSN` sumber); skema hasil migrasi PostgreSQL; `migrate` (tidak perlu mengimpor — target harus sudah dimigrasi).
- Produces: CLI `mysql2pg` dengan flag `--source` (default `cfg.MySQLSourceDSN`), `--target` (default `cfg.DSN`), `--confirm` (wajib untuk menyalin), `--verify-only`. Mengosongkan semua tabel target **kecuali `schema_migrations`** (`TRUNCATE … CASCADE` dalam transaksi), menyalin semua tabel sumber yang ada di target dengan ID eksplisit (FK ditunda `SET CONSTRAINTS ALL DEFERRED`), menyetel identity sequence tiap tabel ke `MAX(id)`, lalu verifikasi: jumlah baris tiap tabel sama di sumber & target, dan SHA-256 atas baris `users` (id, email, password_hash, urut id) sama; keluar non-zero bila ada selisih.

- [ ] **Step 1: Tulis uji yang gagal** — `api/cmd/mysql2pg/main_test.go`

```go
package main

import "testing"

func TestConvertValueForTarget(t *testing.T) {
	// tinyint(1) MySQL → bool PostgreSQL
	if got, err := convertValue("boolean", int64(1)); err != nil || got != true {
		t.Fatalf("tinyint 1 → true, dapat %#v err %v", got, err)
	}
	if got, err := convertValue("boolean", int64(0)); err != nil || got != false {
		t.Fatalf("tinyint 0 → false, dapat %#v err %v", got, err)
	}
	// null dipertahankan
	if got, err := convertValue("boolean", nil); err != nil || got != nil {
		t.Fatalf("nil harus nil, dapat %#v err %v", got, err)
	}
	// json → diteruskan sebagai string
	if got, err := convertValue("jsonb", []byte(`["core"]`)); err != nil || got != `["core"]` {
		t.Fatalf("jsonb, dapat %#v err %v", got, err)
	}
}

func TestTablesToCopyIntersectAndSkipMigrations(t *testing.T) {
	got := tablesToCopy([]string{"users", "roles", "schema_migrations", "sisa_lama"}, []string{"users", "roles", "branch"})
	// hasil hanya irisan, tanpa schema_migrations, urut
	if len(got) != 2 || got[0] != "roles" || got[1] != "users" {
		t.Fatalf("dapat %v", got)
	}
}
```

- [ ] **Step 2: Jalankan uji, pastikan gagal**

Run: `cd api && go test ./cmd/mysql2pg -v`
Expected: FAIL — paket belum ada.

- [ ] **Step 3: Implementasi**
  1. `main.go`: `convertValue(targetType string, v any) (any, error)` (fungsi murni, dipakai uji): boolean dari 0/1/[]byte "0"/"1"; jsonb dari `[]byte` → `string`; `nil` → `nil`; selain itu teruskan (time.Time/[]byte/string/int64). `tablesToCopy(source, target []string) []string`: irisan terurut, tanpa `schema_migrations`.
  2. Saat dijalankan: buka sumber MySQL (`sql.Open("mysql", source)`) & target PostgreSQL (`db.Open`/pgx); ambil daftar tabel (`SHOW TABLES` di sumber; `information_schema.tables WHERE table_schema = current_schema()` di target); cetak ringkasan tabel & jumlah baris target; bila `--confirm` tidak diberikan, berhenti dengan pesan. Bila `--verify-only`, langsung verifikasi tanpa menyalin.
  3. Salin: satu transaksi target; `SET CONSTRAINTS ALL DEFERRED`; `TRUNCATE <semua tabel tabelToCopy + tabel target lain non-schema_migrations> RESTART IDENTITY CASCADE`; untuk tiap tabel urut `tablesToCopy`: ambil kolom yang ada di kedua sisi (`information_schema.columns`), baca sumber baris demi baris (`SELECT col1,… FROM tabel`), konversi tiap nilai dengan `convertValue` memakai tipe target (`data_type` target; boolean/jsonb/waktu), tulis `INSERT INTO tabel (cols) VALUES ($1,…)` (atau batch) — ID eksplisit masuk apa adanya. Setelah semua tabel: untuk tiap kolom identity target (`information_schema.columns WHERE is_identity='YES'`) jalankan `SELECT setval(pg_get_serial_sequence('<tabel>','<kolom>'), COALESCE((SELECT MAX(<kolom>) FROM <tabel>), 1), (SELECT MAX(<kolom>) IS NOT NULL FROM <tabel>));`; commit.
  4. Verifikasi (juga setelah salin): untuk tiap tabel `tablesToCopy`, `SELECT COUNT(*)` sumber & target harus sama; hitung SHA-256 `users` dengan query `SELECT id, email, password_hash FROM users ORDER BY id` (sumber MySQL dan target PG) — bandingkan hex; cetak hasil per tabel + `users_checksum source=… target=… MATCH/MISMATCH`; keluar non-zero bila ada mismatch. Verifikasi juga jumlah `schema_migrations` target tidak berubah.
  5. Skrip verifikasi dijalankan dengan `go run ./cmd/mysql2pg --confirm` lalu `--verify-only` untuk bukti.

- [ ] **Step 4: Jalankan uji unit + bukti salin pada data dev**

Run: `cd api && go test ./cmd/mysql2pg -v`
Expected: PASS (uji unit).
Run di mesin dev dengan PostgreSQL siap: `cd api && go run ./cmd/migrate` lalu `go run ./cmd/mysql2pg --confirm` lalu `go run ./cmd/mysql2pg --verify-only`
Expected: semua tabel jumlah baris sumber == target; `users_checksum … MATCH`; exit 0.

- [ ] **Step 5: Commit**

```bash
git add api/cmd/mysql2pg api/go.mod api/go.sum
git commit -m "tambah alat migrasi data MySQL ke PostgreSQL dengan verifikasi"
```

---

### Task 11: Pembersihan, pagar dialek, dokumentasi, verifikasi akhir P0

**Files:**
- Create: `api/internal/db/dialect_test.go`
- Modify: `README.md`
- Modify: `docs/arsitektur.md` (semua sebutan MySQL/mysql pool → PostgreSQL; struktur folder tambah `internal/migrate`, `internal/testdb`, `cmd/mysql2pg`, `internal/integration`)
- Modify: `docs/desain-klien-server.md` (angka "21 file migrasi" → 19 file; catatan P0 dilakukan)
- Modify: `api/.env.example` bila ada sisa istilah MySQL; `docs/verifikasi.md` bila perlu catatan P0
- Modify: `scripts/verify/*` hanya bila ada yang menyebut MySQL/migrasi lama

**Interfaces:**
- Consumes: seluruh tugas 1–10.
- Produces: pagar otomatis yang menolak kembalinya dialek MySQL; dokumentasi dan `.env.example` sesuai PostgreSQL; bukti akhir P0 (go test dengan DB, build, migrate, mysql2pg verifikasi, smoke API).

- [ ] **Step 1: Tulis uji yang gagal** — `api/internal/db/dialect_test.go` (`package db`)

```go
func TestNoMySQLDialectInServerCode(t *testing.T) {
	// Telusuri semua *.go di bawah api/internal dan api/cmd kecuali:
	//   folder cmd/mysql2pg, file *_test.go, dan isi komentar baris (// ...).
	// Gagal bila menemukan salah satu: `go-sql-driver/mysql`, `mysql.ParseDSN`,
	// `DATE_FORMAT(`, `JSON_ARRAY(`, `IFNULL(`, `INSERT IGNORE`, `ON DUPLICATE KEY`,
	// `DATABASE()` (literal SQL, bukan identifier Go; `current_schema()` dan
	// `information_schema` dengan `current_schema()` tetap sah).
}

func TestMigrationsArePostgreSQL(t *testing.T) {
	// Telusuri scripts/db/*.sql (abaikan komentar baris -- ...):
	// Gagal bila menemukan: `ENGINE=`, `AUTO_INCREMENT`, `TINYINT`, `UNSIGNED`,
	// `JSON_ARRAY(`, `ON DUPLICATE KEY`, `INSERT IGNORE`, `PREPARE `, `DELIMITER`,
	// `ON UPDATE CURRENT_TIMESTAMP`, `CHANGE COLUMN`, `LIKE hris_go`, `DATABASE()`.
	// Juga pastikan 0010_import_legacy.sql tidak ada.
}
```

- [ ] **Step 2: Jalankan uji, pastikan gagal (bila ada sisa) dan lulus setelah bersih**

Run: `cd api && go test ./internal/db -run 'TestNoMySQLDialectInServerCode|TestMigrationsArePostgreSQL' -v`
Expected: awalnya FAIL jika masih ada sisa pola; perbaiki sisanya sampai PASS. (Jika semua tugas sebelumnya sudah bersih, uji ini lulus langsung dan tetap menjadi pagar.)

- [ ] **Step 3: Dokumentasi & konfigurasi**
  - `README.md`: bagian prasyarat MySQL → PostgreSQL 15+ (dev) + cara membuat database kosong; `DATABASE_DSN` contoh URL PostgreSQL; `MYSQL_SOURCE_DSN` untuk `mysql2pg`; langkah migrasi (`go run ./cmd/migrate` kini tidak membuat DB bila tak punya izin—jelaskan); hapus penjelasan `0010_import_legacy`/`hris_go` otomatis dan ganti dengan `mysql2pg`; tambah bagian `TEST_DATABASE_DSN` untuk uji integrasi; perbarui pohon struktur (`internal/migrate`, `testdb`, `cmd/mysql2pg`, `integration`) dan kalimat "satu pool MySQL" → PostgreSQL.
  - `docs/arsitektur.md`: ganti semua sebutan MySQL/pool MySQL/DSN MySQL dengan PostgreSQL; tambah keterangan P0 selesai di status fase; daftar folder disesuaikan.
  - `docs/desain-klien-server.md`: "21 file migrasi"/"21 migrasi" → 19 file.
  - Cek `api/.env.example` sudah memakai URL PostgreSQL & `MYSQL_SOURCE_DSN` (dari Task 1); perbarui bila ada sisa.
  - `grep -rni "mysql\|hris_go"` di repo: hanya boleh tersisa di `cmd/mysql2pg`, dokumen historis (`docs/aplikasi-lama-…`, `catatanku`), `go.mod`/tool, dan komentar/teks yang menjelaskan asal-usul data lama.

- [ ] **Step 4: Verifikasi akhir P0 (bukti lengkap)**
  1. `cd api && go test ./...` (dengan `TEST_DATABASE_DSN` kosong → unit pass, integrasi skip).
  2. `cd api && TEST_DATABASE_DSN='postgres://…/hris_test?sslmode=disable' go test ./... -count=1 -v` → semua lulus termasuk integrasi + testdb.
  3. `cd api && go build -o server.exe ./cmd/server && go vet ./...`
  4. Di mesin dev: `go run ./cmd/migrate` (0 baru) → `go run ./cmd/mysql2pg --verify-only` → `users_checksum … MATCH`, semua baris tabel sama; `.env` menunjuk PostgreSQL hasil salin; `start.bat` (atau `go run ./cmd/server`) lalu jalankan `scripts/verify/iam-smoke.ps1`, `master-smoke.ps1`, `calendar-smoke.ps1`, `employee-smoke.ps1`, `setting-smoke.ps1`, `page-setting-smoke.ps1` → semua lulus; smoke UI `.mjs` dijalankan bila lingkungan Vite tersedia.
  5. Catat hasil bukti singkat (tanggal, perintah, hasil) di `docs/verifikasi.md` bagian P0.

- [ ] **Step 5: Commit**

```bash
git add api/internal/db/dialect_test.go README.md docs/arsitektur.md docs/desain-klien-server.md docs/verifikasi.md api/.env.example scripts/verify
git commit -m "tutup P0: pagar dialek PostgreSQL, dokumentasi, dan bukti verifikasi"
```
