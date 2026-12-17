# Peta Aplikasi Lama — `hris-goserver`

Dokumen referensi untuk perencanaan ulang. Isinya menjelaskan **apa yang benar-benar ada**
di `D:\hris-goserver` (bukan apa yang seharusnya ada), supaya keputusan desain aplikasi baru
dibuat di atas fakta.

- **Sumber:** kode di `D:\hris-goserver`, commit `c7d6c6e` ("menu dan route deteksi kehadiran").
- **Diukur:** 26 November 2026. Angka file/baris/route adalah hasil hitung langsung atas kode.
- **Sifat:** deskriptif. Penilaian ("ini utang teknis") dikumpulkan terpisah di §5.

---

## 0. Ringkasan

| Aspek | Kenyataan |
|---|---|
| Nama proyek | HRIS Go — rewrite backend Laravel menjadi Go, frontend Vue dipertahankan |
| Lokasi | `D:\hris-goserver` (repo git sendiri, riwayat commit per fitur) |
| Backend | Go, modul `hris`, `go 1.27.1` · chi v5 · GORM + MySQL · excelize · bcrypt |
| Frontend | Vue 3.5 + Vite 8 + Pinia 3 + vue-router 5 + Tailwind 4 |
| Database | MySQL, skema warisan Laravel (nama DB default `hris_go`), **tanpa migrasi otomatis** |
| Port | `APP_PORT` (default **8090**); frontend dev di 5173 dengan proxy ke 8090 |
| Autentikasi | Bearer token gaya Sanctum (`id|plaintext`, SHA-256 di `personal_access_tokens`) |
| Otorisasi | Permission gaya Spatie, dicek per route (`RequirePermission("...")`) |
| Ukuran backend | 215 file `.go` (183 non-test + 32 test) · ±66.500 baris non-test |
| Ukuran frontend | 276 `.vue` (±80.300 baris) · 25 `.js` (±2.300 baris) · 1 CSS 863 baris |
| Endpoint | ±404 deklarasi route: 206 GET · 121 POST · 39 PUT · 29 DELETE · 9 PATCH |
| Tabel tersentuh | ±85 tabel MySQL (71 lewat `Table("…")`, sisanya lewat SQL mentah) |
| Halaman | 157 definisi route Vue (141 bernama): ±96 halaman Admin, ±43 halaman Supervisor |
| Permission | ±111 nama izin di backend · 138 entri peta izin route di frontend |

> **Penting untuk konteks:** "aplikasi lama" di sini sudah **bukan** Laravel. Laravel aslinya
> ada di `C:\laragon\www\kusmajalengka2.megakomsel.com` dan dipakai sebagai *oracle*
> pembanding bentuk respons. Yang kita bedah adalah hasil rewrite-nya: backend Go + frontend Vue
> yang sama seperti Laravel dulu. Skema DB dan kontrak JSON sengaja dibekukan agar frontend
> tidak perlu diubah — inilah yang membuat aplikasi ini "aneh" kalau dibaca sebagai aplikasi baru.

---

## 1. Struktur Folder Backend

### 1.1 Pohon direktori

```text
D:\hris-goserver\
├── cmd/
│   ├── hris/                     # entrypoint produksi (main.go, 64 baris)
│   └── routedump/                # utilitas: cetak semua route terdaftar (chi.Walk)
├── internal/
│   ├── auth/                     # login, token, middleware, permission, resource user
│   ├── config/                   # .env loader, Config, FileManagerDir()
│   ├── core/                     # Deps{DB, Cfg, Auth} — satu-satunya bundel dependensi
│   ├── db/                       # pool GORM/MySQL
│   ├── domain/                   # helper baca lintas modul (periode, anggota periode, penempatan)
│   ├── httpx/                    # kontrak respons: JSON/Data/Err/Validation/OK/Collection, query params
│   ├── router/                   # chi: middleware, /api/health, /storage, 18 × Mount, SPA fallback
│   └── modules/                  # 18 paket domain — tempat 95% kode bisnis
│       ├── auth/                 # POST /api/login & sesi
│       ├── platform/             # /api/company, /api/notifications
│       ├── org/                  # work base, departemen, posisi, profil perusahaan
│       ├── settings/             # page settings, system settings, payroll configs, cek jadwal
│       ├── settingsdata/         # salary grade, BPJS config, report config, grouping, titipan, reserve
│       ├── employees/            # data induk karyawan, penempatan/mutasi, keluarga, dokumen, terminasi, import
│       ├── employeedata/         # kontrak, gaji pokok, salary grid, Karyawan Periode, kompensasi
│       ├── dashboard/            # dashboard admin + statistik
│       ├── schedule/             # pola kerja, shift, kalender, roster
│       ├── attendance/           # import log, sync, prepare, audit, lembur, rekap, consecutive
│       ├── detect/               # engine deteksi kehadiran (+ engine/ subpackage murni)
│       ├── leave/                # cuti: jenis, kebijakan, pengajuan, saldo, ledger, PDF
│       ├── payroll/              # periode gaji, gaji karyawan, THR, slip, BPJS
│       ├── pph/                  # PPh 21: roster, tahunan, konfigurasi TER/PTKP/progresif
│       ├── nonemployee/          # modul mandiri non karyawan (freelance/intern/komisaris)
│       ├── reports/              # semua laporan + ekspor + print
│       ├── kasbon/               # kasbon per periode (1 file, 532 baris)
│       └── misc/                 # file manager, audit log, mobile, konstanta, admins/roles/permissions, instance
├── web/                          # sumber Vue + build Vite (dist/)
├── scripts/                      # alat verifikasi & operasional (Node + shell/PowerShell)
├── local/                        # varian skrip untuk instance lokal (dev/start/stop/update)
├── storage/                      # akar File Manager (default storage/file-manager)
├── docs/                         # dokumen desain, status, uistyle, runbook
├── .env                          # APP_PORT, APP_ENV, APP_TIMEZONE, DATABASE_DSN, WEB_DIR, STORAGE_DIR
├── start.bat / stop.bat / update.bat / start-tunnel.bat / stop-tunnel.bat
└── hris.exe (+ beberapa biner varian lama: hris_att.exe, hris_pay.exe, dst.)
```

### 1.2 Paket infrastruktur (7 paket, sengaja kecil)

| Paket | File | Isi & peran |
|---|---|---|
| `internal/core` | `deps.go` (16 baris) | `Deps{DB *gorm.DB; Cfg config.Config; Auth *auth.Manager}`. Satu bundel yang dioper ke **semua** `Mount`; ada di paket terpisah agar tidak terjadi import cycle. |
| `internal/config` | `config.go`, `filemanager_test.go` | Baca `.env` sendiri (tanpa library), isi default, `FileManagerDir()` sebagai **satu-satunya** definisi akar File Manager. |
| `internal/db` | `db.go` (31 baris) | `gorm.Open(mysql)`, `SkipDefaultTransaction`, pool 40 open / 20 idle / 30 menit. AutoMigrate tidak dipakai. |
| `internal/auth` | `auth.go`, `middleware.go`, `handlers.go` | Manajer token + user + permission; `RequireAuth`, `RequirePermission`, `RequireAnyPermission`; handler login/logout/`/api/user`; limiter login. |
| `internal/httpx` | `respond.go`, `query.go` | Pembentuk respons: `H`, `JSON`, `Data`, `Err`, `Validation`, `OK`, `Collection`, `PageParams`, `QueryInt`, `BoolParam`. |
| `internal/domain` | `helpers.go` (154 baris) | Konsep lintas modul yang stabil: `GetPeriod`, `PeriodMembers` (gerbang Karyawan Periode), `LatestInWorkBase`, penempatan karyawan. |
| `internal/router` | `router.go` (114 baris) | Rakit chi: `Recoverer` + `requestLog`, `/api/health`, `/storage/*`, panggil 18 `Mount` berurutan, lalu `spa()` sebagai `NotFound`. |

**Urutan pemanggilan modul di router bersifat tetap** (auth → platform → org → settings →
settingsdata → employees → employeedata → dashboard → schedule → attendance → detect → leave →
payroll → pph → nonemployee → reports → kasbon → misc). Urutan ini penting karena chi memakai
pencocokan pertama yang menang; beberapa modul mendaftarkan path "warisan" yang bertabrakan
secara konsep (mis. `salary-grades` didaftarkan di `settingsdata`, bukan `org`).

### 1.3 Paket modul (18 paket)

| Paket | File | Baris (non-test) | Berkas utama |
|---|---:|---:|---|
| `attendance` | 32 | 10.040 | `module.go`, `imports.go`, `sync.go`, `manualsync.go`, `prepare.go`, `audit.go`, `audit_bulk.go`, `overtime.go`, `overtime_engine_job.go`, `overtime_rule_{config,time,money}.go`, `recap.go`, `rawlogs.go`, `consecutive.go`, `configs.go`, `exports.go`, `jobs.go`, `util.go` |
| `detect` | 30 | 2.417 | `module.go`, `store.go`, `runs.go`, `sessions.go`, `compare.go`, `engine/` (parser, cluster, candidate, dp, classify, confidence, anomaly, profile, config, types, detector) |
| `leave` | 21 | 6.497 | `module.go`, `requests.go`, `models.go`, `handlers_{requests,settings,balances,documents,export,import,misc}.go`, `periods.go`, `settings.go`, `rules.go`, `resolver.go`, `accrual.go`, `ledger.go`, `pdf.go`, `print.go`, `employees.go` |
| `employees` | 16 | 6.283 | `module.go`, `employees.go`, `crud.go`, `import.go`, `export.go`, `rows.go`, `helpers.go`, `families_documents.go`, `workhistory_{handlers,service}.go`, `terminations.go`, `management_ordering.go`, `konstanta.go`, `token.go`, `query.go` |
| `reports` | 16 | 6.362 | `module.go`, `service.go`, `shared.go`, `legacy.go`, `prints.go`, `exports.go`, `handlers_{lembur_um,rekap_kerja,kehadiran,bpjs,pph,uang_makan,rekap_gaji,leave,payroll}.go` |
| `misc` | 13 | 4.636 | `module.go`, `admins.go`, `auditlog.go`, `filemanager*.go` (5), `konstanta.go`, `instance.go`, `mobile.go`, `push.go`, `titipan.go`, `helpers.go` |
| `nonemployee` | 12 | 2.718 | `module.go`, `master.go`, `income.go`, `recap.go`, `annual.go`, `tax.go`, `taxdb.go`, `util.go`, `xlsx.go`, `export.go` |
| `employeedata` | 10 | 6.917 | `module.go`, `period.go` (1.027 baris), `salary.go` (1.1rb), `contracts.go` (1.1rb), `compensation.go`, `grouping.go`, `workinggroups.go`, `helpers.go`, `xlsx.go` |
| `schedule` | 10 | 3.880 | `module.go`, `patterns.go`, `shifts.go`, `calendars.go`, `roster.go`, `roster_write.go`, `groups.go`, `import.go`, `types.go`, `util.go` |
| `payroll` | 9 | 4.815 | `module.go`, `gaji.go` (50 KB), `periods.go`, `payslip.go`, `bpjs.go`, `thr.go`, `configs.go`, `util.go`, `xlsx.go` |
| `settings` | 8 | 3.041 | `module.go`, `page_settings.go`, `system_settings.go`, `payroll_configs.go`, `payroll_configs2.go`, `models.go`, `cekJadwal.go`, `helpers.go` |
| `settingsdata` | 8 | 2.043 | `module.go`, `bpjs.go`, `reportconfigs.go`, `salarygrades.go`, `employeedata.go`, `extraemployees.go`, `reserves.go`, `helpers.go` |
| `org` | 6 | 1.903 | `module.go`, `workbases.go`, `departments.go`, `positions.go`, `company.go`, `helpers.go` |
| `pph` | 6 | 2.259 | `module.go`, `roster.go`, `annual.go`, `config.go`, `util.go`, `xlsx.go` |
| `dashboard` | 2 | 1.066 | `module.go`, `statistik.go` |
| `auth` | 1 | 36 | `module.go` (handler sesi ada di `internal/auth`) |
| `kasbon` | 1 | 532 | `module.go` (seluruh modul dalam satu file) |
| `platform` | 1 | 100 | `module.go` (company + notifications) |

### 1.4 Konvensi di dalam modul

Pola yang konsisten di semua modul:

1. **Satu `module.go` per modul** berisi `type handler struct{ deps *core.Deps }`,
   `newHandler`, dan `func Mount(r chi.Router, d *core.Deps)`.
2. Semua route didaftarkan **di dalam** `Mount`. Router pusat tidak tahu apa pun soal endpoint.
3. Pengelompokan izin memakai closure chi:
   ```go
   r.Group(func(r chi.Router) {
       r.Use(d.Auth.RequireAuth)
       r.With(auth.RequirePermission("view employees")).Get("/api/v1/employees", h.index)
   })
   ```
4. Satu file = satu keluarga fitur (`imports.go`, `exports.go`, `prepare.go`), bukan satu file
   per endpoint. Handler langsung memanggil `h.deps.DB` — **tidak ada lapisan repository/service
   terpisah** (kecuali beberapa modul besar: `reports/service.go`, `employees/workhistory_service.go`).
5. Query memakai campuran GORM (`Table`, `Raw`, `Exec`, `Scan`) dan `map[string]any` untuk bentuk
   respons dinamis. Tidak ada struct model GORM — skema tidak dimodelkan.
6. Nama file uji `<fitur>_test.go` di paket yang sama; 32 file uji, terkonsentrasi di
   `attendance` (12), `detect` (10), dan `nonemployee`/`employees`.

---

## 2. Struktur Folder Frontend

### 2.1 Pohon direktori

```text
web/
├── index.html                    # shell SPA: div#app, skrip tema awal, Boxicons (CDN)
├── vite.config.js                # alias @ → src, proxy /api & /storage → 8090, manualChunks vendor
├── package.json                  # vue, pinia, vue-router, vuedraggable, leaflet, xlsx
├── public/
│   ├── favicon.ico
│   ├── sw.js                     # service worker Web Push
│   ├── dev-login.html            # pembantu login saat dev
│   └── templates/                # template xlsx impor (karyawan, kontrak)
├── dist/                         # hasil build yang disajikan Go (WEB_DIR)
└── src/
    ├── app.js                    # createApp + Pinia + router + app.css
    ├── App.vue
    ├── src_css/app.css           # 863 baris: token warna/ukuran, komponen, layout shell
    ├── router/index.js           # 572 baris: 157 route + peta izin + guard
    ├── Components/               # 19 komponen UI global
    │   ├── Table/                # DataTable.vue, Pagination.vue
    │   ├── ReportPage/           # ReportSettingsModal + settings per laporan
    │   └── Icons/index.js        # registri ikon
    ├── Layouts/
    │   ├── RootLayout.vue        # memilih landing vs router-view berdasarkan sesi
    │   ├── Admin/                # AdminLayout, Sidebar, Topbar, Footer
    │   └── Supervisor/           # SupervisorLayout, Sidebar, Topbar, Footer
    ├── Pages/
    │   ├── Index.vue             # landing page publik (50 KB)
    │   ├── Auth/Login.vue
    │   ├── Admin/                # 18 folder domain, ±96 halaman
    │   └── Supervisor/           # 7 folder domain, ±43 halaman
    ├── Stores/                   # 7 store Pinia
    └── composables/              # 13 composable
```

### 2.2 Peran tiap folder

| Folder | Isi | Peran |
|---|---|---|
| `components` | 19 file | Kit UI: `BaseButton`, `BaseCard`, `BaseModal`, `Badge`, `StatusBadge`, `ConfirmDialog`, `Dropdown`, `SelectInput`, `TextInput`, `SearchableSelect`, `Stepper`, `Offcanvas`, `PageSettingOffcanvas`, `PageTabs`, `HorizontalScroller`, `MapPicker` (leaflet), `NotificationBell`, `NotificationToast`, `BrandLogo`. |
| `components/Table` | 2 file | `DataTable.vue` (12 KB) + `Pagination.vue` — tabel standar seluruh aplikasi. |
| `components/ReportPage` | 4 file | Kerangka bersama halaman laporan: modal pengaturan laporan + tabel pengaturan per jenis laporan. |
| `layouts` | 9 file | Shell aplikasi. Sidebar + topbar + footer; status ciut sidebar disimpan di `localStorage` (`hris:sidebar:collapsed`). |
| `pages` | 276 file | Halaman. Satu folder = satu domain; subfolder `Components/` = komponen khas halaman itu. |
| `router` | 1 file | Daftar route, peta `ROUTE_PERMISSIONS`, guard `beforeEach`. |
| `stores` | 7 file | `auth`, `permission`, `company`, `notification`, `pageSetting`, `schedule`, `workBase`. |
| `composables` | 13 file | `useApi` (klien HTTP), `useAuth`, `useTheme`, `usePageSetting`, `useFileBlob`, `useCurrency`, `useDate`, `useWebPush`, `useNotification`, `useShiftFamily`, `usePayrollSections`, `documentHeader`. |
| `src_css` | 1 file | Semua CSS: token + kelas komponen + kelas shell. Tidak ada CSS per komponen. |

### 2.3 Konvensi halaman

Halaman mengikuti pola nama berkas yang konsisten, sehingga struktur folder sudah menjelaskan
fiturnya:

| Pola | Arti | Contoh |
|---|---|---|
| `Domain/Index.vue` | daftar/tabel utama | `Admin/Organization/Departments/Index.vue` |
| `Domain/Show.vue` | detail | `Admin/Employees/Karyawan/Show.vue` |
| `Domain/Create.vue`, `Edit.vue` | formulir | `Supervisor/Employee/Karyawan/Create.vue` |
| `Domain/Import.vue` | impor dua fase (preview → simpan) | `Admin/Employees/Import.vue`, `Admin/Schedule/Roster/Import.vue` |
| `Domain/Generate.vue` | pembangkitan massal | `Admin/Leave/Generate.vue`, `Admin/Schedule/Roster/Generate.vue` |
| `Domain/Recap.vue`, `Balances.vue`, `Ledger.vue`, `Calendar.vue` | tampilan khusus cuti | `Admin/Leave/*` |
| `Domain/Components/*.vue` | komponen lokal halaman | `Admin/Schedule/WorkPatterns/Components/PatternCard.vue` |
| `Domain/Components/*Modal.vue` / `*Offcanvas.vue` | panel input | `ModalPergerakan.vue`, `SettingsOffcanvas.vue` |

Rata-rata ukuran halaman besar: 5 halaman terbesar adalah `SyncKehadiran.vue` (61 KB),
`Payroll/GajiKaryawan/Index.vue` (59 KB), `Leave/Requests.vue` (55 KB), `Index.vue` landing
(50 KB), dan `Attendance/OvertimeCalculation/Index.vue` (47 KB).

### 2.4 Router & guard

- `createWebHistory` (URL bersih, bukan hash).
- Dua pohon utama: `/admin` (bersarang `RootLayout` → `AdminLayout`) dan `/supervisor`
  (`SupervisorLayout`), ditambah `/`, `/login`, dan catch-all `/:pathMatch(.*)*` → `/`.
- **Peta izin terpusat** `ROUTE_PERMISSIONS` (138 entri): nama route → satu string permission.
  Fungsi `applyRoutePermissions()` menyuntikkan `meta.permission` secara rekursif, jadi tidak ada
  `meta.permission` yang ditulis manual di daftar route.
- Guard `router.beforeEach` memeriksa berurutan: muat user bila token ada → tamu yang sudah login
  dialihkan ke `homePath` → `requiresAuth` → belum punya dashboard → `requiresAdmin` /
  `requiresSupervisor` / `requiresSuperadmin` → `meta.permission`.
- 11 redirect kompatibilitas dipertahankan agar tautan lama tidak mati (mis.
  `employees` → `employees/daftar-karyawan`, `kasbon/requests` → `kasbon`, `reports/pph` →
  `pph/laporan-tahunan`).

### 2.5 State & klien API

- **`useApi.js`**: pembungkus `fetch`. Menyisipkan `Authorization: Bearer <token>` dari
  `localStorage`, mendeteksi `FormData` (tidak memasang `Content-Type`), dan pada **401**
  menghapus token lalu mengarahkan ke `/login?expired=1`. Pesan error diambil dari
  `message` atau `errors.<field>[0]` agar sama dengan Laravel.
- **`Stores/auth.js`**: sumber kebenaran sesi & izin. Menurunkan `canAccessAdmin`,
  `canAccessSupervisor`, `canSwitchApplication`, `homeDashboard`, `homePath`, dan `isReadOnly`
  (user dianggap baca-saja bila semua permission-nya beraksi `view`/`export`/`print`/`switch`).
  Daftar izin **selalu** dibaca dari `/api/user`; tidak ada pemetaan role→permission di frontend.
- **`Stores/permission.js`**: pembungkus `can()` untuk dipakai sidebar/menu.
- **`Stores/pageSetting.js` + `usePageSetting.js`**: pola "pengaturan per halaman". Halaman
  mendaftarkan panel, menyimpan preferensi ke `page_settings` lewat API dengan kunci
  `page_key` (= nama route), dan panelnya dirender lewat `Teleport to="#page-setting-panel"`.
  Ini yang membuat gear di topbar bisa mengatur kolom tabel, dsb.

### 2.6 Styling

- Tailwind 4 via `@tailwindcss/vite`, tetapi **gaya nyata ada di `src_css/app.css`**: token CSS
  (`--bg-main`, `--bg-sidebar`, `--primary`, `--text-main`, `--border-soft`, …) plus kelas
  komponen dan kelas shell (`.app-main`, `.app-sidebar`, `.app-content`, `.app-nav`).
- Dark mode: kelas `dark` di `<html>`, disetel lebih awal oleh skrip inline di `index.html`
  (menghindari kedip), disimpan di `localStorage.theme`, dikelola `useTheme.js`.
- `docs/uistyle.md` (26 KB) adalah panduan gaya **mengikat**: ukuran elemen, resep tombol/tabel/
  badge/modal, urutan skeleton halaman, larangan padding ganda, dan target layar
  **1366 × 768**.
- Ikon: Boxicons 2.1.4 dari CDN, bukan paket npm.

---

## 3. Arsitektur Aplikasi

### 3.1 Gambaran runtime

```text
┌──────────────────────────── Browser ────────────────────────────┐
│  Vue 3 SPA (Vite build: dist/)                                  │
│  · Pinia (sesi + izin)   · vue-router (guard izin per halaman)  │
│  · useApi → fetch + Authorization: Bearer <id>|<plaintext>      │
└───────────────────────────────┬─────────────────────────────────┘
                                │  JSON, snake_case
┌───────────────────────────────▼─────────────────────────────────┐
│  Go HTTP server (chi) — satu proses, satu port                  │
│                                                                 │
│  Recoverer → requestLog                                         │
│  ├─ GET  /api/health                                            │
│  ├─ /storage/*        → file statis (STORAGE_DIR)               │
│  ├─ 18 × Module.Mount                                           │
│  │     RequireAuth → RequirePermission("…") → handler           │
│  └─ NotFound → spa(): sajikan WEB_DIR/index.html, atau 404 JSON │
│                                                                 │
│  internal/auth  : token Sanctum-compatible + permission Spatie  │
│  internal/httpx : bentuk respons ala Laravel                    │
│  internal/domain: periode, anggota periode, penempatan          │
└───────────────────────────────┬─────────────────────────────────┘
                                │ GORM + SQL mentah
┌───────────────────────────────▼─────────────────────────────────┐
│  MySQL — skema warisan Laravel (±85 tabel), TANPA migrasi       │
└─────────────────────────────────────────────────────────────────┘
```

Sifat arsitektur: **monolit tunggal, satu proses, tanpa API gateway, tanpa worker terpisah,
tanpa cache, tanpa message broker.** Pekerjaan berat dijalankan sebagai goroutine di proses yang
sama dan dilacak lewat tabel status.

### 3.2 Boot & siklus hidup

`cmd/hris/main.go` (64 baris):

1. `config.Load()` — baca `.env` sendiri (baris `KEY=VALUE`, tidak menimpa env yang sudah ada).
2. Set `time.Local` dari `APP_TIMEZONE` (default `Asia/Jakarta`).
3. `db.Open(DSN)` → `sqlDB.Ping()`; gagal = `log.Fatalf` (server tidak naik).
4. Susun `core.Deps{DB, Cfg, Auth}`.
5. `http.Server` dengan `ReadHeaderTimeout` 15 s, `Read/WriteTimeout` **10 menit**
   (karena ekspor/impor besar), `IdleTimeout` 2 menit.
6. `SIGINT`/`SIGTERM` → `Shutdown` dengan tenggang 10 detik.

Tidak ada migrasi saat boot. Dua modul membuat tabelnya sendiri secara idempoten saat dipakai:
`attendance_jobs` dan empat tabel `att_detect_*`.

### 3.3 Autentikasi & otorisasi

**Autentikasi** (`internal/auth/auth.go`, 216 baris):

- Token opaque format Sanctum `"<id>|<plaintext>"`; DB menyimpan SHA-256 dari plaintext di
  `personal_access_tokens.token`. `tokenable_type` harus `App\Core\Modules\Auth\Models\User`.
- TTL 12 jam, atau 168 jam bila `remember` — token **tidak diperpanjang otomatis**.
- Password Laravel `$2y$` dinormalkan ke `$2a$` sebelum `bcrypt.CompareHashAndPassword`.
- `last_used_at` diperbarui setiap request yang lolos (satu UPDATE per request).
- Login menolak user yang **tidak punya satu pun permission** (diarahkan ke aplikasi mobile).
- Throttle login 5×/menit **hanya saat `APP_ENV=production`** (di dev sengaja dimatikan).
- Logout menghapus satu token; `logout-all` menghapus semua token user.

**Otorisasi**: murni permission, tanpa nama role di kode route. Permission dihitung ulang
**setiap request** dengan dua query UNION atas tabel Spatie (`model_has_permissions` +
`role_has_permissions` via `model_has_roles`) — tidak ada cache. `RequirePermission(x)` → 403
`{"message":"This action is unauthorized."}`.

**Catatan penting untuk desain ulang:** token disimpan di `localStorage` (bukan cookie HttpOnly),
jadi dapat dibaca JavaScript. Ini keputusan kompatibilitas terhadap frontend Vue lama.

### 3.4 Kontrak API

Bentuk respons **sengaja tidak diseragamkan** karena mengikuti Laravel; ada empat varian yang
masih hidup berdampingan:

| Varian | Bentuk | Dipakai oleh |
|---|---|---|
| Collection | `{data:[…], links:{…}, meta:{current_page,last_page,per_page,total}}` | daftar karyawan, dsb. |
| Wrapper | `{paginated:{…}, stats:{…}}` | beberapa halaman absensi/payroll |
| Amplop sederhana | `{data:[…]}` atau `{data:{…}}` | mayoritas endpoint baru |
| Objek telanjang | `{token,user}`, `{sections,totals}` | login, laporan |

Aturan lain yang mengikat:

- Key **snake_case**; ID tetap number (frontend membandingkan dengan `===`); boolean asli,
  bukan `0/1`; array kosong `[]`, bukan `null` (kecuali Laravel memang `null`).
- Error: `401 {message}` · `403 {message}` · `404 {message}` · `422 {message, errors:{field:[…]}}`.
  Tanpa CSRF, hanya Bearer.
- Unduh: `Content-Disposition: attachment`. Cetak: HTML mentah yang dibaca `res.text()`.
- String permission **tidak boleh berubah** (termasuk yang "salah tulis" seperti
  `view salary_grades`), karena ia tersimpan di DB.
- Route statis wajib didaftarkan **sebelum** wildcard `{id}`.

**Prefiks API tidak seragam** — ini fakta penting:

| Prefiks | Modul |
|---|---|
| `/api/v1/*` | attendance, detect, employees, employeedata, leave, payroll, pph, reports (`/api/v1/reports` dan `/api/v1/laporan`), nonemployee, kasbon, settings, settingsdata, dashboard, statistik |
| `/api/*` (tanpa v1) | login/logout/user, `organization/*`, `schedule/*`, `admins`, `roles`, `permissions`, `mobile/*`, `company`, `notifications`, `health` |
| `/api/mobile/*` | 3 endpoint aplikasi mobile (login, profile, attendance) |

### 3.5 Lapisan data

- **Tanpa model GORM, tanpa AutoMigrate, tanpa migrasi.** Skema milik aplikasi Laravel; kode Go
  hanya "sadar skema". Perubahan skema dilakukan manual dengan file `.sql` di `scripts/`.
- ±85 tabel: 71 diakses lewat `Table("…")`, sisanya lewat SQL mentah
  (`employee_families`, `employee_documents`, `att_records`, `att_consecutive_days`,
  `att_manual_detect`, `attendance_configs`, `employee_groups`, `push_subscriptions`, tabel
  Spatie).
- **Soft delete** di mana-mana (`deleted_at IS NULL`) — ditulis manual di setiap query.
- Agregasi & laporan memakai SQL mentah; sebagian query cukup panjang (>100 baris) dan
  menggabungkan 5–8 tabel.
- Kolom boolean/`sql.NullString` dipetakan manual per handler, sehingga bentuk JSON tiap endpoint
  bisa berbeda tipis.

### 3.6 Pekerjaan latar (job)

Tidak ada queue eksternal. Pola yang dipakai:

- Tabel status `attendance_jobs` (dibuat idempoten saat dipakai) berisi `uuid, type, work_base_id,
  period_id, start_date, end_date, status, processed, total, message, created_by, finished_at`.
- Handler memulai **goroutine**, segera membalas, lalu frontend **polling**
  `GET /api/v1/attendance/prepare/jobs/{id}`.
- Ada pengaman duplikasi: job dengan scope sama yang masih `queued`/`running`, atau dibuat
  < 30 detik lalu, ditolak dengan **409**.
- Engine deteksi kehadiran memakai pola sama dengan `att_detect_runs` (UUID) + tabel
  `att_detect_sessions`, `att_detect_profiles`, `att_detect_anomalies`.

Implikasi: job hilang bila proses restart; tidak ada retry; status hanya seakurat DB.

### 3.7 Penyajian statis & SPA

- Aset hasil build disajikan oleh `spa(webDir)`: bila file ada → sajikan; bila ekstensi tidak
  dikenal → 404; selain itu → `index.html` (sejarah SPA). Path `/api*` yang tidak cocok selalu
  dijawab JSON 404, bukan HTML — agar frontend tidak menerima HTML saat salah path.
- Bila `WEB_DIR` belum dibangun, server membalas teks
  `"Frontend belum dibangun. Jalankan: cd web && npm run build"`.
- `STORAGE_DIR` (opsional) dipasang di `/storage/*` untuk file publik (foto, lampiran).
- File Manager punya akar sendiri lewat `FILE_MANAGER_DIR` (default `storage/file-manager`) dan
  **semua** fitur yang membaca file File Manager wajib lewat `config.FileManagerDir()`.

### 3.8 Impor, ekspor, cetak

- **Excel**: seluruh `.xlsx` dibuat/dibaca dengan `excelize` (backend) dan `xlsx`/SheetJS
  (frontend untuk pratinjau). Pola impor selalu dua fase: `…/import/preview` (validasi + laporan
  baris gagal) lalu `…/import` (tulis).
- **PDF**: cuti memakai jalur HTML→PDF; permintaan cuti juga bisa dicetak sebagai formulir.
- **Print**: endpoint `/print` mengembalikan HTML yang dibuka frontend di tab baru.
- Ekspor tersedia untuk hampir semua laporan, plus `export-combined` untuk rekap kerja.

### 3.9 Deployment & operasional

- `start.bat` — build bila perlu, nyalakan server, buka browser. `stop.bat` — matikan proses di
  `APP_PORT`. `update.bat` — `git pull --rebase --autostash`, `npm run build` bila `web/` berubah,
  `go build`, lalu nyalakan. `.env` tidak disentuh.
- Scheduled Task Windows `HRIS Go Server` menjalankan `scripts/start-boot.bat` saat startup:
  menunggu MySQL di 3306, lalu `start.bat` tanpa browser dan tanpa build. Log:
  `%WINDIR%\Temp\hris-boot-<port>.log`.
- `start-tunnel.bat` / `stop-tunnel.bat` — Cloudflare Tunnel untuk
  `hrismajalengka.megakomsel.com`.
- **Multi-instance**: satu PC bisa menjalankan beberapa salinan; setiap clone punya `.env`
  sendiri (port & DB). Ada tabel `instances` + endpoint `/api/v1/instance/{store,verify,show}`
  untuk identitas instance, dan `local/*.bat` untuk siklus hidup instance lokal.
- Beberapa biner lama (`hris_att.exe`, `hris_pay.exe`, `hris_reports.exe`, …) masih ada di akar
  repo sebagai sisa cara kerja per-modul; yang dipakai sekarang hanya `hris.exe`.

### 3.10 Alur bisnis inti (rantai yang menyatukan modul)

```text
MASTER
  work base ── bagian ── posisi ── shift ── pola kerja ── kalender/libur ── konstanta
      │
KARYAWAN
  employees ── penempatan (employee_work_histories, "penempatan terakhir menang")
      │        └─ kontrak (employee_contracts) ── kompensasi
      ▼
  KARYAWAN PERIODE (employee_period_members)  ◄── gerbang "S15":
      │   payroll, kehadiran, dan laporan hanya memproses karyawan yang
      │   ditandai sebagai anggota periode pada work base tersebut.
      ▼
JADWAL
  roster (sch_employee_shift_rosters) ◄── cuti (update-cuti) ◄── kalender
      ▼
KEHADIRAN
  import log (.bin / Excel) → att_raw_logs → att_prepares (hasil olah)
      → audit & koreksi → hitung lembur & uang makan → employee_overtime
      → deteksi kehadiran (engine DP) sebagai pembanding keputusan HR
      ▼
PAYROLL
  pay_periods → gaji karyawan (komponen, BPJS, PPh 21, THR, kasbon)
      → finalisasi → lock (password) → slip gaji
      ▼
LAPORAN & EKSPOR
  rekap kerja · rekap gaji · lembur & uang makan · BPJS · PPh & kompensasi · cuti · kehadiran
```

Yang perlu dicatat: **cuti memengaruhi jadwal, jadwal memengaruhi kehadiran, kehadiran
memengaruhi lembur/uang makan, dan semuanya memengaruhi payroll.** Urutan itu tidak opsional —
ini sumber sebagian besar kompleksitas aplikasi.

### 3.11 Yang belum ada (menurut `docs/status-board.md` dan kode)

- **Endpoint Supervisor**: halaman Supervisor (±43 halaman) sudah ada, tetapi backend-nya
  belum; sebagian halaman masih memanggil endpoint yang tidak ada.
- **Desktop offline** (Wails + MySQL portable + outbox + resolusi konflik) — belum.
- Pengujian end-to-end untuk sebagian endpoint tulis (finalisasi payroll, job audit, impor dua
  fase) masih manual.
- Normalisasi kode status absensi warisan di data produksi saat cutover.
- Ekspor "gaya visual" belum identik dengan Laravel; isi & kolom sama.

---

## 4. Modul

### 4.1 Ringkasan

| # | Modul | Domain | Halaman Admin | Tabel utama |
|---|---|---|---|---|
| 1 | `auth` + `platform` | sesi, perusahaan, notifikasi | — | `users`, `personal_access_tokens`, `companies`, `notifications` |
| 2 | `org` | work base, bagian, posisi, profil perusahaan | 5 | `work_bases`, `work_base_points`, `departments`, `positions`, `companies`, `branches` |
| 3 | `settings` | pengaturan halaman & sistem, konfigurasi payroll | 1 (bertab) | `page_settings`, `system_settings`, `payroll_configs`, `salary_components`, `thr_configs`, `overtime_rules` |
| 4 | `settingsdata` | data referensi: salary grade, BPJS config, report config, grouping, titipan, reserve | — (dipakai lintas halaman) | `salary_grades`, `bpjs_configs`, `report_configs`, `employee_group_*`, `extra_employees`, `employee_reserves` |
| 5 | `employees` | data induk karyawan & riwayat | 14 | `employees`, `employee_profiles`, `employee_work_histories`, `employee_families`, `employee_documents`, `employee_terminations` |
| 6 | `employeedata` | kontrak, gaji, grid gaji, Karyawan Periode, kompensasi | 6 | `employee_contracts`, `employee_salaries`, `employee_salary_components`, `employee_period_members`, `employee_compensations` |
| 7 | `dashboard` | dashboard & statistik | 2 | agregasi banyak tabel |
| 8 | `schedule` | pola kerja, shift, kalender, roster | 5 | `sch_work_patterns`, `sch_work_pattern_details`, `sch_shifts`, `sch_holidays`, `sch_working_calendars`, `sch_employee_shift_rosters` |
| 9 | `attendance` | kehadiran & lembur | 13 | `att_raw_logs`, `att_prepares`, `employee_overtime`, `attendance_configs`, `attendance_calculator_configs`, `overtime_rules`, `att_consecutive_days`, `attendance_jobs` |
| 10 | `detect` | deteksi kehadiran (engine) | 1 | `att_detect_runs`, `att_detect_sessions`, `att_detect_profiles`, `att_detect_anomalies` |
| 11 | `leave` | cuti | 7 | `leave_types`, `leave_policies`, `leave_periods`, `leave_requests`, `leave_request_days`, `leave_change_requests`, `employee_leaves` |
| 12 | `payroll` | penggajian, THR, slip, BPJS | 6 | `pay_periods`, `pay_records`, `employee_thr`, `employee_bpjs` |
| 13 | `pph` | PPh 21 | 3 | `employee_pph`, `pph_configs`, `ter_rates`, `ptkp_rates`, `progressive_rates` |
| 14 | `nonemployee` | non karyawan & PPh-nya | 3 | `non_employees`, `non_employee_incomes` |
| 15 | `reports` | semua laporan, ekspor, cetak | 10 | membaca tabel modul lain |
| 16 | `kasbon` | kasbon per periode | 1 | `employee_kasbon` |
| 17 | `misc` | file manager, audit log, mobile, konstanta, admin/role/permission, instance, titipan | 3 | `audit_logs`, `konstanta`, `instances`, `karyawan_titipan*`, `push_subscriptions` |

### 4.2 `auth` + `platform` — sesi, perusahaan, notifikasi

**Tujuan.** Pintu masuk aplikasi dan identitas perusahaan.
**Kode.** `internal/auth/*`, `internal/modules/auth/module.go` (36 baris), `internal/modules/platform/module.go` (100 baris).

```text
POST /api/login                → {token, user}   (user memuat roles, permissions, home_dashboard)
GET  /api/user                 → profil + izin
POST /api/logout               → hapus token aktif
POST /api/logout-all           → hapus semua token user
GET  /api/company              → {name, logo_path}   (publik, tanpa auth)
GET  /api/notifications        → daftar + unread_count
POST /api/notifications/mark-all-read
POST /api/notifications/{id}/mark-read
```

`AuthResource` ikut mengirim `home_dashboard` (`admin`/`supervisor`) yang dihitung dari izin
`view admin dashboard` / `view supervisor dashboard`, dan `can.switch_application`.

### 4.3 `org` — struktur organisasi

**Tujuan.** Work base (cabang/unit), titik absensi, bagian, jabatan, profil perusahaan.
**Endpoint** (prefiks `/api/organization`): CRUD `work-bases` + `work-bases/{id}/points`,
CRUD `departments` (+`/options`), CRUD `positions` (+`/options`), `company-profile` (GET/POST).
**Halaman.** `Admin/Organization/{WorkBases,Departments,Positions,SalaryGrades,Admins}`,
`Admin/Company/Profile`.
**Catatan.** `salary-grades` **tidak** ditangani paket ini meskipun halamannya berada di folder
`Organization`; handler-nya ada di `settingsdata` (lihat §4.5), didaftarkan di
`/api/organization/salary-grades` untuk menambal route yang tidak pernah dibuat Laravel.

### 4.4 `settings` — pengaturan platform & konfigurasi payroll

**Tujuan.** Satu tempat untuk semua yang bersifat "pengaturan", termasuk halaman Settings
bertab dan konfigurasi payroll.
**Kode.** 8 file, 3.041 baris. **Halaman.** `Admin/Settings` (13 file, bertab).
**Cakupan endpoint** (semua `/api/v1/settings/…`):

| Kelompok | Endpoint |
|---|---|
| Pengaturan per halaman | `page-settings`, `page-settings/{pageKey}` (GET bebas untuk user login, PUT/DELETE perlu `manage page settings`) |
| Pengaturan umum | `general`, `employee`, `payroll` (GET/POST) |
| Kunci payroll | `payroll-lock-password` (GET/PUT) |
| Tipe pola kerja | `work-pattern-types`, `work-pattern-types/{id}` |
| Komponen gaji | `payroll-configs/components` (CRUD) |
| BPJS | `payroll-configs/bpjs` |
| Lembur | `payroll-configs/overtime` (CRUD) |
| Kalkulator absensi | `payroll-configs/calculator` (CRUD) |
| THR | `payroll-configs/thr` (CRUD) |
| Cek jadwal | `cek-jadwal`, `cek-jadwal/{id}/work-pattern`, `cek-jadwal/{id}/kode` |

### 4.5 `settingsdata` — data referensi & konfigurasi berversi

**Tujuan.** Menyimpan data referensi yang dipakai modul lain, termasuk konfigurasi yang
**berversi dan diaktifkan** (BPJS).
**Kode.** 8 file, 2.043 baris. **Tabel.** `salary_grades`, `bpjs_configs`, `report_configs`,
`employee_group_masters`, `employee_group_members`, `employee_group_settings`, `extra_employees`,
`employee_reserves`.
**Endpoint** (`/api/v1/settings/*`):
`salary-grades` (CRUD) · `bpjs-configs` (CRUD) + `activate`/`deactivate` + `bpjs-configs-active` ·
`report-configs` + `report-configs/{report_type}` · `employee-data/{categories,groups,
group-settings,by-group/{code},pay-periods}` · `extra-employees` (CRUD, "Karyawan Titipan") ·
`employee-reserves` (CRUD, "Data Insentif") · duplikat `salary-grades` di
`/api/organization/salary-grades`.
**Catatan.** `extra-employees` dan `karyawan_titipan` adalah **dua hal berbeda**:
`extra_employees` menyimpan master "karyawan titipan", sedangkan `karyawan_titipan` (di `misc`)
menyimpan data operasional + roster titipan.

### 4.6 `employees` — data induk karyawan

**Tujuan.** Siklus hidup karyawan sebagai orang: profil, penempatan, mutasi, status, keluar.
**Kode.** 16 file, 6.283 baris — modul terbesar kelima menurut baris kode.
**Tabel.** `employees`, `employee_profiles`, `employee_work_histories`, `employee_families`,
`employee_documents`, `employee_terminations`.
**Endpoint utama** (`/api/v1/employees`):

```text
GET    /api/v1/employees                     daftar (filter work base, status, pencarian)
GET    /api/v1/employees/stats               kartu ringkasan
GET    /api/v1/employees/options             pilihan untuk dropdown/combobox
GET    /api/v1/employees/placement           papan penempatan
GET    /api/v1/employees/{id}                detail + relasi
POST   /api/v1/employees                     tambah
PUT|POST|PATCH /api/v1/employees/{id}        ubah (tiga verb demi kompatibilitas)
PATCH  /api/v1/employees/{id}/toggle-status   aktif/nonaktif
POST   /api/v1/employees/{id}/movements       mutasi (menulis work history)
GET|POST|PUT|PATCH|DELETE /api/v1/employees/{id}/work-histories[/{hid}]
GET|POST|PUT|DELETE       /api/v1/employees/{id}/position-histories[/{hid}]
GET|POST|PUT|DELETE       /api/v1/employees/{id}/families[/{fid}]
GET|POST|PUT|DELETE       /api/v1/employees/{id}/documents[/{did}]
POST   /api/v1/employees/{id}/documents/{did}/verify
POST|PUT|DELETE /api/v1/employees/{id}/terminations[/{tid}] + /approve + /reject
GET    /api/v1/employees/import/columns | POST /import/preview | POST /import
GET    /api/v1/employees/export
GET    /api/v1/employees/ordering | POST /ordering/auto-number | POST /ordering/reorder
```

**Halaman.** `Admin/Employees/*` (63 file): Karyawan (Index/Show/Create/Edit + 10 komponen tab),
Import, Pengelolaan Karyawan (mutasi & pengakhiran), Grouping, Kelompok Kerja, Ordering,
Kontrak, Kompensasi, Salaries, SalaryComponents, PositionHistories, Families, Documents,
Terminations, GajiKaryawan.
**Catatan.** `ordering` memakai nomor urut karyawan (`no_urut`) yang bisa digeser drag-and-drop;
`position-histories` berbagi handler dengan `work-histories` (kompatibilitas Laravel).
`workhistory_service.go` (29 KB) menangani logika "penempatan terakhir menang".

### 4.7 `employeedata` — data karyawan yang bersifat periode/uang

**Tujuan.** Semua yang melekat pada karyawan **per periode**: kontrak, gaji pokok, hak,
kompensasi, dan keanggotaan periode.
**Kode.** 10 file, 6.917 baris; `period.go` sendiri 1.027 baris.
**Tabel.** `employee_contracts`, `employee_salaries`, `employee_salary_components`,
`employee_period_members`, `employee_compensations`, `salary_grades`, `salary_components`.
**Endpoint** (`/api/v1/employees/*`): `contracts` (+`stats`, `expired`, `export`, `import`,
`{employee}/contracts/{contract}/print`) · `salary-grid` (+`catalog`, `periods`, `export`,
`toggle`, `bulk`, `prepare-preview`, `prepare`) · `salary-records` (CRUD + `catalog`,
`employees`, `entitlements`, `import/preview`, `import`) · `compensation` (+`periods`, `export`,
`print`, `groups`, `{contract}/mark-paid`, `{contract}/mark-unpaid`) · `grouping` (+`groups`,
`tab-settings`, `period`, `period/files`, `period/bulk-update`, `period/carry-forward`,
`period/import-from-file[/preview]`) · `working-groups` (+`positions`, `employees`, `rename`).

**Konsep kunci — "Karyawan Periode".** Papan `employee_period_members` menentukan siapa yang
diproses pada suatu `pay_period_id` + `work_base_id`. Definisi "siapa yang ada di papan" ada di
satu query (`boardEmployees`): penempatan terakhir di work base **atau** sudah tercatat sebagai
anggota periode (agar karyawan yang dipindah tetap bisa dilepas). Gerbang ini dipakai payroll,
kehadiran, dan laporan — inilah `domain.PeriodMembers`.
Ada juga `period/files` + `import-from-file` ("Update dari file") yang membaca file dari akar
File Manager, plus `carry-forward` untuk memindahkan hak antar periode.

### 4.8 `dashboard` + `statistik`

**Tujuan.** Angka ringkas untuk halaman awal Admin.
**Endpoint.** `GET /api/v1/dashboard/` (izin `view admin dashboard`) ·
`GET /api/v1/statistik/{kehadiran,payroll,payroll/komposisi}` (izin `view reports` /
`view payroll reports`).
**Halaman.** `Admin/Dashboard.vue` (22 KB) dan `Admin/Statistik/Index.vue` (31 KB).
**Catatan.** Komentar di `module.go` menyatakan dashboard Supervisor **tidak** dimiliki paket ini;
ia milik engine terpisah yang belum dibangun.

### 4.9 `schedule` — jadwal kerja

**Tujuan.** Mendefinisikan pola kerja, shift, kalender, lalu menyusun roster karyawan.
**Kode.** 10 file, 3.880 baris. **Prefiks: `/api/schedule`** (bukan `/api/v1`).
**Tabel.** `sch_work_patterns`, `sch_work_pattern_details`, `sch_work_pattern_types`,
`sch_shifts`, `sch_holidays`, `sch_working_calendars`, `sch_employee_shift_rosters`.

```text
/work-patterns        GET, POST, PUT/{id}, DELETE/{id}, POST/{id}/details,
                      DELETE/{id}/details/group
/shift-families       GET
/shifts               GET, POST, PUT/{id}, DELETE/{id}
/calendars            GET, POST, PUT/{id}, DELETE/{id}
/calendars/{id}/holidays  POST, PUT/{holiday_id}, DELETE/{holiday_id}
/roster               GET, GET /employees, POST /generate, POST /import,
                      POST /override, POST /update-cuti
/work-pattern-assignments   GET, POST
/work-pattern-groups        GET, POST /bulk-update
```

**Halaman.** `Admin/Schedule/{WorkPatterns,Shifts,Calendars,Roster}` (12 file) + 6 file di
Supervisor.
**Catatan.** `roster/update-cuti` adalah titik temu cuti→jadwal. `roster_write.go` (24 KB)
memisahkan penulisan roster dari pembacaannya.

### 4.10 `attendance` — kehadiran, lembur, uang makan

Modul terbesar (20 file non-test, 10.040 baris) dan paling banyak berubah (lihat riwayat commit).

**Tujuan.** Mengubah log mesin fingerprint menjadi data kehadiran yang bisa diaudit, lalu
menghitung lembur dan uang makan.
**Tabel.** `att_raw_logs` (log mentah), `att_prepares` (hasil olah), `att_records`,
`employee_overtime`, `attendance_configs`, `attendance_calculator_configs`, `overtime_rules`,
`overtime_rule_details`, `att_consecutive_days`, `att_manual_detect`, `attendance_jobs`.

**Endpoint** (semua `/api/v1/attendance/*`, dengan izin berbeda per kelompok):

| Kelompok | Endpoint | Izin |
|---|---|---|
| Log | `logs`, `logs/cek`, `logs/stats`, `logs/raw-finger`, `logs/raw-finger/periods`, `logs/import`, `logs/import/template`, `logs/import/status/{batch}`, `logs/import-bin`, `DELETE logs/batch/{batch}` | `view attendance logs` / `import attendances` / `delete attendance logs` |
| Prepare | `prepare/sync`, `prepare/list`, `prepare/stats`, `prepare/overtime-summary[/export]`, `prepare/overtime-navigation`, `prepare/overtime-detail/export`, `prepare/overtime-roster/export`, `prepare/lengkapi`, `prepare/hitung-lembur`, `prepare/hitung-uang-lembur`, `prepare/manual-overtime`, `prepare/lock`, `prepare/employee-groups`, `prepare/jobs[/{id}]` | `view/edit/lock attendances`, `calculate overtime`, `export attendances` |
| Audit | `audit`, `audit/employees`, `audit/{id}`, `audit/{id}/results`, `audit/{id}/bulk/preview`, `audit/{id}/bulk`, `audit/row` | `view attendances`, `edit attendances` |
| Consecutive | `consecutive` (GET/POST/PUT/DELETE), `consecutive/export` | `manage consecutive days` |
| Rekap | `recap`, `recap/export`, `recap/save` | `view/edit attendances` |
| Konfigurasi | `configs`, `configs/{page}` (GET/PUT) | `manage attendance configs` |
| Manual sync | `manual-sync/{data,employees,groups}`, `manual-sync/{fetch,save,push-prepare}` | `view attendances` / `sync attendances` |
| Ekspor | `exports.go` — rekap, lembur, uang makan, roster | `export attendances` |

**Halaman** (13, folder `Admin/Attendance`): Import Log, Cek Log, Raw Finger, Deteksi,
Roster, Sync Kehadiran (61 KB — halaman terbesar), Audit, Manual Sync, Lembur,
Perhitungan Lembur (+detail), Hitung Lembur dan UM (+detail), Consecutive Day, Resume Kehadiran.

**Mesin lembur** dipecah per aturan: `overtime_rule_config.go` (konfigurasi),
`overtime_rule_time.go` (perhitungan berbasis waktu), `overtime_rule_money.go` (uang lembur),
`overtime_group_filter.go` (filter grup karyawan), `overtime_engine_job.go` (orkestrasi job).
Semua punya file uji.

### 4.11 `detect` — deteksi kehadiran

**Tujuan.** Menebak pasangan jam masuk/pulang dari tap mentah, sebagai **pembanding** keputusan HR
(bukan pengganti). Modul termuda (riwayat commit terbaru).
**Kode.** 16 file non-test + `engine/` (paket murni tanpa DB, 12 file uji).
**Tabel.** `att_detect_runs`, `att_detect_sessions`, `att_detect_profiles`, `att_detect_anomalies`.

```text
GET  /api/v1/attendance/detect/runs            daftar run
GET  /api/v1/attendance/detect/runs/{uuid}     status run
POST /api/v1/attendance/detect/runs            mulai run (background)
GET  /api/v1/attendance/detect/sessions        matriks sesi
GET  /api/v1/attendance/detect/sessions/{id}   detail sesi
GET  /api/v1/attendance/detect/compare         bandingkan hasil deteksi vs input HR
```

**Pipeline engine** (`DetectEmployee`): `parser` → `cluster` (gabung tap berdekatan) →
`candidate` (kandidat pasangan + skor) → `dp` (optimasi jalur, margin) → `classify` (work date,
tipe sesi) → `confidence` (skor keyakinan) → `anomaly` (kode anomali) → `sessions`.
`profile.go` menyusun profil kebiasaan per karyawan (dasar skor).
**Halaman.** `Admin/Attendance/Deteksi` (Index + SessionMatrix + SessionDetail + CompareTable).
**Catatan.** Ini satu-satunya bagian yang memisahkan logika bisnis murni (`engine/`) dari
handler+DB — pola yang layak dipertimbangkan untuk modul lain.

### 4.12 `leave` — cuti

**Tujuan.** Jenis cuti, kebijakan, periode, pengajuan, persetujuan, saldo, mutasi saldo, kalender.
**Kode.** 21 file, 6.497 baris. **Tabel.** `leave_types`, `leave_policies`, `leave_periods`,
`leave_requests`, `leave_request_days`, `leave_change_requests`, `leave_documents`,
`employee_leaves`.

| Kelompok | Endpoint (`/api/v1/leave/*`) |
|---|---|
| Pengaturan | `module-settings`, `types` (CRUD), `policies` (CRUD), `periods` (CRUD) |
| Pengajuan | `requests` (GET/POST), `requests/{id}` (GET/PUT), `requests/{id}/{approve,reject,cancel}`, `requests/{id}/print`, `requests/{id}/tanggal-masuk`, `requests/{id}/change` |
| Massal | `requests/bulk-{approve,reject,cancel}`, `requests/approve-print`, `requests/import[/preview]` |
| Perubahan | `change-requests` (GET), `change-requests/{id}/{approve,reject}` |
| Saldo | `balances`, `employee-balance`, `ledger`, `ledger/adjustment` |
| Pembangkitan | `accrual/preview`, `generate-quota`, `recap-period`, `calibrate`, `normalize-period` |
| Dokumen | `requests/{id}/documents` (GET/POST), `documents/{id}` (DELETE) |
| Tampilan | `calendar` |
| Ekspor | `export/requests`, `export/requests-pdf`, `export/balances` |

**Halaman** (7): Settings, Generate, Requests, Cancellations, Balances, Recap, Calendar, Ledger.
**Catatan.** `accrual.go` + `rules.go` + `resolver.go` memisahkan perhitungan hak cuti dari
penyimpanan; `ledger.go` adalah buku besar mutasi saldo (sumber kebenaran saldo).

### 4.13 `payroll` — penggajian

**Tujuan.** Periode gaji, perhitungan gaji, THR, slip, dan BPJS.
**Kode.** 9 file, 4.815 baris; `gaji.go` 49,6 KB — file terbesar kedua di repo (terbesar: `employeedata/salary.go`, 51,5 KB).
**Tabel.** `pay_periods`, `pay_records`, `employee_thr`, `employee_bpjs`, `employee_kasbon`,
`employee_pph`, `employee_compensations`.

```text
/api/v1/payroll/periods                GET, POST, GET/{id}, PUT|PATCH/{id}, DELETE/{id}
/api/v1/payroll/gaji-karyawan          GET, POST /simpan, POST /finalisasi,
                                       POST /lock, POST /unlock, POST /sync-missing,
                                       PUT /bulk-update-cabang,
                                       PUT /{id}/upah-lembur, PUT /{id}/transfer-info
/api/v1/payroll/configs/{type}         GET, PUT
/api/v1/payroll/payslips               GET
/api/v1/payroll/thr                    GET, POST /generate, PUT/{id}, DELETE/{id}
/api/v1/bpjs/periods                   GET
/api/v1/bpjs/keanggotaan               GET, PUT/{employee}
/api/v1/bpjs/iuran                     GET, GET /export, POST /generate-iuran
```

**Halaman** (6): Periods (Index/Crud/Detail), GajiKaryawan, Configs (bertab), Slip, THR,
BPJS (Keanggotaan/Iuran/Konfigurasi).
**Catatan.** Siklus status periode: **simpan → finalisasi → lock**. `lock` butuh password
terpisah (`manage payroll lock password`), `unlock` izinnya terpisah. Data yang masuk ke gaji
berasal dari banyak modul (kehadiran, lembur/UM, cuti, kompensasi, BPJS, PPh, kasbon) — `gaji.go`
adalah titik pertemuan semuanya, dan itu sebabnya ia sebesar itu.

### 4.14 `pph` — PPh 21

**Tujuan.** Menghitung pajak penghasilan karyawan: roster bulanan, laporan tahunan, dan
konfigurasi tarif yang ber-versi.
**Kode.** 6 file, 2.259 baris. **Tabel.** `employee_pph`, `pph_configs`, `ter_rates`,
`ptkp_rates`, `progressive_rates`.

```text
/api/v1/pph/periods              GET
/api/v1/pph/roster               GET, POST /generate, PUT/{id}, DELETE/{id}
/api/v1/pph/annual               GET, GET /export
/api/v1/pph/config               GET, GET /versions
/api/v1/pph/config/general|ptkp|ter|progressive   PUT
/api/v1/pph/config/publish       POST
```

**Halaman** (3): Pajak Karyawan, Laporan Tahunan, Konfigurasi.
**Catatan.** Konfigurasi **ber-versi**: perubahan disimpan sebagai versi, lalu `publish` yang
menjadikannya aktif. Modul ini juga menarik data `nonemployee` secara read-only.

### 4.15 `nonemployee` — non karyawan

**Tujuan.** Modul mandiri untuk penerima penghasilan yang bukan karyawan (freelance, intern,
komisaris), termasuk PPh 21 bukan pegawai.
**Kode.** 12 file, 2.718 baris. **Tabel.** `non_employees`, `non_employee_incomes`.
**Endpoint** (`/api/v1/non-employees`): CRUD + laporan/penghasilan + PPh + ekspor
(izin: `view/manage non employees`, `manage non employee pph data`, `export non employee pph`).
**Halaman** (3): Data, PPh, Laporan.
**Catatan.** Perhitungan PPh di `tax.go` + `taxdb.go` (data tarif dari DB), rekap per masa di
`recap.go`, laporan tahunan di `annual.go`. Rujukan desainnya ada di
`docs/superpowers/specs/2026-11-26-modul-non-karyawan-design.md`.

### 4.16 `reports` — laporan, ekspor, cetak

**Tujuan.** Semua keluaran laporan, dengan tiga pintu per laporan: tampil (JSON), ekspor (xlsx),
cetak (HTML).
**Kode.** 16 file, 6.362 baris — `exports.go` 38,4 KB, `service.go` 24 KB.
**Tidak punya tabel sendiri**; membaca tabel modul lain.

| Rute | Isi |
|---|---|
| `/api/v1/reports/lembur/{harian,bulanan,resume}` | lembur (warisan Laravel), + `/export` + `/print` |
| `/api/v1/reports/lembur-uang-makan/{options,detail,resume}` | lembur + uang makan versi baru |
| `/api/v1/reports/uang-makan/{harian,bulanan,resume,rekap,rekap-resume}` | uang makan, + export/print |
| `/api/v1/reports/bpjs/bpjs` | rekap BPJS + export |
| `/api/v1/reports/rekap-gaji`, `/groups` | rekap gaji + export |
| `/api/v1/reports/rekap-kerja`, `/groups`, `/export-combined` | rekap kerja |
| `/api/v1/reports/rekap-pph-kompensasi` + `export-pph` + `export-kompensasi` | rekap PPh & kompensasi |
| `/api/v1/laporan/kehadiran` | laporan kehadiran |
| `/api/v1/laporan/payroll/{laporan-payroll,kirim-audit,kirim-all,detail,resume}` | laporan payroll (termasuk audit pengiriman slip) |
| `/api/v1/laporan/cuti/{rekap,saldo,tren}` | laporan cuti |

**Halaman** (26 file di `Admin/Reports`): Index + UangMakan (Resume/Harian/Bulanan),
Lembur (Resume/Harian/Bulanan), LemburUangMakan (Resume/Detail), Kehadiran, Payroll
(Resume/Payroll/KirimAll), Bpjs, RekapUangMakan (Resume/Rekap), RekapGaji, RekapKerja,
RekapPphKompensasi, KaryawanTitipan, Cuti.
**Catatan.** `legacy.go` menampung bentuk respons warisan; `shared.go` menyatukan parameter
(periode, work base, grup) agar semua laporan menerima filter yang sama.

### 4.17 `kasbon` — kasbon

**Tujuan.** Mencatat kasbon karyawan per periode; payroll yang memotong.
**Kode.** 1 file, 532 baris. **Tabel.** `employee_kasbon`.
**Endpoint.** `GET /api/v1/kasbon/periods`, `GET /api/v1/kasbon`, `POST /api/v1/kasbon/save`.
**Halaman.** `Admin/Kasbon/Index.vue` (satu halaman).
**Catatan.** Model pengajuan/persetujuan/pelunasan sudah **dibuang** (21 Nov 2026) dan route
lamanya dipertahankan sebagai redirect ke `/admin/kasbon`.

### 4.18 `misc` — file manager, audit, mobile, konstanta, admin, instance, titipan

Modul "selebihnya": 13 file, 4.636 baris. Isinya sebenarnya tujuh fitur berbeda:

| Fitur | Endpoint | Tabel / media |
|---|---|---|
| **File Manager** | `/api/v1/file-manager/{browse,tree,folders,rename,move,delete,upload,download,preview,excel}` | filesystem (`FILE_MANAGER_DIR`), dengan penjagaan path (`filemanager_guard.go`) |
| **Audit log** | `GET /api/v1/audit-logs` | `audit_logs` |
| **Mobile** | `POST /api/mobile/login`, `GET /api/mobile/profile`, `GET /api/mobile/attendance[/summary]` | `users`, kehadiran |
| **Konstanta** | `/api/v1/konstanta[/options]`, `/api/v1/konstanta/shift-external-codes` (CRUD) | `konstanta` |
| **Karyawan titipan** | `/api/v1/karyawan-titipan` (CRUD) + `/periods`, `/roster`, `/roster/generate`, `/roster/regenerate`, `/roster/{id}` | `karyawan_titipan`, `karyawan_titipan_rosters` |
| **Admin / role / permission** | `/api/admins` (CRUD + `sync-roles`), `/api/roles` (CRUD), `/api/permissions` (CRUD) | `users`, `roles`, `permissions`, `model_has_*`, `role_has_permissions` |
| **Instance & push** | `POST /api/v1/instance/{store,verify}`, `GET /api/v1/instance/show`, `POST /api/v1/push-subscribe` | `instances`, `push_subscriptions` |
| **Root API** | `GET /api` — daftar versi/identitas API | — |

**Halaman.** `Admin/FileManager` (7 file), `Admin/Master/Konstanta`,
`Admin/Organization/Admins` (4 partial: Users/Roles/Permissions/Assign), `Admin/Notifications`,
`Admin/Reports/KaryawanTitipan`.
**Catatan.** `mobile.go` menangani juga pembentukan URL absolut (`X-Forwarded-Proto`) untuk
lampiran; `instance.go` mengelola identitas instance + password instance.

### 4.19 Peta menu Admin → modul

Menu sidebar (`Admin/Sidebar.vue`) — setiap item menyatakan **satu** permission:

| Grup menu | Item | Route | Permission | Modul |
|---|---|---|---|---|
| Dashboard | Dashboard | `/admin` | `view admin dashboard` | dashboard |
| Data Master | Bagian / Pekerjaan / Kalender | `organization/{departments,positions}`, `schedule/calendars` | `view departments` / `view positions` / `view calendars` | org, schedule |
| | Gaji & LTHR / Penggajian | `payroll/{configs,periods/crud}` | `manage payroll configs|periods` | settings, payroll |
| | Pengaturan Cuti / Konstanta | `leave/settings`, `master/konstanta` | `manage leave settings` / `view konstanta` | leave, misc |
| Perusahaan | Profil / Work Base / Admin | `organization/{company-profile,work-bases,admins}` | `manage company profile` / `view work bases` / `manage admins` | org, misc |
| Data Karyawan | Daftar, Pengelolaan, Group, Kelompok Kerja, Kontrak, Kompensasi, Pengelolaan Gaji, Gaji Karyawan | `employees/*` | 8 izin berbeda | employees, employeedata |
| Jadwal Kerja | Jadwal Umum, Pola & Jadwal Kerja, Shift, Buat Jadwal | `schedule/*` | `view rosters` / `view work patterns` / `view shifts` / `manage rosters` | schedule |
| Kasbon | Kasbon | `kasbon` | `view kasbon` | kasbon |
| Pengelolaan Cuti | Generate, Pengajuan, Pembatalan, Saldo, Rekap, Kalender, Mutasi | `leave/*` | 4 izin | leave |
| Kehadiran | Import, Manual Sync, Sync, Hitung Lembur & UM, Resume, Consecutive, Raw Finger, Deteksi | `attendance/*` | 7 izin | attendance, detect |
| Pengelolaan BPJS | Keanggotaan, Iuran, Konfigurasi | `payroll/bpjs/*` | 3 izin | payroll, settingsdata |
| PPh 21 | Pajak Karyawan, Laporan Tahunan, Konfigurasi | `pph/*` | `view pph` / `manage pph configs` | pph |
| Non Karyawan | Data, PPh, Laporan | `non-employee/*` | `view non employees` | nonemployee |
| Payroll | Gaji Karyawan, Slip Gaji, THR | `payroll/{gaji-karyawan,slip,thr}` | `view payroll` / `print payslip` / `view thr` | payroll |
| Laporan | 10 laporan | `reports/*` | 4 izin | reports |
| Settings | Pengaturan | `settings` | `manage page settings` | settings |
| File Manager | File Manager | `file-manager` | `manage file manager` | misc |

Tiga halaman Admin **tidak** muncul di sidebar: `organization/salary-grades` (dari Data Master),
`employees/ordering`, `notifications`. Ketiganya tetap bisa diakses lewat URL/tautan internal.

### 4.20 Peta menu Supervisor

Halaman Supervisor (±43) mengikuti domain yang sama dengan Admin, tetapi dengan izin berprefiks
`supervisor.`/`* supervisor *`:

| Grup | Isi |
|---|---|
| Dashboard | `supervisor.dashboard` |
| Absensi | Data Absensi, Detail Autolog, Import, Sync, Lembur Staf, Rekap, Snapshot, Roster Autolog (khusus superadmin) |
| Payroll | Gaji Karyawan, Slip Gaji, Perhitungan THR |
| Cuti | Generate, Pengajuan, Pembatalan, Saldo, Rekap |
| Data Master | BPJS, PPh, THR, Aturan Jam Kerja & Denda, Departemen, Jabatan, Pengaturan Cuti |
| Data Karyawan | Karyawan (Index/Create/Show/Edit), Kontrak (+Import), Kompensasi, BPJS, PPh, Karyawan Group |
| Laporan / Jadwal | Laporan; Pola Kerja (+detail), Shift, Roster (+Generate/Import) |

Izin `supervisor.*` sudah terdaftar di peta izin frontend (138 entri), tetapi **endpoint-nya
belum ada di backend Go** — sebagian halaman akan gagal saat memanggil API.

---

## 5. Catatan untuk desain ulang

Bagian ini bukan deskripsi, melainkan bahan keputusan. Dipisahkan agar tidak tercampur fakta.

### 5.1 Aset yang layak dipertahankan

| Aset | Alasan |
|---|---|
| **Pemisahan `internal/modules/<domain>` + `Mount(r, d)`** | Menambah/menghapus modul = satu baris di router. Terbukti skalanya: 18 modul tanpa saling mengimpor. |
| **`core.Deps`** | Satu bundel dependensi, mencegah import cycle, memudahkan pengujian. |
| **`internal/httpx`** | Kontrak respons terpusat; mengubah bentuk respons = mengubah satu paket. |
| **`internal/domain`** | Tempat konsep lintas modul (periode, keanggotaan periode, penempatan) tanpa duplikasi. |
| **`engine/` pada modul detect** | Logika bisnis murni, tanpa DB, mudah diuji. Pola ini yang membuat deteksi bisa diverifikasi. |
| **`docs/uistyle.md` + token CSS** | Disiplin visual yang konsisten di 276 halaman; bukan sesuatu yang mudah dibangun ulang. |
| **`usePageSetting` + `page_settings`** | Preferensi per halaman per pengguna, sudah teruji di puluhan halaman. |
| **Peta izin route terpusat** | Satu tabel (`ROUTE_PERMISSIONS`) menjelaskan seluruh akses halaman. |
| **Pola impor dua fase** | Pratinjau + laporan baris gagal sebelum menulis; dipakai konsisten di 8 tempat. |
| **Skrip verifikasi** (`sweep`, `smoke`, `page-sweep`, `extract-paths`, `compare`) | Jaring pengaman regresi kontrak yang tidak dimiliki aplikasi sejenis. |

### 5.2 Titik yang perlu dikoreksi (bukan sekadar "dirapikan")

| Temuan | Dampak | Bahan keputusan |
|---|---|---|
| Prefiks API bercampur (`/api/v1`, `/api`, `/api/schedule`, `/api/mobile`) | Klien harus tahu pengecualian; dokumentasi sulit | Tetapkan satu prefiks; pertahankan alias lama bila perlu |
| Empat bentuk respons hidup bersama | Setiap halaman menebak bentuk; perbandingan dengan Laravel mencatat 39/42 identik, 3 beda (2 bug Laravel + 1 path uji salah) | Satu kontrak, dengan adapter untuk endpoint warisan |
| Token di `localStorage`, bukan cookie HttpOnly | Rentan XSS; tidak bisa dicabut per-perangkat dengan mudah | Sesi cookie (seperti aplikasi baru di `D:\hrisserver`) |
| Permission dihitung ulang tiap request (2 query UNION) + `last_used_at` di-update tiap request | 3 query tambahan per request, tanpa cache | Cache izin per user + perbarui `last_used_at` berjeda |
| Tanpa migrasi; 5 tabel dibuat saat runtime | Skema tidak dapat direproduksi; `CREATE TABLE` di jalur request | Migrasi eksplisit, termasuk tabel job |
| Tanpa model/tipe domain di backend (`map[string]any` + SQL mentah) | Refactor berisiko; tidak ada satu tempat untuk aturan kolom | Model/tipe untuk entitas inti, raw SQL hanya untuk laporan |
| Job = goroutine + polling, hilang saat restart | Pekerjaan panjang bisa "menggantung" tanpa jejak | Worker dengan status persisten/retry, atau minimal pemulihan saat boot |
| `gaji.go` 50 KB, `exports.go` 39 KB, `manualsync.go` 48 KB | Sulit diuji dan diubah | Pecah per langkah perhitungan, seperti pola `engine/` |
| Modul `misc` menampung 7 fitur tak berhubungan | Batas modul kabur | Pecah: `filemanager`, `audit`, `mobile`, `konstanta`, `titipan`, `iam`, `instance` |
| `settings` vs `settingsdata` tidak jelas bagi pembaca baru | Salah tempat menambah fitur (lihat kasus salary-grades) | Definisi tegas: konfigurasi vs data referensi |
| Halaman Supervisor tanpa backend | Setengah aplikasi tampak ada tetapi tidak berfungsi | Putuskan: dibangun, atau disembunyikan dari menu |
| `go.mod` menyebut `go 1.27.1` | Toolchain tidak lazim | Samakan dengan toolchain yang benar-benar dipakai |
| Beberapa biner `hris_*.exe` di akar repo | Membingungkan saat deploy | Satu biner, artefak build tidak di-commit |
| Duplikasi route demi kompatibilitas (`PUT`+`POST`+`PATCH` untuk update yang sama, `kasbon/` dengan dan tanpa slash) | Permukaan API membesar | Tetapkan satu verb; alias opsional |

### 5.3 Pertanyaan yang perlu dijawab sebelum desain baru dikunci

1. **Nasib data.** Tetap memakai skema warisan (cutover dump/import), atau skema baru + migrasi
   data? Ini menentukan apakah kontrak API lama masih perlu dipertahankan.
2. **Nasib frontend.** 276 halaman Vue adalah aset terbesar. Menulis ulang UI berarti kehilangan
   itu; mempertahankannya berarti kontrak API (termasuk bentuk respons yang tidak seragam) ikut
   dipertahankan. Mana yang dipilih?
3. **Cakupan Supervisor.** Dibangun penuh, atau ditunda dan menunya disembunyikan?
4. **Desktop offline.** Masih target (3 hari offline, replika MySQL)? Jika ya, ia membebani
   desain sinkronisasi sejak awal.
5. **Batas modul.** Perlukah `settings`/`settingsdata`/`misc` dipecah, dan apakah payroll
   dipecah menjadi `payroll-run` + `payroll-config` + `bpjs` + `pph`?
6. **Kontrak API.** Satu bentuk respons dengan adapter, atau tetap empat varian?
7. **Pekerjaan panjang.** Kebutuhan nyata untuk job persisten (impor 10 ribu baris, hitung
   lembur sebulan, deteksi setahun)?

---

## 6. Lampiran

### A. Tabel per domain (±85 tabel)

| Domain | Tabel |
|---|---|
| Identitas & akses | `users`, `personal_access_tokens`, `roles`, `permissions`, `model_has_roles`, `model_has_permissions`, `role_has_permissions`, `instances`, `push_subscriptions`, `notifications` |
| Organisasi | `companies`, `branches`, `work_bases`, `work_base_points`, `departments`, `positions` |
| Karyawan | `employees`, `employee_profiles`, `employee_work_histories`, `employee_families`, `employee_documents`, `employee_terminations`, `extra_employees`, `employee_reserves` |
| Kontrak & uang karyawan | `employee_contracts`, `employee_salaries`, `employee_salary_components`, `employee_period_members`, `employee_compensations`, `salary_grades`, `salary_components` |
| Pengelompokan | `employee_group_masters`, `employee_group_members`, `employee_group_settings`, `employee_groups` |
| Jadwal | `sch_work_patterns`, `sch_work_pattern_details`, `sch_work_pattern_types`, `sch_shifts`, `sch_holidays`, `sch_working_calendars`, `sch_employee_shift_rosters` |
| Kehadiran | `att_raw_logs`, `att_prepares`, `att_records`, `att_consecutive_days`, `att_manual_detect`, `employee_overtime`, `attendance_configs`, `attendance_calculator_configs`, `overtime_rules`, `overtime_rule_details`, `attendance_jobs` |
| Deteksi | `att_detect_runs`, `att_detect_sessions`, `att_detect_profiles`, `att_detect_anomalies` |
| Cuti | `leave_types`, `leave_policies`, `leave_periods`, `leave_requests`, `leave_request_days`, `leave_change_requests`, `leave_documents`, `employee_leaves` |
| Payroll | `pay_periods`, `pay_records`, `employee_thr`, `employee_kasbon`, `thr_configs`, `payroll_configs` |
| BPJS | `employee_bpjs`, `bpjs_configs` |
| PPh | `employee_pph`, `pph_configs`, `ter_rates`, `ptkp_rates`, `progressive_rates` |
| Non karyawan | `non_employees`, `non_employee_incomes` |
| Titipan | `karyawan_titipan`, `karyawan_titipan_rosters` |
| Pengaturan | `page_settings`, `system_settings`, `report_configs`, `konstanta` |
| Lain-lain | `audit_logs` |

### B. Permission (pola & contoh)

Pola: `<aksi> <objek>`. Aksi yang dipakai: `view`, `create`, `edit`, `delete`, `import`,
`export`, `print`, `generate`, `manage`, `approve`, `cancel`, `lock`, `unlock`, `close`, `sync`,
`calculate`, `terminate`, `switch`.

Contoh per domain:

- Karyawan: `view employees`, `create employees`, `edit employees`, `delete employees`,
  `import employees`, `export employees`, `view employee contracts`, `import employee contracts`,
  `view employee salaries`, `import employee salaries`, `view employee movements`,
  `manage employee movements`, `terminate employees`, `manage employee grouping`,
  `manage employee reserves`
- Kehadiran: `view attendances`, `edit attendances`, `import attendances`,
  `export attendances`, `sync attendances`, `lock attendances`, `view attendance logs`,
  `delete attendance logs`, `calculate overtime`, `manage overtime`, `manage consecutive days`,
  `manage attendance configs`
- Cuti: `view leave`, `manage leave`, `approve leave`, `cancel leave`, `export leave`,
  `manage leave settings`, `manage leave types`, `generate leave quota`
- Payroll: `view payroll`, `generate payroll`, `edit payroll`, `close payroll`, `lock payroll`,
  `unlock payroll`, `manage payroll periods`, `manage payroll configs`,
  `manage payroll lock password`, `view payroll reports`, `print payslip`
- BPJS: `view bpjs`, `view employee bpjs`, `edit employee bpjs`, `export bpjs`,
  `manage bpjs configs`, `generate bpjs contributions`
- PPh: `view pph`, `generate pph`, `export pph`, `manage pph configs`, `manage pph data`
- Non karyawan: `view non employees`, `manage non employees`, `manage non employee pph data`,
  `export non employee pph`
- Jadwal: `view work patterns`, `manage work patterns`, `view shifts`, `manage shifts`,
  `view calendars`, `manage calendars`, `view rosters`, `manage rosters`, `generate rosters`,
  `import rosters`
- Laporan: `view reports`, `export reports`, `print reports`, `view payroll reports`
- Platform: `view admin dashboard`, `view supervisor dashboard`, `switch application`,
  `manage admins`, `manage company profile`, `manage page settings`, `manage report configs`,
  `manage file manager`, `view audit logs`, `manage konstanta`, `view karyawan titipan`,
  `manage karyawan titipan`, `manage employment reserves`, `view salary_grades`,
  `create salary_grades`, `edit salary_grades`, `delete salary_grades`,
  `view work bases`, `manage work bases`, `view departments`, `create departments`,
  `edit departments`, `delete departments`, `view positions`, `create positions`,
  `edit positions`, `delete positions`, `view companies`, `view konstanta`, `view kasbon`,
  `edit kasbon`, `view thr`, `generate thr`

> Nama izin adalah **data**, bukan konfigurasi: mengubah string berarti mengubah isi database.
> Karena itu `view salary_grades` yang "bergaya salah" tetap dipertahankan.

### C. Perkakas di `scripts/`

| Berkas | Fungsi |
|---|---|
| `extract-paths.mjs` | Pindai `web/src` → `api-paths.json`; laporkan path yang dipanggil frontend tetapi tidak ada di backend |
| `sweep.mjs` | Panggil semua endpoint GET non-Supervisor dengan parameter wajib → `sweep-report.json` |
| `smoke.mjs` | 15 pemeriksaan alur demo |
| `page-sweep.mjs` | Buka semua halaman Admin di browser headless → `page-sweep-report.json` |
| `cdp-login.mjs` / `cdp-errors.mjs` | Login lewat form nyata dan tangkap error konsol (Chrome DevTools Protocol) |
| `compare.mjs` | Bandingkan bentuk respons Go dengan Laravel (port 8000) |
| `ne-shots.mjs` | Tangkap layar halaman non-employee |
| `reset-db.sh` / `reset-db.ps1` | Kembalikan DB ke salinan produksi bersih |
| `run.ps1`, `start-boot.bat`, `_appport.bat` | Operasional harian & boot otomatis |
| `verify-all.sh` | build + smoke + sweep + compare |
| `2026-11-26-*.sql` | Perubahan skema manual (non-employee, `att_prepares` hari kerja) |

### D. Cara menjalankan & memverifikasi (untuk acuan)

```powershell
# jalankan (build otomatis bila perlu)
D:\hris-goserver\start.bat

# manual
cd D:\hris-goserver
cd web; npm install; npm run build; cd ..
go build -o hris.exe ./cmd/hris
.\hris.exe            # http://127.0.0.1:8090

# verifikasi
go build ./... ; go vet ./...
node scripts/extract-paths.mjs
node scripts/sweep.mjs
node scripts/smoke.mjs
```

Akun demo yang tercatat di README: `superadmin@uranop.com` (password ada di README lokal;
jangan disalin ke dokumen lain).

### E. Dokumen pendamping di repo lama

| Dokumen | Isi |
|---|---|
| `docs/superpowers/specs/2026-11-23-hris-go-rewrite-design.md` | Keputusan arsitektur rewrite + aturan kompatibilitas kontrak |
| `docs/superpowers/specs/2026-11-24-hitung-lembur-dan-um-design.md` | Desain mesin lembur & uang makan |
| `docs/superpowers/specs/2026-11-26-deteksi-kehadiran-design.md` | Desain engine deteksi (pipeline DP) |
| `docs/superpowers/specs/2026-11-26-modul-non-karyawan-design.md` | Desain modul non karyawan |
| `docs/superpowers/specs/2026-11-25-multi-instance-deploy-design.md` | Desain multi-instance |
| `docs/status-board.md` | Status per paket + hasil verifikasi |
| `docs/uistyle.md` | Panduan UI mengikat (token, ukuran, resep komponen) |
| `docs/agent-brief.md` | Aturan kerja per modul (batas kepemilikan file) |
| `docs/demo-runbook.md`, `docs/tunnel.md`, `docs/multi-instance.md` | Operasional |
