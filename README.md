# HRIS v2

Satu aplikasi, dua engine: **core** (operasional penuh) dan **supervisor**
(audit, tabel `sup_*`, perhitungan sendiri). Satu aplikasi melayani satu cabang,
satu cabang boleh punya banyak work base.

Dokumen acuan:

- [`docs/arsitektur.md`](docs/arsitektur.md) — keputusan, dua engine, RBAC V/C/U/D, struktur, fase kerja.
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

F1 dikerjakan dengan cara berbeda dari rencana awal: 111 permission aplikasi lama
**tidak** disalin (aplikasi lama hanya referensi). Matriks diturunkan dari katalog
resource V/C/U/D sendiri, dan superadmin memakai wildcard agar modul baru tidak
kehilangan akses. Rincian: [`docs/catatan-desain-iam.md`](docs/catatan-desain-iam.md).

## Prasyarat

- Go 1.27+
- Node.js 20+ dan npm
- MySQL 8 (default `127.0.0.1:3306`)

## 1. Konfigurasi

```powershell
cd api
Copy-Item .env.example .env
```

Sesuaikan minimal:

| Variabel | Keterangan |
|---|---|
| `DATABASE_DSN` | Koneksi ke database aplikasi (default `hris`) |
| `LEGACY_DATABASE_DSN` | Database aplikasi lama (`hris_go`) — hanya untuk migrasi impor |
| `BRANCH_ID` | Kode cabang; **harus sama** dengan `branch.code` |
| `SESSION_SECRET` | String acak ≥ 48 karakter |

## 2. Migrasi

```powershell
cd api
go run ./cmd/migrate
```

Perilaku:

1. Membuat database bila belum ada (`hris`).
2. Menjalankan file `scripts/db/*.sql` berurutan, dicatat di `schema_migrations`.
3. `0010_import_legacy.sql` menyalin data dari `hris_go` (users, organisasi,
   karyawan, kontrak, cuti, payroll, audit log). File ini **dilewati otomatis**
   bila database `hris_go` tidak ada.
4. `0020_seed_rbac.sql` membuat role + matriks izin superadmin.
5. `0030_seed_branch.sql` mengisi identitas cabang.
6. `0050_iam.sql` mendesain ulang `users`, menambah `user_work_bases` dan katalog
   `permissions`, lalu membangun matriks keempat role. Kata sandi 7 akun lama
   tidak berubah (hash disalin apa adanya).
7. `0060_seed_akun.sql` memberi role terbatas untuk akun lama (`monitoring`,
   `pengawas`, `kasbon`). `0070_users_email_tombstone.sql` membebaskan email akun
   yang dihapus tanpa menghilangkan jejaknya.
8. `0080_branch_profile.sql` menambah `branch.npwp`, `email`, `website`, dan
   `updated_by` untuk profil cabang (dipakai slip, kontrak, dan surat).
9. `0090_branch_identity.sql` memisahkan nama perusahaan dari nama cabang dan
   menambah penandatangan dokumen (`pic_name`, `hr_manager_name`,
   `pic_signature_path`).
10. `0100_page_settings.sql` membuat `page_settings` — pengaturan tampilan per
    halaman untuk seluruh cabang (satu baris per `page_key`).
11. `0110_master_organization.sql` mengarsipkan tabel organisasi lama sebagai
    `legacy_*`, membuat tabel baru (work base, titik absen, bagian, jabatan,
    golongan gaji), menyalin data dengan ID lama, dan memasang foreign key.
12. `0111_master_reference.sql` membuat `reference_groups`/`reference_items`,
    menyalin 52 item `konstanta`, dan menyiapkan baseline untuk instalasi baru.
13. `0112_master_permissions.sql` menambah resource `reference` ke katalog izin.
14. `0113_schedule_calendar.sql` membuat `work_calendars` + `holidays`, menyalin
    2 kalender/19 hari libur lama, dan bootstrap kalender tahun berjalan.
15. `0114_employee_references.sql` menambah konstanta karyawan: gender, agama,
    status perkawinan, golongan darah, bank, PTKP, dan `contract_end`.
16. `0115_calendar_half_day.sql` menambah `half_day_days` dan mengoreksi default
    akhir pekan lama menjadi Minggu saja.

Aman dijalankan berulang: file yang sudah tercatat tidak dijalankan lagi.

## 3. Menjalankan

**Produksi lokal (satu proses):**

```powershell
cd web; npm install; npm run build; cd ..
cd api; go build -o server.exe ./cmd/server; .\server.exe
# buka http://127.0.0.1:<APP_PORT> (APP_PORT dari api/.env)
```

**Pengembangan (dua proses):**

```powershell
# terminal 1
cd api; go run ./cmd/server          # :APP_PORT

# terminal 2
cd web; npm install; npm run dev     # :5173, proxy /api & /storage ke APP_PORT
```

## Akun

User disalin dari aplikasi lama, jadi email & kata sandi lama tetap berlaku.
Contoh: `superadmin@uranop.com` (password mengikuti aplikasi lama).

Role awal: `superadmin` (izin penuh, dua engine), `management`, `hrmanager`,
`auditor`. Matriks izinnya diisi pada F1 dan diperluas saat modul baru ditambah;
rincian ada di [`docs/catatan-desain-iam.md`](docs/catatan-desain-iam.md).

## Struktur singkat

```text
api/
├── cmd/{server,migrate,routedump}/
└── internal/
    ├── auth/       sesi cookie, RBAC V/C/U/D, guard engine
    ├── config/     .env, BRANCH_ID, DSN
    ├── db/         satu pool MySQL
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
cd api; go test ./...; go vet ./...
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
- **Data Master** memakai tabel organisasi baru; tabel hasil impor lama disimpan
  sebagai `legacy_*` sampai F4 stabil. ID lama dipertahankan agar riwayat
  karyawan tetap menunjuk baris yang benar. Kode master tidak dapat diubah dan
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

