
## kriteria aplikasi:
- satu aplikasi 2 engine core ntuk real penggajian fasilitas lengkap, perhitungan lengkap, dan database lengkap dan supervisor untuk pengawaran / dilihat oleh auditor external, fasilitas terbatas, perhitungan lengkap tersendiri dan database sebagian tersendiri.
- button toogle untuk engine hanya untuk supervisor dan yang di berikan wewenang (toogle button di kasih permission).
- satu aplikasi untuk satu cabang
- satu cabang satu aturan dan kebijakan
- satu aplikasi bisa mengelola lebih dari satu work_base

User Management :  (1. Read/)
- role & permission base
- permission scope "V" = view, "C" = create, "U" = update, "D" = delete
- permission view = hanya bisa lihat, otomatis tidak bisa Create, Update, Delete. bila view tidak bisa view maka menu atau tombol atau halaman tidak tampil dan tidak bisa di akses, bila hanya view, maka tombol yang create, update, delete dan proses/generate, disable.
- superadmin : full permission
- role default lain = management, hrmanager,

**Matriks Permission V / C / U / D & Perilaku View / Action**
Setiap resource/modul memakai bitmask atau struktur boolean empat aksi: V (View), C (Create), U (Update), D (Delete).
Aturan Turunan Wajib
1.	Ketergantungan pada V (View):
    -	Jika V = false, maka C, U, D otomatis dianggap false meskipun di database tercatat aktif (normalisasi saat load permission).
    -	UI (web/): Menu sidebar, tab work_base/modul, route halaman, dan tombol aksi tidak dirender sama sekali.
    -	Backend (router): Semua endpoint GET, POST, PUT, PATCH, DELETE pada resource tersebut mengembalikan 403 Forbidden.
2.	Mode Read-Only (V = true, sedangkan C = false, U = false, D = false):
    -	UI (web/): Halaman dan tabel tetap tampil, tetapi tombol Tambah (Create), Edit (Update), Hapus (Delete), serta tombol Proses / Generate / Sync / Approve dirender dalam kondisi disabled (bukan hilang, sesuai spesifikasi kamu agar user tahu fiturnya ada namun terkunci).
    -	Backend (router): Endpoint GET diizinkan; semua endpoint mutasi (POST, PUT, PATCH, DELETE) dan endpoint aksi (*/process, */generate, */sync, */calculate) ditolak dengan 403 Forbidden.
3.	Pemetaan Aksi Proses / Generate:
    -	Aksi seperti payroll.generate, attendance.sync, attendance.process, pph.calculate, atau leave.approve dipetakan ke kebutuhan minimal C atau U (misalnya RequireAny("payroll", PermCreate, PermUpdate)), sehingga user yang hanya memiliki V otomatis tertolak di backend dan tombolnya disabled di frontend.

## Struktur Folder Backend

```
D:\hrisserver\
├── cmd/
│   ├── hris/                     # entrypoint utama aplikasi cabang (mendukung engine core & supervisor)
│   ├── supervisor/               # instance/binary khusus jika ingin isolasi proses terpisah
│   └── routedump/                # cetak semua route terdaftar beserta permission/engine guard
├── internal/
│   ├── auth/                     # login, token, active engine state, RBAC (V/C/U/D), middleware guard
│   ├── config/                   # .env loader, config cabang, DSN CoreDB & SupervisorDB, storage path
│   ├── db/                       # pool terpisah: CoreDB (*gorm.DB) & SupervisorDB (*gorm.DB) + guard
│   ├── engine/                   # engine switcher ("core" vs "supervisor"), kebijakan cabang, resolver work_base
│   │   ├── core/                 # konteks & aturan engine Core (full DB, full calculation, full features)
│   │   └── supervisor/           # konteks & aturan engine Supervisor (scoped DB, audit calculation, limited features)
│   ├── httpx/                    # kontrak respons standar, pagination/filter, helper error & 403
│   ├── domain/                   # kontrak & helper lintas modul (kebijakan cabang, work_base, periode, penempatan)
│   ├── router/                   # chi router, middleware auth/engine/work_base/permission, mount modul, SPA fallback
│   └── modules/                  # domain bisnis per engine + shared murni
│       ├── core/                 # modul engine Core (kalkulasi & fitur penuh)
│       │   ├── payroll/          # proses/generate gaji real, THR, BPJS, kasbon penuh
│       │   ├── pph/              # proses/generate PPh 21 penuh
│       │   ├── attendance/       # import log, sync, lembur, deteksi penuh + multi work_base
│       │   └── ...               # modul lain sesuai kebutuhan cabang di mode Core
│       ├── supervisor/           # modul engine Supervisor (perhitungan mandiri utk audit + fitur terbatas)
│       │   ├── payroll/          # kalkulasi/generate penggajian versi audit (aturan terbatas)
│       │   ├── attendance/       # data & kalkulasi kehadiran versi audit per work_base
│       │   ├── reports/          # laporan & ekspor khusus audit eksternal
│       │   └── ...               # hanya modul yang diizinkan di mode Supervisor
│       └── shared/               # formula murni tanpa akses DB langsung, konstanta, helper format
├── web/                          # sumber Vue + Vite (toggle engine, work_base switcher, permission directive/guard)
├── scripts/                      # skrip build, migrasi DB Core & DB Supervisor, seed role/permission, verifikasi
├── local/                        # skrip operasional lokal (dev/start/stop/update)
├── storage/                      # direktori file (pisahkan folder core vs supervisor agar tidak tercampur)
├── docs/                         # dokumentasi arsitektur, matriks V/C/U/D, aturan kalkulasi Core vs Supervisor
└── .env                          # BRANCH_ID, CORE_DATABASE_DSN, SUPERVISOR_DATABASE_DSN, DEFAULT_ENGINE, APP_PORT

``` 
## Route
- /admin = core
- /supervisor = supervisor
- setiap halaman ter representasikan di route 
- /{engine}/{modul}/{submenu}/{halaman}/{sub-halaman}
- contoh benar halaman daftar karyawan, /admin/employee/daftar-karyawan

## Struktur Folder Frontend

- tiap halaman memiliki folder sendiri
- seperti struktur foldernya nuxt

```
D:\hris-goserver\
├── cmd/
│   ├── hris/                         # entrypoint utama aplikasi (mendukung switch core <-> supervisor)
│   └── routedump/                    # cetak daftar route per engine & matriks permission V/C/U/D
├── internal/
│   ├── auth/                         # login, token/sesi, active_engine, RBAC bitmask (V/C/U/D) & normalisasi
│   ├── config/                       # .env loader (BRANCH_ID, CORE_DATABASE_DSN, SUPERVISOR_DATABASE_DSN, WEB_DIR, STORAGE_DIR)
│   ├── db/                           # pool terpisah: CoreDB (*gorm.DB) & SupervisorDB (*gorm.DB) + guard isolasi
│   ├── engine/                       # kontrak engine ("core" vs "supervisor"), switcher middleware, kebijakan cabang & resolver work_base
│   │   ├── core/                     # konteks & dependensi engine Core (full DB, full rules)
│   │   └── supervisor/               # konteks & dependensi engine Supervisor (scoped DB, audit rules)
│   ├── domain/                       # kontrak/helper lintas modul (kebijakan tunggal cabang, work_base, periode, penempatan)
│   ├── httpx/                        # kontrak respons standar, pagination/filter, helper 403/validation
│   ├── router/                       # chi router: auth, engine switch, work_base scope, permission guard, mount modul, SPA fallback
│   └── modules/
│       ├── core/                     # modul bisnis engine Core (akses & kalkulasi penuh)
│       │   ├── dashboard/            # API & agregasi Dashboard Core (data real penuh per work_base)
│       │   ├── payroll/              # proses/generate gaji real, THR, BPJS, slip penuh
│       │   ├── pph/                  # PPh 21 penuh
│       │   ├── attendance/           # log, sync, lembur, deteksi penuh
│       │   ├── settings/             # kebijakan cabang, sistem, payroll config
│       │   ├── kasbon/               # kasbon per periode
│       │   ├── nonemployee/          # freelance/intern/komisaris
│       │   ├── reports/              # laporan operasional & finansial penuh
│       │   └── ...                   # modul lain khusus Core (employees, employeedata, leave, schedule, org, dll.)
│       ├── supervisor/               # modul bisnis engine Supervisor (fasilitas terbatas & kalkulasi mandiri untuk audit)
│       │   ├── dashboard/            # API & agregasi Dashboard Supervisor (ringkasan audit per work_base)
│       │   ├── payroll/              # kalkulasi & data penggajian versi audit (aturan/database tersendiri)
│       │   ├── attendance/           # rekap & kalkulasi kehadiran versi audit
│       │   ├── employees/            # data karyawan terbatas sesuai kebutuhan audit
│       │   ├── reports/              # laporan & ekspor khusus auditor eksternal
│       │   └── ...                   # hanya modul yang dibuka untuk mode Supervisor
│       └── shared/                   # formula murni tanpa akses DB langsung, konstanta, utilitas format
├── web/
│   ├── index.html
│   ├── vite.config.js
│   ├── package.json
│   ├── public/
│   ├── dist/                         # hasil build Vite yang disajikan Go (WEB_DIR)
│   └── src/
│       ├── app.js                    # bootstrap Vue + Pinia + Router + directive/helper permission
│       ├── App.vue
│       ├── src_css/
│       │   └── app.css               # token tema (termasuk pembeda visual Core vs Supervisor)
│       ├── router/
│       │   ├── index.js              # root router, guard auth, guard engine, guard V/C/U/D
│       │   ├── core.routes.js        # definisi route engine Core (Dashboard Core + 18 domain)
│       │   └── supervisor.routes.js  # definisi route engine Supervisor (Dashboard Supervisor + 7 domain)
│       ├── Stores/
│       │   ├── auth.store.js         # user, role (superadmin/management/hrmanager/auditor), allowedEngines
│       │   ├── engine.store.js       # activeEngine ("core"|"supervisor"), toggleEngine(), activeWorkBase
│       │   ├── permission.store.js   # peta V/C/U/D per resource untuk engine aktif
│       │   └── ...                   # store domain lainnya
│       ├── composables/
│       │   ├── usePermission.js      # canView(), canCreate(), canUpdate(), canDelete(), canProcess()
│       │   ├── useEngine.js          # helper switch engine & sinkronisasi header X-Engine-Mode
│       │   ├── useWorkBase.js        # filter & state multi work_base dalam 1 cabang
│       │   └── ...
│       ├── Components/
│       │   ├── Navigation/
│       │   │   ├── EngineToggle.vue  # tombol toggle Core <-> Supervisor (tampil jika punya akses 2 engine)
│       │   │   └── WorkBaseSelect.vue# pemilih work_base di dalam cabang aktif
│       │   ├── Table/                # DataTable.vue, Pagination.vue (otomatis terikat work_base & V/C/U/D)
│       │   ├── ReportPage/
│       │   └── Icons/
│       ├── Layouts/
│       │   ├── RootLayout.vue        # memilih AdminLayout (Core) vs SupervisorLayout (Supervisor)
│       │   ├── Admin/                # AdminLayout, Sidebar, Topbar (dengan EngineToggle & WorkBaseSelect), Footer
│       │   └── Supervisor/           # SupervisorLayout, Sidebar, Topbar (badge Audit + EngineToggle & WorkBaseSelect), Footer
│       └── Pages/
│           ├── Index.vue
│           ├── Auth/Login.vue
│           ├── Errors/Forbidden.vue  # halaman 403 saat akses tanpa permission View
│           ├── Admin/                # Halaman engine Core
│           │   ├── Dashboard/        # Dashboard Core (metrik real penuh, shortcut proses/generate)
│           │   ├── Payroll/
│           │   ├── Attendance/
│           │   ├── Settings/         # pengaturan kebijakan tunggal cabang & role/permission V/C/U/D
│           │   └── ...               # domain Core lainnya
│           └── Supervisor/           # Halaman engine Supervisor
│               ├── Dashboard/        # Dashboard Supervisor (ringkasan audit, status rekonsiliasi, ekspor)
│               ├── Payroll/
│               ├── Attendance/
│               ├── Reports/
│               └── ...               # domain Supervisor lainnya
├── scripts/                          # build, migrasi DB Core & DB Supervisor terpisah, seed role/permission
├── local/                            # skrip dev/start/stop/update lokal
├── storage/
│   ├── core/                         # file manager & ekspor engine Core
│   └── supervisor/                   # file manager & ekspor engine Supervisor (terisolasi)
├── docs/                             # spesifikasi arsitektur, matriks V/C/U/D, aturan kalkulasi Core vs Supervisor
└── .env                              # BRANCH_ID, CORE_DATABASE_DSN, SUPERVISOR_DATABASE_DSN, APP_PORT, WEB_DIR, STORAGE_DIR
```


cara menentukan karyawan aktif adalah employee dari work_base yang di pilih -> dengan ->employee_work_histories -> dimana employee_work_histories->periode_aktif === true, dimana employee_work_histories->end_date null dan employee_work_histories->end_date lebih lama dari pay_periods->end_date dan employee_work_histories->start_date lebih baru dari pay_periods->start_date. paham tidak ? 