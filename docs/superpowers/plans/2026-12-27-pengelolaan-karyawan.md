# Pengelolaan Karyawan Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Membangun submenu Pengelolaan Karyawan: daftar manajemen per work base, pengakhiran + pembatalan, rekrut ulang, 6 pergerakan + kontrak, serta koreksi/hapus periode kerja.

**Architecture:** Modul `core/employee` yang sudah ada ditambah berkas `management.go`, `movements.go`, `terminations.go`; `workhistories.go` diperluas; frontend menambah halaman `pengelolaan` dan tiga modal bersama yang juga dipakai halaman profil.

**Tech Stack:** Go (chi, pgx, PostgreSQL), Vue 3 + Vite + Pinia, skrip smoke PowerShell/Node.

**Spec:** [`docs/modul-karyawan/pengelolaan-karyawan.md`](../../modul-karyawan/pengelolaan-karyawan.md) (disetujui 27 Des 2026; semua default K1–K8 dipakai).

## Global Constraints

- Semua mutasi dalam satu transaksi + `audit.Record` (`Module: "Employee"`).
- Semua endpoint memakai `auth.RequirePermission`; tidak ada endpoint tanpa resource.
- Izin: `employee.movement` V/C/U/D, `employee.termination` V/C/U/D, `employee.contract` C untuk tulis kontrak; `employee.termination.approve` tidak dipakai (K1 langsung efektif).
- Tanpa kolom `periode_aktif`; periode terbuka = `end_date IS NULL` (unique index parsial).
- Pengakhiran: `end_date = akhir pay_periods yang memuat effective_date` (fallback akhir bulan), `actual_end = effective_date`; `employment_status`/`change_reason` = `termination_type`; kontrak `is_latest` berstatus `terminated`.
- Tanggal API `YYYY-MM-DD`, uang angka; pesan error/sukses Bahasa Indonesia; field validation memakai kunci nama field.
- Route halaman `/admin/employee/pengelolaan`; klik baris → `/admin/employee/daftar-karyawan/detail/{id}?tab=riwayat`.
- Rekam ui memakai komponen yang sudah ada (`UiTabs`, `UiModal`, `UiDataTable`, `UiActionButton`, `UiConfirmDialog`, `UiBadge`, `UiStatusBadge`, `UiField`, `UiSelect`).

## Review Focus

- Karyawan tanpa periode kerja sama sekali: `movements` harus menolak 422 dan mengarahkan ke penempatan awal (bukan membuat periode baru diam-diam).
- Tanggal berlaku pengangkatan/demosi tidak sama dengan `end_date kontrak terakhir + 1`: non-superadmin ditolak 422.
- Batal pengakhiran pada karyawan yang sudah direkrut ulang (ada periode penerus): ditolak 422, data tidak berubah.
- Dua pengakhiran approved beruntun untuk karyawan yang sama: ditolak oleh validasi/unique parsial.
- Koreksi periode yang dirujuk terminasi/kontrak/pay record: hanya `notes` yang boleh berubah; selainnya 422 dan tidak ada baris berubah.

---

### Task 1: Migrasi `0122` + helper tanggal/validasi

- [x] Tulis `scripts/db/0122_employee_management.sql` (`previous_employment_status`).
- [x] Tambah helper murni di `movements.go`: `contractEndDate`, `resolveTenureStart`, `periodFitsEffective`, `endOfMonth`; tes unit.
- [x] Commit.

### Task 2: `GET /core/employees/management`

- [x] `management.go`: query latest placement per employee, filter work base dalam akses, search, sort whitelist, paginasi, kontrak terakhir (status dihitung), terminasi terakhir untuk karyawan nonaktif.
- [x] Daftarkan route sebelum `/employees/{id}` di `employee.go`.
- [x] Tes unit helper label/status bila ada; `go test ./...`.
- [x] Commit.

### Task 3: Pergerakan + rekrut ulang

- [x] `movements.go`: `POST /employees/{id}/movements`, `POST /employees/{id}/rehire`, `replaceContract`, `assertNoOverlap`, penutupan periode, pewarisan field, tenure, validasi referensi.
- [x] `workhistories.go`: helper baca periode (`latestPeriod`, lock) dan validasi field.
- [x] Tes unit aturan murni + route.
- [x] Commit.

### Task 4: Pengakhiran + pembatalan

- [x] `terminations.go`: GET per karyawan, GET global, POST, PUT, DELETE (batal); `periodEndFor`; previous status; kontrak `terminated`; restore saat batal.
- [x] Daftarkan route di `employee.go`.
- [x] Tes unit + `go test ./...`.
- [x] Commit.

### Task 5: Koreksi & hapus periode

- [x] `workhistories.go`: `PUT`/`DELETE /employees/{id}/work-histories/{hid}`, blocker check, label helper status aktif.
- [x] Daftarkan route.
- [x] Tes unit + `go test ./...`.
- [x] Commit.

### Task 6: Opsi form + frontend halaman & modal

- [x] `formOptions`: tambah `salary_grades` (untuk grade gaji modal rekrut ulang).
- [x] `pengelolaan/index.vue`, route, sidebar, `ModalPengakhiran.vue`, `ModalRekrutUlang.vue`, `ModalPergerakan.vue`, `ModalKoreksiPeriode.vue`.
- [x] Perbarui `detail/[id].vue`: toolbar Pengakhiran/Rekrut Ulang, banner batal pengakhiran, tombol pergerakan + aksi koreksi/hapus di tab Riwayat.
- [x] `npm run build` lulus.
- [x] Commit.

### Task 7: Verifikasi & dokumentasi

- [x] `go test ./...`, `go vet ./...`, `go build ./cmd/hris`, `go run ./cmd/routedump` (cek route item 2 berizin).
- [x] Smoke API/UI bila lingkungan PostgreSQL tersedia; bila tidak, catat jujur di `docs/verifikasi.md`.
- [x] Perbarui `docs/rencana-karyawan.md` §9 Item 2 + §12 status.
- [x] Commit.
