# HRIS v2

Satu aplikasi, dua engine: **core** (operasional penuh) dan **supervisor**
(audit, tabel `sup_*`, perhitungan sendiri). Satu aplikasi melayani satu cabang,
satu cabang boleh punya banyak work base.

Dokumen acuan:

- [`docs/arsitektur.md`](docs/arsitektur.md) — keputusan, dua engine, RBAC V/C/U/D, struktur, fase kerja.
- [`docs/desain-klien-server.md`](docs/desain-klien-server.md) — mode server & klien desktop, PostgreSQL tertanam, sinkronisasi, update otomatis (ringkasan di arsitektur §2.8 & §8.1).
- [`docs/catatan-desain-iam.md`](docs/catatan-desain-iam.md) — pengguna, role, katalog izin, scope work base.
- [`docs/rencana-setting.md`](docs/rencana-setting.md) — serah-terima & rencana modul Setting.
- [`docs/rencana-data-master.md`](docs/rencana-data-master.md) — rencana & catatan F3 Data Master + F4a Kalender.
- [`docs/rencana-karyawan.md`](docs/rencana-karyawan.md) — rencana modul Karyawan (tujuh item, dikerjakan satu per satu).
- [`docs/komponen-ui.md`](docs/komponen-ui.md) — katalog komponen UI.
- [`docs/api.md`](docs/api.md) — kontrak API yang sudah berjalan.
- [`docs/aplikasi-lama-hris-goserver.md`](docs/aplikasi-lama-hris-goserver.md) — peta aplikasi lama.

## Status

| Fase | Isi | Status |
|---|---|---|
| F0 | Setup, konfigurasi, migrasi, auth sesi, RBAC V/C/U/D, engine guard, router, 403 | ✅ |
| F2 | Layout (sidebar/topbar/footer), toggle engine, tema, halaman login | ✅ |
| Dashboard | 4 KPI, chart payroll 6 periode, kontrak berakhir, audit log, ultah | ✅ |
| F1 | Katalog izin + matriks role management/hrmanager/auditor + scope work base per user | ✅ |
| User Manager | API pengguna, role, dan matriks izin (`/core/users`, `/core/roles`, `/core/permissions`) | ✅ |
| User Manager UI | `/admin/platform/pengguna` + `/admin/platform/role` (matriks centang) | ✅ |
| Setting | Profil perusahaan & cabang (logo, tanda tangan PIC) + identitas instalasi | ✅ |
| F3 Data Master | Work base + titik absen, bagian berhierarki, jabatan, golongan gaji, katalog referensi | ✅ |
| F4a Kalender & Libur | Kalender kerja, pola akhir pekan, hari libur nasional/perusahaan | ✅ |
| F4 Karyawan | Item 1: Daftar Karyawan, profil, keluarga, dokumen, penempatan awal, impor/ekspor | ✅ |
| F4+ | Modul bisnis lanjutan (pengelolaan karyawan, kontrak, kompensasi, gaji, jadwal, kehadiran, payroll, …) | ⬜ |
| F5 | Modul engine supervisor (dataset, rekonsiliasi, temuan) | ⬜ |
| P0 | Migrasi PostgreSQL (`pgx`, 19 migrasi, `cmd/mysql2pg`) | ✅ |
| P1 | PostgreSQL tertanam, binary `hris server\|client`, jendela WebView, lock instance klien | ✅ |
| P2 | Fondasi sync & pairing (`sync_*`, `node_id`, TLS, bootstrap snapshot) | ⬜ |
| P3 | Sinkron penuh (semua tabel, blob, kunci unik bentrok, tombol & jadwal sinkron) | ⬜ |
| P4 | Konflik sinkronisasi & keputusan superadmin | ⬜ |
| P5 | Installer Windows/Linux, layanan OS, backup & `hris restore` | ⬜ |
| P6 | Update otomatis (manifest bertanda tangan, rollback) | ⬜ |

F1 dikerjakan dengan cara berbeda dari rencana awal: 111 permission aplikasi lama
**tidak** disalin (aplikasi lama hanya referensi). Matriks diturunkan dari katalog
resource V/C/U/D sendiri, dan superadmin memakai wildcard agar modul baru tidak
kehilangan akses. Rincian: [`docs/catatan-desain-iam.md`](docs/catatan-desain-iam.md).

## Prasyarat

- Go 1.27+
- Node.js 20+ dan npm
- PostgreSQL **tidak wajib dipasang**: kedua mode memakai PostgreSQL tertanam
  (binary resmi PostgreSQL 17, diunduh otomatis dari Maven saat pertama kali
  jalan atau disediakan lewat `PG_BINARIES_DIR`). PostgreSQL eksternal hanya
  opsional untuk server (`PG_EMBEDDED=false`) atau uji integrasi
  (`TEST_DATABASE_DSN`).
- MySQL 8 hanya bila ingin memindahkan data dari aplikasi/database lama (`cmd/mysql2pg`)

## 1. Konfigurasi

```powershell
cd api
Copy-Item .env.example .env
```

Sesuaikan minimal:

| Variabel | Keterangan |
|---|---|
| `DATA_DIR` | Folder data per komputer (`pgdata/`, `pgcache/`, `pgruntime/`, `logs/`, `storage/`, `client.lock`). Kosong = `%ProgramData%\HRIS` (Windows) / `/var/lib/hris` (Linux); untuk dev arahkan ke folder yang bisa ditulis, mis. `../local/data` |
| `PG_EMBEDDED` | `true` (default) = PostgreSQL tertanam. Mode klien selalu tertanam; `false` hanya untuk server dengan `DATABASE_DSN` |
| `PG_PORT` | Port PostgreSQL tertanam (`0` = pilih port bebas di `127.0.0.1`) |
| `PG_BINARIES_DIR` | Folder runtime PostgreSQL siap pakai (mis. `pgsql/` dari bundel atau `bin/pg_ctl` + `bin/postgres`). Kosong = deteksi `pgsql/` di samping binary atau `DATA_DIR/pgsql`, lalu unduh otomatis ke `pgcache/` |
| `HTTP_ADDR` | Override alamat dengar HTTP. Kosong = server `0.0.0.0:APP_PORT`, klien `127.0.0.1:APP_PORT` |
| `DATABASE_DSN` | Hanya untuk server eksternal `PG_EMBEDDED=false` atau uji dengan `TEST_DATABASE_DSN` |
| `MYSQL_SOURCE_DSN` | DSN MySQL lama — hanya dipakai `cmd/mysql2pg` untuk memindahkan data |
| `TEST_DATABASE_DSN` | URL PostgreSQL kosong khusus uji integrasi (`go test`) |
| `BRANCH_ID` | Kode cabang; **harus sama** dengan `branch.code` |
| `SESSION_SECRET` | String acak ≥ 48 karakter |

## 2. Migrasi

Migrasi otomatis dijalankan saat `hris server`/`hris client` start. Untuk
menjalankannya terpisah:

```powershell
cd api
go run ./cmd/hris migrate
# atau (kompatibel lama, memakai DATABASE_DSN eksternal):
go run ./cmd/migrate
```

Perilaku:

1. Membuat database PostgreSQL bila belum ada (bila kredensial punya izin), lalu
   menjalankan 19 file `scripts/db/*.sql` berurutan, dicatat di `schema_migrations`.
2. Skema PostgreSQL bersih + seed: role & matriks izin superadmin, identitas
   cabang, katalog izin, work base `BASE-01`, kalender tahun berjalan, katalog
   referensi, dan konstanta karyawan.
3. Tidak ada lagi impor lintas-database MySQL di file migrasi (tabel warisan
   seperti `audit_logs`, `employee_contracts`, `pay_periods`, `pay_records`,
   `leave_types`, `leave_requests`, `konstanta`, `companies` didefinisikan di
   `0005_legacy_tables.sql`; datanya dipindahkan alat terpisah).
4. **Memindahkan data MySQL lama** (database `hris` yang sudah berisi data
   produksi) setelah migrasi PostgreSQL berjalan:

   ```powershell
   go run ./cmd/mysql2pg --confirm      # kosongkan tabel target (kecuali schema_migrations), salin semua tabel + ID
   go run ./cmd/mysql2pg --verify-only  # bandingkan jumlah baris tiap tabel + checksum users (harus MATCH)
   ```

   ID dipertahankan, foreign key ditunda dalam satu transaksi, dan sequence
   identity disetel ulang ke MAX(id). Alat ini gagal dengan exit non-zero bila
   ada tabel/checksum yang tidak cocok.

Aman dijalankan berulang: file yang sudah tercatat tidak dijalankan lagi, dan
`mysql2pg` memeriksa hasil salinan.
## 3. Menjalankan

**Dua mode dalam satu binary (`cmd/hris`):**

```powershell
cd web; npm install; npm run build; cd ..
cd api
go build -o hris.exe ./cmd/hris

# Mode server (headless): HTTP di 0.0.0.0:<APP_PORT>, melayani web & klien, tanpa jendela
.\hris.exe server

# Mode client (desktop): HTTP hanya 127.0.0.1:<APP_PORT> + jendela WebView (WebView2 di Windows)
.\hris.exe client

# Migrasi saja
.\hris.exe migrate
```

- Kedua mode menyalakan PostgreSQL tertanam di `DATA_DIR` dan menjalankan
  migrasi otomatis sebelum HTTP siap. `cmd/server` tetap ada sebagai alias mode
  server untuk skrip lama (`go build -o server.exe ./cmd/server`).
- `hris migrate` dengan `PG_EMBEDDED=false` memakai `DATABASE_DSN` eksternal.
- Klien kedua pada komputer/data dir yang sama mendeteksi lock instance dan
  hanya membuka jendela ke URL yang sudah berjalan (tidak menyalakan PostgreSQL
  kedua).
- Linux klien: build dengan CGO memakai `webview_go` (butuh WebKitGTK2); build
  tanpa CGO memakai fallback `xdg-open` ke browser default. Jendela WebView2 di
  Windows memakai `jchv/go-webview2` (tanpa CGO).

**Bundel siap-pakai — client & server, termasuk PostgreSQL:**

```powershell
cd api
go run ./cmd/bundle            # hasil di ../bundle (default)
```

Isi bundel:

```text
bundle/
├── api/        hris.exe, .env (+ .env.example), pgsql/  (runtime PostgreSQL 17.5 lengkap)
├── web/dist/   frontend hasil build
└── scripts/db/ 19 migrasi PostgreSQL
```

Jalankan dari folder `bundle/api`: `hris.exe client` (desktop) atau `hris.exe server`.
**Runtime PostgreSQL ikut di bundel** (`api/pgsql`) sehingga mode klien maupun server
tidak perlu memasang PostgreSQL dan tidak mengunduh apa pun saat instalasi. Urutan
pencarian runtime PostgreSQL: `PG_BINARIES_DIR` → `pgsql/` di samping binary → `DATA_DIR/pgsql`
→ unduh otomatis. Edit `bundle/api/.env` (`SESSION_SECRET`, `BRANCH_ID`) sebelum dipakai.
Installer P5 tinggal membungkus folder ini (`--skip-web-build` bila `web/dist` sudah ada).

**Skrip bantu Windows — `dev.bat`:**

Menjalankan mode pengembangan tanpa build exe: `go run ./cmd/hris server` di jendela
terpisah + `npm run dev` (Vite) di jendela ini. Prasyarat: `api\.env` sudah ada.
Hentikan dengan Ctrl+C di jendela Vite lalu tutup jendela HRIS API.

Untuk build manual (bukan dev): `go build -o hris.exe ./cmd/hris` di `api/` dan
`npm run build` di `web/`.

**Pengembangan (dua proses, mode server + Vite):**

```powershell
# terminal 1
cd api; go run ./cmd/hris server     # :APP_PORT (default 8070)

# terminal 2
cd web; npm install; npm run dev     # :5173, proxy /api & /storage ke APP_PORT
```

**Uji integrasi terhadap PostgreSQL tertanam** (mengunduh binary PG sekali):

```powershell
cd api
$env:TEST_EMBEDDED_PG = '1'
go test ./internal/pgrt ./internal/app -v
```

Dengan PostgreSQL eksternal: isi `TEST_DATABASE_DSN` ke database kosong lalu
`go test ./...`.

## Akun

User disalin dari aplikasi lama, jadi email & kata sandi lama tetap berlaku.
Contoh: `superadmin@uranop.com` (password mengikuti aplikasi lama).

Role awal: `superadmin` (izin penuh, dua engine), `management`, `hrmanager`,
`auditor`. Matriks izinnya diisi pada F1 dan diperluas saat modul baru ditambah;
rincian ada di [`docs/catatan-desain-iam.md`](docs/catatan-desain-iam.md).

## Struktur singkat

```text
api/
├── cmd/{hris,server,migrate,routedump,mysql2pg,bundle}/ // hris = binary utama dua mode; bundle = siapkan folder distribusi + PG
└── internal/
    ├── auth/       sesi cookie, RBAC V/C/U/D, guard engine
    ├── config/     .env, BRANCH_ID, DSN, mode, DATA_DIR, PG tertanam
    ├── db/         satu pool PostgreSQL (pgx)
    ├── app/        siklus hidup server/client: PG → migrasi → HTTP → jendela
    ├── pgrt/       runtime PostgreSQL tertanam (127.0.0.1, embedded-postgres)
    ├── instancelock/ kunci instance klien tunggal per komputer
    ├── desktop/    jendela WebView per OS (Windows go-webview2; Linux webview_go/xdg-open)
    ├── migrate/    runner migrasi + pagar dialek PostgreSQL
    ├── testdb/     harness uji integrasi (schema uji + migrasi)
    ├── integration/ uji HTTP terhadap PostgreSQL
    ├── engine/     core/ & supervisor/ (Deps terpisah)
    ├── httpx/      satu bentuk respons
    ├── audit/      penulis jejak perubahan ke `audit_logs`
    ├── router/     middleware + mount dua engine + SPA
    └── modules/
        ├── core/      dashboard, iam, setting, pagesetting, organization, reference,
        │              schedule, employee
        ├── supervisor/ (F5)
        └── shared/     (formula murni, tanpa DB)
web/
├── public/{fonts,vendor}   aset lokal (Boxicons, Roboto Condensed)
└── src/
    ├── components/  katalog UI (didaftarkan global lewat components/index.js)
    ├── layouts/     Root, Admin, Supervisor
    ├── pages/       admin/{dashboard,organization,schedule,master,employee,platform,setting},
    │                supervisor/dashboard, Login, Errors
    ├── router/      core.routes.js, supervisor.routes.js, guard
    ├── stores/      auth (izin), engine (ruang kerja), workBase (pita tab)
    └── styles/      tokens.css + components.css (design system) + app.css
scripts/
├── db/       0001..0120 (skema, impor, seed, index, IAM, profil cabang,
│             page settings, Data Master, kalender/libur, konstanta karyawan,
│             setengah hari, data induk karyawan)
└── verify/   ui-smoke.mjs, iam-smoke.ps1, iam-ui-smoke.mjs,
             setting-smoke.ps1, setting-ui-smoke.mjs,
             master-smoke.ps1, master-ui-smoke.mjs,
             calendar-smoke.ps1, employee-smoke.ps1, employee-ui-smoke.mjs
storage/      berkas publik (logo cabang) — disajikan sebagai /storage/*
              + private/ untuk foto/dokumen karyawan (tidak disajikan publik)
```

## Verifikasi

```powershell
cd api; go test ./...; go vet ./... # untuk uji integrasi: set TEST_DATABASE_DSN ke database PostgreSQL kosong
cd web; npm run build
```

Smoke API (butuh server berjalan; port dibaca dari `APP_PORT` di `api/.env`);
memakai cookie sesi bertanda tangan, jadi tidak perlu kata sandi akun:

```powershell
pwsh scripts/verify/iam-smoke.ps1
pwsh scripts/verify/setting-smoke.ps1
pwsh scripts/verify/page-setting-smoke.ps1
pwsh scripts/verify/master-smoke.ps1
pwsh scripts/verify/calendar-smoke.ps1
pwsh scripts/verify/employee-smoke.ps1
```

Smoke UI User Manager (login nyata di browser + simpan matriks izin pada role
sementara). Butuh browser dengan port debug `9222` dan `web/dist` terbaru:

```powershell
node scripts/verify/iam-ui-smoke.mjs
node scripts/verify/setting-ui-smoke.mjs
node scripts/verify/master-ui-smoke.mjs
node scripts/verify/employee-ui-smoke.mjs
```

Smoke UI dashboard (butuh browser headless dengan port debug 9222):

```powershell
msedge --headless=new --remote-debugging-port=9222 --user-data-dir=tmp/edge-profile about:blank
node scripts/verify/ui-smoke.mjs
```

Hasil terakhir ada di [`docs/verifikasi.md`](docs/verifikasi.md); tangkapan layar
di [`docs/screenshots/`](docs/screenshots) (dashboard, pengguna, role & izin,
profil cabang, identitas instalasi, Data Master, kalender, dan daftar karyawan).

## Catatan

- **Satu database, dua kelompok tabel.** Core tanpa prefix, supervisor `sup_*`.
  Pemisahan ditegakkan di kode (Deps per engine) dan diuji.
- **Sesi cookie HttpOnly** (HMAC), bukan token di localStorage.
- **Izin V/C/U/D** dimuat sekali per request; `V=0` memaksa C/U/D menjadi 0.
- **Engine ditentukan URL**: `/admin` (core), `/supervisor` (audit).
- **Berkas publik** disajikan dari `STORAGE_DIR` lewat `/storage/*` (tanpa daftar
  folder; logo cabang). Prefix `private/` selalu 404; foto/dokumen karyawan
  hanya keluar lewat endpoint ber-izin.
- **Karyawan** dibangun ulang dengan ID lama dipertahankan. Satu karyawan punya
  paling banyak satu periode kerja terbuka (dijaga unique parsial). Daftar per
  work base memakai penempatan terakhir; papan penempatan hanya untuk yang belum
  pernah ditempatkan. Impor/ekspor CSV; hapus = arsip dengan penjagaan pemakaian.
- **Pengaturan halaman** disimpan per cabang (satu baris per `page_key`), default
  tetap di kode; `GET /core/page-settings/{pageKey}` selalu menjawab dengan
  `is_default` agar klien tidak perlu membedakan "belum diatur" dan 404.
- **Data Master** memakai tabel organisasi baru; data lama dipindahkan dengan ID
  tetap lewat `cmd/mysql2pg`, sehingga riwayat karyawan tetap menunjuk baris yang benar. Kode master tidak dapat diubah dan
  penghapusan bersifat *soft delete* dengan penjagaan pemakaian.
- **Katalog referensi** menggantikan `konstanta`. Kode item (mis. `pkwt`,
  `monthly`, `resign`) adalah nilai yang disimpan di tabel karyawan/kontrak;
  label dan warna boleh berubah, kode tidak.
- **Kalender & hari libur** disimpan terpisah dari referensi karena punya tahun,
  pola hari (kerja/setengah hari/libur), dan tanggal. Kalender default per tahun
  dipakai kehadiran dan payroll; hari libur boleh berada di luar tahun kalender
  untuk kebutuhan periode lintas tahun.
- Dashboard memakai **realisasi** `pay_records` untuk periode berjalan
  (`on_record`). Estimasi on-the-fly menyusul bersama modul payroll.

