# Verifikasi — F0, Auth, Layout, Dashboard, IAM, Setting, Data Master, Kalender, Karyawan

Diuji 28 November 2026 di mesin pengembangan; bagian Data Master ditambahkan
1 Desember 2026. Semua bukti di bawah berasal dari eksekusi nyata terhadap
database salinan produksi (`hris`, diimpor dari `hris_go`).

Lingkungan: Go 1.27.1 · Node 24.21.0 · MySQL 8.4.9 · Chrome headless 1366×768.

---

## 1. Migrasi

```
terpasang 0001_schema_core.sql (435ms)
terpasang 0010_import_legacy.sql (21.472s)
terpasang 0020_seed_rbac.sql (39ms)
terpasang 0030_seed_branch.sql (10ms)
```

Tambahan setelah pengukuran dashboard:

```
terpasang 0040_indexes.sql (1.881s)
```

`0040` menambahkan index `audit_logs (created_at)` karena query dashboard
(`ORDER BY created_at DESC LIMIT 15`) melakukan filesort 282 ribu baris.
Waktu respons `GET /api/v1/core/dashboard` turun dari **±1.000 ms** menjadi
**12–45 ms**.

Data yang tersalin:

| Tabel | Baris |
|---|---:|
| `users` | 7 |
| `employees` | 241 |
| `employee_profiles` | 241 |
| `employee_work_histories` | 318 |
| `employee_contracts` | 624 |
| `leave_requests` | 1.580 |
| `leave_types` | 14 |
| `pay_periods` | 12 |
| `pay_records` | 404 |
| `audit_logs` | 282.424 |
| `work_bases` | 1 |
| `departments` | 10 |
| `positions` | 38 |
| `konstanta` | 52 |
| `companies` | 1 |

Tabel baru: `branch`, `roles`, `role_permissions`, `user_roles`,
`schema_migrations`.

Seed RBAC:

| Role | engine_access | Izin |
|---|---|---|
| superadmin | core, supervisor | 91 resource core + 12 resource supervisor (V/C/U/D penuh) |
| management | core | 0 (menunggu F1) |
| hrmanager | core | 0 (menunggu F1) |
| auditor | supervisor | 0 (menunggu F5) |

Pemetaan user lama: `superadmin@uranop.com` → superadmin,
`management@uranop.com` → management, `hr@uranop.com` → hrmanager. Empat akun
lain belum diberi role (F1).

> Keadaan di atas adalah hasil seed awal. Matriks role berubah pada migrasi
> `0050_iam.sql` — lihat §6.

## 2. Build & tes backend

```
go build ./...   lulus (tanpa keluaran)
go vet ./...     lulus (tanpa keluaran)
go test ./...    ok  github.com/hris-majalengka/api/internal/auth  1.327s
```

Tes yang berjalan (9):

| Tes | Yang dibuktikan |
|---|---|
| `TestSessionRoundTrip` | token sesi sah diterima; token diubah/dikosongkan ditolak |
| `TestExpiredSession` | sesi kedaluwarsa ditolak |
| `TestNormalizedForcesActionsOff` | `V=false` memaksa C/U/D menjadi false |
| `TestRequirePermissionCore` | bit `view` lolos; `create` tanpa bit → 403 |
| `TestRequirePermissionIsEngineAware` | izin core tidak bocor ke engine supervisor |
| `TestRequireEngine` | user tanpa `engine_access` supervisor → 403 |
| `TestCheckPasswordLaravelPrefix` | hash Laravel `$2y$` tetap terverifikasi |
| `TestWildcardAppliesToEveryResource` | role `all_permissions` lolos untuk resource apa pun, tetapi tidak membuka engine supervisor |
| `TestResolveWorkBase` | pemilihan work base: satu otomatis, dua tanpa pilihan → kosong, di luar akses → error |

## 3. Smoke API

| Pemeriksaan | Hasil |
|---|---|
| `GET /api/v1/health` | `200 {"status":"ok"}` |
| `POST /api/v1/auth/login` (superadmin) | `200` + cookie `hris_session` |
| `GET /api/v1/auth/me` | user, `engine_access: [core, supervisor]`, role superadmin |
| Izin termuat | 91 resource core + 12 resource supervisor |
| `GET /api/v1/core/dashboard` | `200` |
| Nilai KPI | karyawan 225 · cuti 27 · izin 0 · payroll 0 |
| Chart payroll | 6 periode |
| Kontrak berakhir | 10 baris |
| Audit log terbaru | 15 baris |
| Ultah bulan ini | 19 baris |

## 4. Build frontend

```
vite v6.4.6 building for production...
dist/index.html                    0,90 kB
dist/assets/index-*.css           42,16 kB │ gzip: 8,21 kB
dist/assets/index-*.js           121,73 kB │ gzip: 46,67 kB
✓ built in 1,47s
```

Aset lokal ikut tersalin: `dist/fonts/` (Boxicons 4 format + Roboto Condensed),
`dist/vendor/boxicons.min.css`, `dist/favicon.svg`.

## 5. Smoke UI (Chrome headless, login form nyata)

```
loginTitle : "Masuk ke akun Anda"
submitted  : true
path       : /admin/dashboard
heading    : "Selamat siang, Super  · LIVE"
kpi        : Total Karyawan · Cuti Periode Ini · Izin Periode Ini · Total Payroll
kpiValues  : 225 · 27 · 0 · Rp 0
cards      : Progress Gaji Bulanan · Kontrak Berakhir · Aktivitas Terbaru · Ulang Tahun Bulan Ini
auditRows  : 15
sidebar    : Dashboard
engineToggle: true
overflowCards: 0
failedRequests: []
errors     : []

SMOKE UI LOLOS
```

Tangkapan layar:

- `docs/screenshots/login.png`
- `docs/screenshots/dashboard-light.png`
- `docs/screenshots/dashboard-dark.png`

Dua masalah yang ditemukan pada percobaan pertama dan sudah diperbaiki:

1. `/auth/me` dipanggil di halaman login → 401 di konsol. Guard kini tidak
   memanggil `/auth/me` pada route tamu.
2. Kartu kontrak & tabel audit melimpah keluar kartu. Daftar kini dibatasi
   `max-height` dan menggulir di dalam kartu (`overflowCards: 0`).

## 6. IAM — migrasi `0050_iam.sql` (29 November 2026)

```
selesai: 1 migrasi baru, 0 dilewati, database "hris"
terpasang 0050_iam.sql (319ms)
```

Cadangan baris IAM diambil lebih dulu (`users` 7, `roles` 4, `role_permissions` 103,
`user_roles` 3) karena DDL MySQL tidak bisa dibatalkan.

### 6.1 Kata sandi tujuh akun tidak berubah

`SHA256` atas `id|email|hash` berurutan, diukur sebelum dan sesudah migrasi:

```
sebelum : f3763303b29eb5e044dabe431442d1195c3208f311fed2ed1f344a9e6713cd2d
sesudah : f3763303b29eb5e044dabe431442d1195c3208f311fed2ed1f344a9e6713cd2d
```

Id 1–7 dan email tetap; kolom `password` hanya berganti nama menjadi `password_hash`.
Tidak ada reset, tidak ada akun yang dibuat ulang.

### 6.2 Bentuk tabel

`users`: `id`, `employee_id`, `name`, `email`, `password_hash`, `phone`, `is_active`,
`must_change_password`, `work_base_scope_all`, `last_login_at`, `last_login_ip`,
`created_at`, `updated_at`, `deleted_at`. Kolom `uuid`, `remember_token`,
`email_verified_at`, `employee_number` dibuang.

Tabel baru: `user_work_bases` (user_id, work_base_id), katalog `permissions`,
kolom `roles.all_permissions`.

### 6.3 Katalog dan matriks

| Ukuran | Nilai |
|---|---|
| Katalog `permissions` | 103 (91 core + 12 supervisor; 73 mode `full` + 30 mode `action`) |
| `role_permissions` superadmin | 103 |
| `role_permissions` hrmanager | 84 |
| `role_permissions` management | 64 |
| `role_permissions` auditor | 12 |

Pemeriksaan integritas (semua bernilai 0, sesuai harapan):

| Pemeriksaan | Hasil |
|---|---|
| Resource aksi dengan `can_view = 0` | 0 |
| Baris matriks yatim (resource di luar katalog) | 0 |
| `user_roles` menunjuk role yang tidak ada | 0 |
| Resource `action` tanpa `action_bit` | 0 |
| Resource `full` dengan `action_bit` | 0 |
| `engine.switch` pada hrmanager | 0 baris (disengaja) |

### 6.4 Uji end-to-end lewat server nyata

Sesi dibuat dengan menandatangani cookie `hris_session` memakai `SESSION_SECRET`,
sehingga setiap role bisa diuji tanpa mengetahui kata sandi akun.

| Pemeriksaan | Hasil |
|---|---|
| Server diluncurkan ulang dengan biner baru | PID baru, `/api/v1/health` → `200` |
| `POST /auth/login` kata sandi salah | `401 invalid_credentials` (bukan 500 → query `password_hash` sah) |
| `/auth/me` superadmin | 92 kunci izin core (91 resource + `*`), `work_base_scope_all: true` |
| `/core/work-bases` superadmin | `{"scope_all":true,"items":[{"id":1,"code":"BASE-01","name":"Utama"}]}` |
| `/core/dashboard` superadmin | `200`; karyawan 225 · chart 6 · kontrak 10 · ultah 19 |
| `/auth/me` hrmanager | 84 resource core; `employee` V/C/U/D; `payroll.entry` V/C/U **tanpa D**; `user` tidak ada; `dashboard` V saja |
| `/auth/me` management | 64 resource core; `employee` V saja; `payroll.entry` tidak ada; `leave.request.approve` U |
| `/core/work-bases` user tanpa role | `403 engine_forbidden` |

### 6.5 Yang belum

Endpoint CRUD pengguna/role dan layar User Manager belum dibangun; 4 akun lama
(`hrast@`, `adm@`, `hrbranch@`, `hrbast@`) masih tanpa role sehingga belum bisa masuk.
Rinciannya di [`catatan-desain-iam.md`](catatan-desain-iam.md).

## 7. User Manager — API IAM (29 November 2026)

Migrasi: `0060_seed_akun.sql` (role terbatas + penetapan akun) dan
`0070_users_email_tombstone.sql` (email akun terhapus tidak menahan indeks unik).

Skrip verifikasi: `scripts/verify/iam-smoke.ps1` (butuh server berjalan di `:8091`).
Sesi dibuat dengan menandatangani cookie `hris_session`, jadi tidak perlu kata sandi
akun. **Hasil: 32 pemeriksaan, 32 lulus, 0 gagal**, dan skrip yang sama lulus saat
dijalankan dua kali berturut-turut (membuktikan email bisa dipakai ulang setelah
akun dihapus).

| Kelompok | Yang dibuktikan |
|---|---|
| Katalog | `GET /core/permissions` → 103 resource, 17 grup |
| Role | 7 role; `superadmin.all_permissions`; role `kasbon`/`monitoring`/`pengawas` ada |
| Akun lama | `hr@` & `hrast@` → `[dashboard]` core saja; `adm@` → `[dashboard, kasbon]` dengan C/U/D kasbon; `hrbranch@` & `hrbast@` → hanya `sup.dashboard`, tanpa izin core |
| CRUD pengguna | buat 201 (scope_all tanpa work base), ubah 200, reset sandi 200, hapus 200 |
| CRUD role | buat 201, matriks 200, role memuat 3 izin, hapus 200 |
| Matriks | aksi impor dipaksa `V=1` + bit `C` saja walau klien mengirim V=false dan U; resource di luar katalog → 422 |
| Pengaman | hapus akun sendiri 409, ubah role sendiri 409, email duplikat 422, tanpa work base 422, hapus role sistem 409, akun tanpa izin `user` → 403 |

Bug yang ditemukan dan diperbaiki pada percobaan ini:

| Gejala | Sebab | Perbaikan |
|---|---|---|
| `POST /core/users` gagal 500 setelah akun uji dihapus | email akun soft-delete masih memegang indeks unik `users.email` | `0070`: kolom `deleted_from_email`; saat dihapus, `email` menjadi `dihapus+<id>+<email>` (penanda unik) sehingga email asli bebas dipakai |

## 8. User Manager — UI (29 November 2026)

Skrip: `scripts/verify/iam-ui-smoke.mjs` — login nyata di browser (Chrome DevTools
Protocol), lalu memeriksa halaman, membuka form, dan **menyimpan matriks izin** pada
role sementara yang dibuat dan dihapus skrip itu sendiri. Prasyarat: server `:8091`,
`web/dist` terbaru, browser dengan `--remote-debugging-port=9222`.

**Hasil: LOLOS** — 0 request gagal, 0 error konsol.

| Pemeriksaan | Hasil |
|---|---|
| Menu sidebar | keadaan awal: `Dashboard`, `Pengaturan` (induk tertutup) |
| Menu bertingkat | di halaman pengguna induk terbuka otomatis; anak `Pengguna`, `Role & Izin` tampil |
| Buka/tutup manual | klik induk menutup, klik lagi membuka |
| Sidebar diciutkan | hanya ikon; anak & chevron disembunyikan |
| Klik induk saat ciut | sidebar terbuka kembali dan anaknya tampil |
| `/admin/platform/pengguna` | 7 baris, "7 akun", paginasi "Menampilkan 1–7 dari 7" |
| Form tambah pengguna | judul "Tambah pengguna"; field Nama, Email, Nomor telepon, Kata sandi, Role; 3 switch |
| Modal tertutup lewat Batal | ya |
| `/admin/platform/role` | 7 role, 116 baris matriks, 13 grup, 322 checkbox |
| Simpan matriks | 3 centang → tersimpan `employee` (V+C) dan `employee.import` (V+C, tanpa U) |
| Role uji dihapus | `200` |

Tangkapan layar: `docs/screenshots/iam-pengguna.png`,
`iam-pengguna-dark.png`, `iam-pengguna-form.png`, `iam-role.png`,
`iam-role-dark.png`, `iam-sidebar-collapsed.png`.

Skrip membersihkan `localStorage['hris:nav:open']` sebelum login supaya keadaan
sidebar yang diperiksa benar-benar keadaan awal (menu induk menyimpan status
buka/tutupnya di sana, jadi run berikutnya tidak lagi "tertutup").

Cacat tampilan yang ditemukan dari tangkapan layar dan diperbaiki:

| Gejala | Sebab | Perbaikan |
|---|---|---|
| Nama dan email/kode resource menempel (`Profil Cabangbranch.profile`) | `.cell-strong`/`.cell-sub` hanya bergaya, tidak `display: block` di dalam sel IAM | aturan penumpukan di `app.css` |
| Select status melebar satu baris penuh | `.ui-control` ber-`width: 100%` di dalam toolbar flex | kelas `.iam-select` dengan lebar tetap |
| Field form menyusut selebar label | `.ui-form-grid` 12 kolom, field tanpa `ui-col-*` | setiap field diberi `ui-col-6` |
| Panel modal tembus pandang di tangkapan layar | transisi opacity modal belum selesai saat gambar diambil | skrip menunggu 450 ms sebelum menangkap |

Perbaikan 30 November 2026 (temuan pemilik aplikasi saat meninjau layar): judul dan
tombol di kepala kedua kartu halaman Role & Izin menempel pada garis kartu.
Sebabnya `.ui-card-flush` menghapus seluruh padding kartu, termasuk kepala kartu.
`styles/components.css` kini memberi `padding: 14px 16px 0` pada
`.ui-card-flush > .ui-card-head` dan `margin: 0 16px 12px` pada
`.ui-card-flush > .ui-alert` — isi tabel/daftar tetap menempel ke tepi, kepala kartu
tidak lagi. `iam-ui-smoke.mjs` memeriksa `cardHeadPadding` (minimal 12 px) agar cacat
ini tidak kembali; `iam-role.png`, `iam-role-dark.png`, dan `dashboard-*.png`
(perbaikan ikut terlihat di kartu "Aktivitas Terbaru") diperbarui.

Regresi: `scripts/verify/ui-smoke.mjs` (dashboard) dijalankan ulang setelah menu
sidebar berubah — **LOLOS**, tanpa request gagal maupun error konsol.

## 9. Modul Setting — profil cabang & identitas instalasi (30 November 2026)

Migrasi `0080_branch_profile.sql` menambah `branch.npwp`, `email`, `website`, dan
`updated_by` (FK ke `users`, `ON DELETE SET NULL`). Migrasi lanjutan
`0090_branch_identity.sql` memisahkan **nama perusahaan** dari **nama cabang** — nilai lama
`PT KEMILAU SURYA MANDIRI` pindah ke `company_name`, `name` menjadi `KSM MAJALENGKA` — dan
menambah `pic_name`, `hr_manager_name`, `pic_signature_path`. Modul
`api/internal/modules/core/setting/` memasang tujuh endpoint; dua halaman baru:
`/admin/setting/profil-cabang` dan `/admin/setting/instalasi`. Router kini juga menyajikan
`/storage/*` dari `STORAGE_DIR`.

Keputusan bentuk penyimpanan kebijakan diambil pada sesi ini: **A — tabel per domain
berversi** (`effective_from`/`effective_to`). Belum diimplementasikan; kebijakan kerja
adalah pekerjaan berikutnya (`docs/rencana-setting.md` §3–4).

### 9.1 Build & tes backend

```
go build ./...   lulus
go vet ./...     lulus
go test ./...    ok  internal/auth · internal/modules/core/iam · internal/modules/core/setting
```

Tes baru (9 fungsi, 20 kasus termasuk subtes) di
`internal/modules/core/setting/validate_test.go`:

| Tes | Yang dibuktikan |
|---|---|
| `TestNormalizeBranchValid` | body lengkap lolos; nama dipangkas; NPWP `01.234.…` → `012345678901000` |
| `TestNormalizeBranchOnlySentFields` | hanya field yang dikirim yang ditulis (pola PUT parsial) |
| `TestNormalizeBranchEmptyToNull` | string kosong → `NULL`, bukan `""` |
| `TestNormalizeBranchRejectsBadValues` | 11 kasus: nama & nama perusahaan kosong, zona waktu asing/kosong, email salah & bentuk `Nama <email>`, situs tanpa skema/bukan http, telepon berhuruf, NPWP pendek/berhuruf |
| `TestNormalizeBranchLengthLimits` | batas 255/2000/50 karakter ditegakkan, termasuk nama PIC & HR Manager |
| `TestNormalizeBranchSignatories` | nama PIC dipangkas; nama HR Manager kosong → `NULL` |
| `TestNormalizeNPWP` | 15/16 digit diterima, 14/17/tanda garis miring ditolak |
| `TestStoredURL` | path storage → `/storage/…`, pemisah Windows dirapikan |
| `TestBuildInfoFallback` | tanpa riwayat VCS versi tetap terisi (`dev`) |

### 9.2 Smoke API — `scripts/verify/setting-smoke.ps1`

Cookie sesi ditandatangani (`SESSION_SECRET`), jadi tidak perlu kata sandi. Data cabang
diubah selama uji lalu **dikembalikan ke keadaan semula**; blok logo dan tanda tangan
dilewati bila asetnya sudah ada. **Hasil: 42 lulus, 0 gagal** saat logo belum ada;
**36 lulus** bila logo sudah ada (enam pemeriksaan blok logo dilewati).

| Kelompok | Yang dibuktikan |
|---|---|
| Profil | `GET` 200; `code` = `BRANCH_ID`; `env.matches`; zona waktu, nama perusahaan, dan nama cabang terisi |
| Validasi | nama perusahaan kosong + nama kosong + zona waktu `Mars/Olympus` + email `salah` + NPWP `123` → 422 dengan lima field; field asing (`code`) → 422 `body` |
| Simpan sebagian | nama cabang berubah; nama perusahaan & email tidak ikut; NPWP bertitik dinormalkan; nama PIC & HR Manager tersimpan; `updated_by.id = 1` |
| Izin | management GET 200 tetapi PUT 403 `branch.profile/update`; management tanpa `instance` → 403; monitoring → 403 |
| Instalasi | key `KSM@…/hris`; `branch_match`; nama perusahaan ikut; database `hris`; migrasi ≥ 9; `0090` tercatat; storage `writable` |
| Storage publik | `GET /storage/branch/` → 404 (daftar folder tidak disajikan) |
| Logo | dilewati bila sudah ada; unggah 200, disajikan `image/png`, non-gambar 422, hapus 200 |
| Tanda tangan PIC | unggah 200; `pic_signature_url` = `/storage/branch/signature-…png`; disajikan `image/png`; non-gambar 422; hapus 200 dan berkas hilang |

### 9.3 Smoke UI — `scripts/verify/setting-ui-smoke.mjs`

Login nyata di Edge headless (`--remote-debugging-port=9222`). **LOLOS** — 0 request
gagal, 0 error konsol.

| Pemeriksaan | Hasil |
|---|---|
| Menu | `Pengaturan` → Pengguna, Role & Izin, **Profil Cabang**, **Identitas Instalasi** |
| Profil cabang | judul; 11 label form (Kode, Nama perusahaan, Nama cabang, NPWP, Zona waktu, Email, Telepon, Situs web, Nama PIC / Branch Manager, Nama HR Manager, Alamat); kode `KSM` disabled; kartu tanda tangan tampil; simpan mati sebelum ada perubahan |
| Validasi 422 | nama perusahaan kosong & NPWP salah → pesan per field tampil |
| Simpan | nama cabang & nama PIC `(uji)` tersimpan; nama perusahaan tidak berubah; `updated_by` terisi; data dikembalikan lewat API |
| Tanda tangan | modal goresan dibuka, garis digambar lewat `PointerEvent` sintetis, tombol simpan aktif setelah ada goresan, PNG tersimpan, pratinjau 711 px tampil, nama PIC tercetak di bawahnya, hapus mengosongkan `pic_signature_url` |
| Instalasi | 24 baris ringkasan (termasuk nama perusahaan & nama cabang), 6 migrasi terakhir, badge `Cocok` / `local` / `dapat ditulis`; path storage absolut |

Tangkapan layar: `docs/screenshots/setting-profil-cabang.png`,
`setting-profil-cabang-dark.png`, `setting-profil-cabang-logo.png`,
`setting-profil-cabang-ttd.png`, `setting-instalasi.png`, `setting-instalasi-dark.png`.

Temuan saat menulis uji:

| Gejala | Sebab | Perlakuan |
|---|---|---|
| Klik simpan tidak bereaksi | `dirty` Vue diperbarui asinkron; tombol masih `disabled` dalam evaluasi yang sama | skrip memisahkan pengisian input dan klik (jeda 350 ms) |
| Tombol simpan tanda tangan terbaca `disabled` | sama: `hasInk` baru terpasang setelah render | skrip menunggu 300 ms sebelum membaca keadaan tombol |
| `setPointerCapture` melempar galat untuk pointer sintetis | tidak ada pointer aktif pada uji otomatis | ditangkap `try/catch` di komponen; menggambar tetap berjalan |

### 9.4 Regresi

Ketiga skrip lama dijalankan ulang setelah modul ditambah:

| Skrip | Hasil |
|---|---|
| `scripts/verify/iam-smoke.ps1` | 32 lulus, 0 gagal |
| `scripts/verify/iam-ui-smoke.mjs` | LOLOS |
| `scripts/verify/ui-smoke.mjs` | LOLOS; menu sidebar kini memuat dua item baru |

Ketiga skrip kini membaca `APP_PORT` dari `api/.env` (sebelumnya tetap `:8091`, sehingga
gagal saat port diubah ke `:8070`).

## 10. Pengaturan halaman — backend (30 November 2026)

Keputusan pemilik produk: **backend dulu**, UI menyusul; cakupan penyimpanan **per cabang**
(satu baris per `page_key`), bukan per pengguna. Aplikasi lama menyimpan `scope_type`,
`scope_id`, `effective_date`, dan `version`, tetapi `page_key`-nya `UNIQUE` sehingga
praktisnya juga satu baris per halaman — versi baru menghapus kolom yang tidak terpakai dan
menyimpan penyimpangan saja.

### 10.1 Skema & modul

Migrasi `0100_page_settings.sql`: tabel `page_settings` (`id`, `page_key` unik,
`settings` JSON, `updated_by` FK `users` `ON DELETE SET NULL`, timestamps). Tidak ada
`branch_id`/`tenant_id` (identitas cabang sudah tunggal di tabel `branch`) dan tidak ada
kolom versi (preferensi tampilan tidak memengaruhi angka payroll).

Modul `api/internal/modules/core/pagesetting/` memasang empat endpoint ber-izin
`page.setting`: `GET /core/page-settings`, `GET|PUT|DELETE /core/page-settings/{pageKey}`.
`GET` selalu `200`; halaman yang belum diatur dijawab `is_default: true` dengan
`settings: {}`, sehingga klien tidak perlu membedakan 404 dan "belum diatur".

Tes baru (5 fungsi, 10 kasus): bentuk kunci halaman (huruf kecil/angka/titik, 150 karakter),
settings objek vs array/skalar/`null`, pemadatan whitespace, dan batas 16 KB.

### 10.2 Smoke API — `scripts/verify/page-setting-smoke.ps1`

Cookie sesi ditandatangani; skrip membuat satu baris uji lalu menghapusnya.
**Hasil: 26 lulus, 0 gagal.**

| Kelompok | Yang dibuktikan |
|---|---|
| Keadaan awal | `GET` daftar 200 (array); halaman baru `is_default: true`, `settings: {}` |
| Simpan | `PUT` 200; `is_default` menjadi `false`; array & angka tersimpan dengan tipe benar; `updated_by.id = 1`; `updated_at` terisi; `GET` mengembalikan nilai yang sama; muncul di daftar |
| Validasi | settings array → 422; settings string → 422; objek 20 KB → 422 (`16 KB`); kunci `Bad_Key` → 422 `page_key`; field asing → 422 `body` |
| Izin | management GET/PUT → 403 `page.setting`; monitoring → 403 |
| Hapus | `DELETE` 200 → `is_default: true`, `settings: {}`; `GET` setelah hapus default; baris hilang dari daftar |

### 10.3 Yang belum

- Panel UI (`UiPageSettingsPanel`, `usePageSetting`) dan dukungan kolom tersembunyi di
  `UiDataTable` — sesuai keputusan, ditunda sampai ada halaman tabel yang memakainya.
- Izin `page.setting` saat ini hanya dimiliki superadmin (lewat wildcard); `management` dan
  `hrmanager` belum diberi, jadi pengaturan halaman tidak bisa diubah role lain.

## 11. Deviasi yang disengaja

| Hal | Alasan |
|---|---|
| `total_payroll` = 0 pada periode berjalan | Dashboard memakai realisasi `pay_records` (`on_record`). Estimasi on-the-fly butuh modul payroll yang belum ada. |
| Role `management`/`hrmanager`/`auditor` awalnya tanpa izin | Diisi lewat `0050_iam.sql` (§6); matriks 111 permission lama **tidak** disalin karena aplikasi lama hanya referensi. |
| Halaman `/supervisor` hanya halaman status | Modul audit dijadwalkan F5; guard engine sudah aktif dan diuji. |
| Menu sidebar hanya "Dashboard" (sejak §9 juga berisi Pengaturan) | Item lain ditambah bersama modulnya agar tidak ada tautan mati. |
| `WorkBaseSelect` belum dipasang | Data baru punya 1 work base, dan sesuai rancangan komponen hanya tampil bila >1. Endpoint `GET /core/work-bases` sudah tersedia untuk komponen itu. |
| KPI sensitif dashboard | Dashboard masih menampilkan total payroll ke siapa pun yang punya V `dashboard` (termasuk role `kasbon`). Dibatasi per izin saat modul payroll dibangun. |
| `cmd/routedump` hanya mencetak path | Dokumen menyebut ia juga mencetak resource/bit. Metadata izin masih ditulis inline di router, sehingga belum bisa dibaca ulang; perlu tabel route deklaratif sebelum bisa dicetak. |
| Halaman Setting baru memuat identitas, bukan kebijakan | Kebijakan kerja/cuti/payroll menunggu tabel per domain berversi (`rencana-setting.md` §3). Identitas dikerjakan lebih dulu karena menjawab "instalasi ini cabang apa". |
| `instance` hanya untuk superadmin | Role `management`/`hrmanager` tidak diberi resource `instance` karena halaman menampilkan path folder dan nama database. Dapat dibuka per role lewat matriks izin tanpa mengubah kode. |
| Tanda tangan hanya untuk PIC | Dokumen resmi ditandatangani Branch Manager; HR Manager tercetak sebagai nama. Bila nanti HR Manager juga perlu tanda tangan, tambahkan `hr_manager_signature_path` + endpoint dengan pola yang sama. |
| Pengaturan halaman belum punya UI | Diputuskan backend lebih dulu; panel gerigi (`UiPageSettingsPanel`) + `usePageSetting` menyusul bersama halaman tabel pertama yang butuh kolom tersembunyi. |

## 12. Cara mengulang

```powershell
# 1. backend
cd api; go test ./...; go vet ./...; go run ./cmd/migrate; go run ./cmd/server

# 2. frontend
cd web; npm run build

# 3. smoke API (tanpa kata sandi, memakai cookie bertanda tangan)
pwsh scripts/verify/iam-smoke.ps1
pwsh scripts/verify/setting-smoke.ps1
pwsh scripts/verify/page-setting-smoke.ps1
pwsh scripts/verify/master-smoke.ps1
pwsh scripts/verify/calendar-smoke.ps1

# 4. smoke UI (browser dengan port debug 9222)
msedge --headless=new --remote-debugging-port=9222 --user-data-dir=tmp/edge-profile about:blank
node scripts/verify/ui-smoke.mjs
node scripts/verify/iam-ui-smoke.mjs
node scripts/verify/setting-ui-smoke.mjs
node scripts/verify/master-ui-smoke.mjs
```

Semua skrip membaca `APP_PORT` dari `api/.env`, jadi tidak perlu diubah saat port berganti.

## 13. Data Master (F3) — 1 Desember 2026

### 13.1 Migrasi

```
terpasang 0110_master_organization.sql (777ms)
terpasang 0111_master_reference.sql (109ms)
terpasang 0112_master_permissions.sql (16ms)
```

Migrasi diuji dua kali: pada salinan database `hris` (10 bagian, 38 jabatan,
52 konstanta) dan pada database skema-kosong (instalasi baru). Keduanya lulus.

Data setelah migrasi:

| Tabel | Sebelum | Sesudah |
|---|---:|---:|
| `work_bases` | 1 | 1 (`BASE-01`, branch_id terisi, primary) |
| `departments` | 10 | 10 (`level=1`, path `/id/`) |
| `positions` | 38 | 38 (department FK valid) |
| `reference_items` | 52 (`konstanta`) | 52 |
| `reference_groups` | — | 8 |
| `permissions` | 103 | 104 (`reference`) |
| Riwayat karyawan yatim | 0 | 0 |

Foreign key baru: `work_bases.branch_id`, `work_base_points.work_base_id`,
`departments.parent_id`, `positions.department_id`,
`positions.salary_grade_id`, `positions.reports_to_position_id`, dan
`user_work_bases.work_base_id` (utang `0050` dibayar). Tabel lama disimpan
sebagai `legacy_work_bases`, `legacy_departments`, `legacy_positions`, dan
`legacy_konstanta`.

### 13.2 Tes backend

```
go test ./...   lulus
go vet ./...    lulus
```

Tes baru: pola kode, escape `LIKE`, `statusClause` ber-alias, `nullableInt`
(absen vs null vs angka), `nullableFloat`, warna/format referensi, audit
(`FromRequest`, marshal, pemotongan teks).

### 13.3 Smoke API — `scripts/verify/master-smoke.ps1`

Cookie sesi bertanda tangan; skrip membuat lalu menghapus data sementara.
**Hasil: 54 lulus, 0 gagal** (termasuk pemeriksaan konstanta karyawan).

| Kelompok | Yang dibuktikan |
|---|---|
| Daftar awal | Work base, 10 bagian, 38 jabatan, 8 grup referensi tetap terbaca |
| Work base | Buat/ubah/hapus; kode immutable 422; titik absen CRUD; lintang tanpa bujur 422 |
| Bagian | Akar + anak, path `/id/` dan `/induk/anak/`, level 2; siklus 422; hapus induk berisi anak 409 |
| Golongan & jabatan | Rentang gaji terbalik 422; jabatan memakai golongan; pindah bagian jabatan 409 `immutable_field`; hapus golongan yang dipakai 409 |
| Referensi | Buat/ubah/hapus item; hapus kode yang dipakai 409 `in_use` |
| Izin | `management` GET 200 / POST 403; `auditor` core 403 |
| Data lama | Work base, 10 bagian, 38 jabatan, referensi tetap utuh setelah uji |

### 13.4 Smoke UI — `scripts/verify/master-ui-smoke.mjs`

Login nyata sebagai superadmin; browser Edge headless 1366×1200.
**Hasil: 6 halaman F3 + form lulus.** Halaman kalender diuji di §14.

| Halaman | Baris awal | Console error | Request gagal |
|---|---:|---:|---:|
| Work Base | 1 | 0 | 0 |
| Titik Absen | 0 (empty state) | 0 | 0 |
| Bagian | 10 | 0 | 0 |
| Jabatan | 20 (halaman 1) | 0 | 0 |
| Golongan Gaji | 0 (empty state) | 0 | 0 |
| Referensi | 12 | 0 | 0 |

Form work base diuji lewat UI: modal terbuka, field terisi, submit berhasil,
baris muncul, lalu data dihapus (200). Screenshot:
`docs/screenshots/master-{work-base,titik-absen,bagian,jabatan,golongan-gaji,referensi}.png`
dan form `docs/screenshots/master-work-base-form.png`.

### 13.5 Deviasi yang disengaja

| Hal | Alasan |
|---|---|
| `positions.salary_grade_id` lama disalin sebagai NULL | Tabel golongan baru kosong dan seluruh data lama memang NULL; tidak ada nilai yang hilang |
| `departments.manager_id` lama tidak dibawa | Manajer bagian menunggu modul karyawan; kolom baru `manager_employee_id` disiapkan nullable |
| Kode referensi 1–50 karakter, bukan minimal 2 | Kode shift lama memakai satu huruf (`P`, `S`, `M`, `L`) |
| `hrmanager` tetap V untuk `work_base`/`work_base.point` | Keputusan produk D13; hanya superadmin yang mengubah work base |
| Audit ditulis ke `audit_logs` lama | Tabel sudah ada dan dibaca dashboard; belum ada modul audit tersendiri |
| Tabel `legacy_*` belum dihapus | Menunggu F4 stabil; drop dilakukan migrasi terpisah |

## 14. Kalender & Hari Libur + Konstanta Karyawan — 1 Desember 2026

### 14.1 Migrasi

```
terpasang 0113_schedule_calendar.sql (118ms)
terpasang 0114_employee_references.sql (12ms)
terpasang 0115_calendar_half_day.sql (144ms)
```

| Tabel / katalog | Sebelum | Sesudah |
|---|---:|---:|
| `work_calendars` | — | 2 (`CAL-2025`, `CAL-2026`) |
| `holidays` | — | 19 (1 di 2025, 18 di 2026) |
| `reference_groups` | 8 | 14 |
| `reference_items` | 52 | 82 |

Kalender 2026 menjadi default. `weekend_days` lama NULL diisi `[7]`
(Minggu saja), sesuai perilaku aplikasi lama; Sabtu tetap hari kerja. Hari libur
2026 berjumlah 18 karena satu baris lama
`2025-12-25` ikut tersalin ke kalender 2026; data dibiarkan apa adanya.

Konstanta baru: `gender`, `religion`, `marital_status`, `blood_type`, `bank`,
`ptkp`, dan `employment_status.contract_end`.

### 14.2 Tes backend

```
go test ./...   lulus (termasuk schedule: pola kode, weekend_days, tipe libur)
go vet ./...    lulus
```

### 14.3 Smoke API — `scripts/verify/calendar-smoke.ps1`

**Hasil: 31 lulus, 0 gagal.**

| Kelompok | Yang dibuktikan |
|---|---|
| Data lama | 2 kalender, 2026 default, weekend Minggu, 18 hari libur 2026 |
| Kalender | Buat/ubah/hapus; Minggu saja; setengah hari Sabtu; weekend tidak sah 422; kode duplikat 422; hari libur & setengah hari bertabrakan 422 |
| Hari libur | Buat/ubah/hapus; duplikat 409 `duplicate_holiday`; tanggal salah 422; hapus kalender berisi libur 409 `in_use` |
| Izin | `management` GET 200 / POST 403; `auditor` core 403 |
| Bersih-bersih | Data uji dihapus; kalender lama tetap ada |

`master-smoke.ps1` diperluas ke **54 lulus, 0 gagal**: 14 grup referensi,
`contract_end`, gender 2 item, bank 7 item, PTKP 5 item.

### 14.4 Smoke UI — `scripts/verify/master-ui-smoke.mjs`

Tujuh halaman Data Master + detail kalender lulus tanpa console error/request gagal:

| Halaman | Baris awal |
|---|---:|
| Work Base | 1 |
| Titik Absen | 0 (empty state) |
| Bagian | 10 |
| Jabatan | 20 (halaman 1) |
| Golongan Gaji | 0 (empty state) |
| Kalender Kerja | 2 kartu |
| Detail Kalender | 31 hari + 18 libur |
| Referensi | 12 |

Screenshot: `docs/screenshots/master-kalender.png` (grid kartu, gaya aplikasi lama)
dan `docs/screenshots/master-kalender-detail.png` (kalender bulanan + daftar libur).

### 14.5 Deviasi yang disengaja

| Hal | Alasan |
|---|---|
| Hari libur boleh di luar tahun kalender | Data lama punya `2025-12-25` di kalender 2026; periode gaji dapat melintasi tahun |
| `weekend_days` & `half_day_days` memakai angka ISO 1–7 | Aman untuk perhitungan, tidak bergantung nama hari |
| Setengah hari belum punya jam | Kalender hanya menandai; jam kerja setengah hari menyusul di shift/kebijakan kerja |
| PTKP memakai kode `TK0`/`K0`…`K3` | Pola kode referensi tidak mengizinkan `/`; label tetap `TK/0` dan seterusnya |
| Kalender yang masih punya hari libur tidak bisa dihapus | Belum ada relasi ke roster; penjagaan saat ini hanya hari libur |
| `schedule.calendar` dipakai untuk kalender + hari libur | Satu halaman, satu tanggung jawab; resource `schedule.holiday` bisa ditambah bila perlu pemisahan izin |


---

## 15. Modul Karyawan — Item 1: Daftar Karyawan (4 Desember 2026)

### 15.1 Migrasi `0120_employee_master.sql`

```
go run ./cmd/migrate
terpasang 0120_employee_master.sql (385ms)
```

Tabel lama diarsipkan (`legacy_employees`, `legacy_employee_profiles`,
`legacy_employee_work_histories`), tabel baru memakai foreign key ke organisasi
F3, dan data disalin dengan ID yang sama:

| Tabel | Baris | Catatan |
|---|---:|---|
| `employees` | 241 | 225 aktif, 16 nonaktif |
| `employee_profiles` | 241 | 1:1 dengan karyawan |
| `employee_work_histories` | 318 | 226 periode terbuka; 15 karyawan tanpa periode terbuka |
| `employee_families` | 211 | Diimpor dari `hris_go` |
| `employee_documents` | 0 | Tabel lama kosong |
| `employee_terminations` | 26 | 16 disetujui pada baris non-terhapus |

Perbaikan data:

- **M1** — sembilan karyawan punya dua periode terbuka. Periode yang lebih lama
  ditutup sehari sebelum periode berikutnya mulai; jumlah periode terbuka turun
  dari 235 menjadi 226 (satu per karyawan).
- `tenure_start_date` diisi dari periode paling awal bila kosong.
- `employees.user_id` dibuang; `users.employee_id` diberi foreign key
  `users_employee_id_fk`.

Pemeriksaan integritas mengembalikan 0 baris: tidak ada karyawan dengan >1
periode terbuka, tidak ada `tenure_start_date` kosong, dan tidak ada referensi
yatim ke work base/bagian/jabatan.

### 15.2 Tes backend

```
go test ./...   lulus (termasuk employee: status kontrak, normalisasi header CSV,
                path berkas privat, nama berkas, pemetaan duplikat)
go vet ./...    lulus
```

`cmd/routedump` memuat 29 route karyawan; semuanya memakai
`auth.RequirePermission` (tidak ada endpoint tanpa resource).

### 15.3 Smoke API — `scripts/verify/employee-smoke.ps1`

**Hasil: 48 lulus, 0 gagal.**

| Kelompok | Yang dibuktikan |
|---|---|
| Daftar & filter | 241 karyawan; paginasi; pencarian nama; filter bagian; urut server; statistik |
| Dashboard | `/core/dashboard` 200 dan KPI karyawan tetap 225 setelah tabel dibangun ulang |
| Izin | Akun `monitoring` ditolak 403 pada daftar karyawan |
| Buat | 201; kode tersimpan; NIK ganda 422; profil, penempatan, dan keluarga dalam satu transaksi |
| Ubah | Nama/telepon berubah; email lama tidak ikut terhapus saat field tidak dikirim |
| Keluarga | Tambah 201, ubah 200, hapus 200 |
| Dokumen | Unggah PDF 201; unduh 200 bertipe PDF; unduh tanpa sesi 401; `/storage/private/` 404; hapus 200 |
| Foto | Unggah PNG 200; unduh 200 `image/png`; hapus 200 |
| Penempatan | Papan 200 (kolom work base + belum ditempatkan); karyawan yang sudah punya work base ditolak 422 |
| Impor | Pratinjau 1 valid; simpan 1 karyawan; berkas campuran (1 sah + 1 salah) ditolak 422 dan **tidak ada baris tersimpan** |
| Ekspor | CSV 200 dengan header baku |
| Arsip | Karyawan uji 200 lalu 404; karyawan berkontrak ditolak 409 |

Data uji dibuat dengan kode/NIK berstempel waktu lalu diarsipkan di akhir.
Setelah smoke, baris uji dibersihkan manual dari database sehingga hitungan
kembali 241/225.

### 15.4 Smoke UI — `scripts/verify/employee-ui-smoke.mjs`

**Hasil: 6 lulus, 0 gagal**, tanpa console error/request gagal:

| Halaman | Yang diperiksa |
|---|---|
| `/admin/employee/daftar-karyawan` | Judul, pita tab (work base + Penempatan), baris tabel terisi |
| `/admin/employee/daftar-karyawan?tab=placement` | Papan penempatan dengan ≥2 kolom |
| `/admin/employee/daftar-karyawan/tambah` | Wizard empat langkah |
| `/admin/employee/daftar-karyawan/import` | Tombol unduh templat dan pemilih berkas |
| `/admin/employee/daftar-karyawan/detail/1` | Empat tab profil dan rincian identitas |
| `/admin/employee/daftar-karyawan/1/ubah` | Form identitas dengan kode terkunci |

Alur tambah juga diuji lewat browser nyata: isi langkah 1–2, lanjut ke
ringkasan, simpan; aplikasi berpindah ke `/detail/{id}` dengan toast
"Karyawan ditambahkan." lalu data uji diarsipkan.

Screenshot: `docs/screenshots/employee-daftar-karyawan.png`,
`employee-penempatan.png`, `employee-tambah.png`, `employee-import.png`,
`employee-detail.png`, `employee-ubah.png`.

### 15.5 Deviasi yang disengaja

| Hal | Alasan |
|---|---|
| Impor/ekspor CSV, bukan xlsx | D2; tidak menambah dependensi baru. Templat CSV UTF-8 dengan BOM dapat dibuka Excel |
| Foto diunggah setelah karyawan dibuat | Satu permintaan tambahan; karyawan tidak batal hanya karena foto gagal |
| `UiImportWizard` generik belum ada | Halaman impor memakai `UiFileInput` + tabel pratinjau; komponen generik menyusul bila dibutuhkan item 5/7 |
| Hapus karyawan = arsip | D3; kode/NIK tidak dipakai ulang. Karyawan dengan kontrak/payroll/terminasi ditolak 409 |
| Papan penempatan tidak punya kolom "lepas" | Penempatan pertama hanya menempatkan; pelepasan/pemindahan ada di item 2 |
| `no_urut` tidak dipakai | Seluruh data lama NULL; urutan memakai kolom tabel |
| Status kontrak di daftar diturunkan dari tanggal | Kolom lama sudah basi (25 kontrak `active` yang lewat `end_date`) |

---

## 16. P0 — Migrasi PostgreSQL (18 Desember 2026)

Perubahan: driver `pgx/v5`, seluruh query modul core/schedule/reference/pagesetting/setting/dashboard/IAM/karyawan di-port ke SQL PostgreSQL, 19 file migrasi `scripts/db/*.sql` ditulis ulang sebagai baseline PostgreSQL murni (0010 diganti `0005_legacy_tables.sql`), runner `internal/migrate`, harness `internal/testdb`, uji integrasi HTTP `internal/integration`, alat `cmd/mysql2pg`, dan pagar dialek `internal/db/dialect_test.go`.

Lingkungan eksekusi: Go 1.27.1 di mesin pengembangan tanpa server PostgreSQL maupun MySQL (`psql`, `mysql`, `docker` tidak tersedia). Karena itu:

| Bukti | Hasil |
|---|---|
| `go test ./...` (tanpa `TEST_DATABASE_DSN`) | Lulus — seluruh uji unit; uji `internal/testdb` & `internal/integration` ter-skip dengan pesan `TEST_DATABASE_DSN tidak diisi` |
| `TestNoMySQLDialectInServerCode`, `TestMigrationsArePostgreSQL` | Lulus — tidak ada sisa pola MySQL di kode server maupun file migrasi |
| `go build ./cmd/server`, `go vet ./...` | Lulus |
| Uji integrasi terhadap PostgreSQL nyata (migrasi 19 file, seed, CRUD tiap modul, ILIKE, JSONB, boolean, error 23505) | **Belum dijalankan** — butuh `TEST_DATABASE_DSN` ke PostgreSQL kosong |
| `cmd/mysql2pg --confirm` + `--verify-only` atas data `hris` lama | **Belum dijalankan** — butuh server MySQL sumber & PostgreSQL target |
| Smoke API `scripts/verify/*-smoke.ps1` terhadap server PostgreSQL hasil salinan | **Belum dijalankan** — menunggu dua baris di atas |

Langkah berikutnya di mesin yang memiliki PostgreSQL + MySQL:

```powershell
cd api
$env:TEST_DATABASE_DSN = 'postgres://user:pass@127.0.0.1:5432/hris_test?sslmode=disable'
go test ./... -count=1
go run ./cmd/migrate
go run ./cmd/mysql2pg --confirm
go run ./cmd/mysql2pg --verify-only     # harus MATCH semua tabel + users_checksum
# jalankan server, lalu smoke API F0–F4
```

---

## 17. P1 — PostgreSQL Tertanam & Binary Dua Mode (18 Desember 2026)

Yang dikerjakan: `internal/pgrt` (PostgreSQL 17.5.0 tertanam via `fergusstrange/embedded-postgres`, `listen_addresses=127.0.0.1`, initdb UTF8), `internal/instancelock` (klien tunggal per komputer + deteksi lock stale), `internal/desktop` (Windows `jchv/go-webview2` CGO-free; Linux `webview_go` saat CGO atau `xdg-open`), `internal/app` (PG → migrasi → HTTP → jendela, shutdown bersih), `cmd/hris` (`server|client|migrate`) dan `cmd/server` sebagai alias server. `config` mendapat `DATA_DIR`, `PG_EMBEDDED`, `PG_PORT`, `PG_BINARIES_DIR`, `HTTP_ADDR`, `PG_*`.

Lingkungan eksekusi: Windows 10 amd64, Go 1.27.1, `CGO_ENABLED=0`, Node 24.21.0; jaringan ke `repo1.maven.org` tersedia sehingga binary PostgreSQL tertanam diunduh dan dijalankan nyata.

### Bukti yang dijalankan

| Perintah | Hasil nyata |
|---|---|
| `cd api && go test ./... -count=1` | Lulus seluruh paket unit; uji gated tanpa `TEST_EMBEDDED_PG` ter-skip |
| `cd api && go vet ./... && go build ./...` | Lulus |
| `cd api && TEST_EMBEDDED_PG=1 go test ./internal/pgrt -v -count=1` | **PASS** — PostgreSQL tertanam start di 127.0.0.1 port bebas, `SHOW listen_addresses` = `127.0.0.1`, 19 migrasi P0 terpasang, `Stop` menutup port, `Start` kedua pada data dir sama memakai data lama, migrasi kedua 0 baru/19 dilewati |
| `cd api && TEST_EMBEDDED_PG=1 go test ./internal/app -v -count=1` | **PASS** — `Run server` headless menyajikan `/api/v1/health` 200; `Run client` membuka URL `http://127.0.0.1:<port>` ke jendela (fake opener), lock `client.lock` ada saat jalan dan terhapus setelah stop; klien kedua dengan data dir sama membuka URL yang sama tanpa menyalakan PG; `MigrationsDir` salah → error, lock bersih, tidak membuka jendela |
| `cd api && go test ./internal/config ./internal/instancelock ./internal/desktop -v` | **PASS** — alamat dengar server `0.0.0.0` vs klien loopback, validasi URL WebView, lock/health/stale/corrupt |
| Validasi P0 terhadap PostgreSQL tertanam (uji `../internal/testdb` + `../internal/integration` dengan `TEST_DATABASE_DSN` dari `pgrt` sementara) | **PASS semua** — migrasi 19 file, seed fresh, IAM, organisasi, referensi/page setting/kalender, setting/dashboard, karyawan inti & sub-resource/ekspor. Dua bug uji ditemukan & diperbaiki: nama schema uji bentrok (ditambah counter atomik) dan payload kalender mengisi hari libur sekaligus setengah hari |

### Belum terverifikasi di mesin ini

- **Jendela WebView2 nyata (tampilan grafis)** tidak dapat diotomatisasi di lingkungan tanpa desktop interaktif; verifikasi manual: jalankan `hris.exe client` di Windows dan pastikan jendela HRIS terbuka ke halaman login.
- **Build Linux** (`linux && cgo` dengan WebKitGTK2, serta fallback `xdg-open`) belum dikompilasi di mesin Windows ini.
- **`cmd/mysql2pg` terhadap data MySQL nyata** belum dijalankan karena server MySQL tidak tersedia; baru uji unit konversi/irisan tabel.
- Installer `.exe`/`install.sh` dan layanan OS (Windows service/systemd) adalah P5; updater adalah P6.

### Perbaikan pasca-review P1

- Windows WebView: pembatalan ctx memakai `Dispatch` ke thread UI (bukan `Terminate` lintas-thread), dan user-data WebView2 unik per PID agar instance kedua bisa membuka jendela.
- Lock instance klien ditulis atomik (file sementara + hard-link) dengan nonce pemilik; PID mati = basi walau URL sehat; PID hidup yang masih start ditunggu sampai health siap; `Release` hanya menghapus lock miliknya; `HTTP_ADDR` non-loopback dipaksa loopback untuk klien.
- PostgreSQL tertanam: Job Object Windows `KILL_ON_JOB_CLOSE` agar postgres ikut mati bila proses induk dibunuh; `postmaster.pid` basi dibersihkan otomatis dan PID hidup menghasilkan error jelas; `hris migrate` menolak saat klien sedang berjalan.
- Fallback WebView gagal: server lokal tetap hidup dan URL dibuka di browser default; pesan manual bila browser juga gagal; subcommand divalidasi sebelum memuat konfigurasi.
- Uji gated dijalankan ulang setelah perbaikan: `TEST_EMBEDDED_PG=1 go test ./internal/pgrt ./internal/app -count=1` lulus (termasuk fallback browser dan postmaster.pid basi/hidup); `go test ./...` dan `go vet ./...` lulus.

---

## 18. Bundel PostgreSQL untuk client & server (27 Desember 2026)

Perubahan agar runtime PostgreSQL ikut dalam bundel (khususnya mode client desktop) tanpa
unduhan internet:

- `internal/config`: `PG_BINARIES_DIR` eksplisit → deteksi otomatis `pgsql/` di samping binary
  atau `DATA_DIR/pgsql` (`IsPGRuntimeDir`: `bin/postgres` + `bin/pg_ctl`).
- `internal/pgrt`: validasi folder runtime bundel + penanda `bin/pg_ctl` (tanpa ekstensi) di
  Windows agar `embedded-postgres` tidak mengunduh ulang arsip; error jelas bila folder tidak lengkap.
- `cmd/bundle`: menyusun `bundle/{api/hris.exe, api/pgsql, api/.env(.example), web/dist, scripts/db}`
  (opsi `--skip-web-build`, `-out`). `.gitignore` menambah `/bundle/`.
- `api/.env.example`, `README.md`, `arsitektur.md` (§2.8, §4, §8.1), `desain-klien-server.md` (§5.10)
  diperbarui.

Bukti yang dijalankan:

| Perintah / uji | Hasil |
|---|---|
| `cd api && go test ./... -count=1` | Lulus semua paket; termasuk `TestLoadDetectsBundledPGSQLInDataDir`, `TestIsPGRuntimeDir`, `TestPrepareBinariesDir` |
| `cd api && go vet ./... && go build ./...` | Lulus |
| `cd api && go run ./cmd/bundle -skip-web-build` | `bundle/api/hris.exe` (21,5 MB) + `bundle/api/pgsql` (bin `pg_ctl.exe`, `postgres.exe`, penanda `pg_ctl`) + `web/dist` + `scripts/db` + `.env` |
| `cd bundle/api && APP_PORT=8097 DATA_DIR=<baru> ./hris.exe server` | `GET /api/v1/health` **200**; root menyajikan `web/dist`; 19 migrasi terpasang; proses postgres dari `bundle/api/pgsql/bin/postgres.exe`; **0 file** di `pgcache` (tidak mengunduh) |

Belum diverifikasi di mesin ini: jendela WebView2 nyata mode `client` (sama dengan catatan §17);
jalur `client` memakai `defaultStartDB` yang sama dengan server sehingga deteksi `pgsql/` berlaku identik.

---

## 19. Modul Karyawan — Item 2: Pengelolaan Karyawan (27 Desember 2026)

Spesifikasi yang disetujui: [`modul-karyawan/pengelolaan-karyawan.md`](modul-karyawan/pengelolaan-karyawan.md)
(K1–K8 memakai default). Lingkungan: Windows 10, Go 1.27.1, Node 24.21.0,
PostgreSQL 17.5 tertanam di dev; database dev berisi migrasi baru (0 karyawan
sebelum uji, bukan salinan produksi 241 karyawan).

### 19.1 Perubahan

- Migrasi `0122_employee_management.sql`: `employee_terminations.previous_employment_status`;
  unique index pengakhiran approved diganti per `work_history_id` (bukan per
  karyawan) agar siklus kerja setelah rekrut ulang bisa diakhiri lagi.
- Backend `core/employee`: `management.go` (`GET /core/employees/management`),
  `movements.go` (`POST /employees/{id}/movements`, `POST /employees/{id}/rehire`,
  `replaceContract`), `terminations.go` (GET/POST/PUT/DELETE pengakhiran,
  `periodEndTx`, pembatalan), `workhistories.go` (`PUT`/`DELETE` periode),
  `period_helpers.go` (aturan tanggal/tenure/validasi), `employee.go` (route),
  `employees.go` (`salary_grades` di form-options).
- Frontend: halaman `/admin/employee/pengelolaan` + menu sidebar, modal
  `ModalPengakhiran`, `ModalRekrutUlang`, `ModalPergerakan`,
  `ModalKoreksiPeriode`; profil karyawan mendapat toolbar Pengakhiran/Rekrut
  Ulang, banner batal pengakhiran, tombol 6 pergerakan, dan aksi koreksi/hapus
  di tab Riwayat Pekerjaan.

### 19.2 Tes & build

| Perintah | Hasil nyata |
|---|---|
| `cd api && go test ./... -count=1` | Lulus semua paket; termasuk `TestContractEndDateClampsToMonthEnd`, `TestResolveTenureStart`, `TestPeriodFitsEffective`, `TestEndOfMonthAndAddDays`, `TestNullableStringDistinguishesUnsetAndNull`, `TestMigrationsArePostgreSQL` (20 file) |
| `cd api && go vet ./... && go build ./...` | Lulus |
| `cd api && go run ./cmd/migrate` (DSN dev) | `terpasang 0122_employee_management.sql (2ms)`, 19 dilewati |
| `cd api && TEST_DATABASE_DSN=… go test ./internal/testdb ./internal/integration -count=1` | Lulus (schema uji baru, 20 migrasi termasuk `0122`, pengujian HTTP terintegrasi) |
| `cd web && npm run build` | Lulus (`pengelolaan` dan modal-modal terkompilasi) |

### 19.3 Smoke API — `scripts/verify/employee-management-smoke.ps1`

**Hasil: 43 lulus, 0 gagal** (dijalankan terhadap server dev port 8071 yang
memakai PostgreSQL tertanam dev):

| Kelompok | Yang dibuktikan |
|---|---|
| Izin & validasi | tanpa sesi 401; tanpa `work_base_id` 422 |
| Daftar manajemen | buat bagian/jabatan/karyawan uji; pencarian menemukan baris; tipe kontrak terbaca; urut status server; dashboard 200 |
| Pergerakan | promosi 201; periode lama ditutup sehari sebelum; tenure diteruskan; tanggal sama dengan mulai 422; pengangkatan tanpa tipe kontrak 422; pengangkatan lengkap 201 dan kontrak PKWTT aktif |
| Pengakhiran & batal | pengakhiran 201; karyawan nonaktif; status periode menjadi jenis pengakhiran; `actual_end` = tanggal efektif; `end_date` = akhir bulan (tanpa pay_period); terminasi approved; daftar menampilkan status keluar; kontrak `terminated`; pengakhiran kedua 422; batal 200; karyawan aktif kembali; status periode dipulihkan; periode dibuka lagi; kontrak kembali `active` |
| Pengakhiran ulang & rekrut ulang | pengakhiran 201 di siklus baru; rekrut ulang 201; periode `rehire`; tenure direset; karyawan aktif tanpa status keluar; kontrak rehire berlaku sampai 2028-02-01; rekrut ulang karyawan aktif 422 |
| Koreksi & hapus | koreksi catatan 200; koreksi tanpa perubahan 422; koreksi tanggal periode berkontrak 422; hapus periode berjalan 422 |

Pemeriksaan tambahan lewat skrip HTTP ad-hoc (di luar skrip di atas):
`GET /core/employee-terminations` 200 + paginasi, `PUT /core/employee-terminations/{tid}`
mengubah tanggal efektif dan menyelaraskan periode terkait, pengakhiran setelah
rekrut ulang lolos dengan index baru, dan pembatalan pengakhiran setelah rekrut
ulang memulihkan status kontrak. Data uji (3 karyawan, 4 bagian/jabatan) sudah
dibersihkan manual dari database dev setelah uji; hitungan kembali 0 karyawan.

### 19.4 Smoke UI — `scripts/verify/employee-management-ui-smoke.mjs`

**Hasil: 10 lulus, 0 gagal**, tanpa console error/request gagal:

| Pemeriksaan | Hasil |
|---|---|
| `/admin/employee/pengelolaan` | judul, pita work base, tabel manajemen berisi karyawan, tanpa request gagal |
| Modal pengakhiran | dropdown baris → pilih Resign → modal berjudul "Pengakhiran: Resign" terbuka |
| `/admin/employee/daftar-karyawan/detail/{id}?tab=riwayat` | tab Riwayat Pekerjaan termuat, tombol Promosi/Pengangkatan tampil, modal Promosi terbuka |

Screenshot: `docs/screenshots/employee-pengelolaan.png`,
`docs/screenshots/employee-pengelolaan-modal.png`,
`docs/screenshots/employee-pengelolaan-riwayat.png`.

### 19.5 Deviasi & batasan yang belum terverifikasi di mesin ini

| Hal | Keterangan |
|---|---|
| K1 | Pengakhiran langsung `approved` tanpa antrean; endpoint approve/reject tidak dibangun; `employee.termination.approve` belum dipakai |
| K2 | `end_date` = akhir `pay_periods` yang memuat tanggal efektif, fallback akhir bulan; `actual_end` = tanggal efektif |
| K3 | Kontrak berjalan ditandai `terminated` dengan `is_latest` tetap 1 (tidak ada kontrak pengganti); kolom `duration_months`/`version` tetap menyusul item 5 |
| K4 | Rekrutmen Baru, Tambah Periode Lampau (`historical`), dan inline edit cepat belum dibuat; koreksi/hapus memakai izin `employee.movement` U/D |
| K5 | Tanpa `periode_aktif`; periode terbuka = `end_date IS NULL` (unique index parsial) |
| Index terminasi | Unique index approved lama per karyawan diganti per `work_history_id` di `0122`; diperlukan karena rekrut ulang menyimpan pengakhiran lama |
| Data produksi | Smoke dijalankan pada database dev yang kosong (0 karyawan); regresi hitungan 241 karyawan / 225 aktif / dashboard produksi belum dijalankan ulang di mesin ini — jalankan smoke yang sama terhadap salinan PostgreSQL produksi |
| UI modal lain | Modal Rekrut Ulang dan Koreksi Periode terkompilasi dan dipakai di alur, tetapi interaksi buka-simpan belum diotomatisasi di UI smoke; endpoint-nya lulus smoke API |
| Demosi | Aturan backend sama dengan pengangkatan (`replaceContract`), tetapi jalur demosi belum punya kasus di smoke API |
