# Rencana Modul Data Master (F3 + F4a)

Dokumen ini dibuat 30 November 2026 untuk memulai modul **Data Master** pada HRIS v2.
Isinya: batas modul, keputusan yang perlu dikunci, skema, kontrak API, halaman,
urutan kerja, dan cara membuktikan hasilnya.

**Status:** selesai diimplementasikan 1 Desember 2026. Dokumen ini tetap menjadi
acuan rencana; hasil F3 ada di [`verifikasi.md`](verifikasi.md) §13 dan perluasan
kalender/konstanta di §14.

**Kalimat pemicu di sesi baru:** "lanjutkan data master".

---

## 0. Ringkasan

- **Cakupan:** work base + titik absen, bagian, jabatan, golongan gaji, katalog
  referensi, serta perluasan **kalender kerja & hari libur**. Data karyawan,
  cuti, BPJS, PPh, THR, dan kebijakan tetap di modulnya masing-masing.
- **Skema:** tabel organisasi dibangun ulang dengan ID lama dipertahankan; tabel
  lama diarsipkan sebagai `legacy_*`. Tiga migrasi: `0110` organisasi, `0111`
  referensi, `0112` izin.
- **Backend:** dua modul baru, `organization` dan `reference`, dengan audit dan
  delete guard.
- **Frontend:** enam halaman di grup menu **Data Master**, ditambah empat
  komponen form/tabel minimum.
- **Verifikasi:** tes unit, `master-smoke.ps1`, `master-ui-smoke.mjs`, dan
  pemeriksaan data lama.
- **Yang perlu dikunci lebih dulu:** rebuild tabel, kedalaman bagian, izin
  `hrmanager` untuk work base, dan cakupan referensi (§11).

**Catatan implementasi (1 Desember 2026):**

- Kode referensi memakai 1–50 karakter karena kode shift lama ada yang satu
  huruf (`P`, `S`, `M`, `L`).
- `positions.salary_grade_id` lama disalin NULL; seluruh data lama memang NULL
  dan tabel golongan baru kosong.
- `manager_employee_id` disiapkan tetapi belum ditampilkan; menunggu modul
  karyawan.
- `hrmanager` tetap V untuk `work_base`/`work_base.point`; hanya superadmin yang
  mengubah.
- Tabel `legacy_*` disimpan sampai F4 stabil.
- Perluasan 1 Desember 2026: kalender kerja/hari libur masuk sebagai F4a
  (`0113`) dan konstanta karyawan ditambah (`0114`).
- UI kalender mengikuti aplikasi lama: daftar kartu per tahun, lalu halaman
  detail berisi kalender bulanan dan daftar hari libur di sampingnya.
- Kalender membedakan tiga status harian: **hari kerja**, **setengah hari**, dan
  **libur/weekend**. Default lama mengikuti aplikasi lama: Minggu libur, Sabtu
  hari kerja; setengah hari ditandai terpisah tanpa jam kerja.

---

## 1. Sasaran

Menyediakan data induk yang menjadi rujukan modul karyawan, jadwal, kehadiran, dan
payroll — dengan CRUD yang dijaga izin V/C/U/D, hierarki yang konsisten, dan data
lama yang tidak hilang.

F3 adalah gerbang sebelum F4. Kalau pola CRUD + izin + UI di sini belum nyaman,
modul karyawan belum boleh dimulai.

Yang harus benar setelah F3:

1. Satu work base bisa punya banyak titik absen.
2. Bagian dan jabatan punya hierarki yang tidak melingkar.
3. Golongan gaji bisa dirujuk jabatan dan riwayat karyawan.
4. Data referensi (status kepegawaian, tipe kontrak, siklus payroll, …) punya
   kode yang stabil dan label yang bisa diubah tanpa mengubah data lama.
5. Semua data lama hasil impor `0010` tetap utuh dan masih bisa dibaca dashboard.
6. Tidak ada endpoint tanpa resource izin.

---

## 2. Batas modul

### 2.1 Termasuk

| Domain | Entitas | Resource izin | Catatan |
|---|---|---|---|
| Organisasi | Work base | `work_base` | Unit pengelolaan di dalam satu cabang (K3) |
| Organisasi | Titik absen work base | `work_base.point` | Koordinat, radius, titik utama |
| Organisasi | Bagian/departemen | `department` | Berhierarki, punya kode dan cost center |
| Organisasi | Jabatan | `position` | Milik satu bagian, bisa punya atasan jabatan |
| Organisasi | Golongan gaji | `salary_grade` | Rentang gaji, belum mengikat nominal karyawan |
| Referensi | Katalog referensi | `reference` (baru) | Pengganti `konstanta` lama |
| Jadwal | Kalender kerja | `schedule.calendar` | Perluasan F4a: tahun, weekend, default |
| Jadwal | Hari libur | `schedule.calendar` | Perluasan F4a: tanggal, jenis, nasional/perusahaan |

### 2.2 Tidak termasuk

| Hal | Dikerjakan di | Alasan |
|---|---|---|
| Data karyawan (NIK, profil, penempatan, kontrak, keluarga, dokumen) | F4 `employee` | Terlalu besar; butuh alur mutasi dan riwayat |
| Kebijakan kerja, cuti, payroll, BPJS, PPh | Modul Setting / modul masing-masing | Sudah diputuskan berversi per domain (`rencana-setting.md` §3) |
| Kalender, shift, pola kerja, roster | `schedule` | Kalender & hari libur sudah dikerjakan sebagai F4a; shift/pola/roster menyusul |
| Jenis cuti (`leave_types`) | Modul cuti | Entitas domain dengan banyak aturan, bukan katalog datar |
| Komponen gaji, THR, BPJS, PPh, aturan lembur | Modul payroll/BPJS/PPh | Konfigurasi domain, bukan data master |
| Karyawan titipan, insentif, reserve | Modul karyawan | Bergantung pada data karyawan |
| Peta interaktif titik absen | Ditunda | Tidak perlu menambah dependensi peta di F3 |

### 2.3 Istilah "Data Master" lama vs baru

Menu **Data Master** di aplikasi lama mencampur tiga hal yang berbeda. Di aplikasi
baru ketiganya dipisah supaya tidak menjadi tempat menumpuk semua hal:

| Menu lama | Tempat baru | Fase |
|---|---|---|
| Departemen, Jabatan, Kalender | Organisasi (departemen/jabatan) dan Schedule (kalender) | F3 / F4 |
| BPJS, PPh, THR, Aturan Jam Kerja & Denda | Modul BPJS, PPh, Payroll, Kehadiran | F6 |
| Pengaturan Cuti, Konstanta | Modul Cuti dan katalog Referensi | F6 / F3 |

Halaman Data Master di aplikasi baru **hanya** berisi organisasi dan katalog
referensi. Konfigurasi tetap tinggal di modul yang memakainya.

---

## 3. Keadaan sekarang (fakta)

Diukur dari database `hris` dan kode di `D:\hrisserver` pada 30 November 2026.

### 3.1 Data

| Tabel | Jumlah | Keadaan |
|---|---:|---|
| `work_bases` | 1 | `BASE-01` / `Utama`, tipe `plant`, primary, aktif |
| `departments` | 10 | Semua `parent_id` NULL, `level=1`, `path="/"` — belum berhierarki |
| `positions` | 38 | Semua `salary_grade_id` NULL, `reports_to_position_id` NULL, non-manajerial |
| `employees` | 241 | 225 aktif, 16 nonaktif |
| `employee_work_histories` | 318 | 235 masih terbuka; semua referensi ke work base/bagian/jabatan valid |
| `employee_contracts` | 624 | Tidak diubah oleh modul ini |
| `konstanta` | 52 | 8 grup referensi |
| `leave_types` | 14 | Tidak diubah oleh modul ini |
| `salary_grades` | — | **Tabel belum ada di `hris`** |
| `work_base_points` | — | **Tabel belum ada di `hris`** |

Fakta penting:

- `0010_import_legacy.sql` hanya menyalin `work_bases`, `departments`, `positions`;
  `salary_grades` dan `work_base_points` tidak ikut, walaupun tabelnya ada di
  `hris_go` (keduanya kosong).
- Tabel organisasi hasil impor **tidak punya foreign key**. Yang ada hanya index
  dengan nama `*_foreign`.
- `departments.manager_id` dan `positions.salary_grade_id` seluruhnya NULL.
- `departments.path` lama berisi `/` untuk semua baris, jadi belum bisa dipakai
  untuk mencari turunan.
- `user_work_bases` sengaja belum punya FK ke `work_bases`; komentar di
  `0050_iam.sql` menyebut FK menunggu desain ulang tabel ini di F3.
- Dashboard membaca `departments` dan `work_bases`; rename/rebuild tabel harus
  tetap mempertahankan kolom yang dipakai query dashboard.

### 3.2 Izin yang sudah ada

Katalog sudah memuat `work_base`, `work_base.point`, `department`, `position`,
`salary_grade` di grup **Organisasi**. Matriks saat ini:

| Role | Organisasi |
|---|---|
| `superadmin` | V/C/U/D semua (wildcard) |
| `hrmanager` | V/C/U/D untuk department, position, salary_grade; **V saja** untuk work_base dan work_base.point |
| `management` | V saja |
| `auditor` | Tidak ada akses core |

Belum ada resource `reference` di katalog.

### 3.3 Kode dan UI

- Belum ada modul `organization` atau `reference` di backend.
- Belum ada halaman Data Master di frontend.
- Sidebar baru berisi Dashboard dan Pengaturan.
- Komponen yang sudah ada: `UiPageHeader`, `UiCard`, `UiDataTable`, `UiModal`,
  `UiActionButton`, `UiButton`, `UiIcon`, `UiBadge`, `UiAlert`, `UiEmptyState`,
  `UiConfirmDialog`, `UiStatCard`, `UiTooltip`, `UiToastHost`.
- Komponen form yang belum ada: `UiField`, `UiSelect`, `UiFormSection`,
  `UiPagination`, `UiStatusBadge`. Halaman IAM/Setting masih memakai markup form
  langsung.

---

## 4. Keputusan yang diusulkan

Nomor yang perlu dikunci pemilik produk ditandai **〔putuskan〕**. Sisanya adalah
keputusan teknis yang diusulkan dan boleh dikoreksi sebelum DM-1.

| # | Keputusan | Usulan | Alasan / akibat |
|---|---|---|---|
| D1 | Cakupan | Organisasi + katalog referensi | Cukup untuk F3 dan F4; konfigurasi domain tetap di modulnya |
| D2 | Tabel lama | **Rebuild**: rename ke `legacy_*`, buat tabel baru, salin data dengan ID yang sama | Skema lama tidak punya FK dan mencampur kolom warisan. ID dipertahankan agar riwayat karyawan tetap valid |
| D3 | Identitas | `id` tetap; `uuid` dipertahankan untuk kompatibilitas | Tidak ada kode yang membaca uuid organisasi, tetapi pola tabel lama memakainya |
| D4 | Cakupan organisasi | Bagian/jabatan/golongan gaji berlaku **satu cabang**; work base hanya untuk titik absen dan scope data | Menambah `work_base_id` ke bagian/jabatan akan menggandakan struktur tanpa kebutuhan nyata |
| D5 | Kode | Kode **tidak dapat diubah** setelah dibuat | Kode dipakai integrasi absensi/payroll dan laporan; typo diperbaiki dengan menonaktifkan lalu membuat baris baru |
| D6 | Hapus | Soft delete (`deleted_at`) + nonaktif; hapus ditolak bila masih dipakai | Riwayat karyawan tidak boleh kehilangan rujukan |
| D7 | Hierarki | Bagian berhierarki; jabatan menunjuk satu bagian; atasan jabatan boleh lintas bagian | Mengikuti praktik organisasi; yang dilarang hanya siklus |
| D8 | Kedalaman bagian | Maksimum **5 level** 〔putuskan〕 | Cukup untuk struktur cabang; mencegah pohon tak terkendali |
| D9 | Golongan gaji | Satu baris per golongan, tanpa versi/effective date di F3 | Nominal karyawan ada di riwayat gaji, bukan di golongan. Versi bisa ditambahkan bila payroll membutuhkannya |
| D10 | Referensi | Tabel `reference_groups` + `reference_items`, menggantikan `konstanta` | Group eksplisit, kode unik per grup, label bisa diubah, tidak ada `grup` string bebas |
| D11 | Manager bagian | Ditunda sampai modul karyawan ada | `manager_employee_id` disiapkan nullable, tetapi tidak ditampilkan di form F3 |
| D12 | Audit | Setiap create/update/delete menulis `audit_logs` dalam transaksi yang sama | Master data memengaruhi banyak modul; perubahan harus bisa ditelusuri |
| D13 | Izin work base | Pertahankan matriks sekarang: `hrmanager` hanya V untuk `work_base` dan `work_base.point` | Work base dan titik absen adalah keputusan tingkat cabang; jangan longgarkan tanpa keputusan produk |

> **D2 adalah keputusan paling berisiko.** Sebelum migrasi dijalankan: backup
> database, pastikan tidak ada proses lain yang menulis, dan hitung ulang jumlah
> baris sebelum/sesudah.

---

## 5. Skema target

Semua tabel operasional baru memakai `ENGINE=InnoDB`, `utf8mb4_unicode_ci`, kolom
audit `created_by`, `updated_by`, `created_at`, `updated_at`, `deleted_at`, dan
`is_active` bila punya status operasional. `reference_groups` hanya memuat
`created_at`/`updated_at` karena isinya seed sistem, bukan data yang dibuat user.

### 5.1 `work_bases`

| Kolom | Tipe | Aturan |
|---|---|---|
| `id` | BIGINT UNSIGNED | PK, auto increment; ID lama dipertahankan |
| `uuid` | CHAR(36) | Unik, dibuat server |
| `branch_id` | BIGINT UNSIGNED | NOT NULL, FK ke `branch.id` |
| `code` | VARCHAR(20) | Unik per cabang, immutable |
| `name` | VARCHAR(255) | Wajib |
| `type` | ENUM(`plant`,`office`,`warehouse`,`client`,`other`) | Default `plant` |
| `address` | TEXT | Opsional |
| `timezone` | VARCHAR(50) | Wajib; default zona waktu cabang |
| `is_primary` | TINYINT(1) | Maksimal satu per cabang |
| `is_active` | TINYINT(1) | Default 1 |
| `sort_order` | INT | Default 0 |
| audit | — | Lihat aturan umum |

Aturan:

- `(branch_id, code)` unik.
- Menjadikan satu work base primary harus menurunkan `is_primary` baris lain
  dalam transaksi yang sama.
- Tidak boleh menonaktifkan/menghapus work base aktif terakhir.
- Work base yang masih dipakai `employee_work_histories` atau `user_work_bases`
  tidak boleh dihapus; nonaktifkan.
- `user_work_bases.work_base_id` diberi FK ke tabel baru (utang `0050` dibayar).

### 5.2 `work_base_points`

| Kolom | Tipe | Aturan |
|---|---|---|
| `id` | BIGINT UNSIGNED | PK |
| `uuid` | CHAR(36) | Unik |
| `work_base_id` | BIGINT UNSIGNED | NOT NULL, FK ke `work_bases.id` |
| `name` | VARCHAR(255) | Wajib, mis. "Gerbang Utama" |
| `latitude` | DECIMAL(10,7) | -90…90; boleh NULL bila belum diisi |
| `longitude` | DECIMAL(10,7) | -180…180; boleh NULL |
| `radius_meters` | INT UNSIGNED | 10…5000, default 100 |
| `is_primary` | TINYINT(1) | Maksimal satu per work base |
| `is_active` | TINYINT(1) | Default 1 |
| audit | — | — |

Aturan:

- `latitude` dan `longitude` harus diisi bersamaan atau sama-sama kosong.
- `(work_base_id, name)` unik.
- Menghapus titik primary mempromosikan titik aktif lain bila ada.

### 5.3 `departments`

| Kolom | Tipe | Aturan |
|---|---|---|
| `id` | BIGINT UNSIGNED | PK; ID lama dipertahankan |
| `uuid` | CHAR(36) | Unik |
| `parent_id` | BIGINT UNSIGNED | NULL = akar; FK self |
| `code` | VARCHAR(50) | Unik, immutable |
| `name` | VARCHAR(200) | Wajib |
| `description` | TEXT | Opsional |
| `manager_employee_id` | BIGINT UNSIGNED | NULL; belum dipakai di F3 |
| `cost_center` | VARCHAR(50) | Opsional |
| `level` | INT | 1 untuk akar; dihitung server |
| `path` | VARCHAR(500) | Materialized path, mis. `/1/4/9/` |
| `sort_order` | INT | Default 0 |
| `is_active` | TINYINT(1) | Default 1 |
| audit | — | — |

Aturan:

- `parent_id` tidak boleh diri sendiri atau turunannya.
- `level` = level induk + 1; `path` = `path(induk) + id + "/"`.
- Pindah induk memperbarui `path` dan `level` seluruh turunan dalam satu transaksi.
- Kedalaman maksimum 5 level (D8).
- Hapus hanya boleh bila tidak punya anak, tidak dipakai `positions`, dan tidak
  dipakai `employee_work_histories`.
- Pindah bagian diperbolehkan walau ada riwayat karyawan; riwayat tetap menunjuk
  `department_id` yang sama, dan perubahan dicatat di audit.

### 5.4 `positions`

| Kolom | Tipe | Aturan |
|---|---|---|
| `id` | BIGINT UNSIGNED | PK; ID lama dipertahankan |
| `uuid` | CHAR(36) | Unik |
| `department_id` | BIGINT UNSIGNED | NOT NULL, FK; **tidak boleh diubah** setelah dibuat |
| `code` | VARCHAR(50) | Unik, immutable |
| `name` | VARCHAR(200) | Wajib |
| `description` | TEXT | Opsional |
| `job_grade` | VARCHAR(20) | Opsional, teks bebas |
| `salary_grade_id` | BIGINT UNSIGNED | NULL, FK ke `salary_grades.id` |
| `reports_to_position_id` | BIGINT UNSIGNED | NULL, FK self |
| `is_managerial` | TINYINT(1) | Default 0 |
| `max_incumbents` | INT | Default 1, 1…999 |
| `requirements` | TEXT | Opsional |
| `sort_order` | INT | Default 0 |
| `is_active` | TINYINT(1) | Default 1 |
| audit | — | — |

Aturan:

- `department_id` immutable supaya riwayat karyawan tidak berubah arti. Kalau
  jabatan pindah bagian, buat jabatan baru dan nonaktifkan yang lama.
- `reports_to_position_id` tidak boleh diri sendiri atau membentuk siklus.
- Atasan boleh berada di bagian lain.
- `max_incumbents` disimpan untuk kebutuhan rekrutmen; belum ditegakkan sampai
  modul karyawan ada.
- Hapus hanya boleh bila tidak dipakai `employee_work_histories` dan tidak
  menjadi atasan jabatan lain.

### 5.5 `salary_grades`

| Kolom | Tipe | Aturan |
|---|---|---|
| `id` | BIGINT UNSIGNED | PK |
| `uuid` | CHAR(36) | Unik |
| `code` | VARCHAR(50) | Unik, immutable |
| `name` | VARCHAR(200) | Wajib |
| `min_salary` | DECIMAL(15,2) | ≥ 0 |
| `max_salary` | DECIMAL(15,2) | ≥ `min_salary` |
| `description` | TEXT | Opsional |
| `is_active` | TINYINT(1) | Default 1 |
| `sort_order` | INT | Default 0 |
| audit | — | — |

Aturan:

- `min_salary <= max_salary`.
- Hapus ditolak bila dipakai `positions` atau `employee_work_histories`.
- Tidak ada version/effective date di F3 (D9). Perubahan rentang dicatat audit;
  nominal historis tetap ada di riwayat gaji karyawan.

### 5.6 `reference_groups` dan `reference_items`

`reference_groups`:

| Kolom | Tipe | Aturan |
|---|---|---|
| `code` | VARCHAR(50) | PK, snake_case |
| `name` | VARCHAR(100) | Wajib |
| `description` | TEXT | Opsional |
| `is_system` | TINYINT(1) | Grup sistem tidak bisa dihapus |
| `sort_order` | INT | Default 0 |
| `created_at` / `updated_at` | TIMESTAMP | Diisi seed/migrasi |

`reference_items`:

| Kolom | Tipe | Aturan |
|---|---|---|
| `id` | BIGINT UNSIGNED | PK |
| `group_code` | VARCHAR(50) | FK ke `reference_groups.code` |
| `code` | VARCHAR(50) | Unik per grup; immutable |
| `label` | VARCHAR(150) | Wajib |
| `description` | TEXT | Opsional |
| `color` | VARCHAR(20) | Token: `primary`,`success`,`warning`,`danger`,`info`,`neutral` |
| `sort_order` | INT | Default 0 |
| `is_active` | TINYINT(1) | Default 1 |
| audit | — | — |

Aturan:

- `(group_code, code)` unik.
- Kode tidak boleh berubah; label boleh.
- `reference_items.code` adalah **nilai yang disimpan** di tabel karyawan
  (`employment_status`, `contract_type`, `payroll_cycle`, `change_reason`, …).
  Jadi jangan mengganti kode yang sudah dipakai; nonaktifkan dan buat kode baru.
- Hapus item ditolak bila kodenya masih dipakai riwayat karyawan/kontrak; gunakan
  nonaktif.
- Grup sistem tidak bisa ditambah/dihapus lewat API; hanya item yang dikelola.

Grup awal yang dimigrasikan dari `konstanta`:

| Grup | Jumlah | Isi |
|---|---:|---|
| `change_reason` | 12 | initial, transfer, promotion, … |
| `contract_status` | 5 | draft, active, expiring_soon, expired, terminated |
| `contract_type` | 5 | pkwt, pkwtt, harian_lepas, freelance, alih_daya |
| `employment_status` | 4 | permanent, contract, utusan, magang |
| `payroll_cycle` | 3 | monthly, weekly, daily |
| `salary_change_type` | 4 | initial, adjustment, increase, decrease |
| `shift_external_code` | 13 | P, P1, P2, S, S2, S4, ML, ML1…ML4, M, L |
| `termination_type` | 6 | resign, retirement, fired, contract_end, death, other |

### 5.7 Migrasi dan data lama

File migrasi:

| File | Isi |
|---|---|
| `0110_master_organization.sql` | Rename tabel lama, buat tabel baru, salin data, backfill, FK, bootstrap |
| `0111_master_reference.sql` | Buat `reference_groups`/`reference_items`, salin `konstanta`, seed baseline |
| `0112_master_permissions.sql` | Tambah resource `reference` + grant role |

Urutan `0110`:

1. Cek keberadaan tabel lama lewat `information_schema`; rename hanya bila ada
   dan `legacy_*` belum ada (pakai pola `PREPARE` seperti `0050`).
2. Buat tabel baru `work_bases`, `work_base_points`, `departments`, `positions`,
   `salary_grades`.
3. Salin data lama dengan **ID yang sama**:
   - `work_bases`: `branch_id` diisi dari baris tunggal `branch`; `is_primary`
     dipertahankan.
   - `departments`: `parent_id` disalin; `level`/`path` dihitung ulang.
   - `positions`: `department_id`, `code`, `name`, dan kolom lain disalin.
   - `salary_grades` dan `work_base_points`: kosong; tidak ada data lama di `hris`.
4. Backfill `departments.path` menjadi `/id/` untuk akar dan
   `/induk/.../id/` untuk anak; `level` 1 untuk akar.
5. Bila tidak ada work base sama sekali (instalasi baru tanpa `hris_go`), buat
   `BASE-01` / `Utama` / `plant` / primary dari identitas `branch`.
6. Validasi tidak ada baris yatim, lalu tambah FK: `work_bases.branch_id`,
   `work_base_points.work_base_id`, `departments.parent_id`,
   `positions.department_id`, `positions.salary_grade_id`,
   `positions.reports_to_position_id`, `user_work_bases.work_base_id`.
7. Biarkan `legacy_*` tetap ada sampai F4 stabil; drop dilakukan migrasi
   terpisah setelah sign-off.

`0111`:

- Buat grup + item dari `konstanta`; `grup` → `group_code`, `kode` → `code`,
  `label` → `label`, `urutan` → `sort_order`, `warna` → `color`.
- Bila `konstanta` tidak ada (instalasi baru), seed baseline 8 grup/52 item yang
  sama. Ini penting karena modul karyawan akan memakai kode tersebut.
- `parent_kode` tidak dibawa; belum ada grup yang membutuhkannya.

`0112`:

- Tambah baris katalog:
  `('reference','core','Organisasi','Data Referensi','full',NULL,16)`.
- Grant: `hrmanager` V/C/U/D; `management` V; `superadmin` tetap wildcard.
- Jangan mengubah grant `work_base`/`work_base.point` yang sudah ada.

### 5.8 Aturan audit

Helper baru `api/internal/audit`:

```go
type Entry struct {
    UserID    int64
    Action    string // create | update | delete
    Module    string // Organization | Reference
    ModelType string // work_base, department, …
    ModelID   int64
    OldValues any
    NewValues any
    IP        string
    UserAgent string
}
```

- Dipanggil di dalam transaksi yang sama dengan perubahan data.
- `audit_logs.context = 'main'`.
- `old_values`/`new_values` berupa JSON objek; nilai sensitif tidak ada di modul ini.
- Bila penulisan audit gagal, transaksi dibatalkan.

---

## 6. Kontrak API

Semua endpoint di bawah `/api/v1/core`, memakai sesi + engine core + resource
izin. Bentuk respons tetap `httpx.Data` / `httpx.Page` / `httpx.FieldError`.

### 6.1 Work base

| Metode | Path | Bit | Keterangan |
|---|---|---|---|
| GET | `/organization/work-bases` | `work_base` V | Daftar; `search`, `status`, `page`, `per_page` |
| POST | `/organization/work-bases` | `work_base` C | Buat |
| GET | `/organization/work-bases/{id}` | `work_base` V | Detail + jumlah titik |
| PUT | `/organization/work-bases/{id}` | `work_base` U | Ubah; `code` ditolak bila berubah |
| DELETE | `/organization/work-bases/{id}` | `work_base` D | Soft delete; 409 bila dipakai |
| GET | `/organization/work-bases/{id}/points` | `work_base.point` V | Titik absen |
| POST | `/organization/work-bases/{id}/points` | `work_base.point` C | Tambah titik |
| PUT | `/organization/work-bases/{id}/points/{pointId}` | `work_base.point` U | Ubah titik |
| DELETE | `/organization/work-bases/{id}/points/{pointId}` | `work_base.point` D | Hapus titik |

Body work base:

```jsonc
{
  "code": "BASE-02",
  "name": "Gudang Timur",
  "type": "warehouse",
  "address": "…",
  "timezone": "Asia/Jakarta",
  "is_primary": false,
  "is_active": true,
  "sort_order": 20
}
```

`branch_id` tidak diterima dari klien; server mengambil dari baris `branch`.

### 6.2 Bagian

| Metode | Path | Bit | Keterangan |
|---|---|---|---|
| GET | `/organization/departments` | `department` V | Semua baris (maks. 500), urut `path`; `search`, `status` |
| POST | `/organization/departments` | `department` C | Buat |
| GET | `/organization/departments/{id}` | `department` V | Detail + jumlah turunan/jabatan/karyawan |
| PUT | `/organization/departments/{id}` | `department` U | Ubah; pindah induk lewat `parent_id` |
| DELETE | `/organization/departments/{id}` | `department` D | 409 bila punya anak/jabatan/riwayat |

Body:

```jsonc
{
  "parent_id": null,
  "code": "PRD",
  "name": "Printing Production",
  "description": "…",
  "cost_center": "CC-PRD",
  "sort_order": 10,
  "is_active": true
}
```

Respons daftar memuat `level`, `path`, `parent_name`, `position_count`,
`employee_count` agar UI bisa menampilkan pohon dan alasan tidak bisa dihapus.

### 6.3 Jabatan

| Metode | Path | Bit | Keterangan |
|---|---|---|---|
| GET | `/organization/positions` | `position` V | `department_id`, `search`, `status`, paginasi |
| POST | `/organization/positions` | `position` C | Buat |
| GET | `/organization/positions/{id}` | `position` V | Detail |
| PUT | `/organization/positions/{id}` | `position` U | Ubah; `department_id` dan `code` tidak boleh berubah |
| DELETE | `/organization/positions/{id}` | `position` D | 409 bila dipakai riwayat |

Body:

```jsonc
{
  "department_id": 1,
  "code": "POS-MANAGER-PRD",
  "name": "Manager Produksi",
  "description": "…",
  "job_grade": "M1",
  "salary_grade_id": 2,
  "reports_to_position_id": null,
  "is_managerial": true,
  "max_incumbents": 1,
  "requirements": "…",
  "is_active": true,
  "sort_order": 10
}
```

### 6.4 Golongan gaji

| Metode | Path | Bit | Keterangan |
|---|---|---|---|
| GET | `/organization/salary-grades` | `salary_grade` V | Daftar; `search`, `status`, paginasi |
| POST | `/organization/salary-grades` | `salary_grade` C | Buat |
| GET | `/organization/salary-grades/{id}` | `salary_grade` V | Detail |
| PUT | `/organization/salary-grades/{id}` | `salary_grade` U | Ubah |
| DELETE | `/organization/salary-grades/{id}` | `salary_grade` D | 409 bila dipakai |

Body:

```jsonc
{
  "code": "G1",
  "name": "Golongan 1",
  "min_salary": 3000000,
  "max_salary": 4500000,
  "description": "…",
  "is_active": true,
  "sort_order": 10
}
```

### 6.5 Referensi

| Metode | Path | Bit | Keterangan |
|---|---|---|---|
| GET | `/reference-groups` | `reference` V | Daftar grup + jumlah item |
| GET | `/references` | `reference` V | `group` wajib; `search`, `status` |
| POST | `/references` | `reference` C | Tambah item |
| PUT | `/references/{id}` | `reference` U | Ubah label/warna/urutan/status |
| DELETE | `/references/{id}` | `reference` D | 409 bila kode masih dipakai |

Body item:

```jsonc
{
  "group_code": "employment_status",
  "code": "contract",
  "label": "Kontrak",
  "description": null,
  "color": "warning",
  "sort_order": 20,
  "is_active": true
}
```

### 6.6 Aturan umum API

- `page` default 1; `per_page` default 20, maksimum 100.
- `status` hanya `active` / `inactive`; tanpa nilai = semua yang belum dihapus.
- `search` maksimum 100 karakter, mencari `code` dan `name`/`label`; karakter
  `%` dan `_` di-escape agar tidak menjadi wildcard.
- Format kode:
  - `work_base`: 2–20 karakter, `^[A-Z0-9][A-Z0-9-]{1,19}$`.
  - `department`, `position`, `salary_grade`: 2–50 karakter,
    `^[A-Z0-9][A-Z0-9_-]{1,49}$`.
  - `reference_items`: 1–50 karakter, `^[A-Za-z0-9][A-Za-z0-9_]{0,49}$`
    (kode shift lama memakai satu huruf, mis. `P`).
  - `reference_groups`: 2–50 karakter, `^[a-z][a-z0-9_]{1,49}$`.
- Field asing di body ditolak 422 (`fields.body`).
- `PUT` hanya mengubah field yang dikirim; field yang tidak dikirim tidak berubah.
- `code` pada `PUT` harus sama dengan nilai lama; kalau berbeda → 422
  `fields.code = "Kode tidak dapat diubah."`.
- Error konflik memakai 409 dengan kode:
  - `duplicate_code` — kode sudah dipakai.
  - `in_use` — masih dipakai tabel lain.
  - `last_active` — tidak boleh menonaktifkan work base aktif terakhir.
  - `immutable_field` — department_id jabatan atau code berubah.
- Pelanggaran validasi hierarki memakai 422: `cycle` (induk/atasan melingkar),
  `depth_limit` (lebih dari 5 level), `invalid_parent` (induk tidak ada/nonaktif).
- Semua pesan error berbahasa Indonesia; identifier JSON berbahasa Inggris.

---

## 7. Frontend

### 7.1 Route dan menu

Grup sidebar **Data Master**:

| Menu | Path | Name | Resource |
|---|---|---|---|
| Work Base | `/admin/organization/work-base` | `core.organization.work-base` | `work_base` |
| Titik Absen | `/admin/organization/titik-absen` | `core.organization.titik-absen` | `work_base.point` |
| Bagian | `/admin/organization/bagian` | `core.organization.bagian` | `department` |
| Jabatan | `/admin/organization/jabatan` | `core.organization.jabatan` | `position` |
| Golongan Gaji | `/admin/organization/golongan-gaji` | `core.organization.golongan-gaji` | `salary_grade` |
| Referensi | `/admin/master/referensi` | `core.master.referensi` | `reference` |

Semua route ditulis eksplisit di `router/core.routes.js` dengan `meta.title` dan
`meta.resource`; sidebar memfilter dengan `auth.can(resource, 'view', 'core')`.

### 7.2 Halaman

| Halaman | Isi | Aksi |
|---|---|---|
| Work Base | Tabel kode, nama, tipe, zona waktu, primary, status; form modal | Tambah, ubah, jadikan primary, nonaktifkan/hapus |
| Titik Absen | Filter work base; tabel nama, koordinat, radius, primary, status | Tambah, ubah, jadikan primary, hapus |
| Bagian | Tabel berindentasi sesuai `level`; kolom kode, nama, induk, jumlah jabatan/karyawan, status | Tambah, ubah, pindah induk, hapus |
| Jabatan | Filter bagian; tabel kode, nama, bagian, golongan, manajerial, status | Tambah, ubah, hapus |
| Golongan Gaji | Tabel kode, nama, rentang, status | Tambah, ubah, hapus |
| Referensi | Pilih grup; tabel kode, label, urutan, warna, status | Tambah, ubah, nonaktifkan/hapus |

Perilaku UI:

- Tombol Tambah/Edit/Hapus memakai `UiActionButton` atau `v-can`; tanpa bit,
  tombol disabled dengan tooltip alasan.
- Form memakai `UiModal` + `UiField` + `UiSelect`; error 422 dipetakan ke field.
- Hapus selalu lewat `UiConfirmDialog`; bila 409, tampilkan pesan dan tawarkan
  "Nonaktifkan" sebagai jalan keluar.
- Tabel memakai `UiDataTable`; keadaan kosong memakai `UiEmptyState`; error
  memakai `UiAlert` + tombol coba lagi.
- Work base yang bukan primary diberi aksi "Jadikan utama"; primary diberi badge.
- Bagian ditampilkan dengan indentasi `level * 20px` dan kode di kolom pertama.
  Belum perlu komponen pohon interaktif di F3.
- Titik absen tidak memakai peta; cukup input lintang/bujur dan radius. Peta
  interaktif ditunda.

### 7.3 Komponen minimum yang ditambahkan

Jangan membangun seluruh katalog `komponen-ui.md` sekaligus. Cukup:

| Komponen | Alasan |
|---|---|
| `UiField.vue` | Label, wajib, hint, error — dipakai 6 form |
| `UiSelect.vue` | Select dengan placeholder dan keadaan disabled; memperbaiki `.ui-control` yang `display:flex` |
| `UiPagination.vue` | Daftar jabatan/golongan gaji butuh halaman |
| `UiStatusBadge.vue` | Badge aktif/nonaktif/primary yang konsisten |

Sisanya memakai komponen yang sudah ada. Kalau pola form ternyata hanya dipakai
satu halaman, komponen boleh tetap lokal di folder halaman.

---

## 8. Urutan kerja

| Tahap | Isi | Keluaran | Perkiraan |
|---|---|---|---|
| DM-0 | Kunci keputusan §11, backup DB, siapkan rollback | Checklist keputusan disetujui | 0,5 hari |
| DM-1 | Migrasi `0110`–`0112`, backfill, FK, audit helper | Migrasi lulus di salinan DB; data lama utuh | 1,5 hari |
| DM-2 | Modul `organization` (work base, point, department, position, salary grade) | CRUD + validasi + audit + tes unit | 3 hari |
| DM-3 | Modul `reference` | CRUD item + seed 52 item + tes | 1 hari |
| DM-4 | UI 6 halaman + menu + komponen minimum | Halaman berfungsi dengan izin | 3,5 hari |
| DM-5 | Verifikasi, dokumentasi, screenshot | Smoke API/UI lulus; docs diperbarui | 1,5 hari |

Total kasar: **11 hari kerja**. Angka ini bukan komitmen; dipakai untuk urutan
dan pemecahan pekerjaan.

### DM-0 — Keputusan

- [x] Konfirmasi cakupan (organisasi + referensi).
- [x] Konfirmasi D2 (rebuild vs alter).
- [x] Konfirmasi D8 (maksimum 5 level).
- [x] Konfirmasi izin `work_base` dan `work_base.point` untuk `hrmanager`
      (tetap V atau beri C/U/D).
- [x] Backup database dan catat jumlah baris sebelum migrasi.

### DM-1 — Skema dan migrasi

- [x] Tulis `0110_master_organization.sql` dengan rename kondisional.
- [x] Tulis `0111_master_reference.sql` + seed baseline.
- [x] Tulis `0112_master_permissions.sql`.
- [x] Jalankan di database salinan; bandingkan jumlah baris.
- [x] Uji instalasi baru tanpa `hris_go` (bootstrap work base + referensi).
- [x] Tulis `scripts/db/rollback/0110_master_organization_down.sql` (manual,
      tidak dijalankan otomatis).

### DM-2 — Backend organisasi

File:

```text
api/internal/modules/core/organization/
├── organization.go      # Mount + handler + decode + fail
├── workbases.go         # CRUD work base
├── points.go            # CRUD titik absen
├── departments.go       # CRUD + pindah + path/level
├── positions.go         # CRUD + siklus atasan
├── salarygrades.go      # CRUD
├── validate.go          # validasi murni (bisa diuji tanpa DB)
└── organization_test.go
```

- [x] `Mount` mendaftarkan semua route dengan `auth.RequirePermission`.
- [x] Daftarkan `organization.Mount` dan `reference.Mount` di `router.go`.
- [x] Validasi kode, tipe, zona waktu, koordinat, radius, rentang gaji.
- [x] Transaksi untuk primary, pindah bagian, dan delete guard.
- [x] Audit create/update/delete.
- [x] Tes unit untuk regex kode, siklus, path, rentang gaji.

### DM-3 — Backend referensi

File:

```text
api/internal/modules/core/reference/
├── reference.go
├── validate.go
└── reference_test.go
```

- [x] Daftar grup + item.
- [x] CRUD item; grup read-only.
- [x] Cek pemakaian kode sebelum hapus.
- [x] Tes validasi kode/grup/warna.

### DM-4 — Frontend

File:

```text
web/src/pages/admin/organization/work-base/index.vue
web/src/pages/admin/organization/titik-absen/index.vue
web/src/pages/admin/organization/bagian/index.vue
web/src/pages/admin/organization/jabatan/index.vue
web/src/pages/admin/organization/golongan-gaji/index.vue
web/src/pages/admin/master/referensi/index.vue
web/src/components/UiField.vue
web/src/components/UiSelect.vue
web/src/components/UiPagination.vue
web/src/components/UiStatusBadge.vue
```

- [x] Route eksplisit + meta resource.
- [x] Menu grup Data Master di `Sidebar.vue`.
- [x] Daftarkan komponen baru di `components/index.js`.
- [x] Form modal per halaman; validasi server dipetakan ke field.
- [x] Tombol mengikuti izin; `management` hanya melihat.
- [x] Empty/error/loading state.
- [x] Build `npm run build` lulus.

### DM-5 — Verifikasi dan dokumentasi

- [x] `go build ./...`, `go vet ./...`, `go test ./...`.
- [x] `go run ./cmd/routedump` memastikan semua route terpasang.
- [x] `npm run build`.
- [x] `scripts/verify/master-smoke.ps1`.
- [x] `scripts/verify/master-ui-smoke.mjs`.
- [x] Regresi `iam-smoke.ps1`, `setting-smoke.ps1`, `ui-smoke.mjs`.
- [x] Update `docs/api.md`, `README.md`, `docs/verifikasi.md`, dan status F3 di
      `docs/arsitektur.md`.
- [x] Screenshot ke `docs/screenshots/`.

---

## 9. Verifikasi

### 9.1 Tes Go

| Tes | Yang dibuktikan |
|---|---|
| `TestCodePattern` | Kode work base/bagian/jabatan/golongan/referensi |
| `TestDepartmentPath` | Path/level akar dan anak |
| `TestDepartmentCycle` | Induk sendiri/turunan ditolak |
| `TestDepartmentDepth` | Level 6 ditolak |
| `TestPositionCycle` | Atasan melingkar ditolak |
| `TestSalaryRange` | `min > max` ditolak |
| `TestCoordinatePair` | Lintang/bujur harus berpasangan |
| `TestReferenceColor` | Warna hanya token yang dikenal |
| `TestPagination` | Meta halaman konsisten |

### 9.2 Smoke API (`master-smoke.ps1`)

Memakai cookie sesi bertanda tangan seperti `iam-smoke.ps1`; membaca `APP_PORT`
dari `api/.env`.

Kasus wajib:

1. Superadmin: CRUD work base, titik, bagian, jabatan, golongan, referensi.
2. Bagian: buat anak, pindah, path/level benar; siklus ditolak 422.
3. Jabatan: atasan lintas bagian diterima; siklus ditolak; ganti
   `department_id` ditolak.
4. Duplikat kode → 409 `duplicate_code`.
5. Hapus bagian yang punya jabatan → 409 `in_use`.
6. Hapus work base yang dipakai `employee_work_histories` → 409.
7. Nonaktifkan work base aktif terakhir → 409 `last_active`.
8. `management`: GET 200, POST/PUT/DELETE 403.
9. `auditor`: seluruh endpoint core 403.
10. Jumlah data lama sebelum/sesudah: 1 work base, 10 bagian, 38 jabatan,
    52 referensi.
11. Tidak ada riwayat karyawan yang kehilangan rujukan.

### 9.3 Smoke UI (`master-ui-smoke.mjs`)

Login nyata di browser, port debug 9222, `web/dist` terbaru:

1. Buka keenam halaman; tidak ada console error dan tidak ada request gagal.
2. Buat satu work base sementara + titik; jadikan primary; hapus.
3. Buat bagian anak; pindah ke induk lain; hapus.
4. Buat jabatan; coba hapus setelah dipakai (bila ada data uji).
5. Buka halaman referensi; ubah label satu item; kembalikan.
6. Login akun `management`; tombol tambah/edit/hapus disabled.
7. Screenshot tiap halaman ke `docs/screenshots/`.

### 9.4 Pemeriksaan data setelah migrasi

```sql
-- tidak boleh ada anak yatim
SELECT COUNT(*) FROM employee_work_histories h
LEFT JOIN work_bases w ON w.id = h.work_base_id
WHERE h.work_base_id IS NOT NULL AND w.id IS NULL;

SELECT COUNT(*) FROM employee_work_histories h
LEFT JOIN departments d ON d.id = h.department_id
WHERE h.department_id IS NOT NULL AND d.id IS NULL;

SELECT COUNT(*) FROM employee_work_histories h
LEFT JOIN positions p ON p.id = h.position_id
WHERE h.position_id IS NOT NULL AND p.id IS NULL;

-- path/level konsisten
SELECT COUNT(*) FROM departments
WHERE level < 1 OR path NOT LIKE CONCAT('%/', id, '/%');

-- kode ganda
SELECT code, COUNT(*) FROM departments GROUP BY code HAVING COUNT(*) > 1;
SELECT code, COUNT(*) FROM positions GROUP BY code HAVING COUNT(*) > 1;
```

---

## 10. Risiko dan mitigasi

| Risiko | Dampak | Mitigasi |
|---|---|---|
| Rebuild tabel memutus query dashboard | Dashboard/App 500 | Backup; pertahankan kolom yang dipakai; smoke dashboard setelah migrasi |
| ID lama tidak dipertahankan | Riwayat karyawan menunjuk baris salah | Salin eksplisit dengan `id`; uji orphan = 0 |
| Migrasi dijalankan di DB tanpa `hris_go` | Gagal karena tabel lama tidak ada | Semua rename/select kondisional; bootstrap work base dan referensi |
| Kode master diubah | Integrasi absensi/payroll rusak | Kode immutable; 422 bila berubah |
| Hapus master yang dipakai | Riwayat kehilangan label | Delete guard 409 + soft delete |
| Work base aktif terakhir dinonaktifkan | Pengguna kehilangan scope data | Tolak 409 `last_active` |
| `hrmanager` tidak bisa mengelola work base | Operasional macet | Konfirmasi D13; kalau perlu, grant C/U/D di migrasi terpisah |
| Cakupan melebar ke karyawan/BPJS/PPh | F3 tidak selesai | Batas §2.2; tolak perubahan di luar itu |
| UI form disalin 6 kali | Perbaikan lambat | Komponen minimum §7.3 |
| `select` di `.ui-control` tidak tampil | Form rusak | `UiSelect` memakai `display:block`; uji UI |
| Audit gagal tetapi data tersimpan | Jejak hilang | Audit dalam transaksi yang sama |

---

## 11. Yang perlu diputuskan sebelum DM-1

1. **Cakupan** — Apakah Data Master = organisasi + katalog referensi (usulan),
   organisasi saja, atau ikut jenis cuti?
2. **Tabel lama** — Rebuild via `legacy_*` (usulan) atau `ALTER TABLE` di tempat?
3. **Kedalaman bagian** — Maksimum 5 level (usulan) atau tanpa batas?
4. **Izin work base** — `hrmanager` tetap V saja untuk `work_base` dan
   `work_base.point` (usulan, sesuai matriks sekarang) atau diberi C/U/D?
5. **Golongan gaji** — Sederhana tanpa versi (usulan) atau berversi dengan
   `effective_from`/`effective_to`?
6. **Grup referensi** — Cukup 8 grup dari `konstanta` (usulan) atau tambah
   `gender`, `religion`, `marital_status`, `education_level` sekarang?
7. **Arsip `legacy_*`** — Simpan sampai F4 stabil (usulan) atau hapus setelah
   migrasi diverifikasi?

---

## 12. Definition of Done

F3 Data Master dianggap selesai bila:

- [x] Migrasi `0110`–`0112` terpasang dan idempoten pada DB kosong maupun DB
      hasil impor.
- [x] 1 work base, 10 bagian, 38 jabatan, 52 referensi tetap ada dengan ID yang
      sama; tidak ada riwayat karyawan yang yatim.
- [x] Semua endpoint punya resource + bit; `management` hanya V; `auditor` 403.
- [x] CRUD work base, titik, bagian, jabatan, golongan, referensi berjalan.
- [x] Hierarki bagian dan atasan jabatan menolak siklus.
- [x] Delete guard mengembalikan 409 yang bisa dijelaskan UI.
- [x] Halaman Data Master tampil, tombol mengikuti izin, tanpa console error.
- [x] `go test ./...`, `go vet ./...`, `npm run build` lulus.
- [x] `master-smoke.ps1` dan `master-ui-smoke.mjs` lulus.
- [x] `docs/api.md`, `README.md`, `docs/verifikasi.md`, dan status F3 diperbarui.

