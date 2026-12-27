# Rencana Modul Karyawan (Menu Karyawan)

Dokumen ini dibuat 1 Desember 2026 untuk memulai **modul karyawan** pada HRIS v2.
Isinya: batas modul, peta menu lama → baru, fakta data, keputusan yang perlu
dikunci, skema & migrasi, kontrak API, halaman, urutan kerja **tujuh item**, dan
cara membuktikan hasilnya.

**Status:** rencana, belum ada kode modul karyawan. F0–F4a (fondasi, IAM,
Setting, Data Master, Kalender) sudah selesai; lihat [`verifikasi.md`](verifikasi.md).

**Cara kerja yang disepakati:**

1. Dokumen ini adalah **plan keseluruhan**. Ia tidak dikerjakan sekaligus.
2. Tujuh item dikerjakan **satu per satu, berurutan** (§9).
3. Sebelum item ke-N dikerjakan, bagian item itu di dokumen ini **direview
   ulang**: tujuan, keputusan yang masih terbuka, berkas yang disentuh, dan
   kriteria selesai. Bila ada yang perlu diubah, dokumen diperbarui dulu.
4. Setelah review, **tunggu instruksi**. Tidak ada item berikutnya yang
   dikerjakan tanpa perintah.
5. Satu item selesai hanya bila buktinya ada (§10): tes, smoke API/UI, dan
   pemeriksaan data.

**Kalimat pemicu di sesi baru:** "lanjutkan karyawan item 1" (ganti angka sesuai
item yang diperintahkan).

---

## 0. Ringkasan

- **Cakupan:** tujuh halaman menu Karyawan — Daftar Karyawan, Pengelolaan
  Karyawan, Group Karyawan, Kelompok Kerja, Kontrak Kerja, Kompensasi, Gaji
  Karyawan — beserta profil karyawan dan datanya.
- **Skema:** tabel karyawan dibangun ulang dengan pola F3 (ID lama
  dipertahankan, tabel lama diarsipkan sebagai `legacy_*`, foreign key ke
  organisasi baru, `uuid`, audit, soft delete). Migrasi `0120`–`0126`.
- **Backend:** satu modul `core/employee` (dipecah per berkas), ditambah satu
  berkas kerja untuk papan kelompok kerja.
- **Frontend:** grup menu **Karyawan** berisi tujuh item, satu halaman per item,
  dengan profil karyawan bertab.
- **Verifikasi:** tes unit per aturan, `employee-*-smoke.ps1` per item, smoke UI,
  pemeriksaan integritas data lama, dan regresi dashboard.
- **Yang perlu dikunci lebih dulu:** daftar item vs menu lama (terutama
  "Pengelolaan Gaji" yang tidak ada di tujuh item), format impor/ekspor,
  arti "Kelompok Kerja", dan perlakuan data lama yang tidak konsisten (§5).

---

## 1. Sasaran

Setelah modul ini selesai, HR cabang dapat mengelola siklus hidup karyawan
sebagai orang dan sebagai data keuangan, tanpa membuka aplikasi lama:

1. Menemukan karyawan lewat daftar per work base, dengan pencarian dan filter
   yang bekerja di server.
2. Melihat dan mengubah identitas, profil, keluarga, dokumen, serta penempatan
   awal karyawan.
3. Mencatat pergerakan (mutasi, promosi, demosi, rotasi, transfer, pengangkatan)
   dan pengakhiran hubungan kerja beserta persetujuannya.
4. Mengelompokkan karyawan ke grup yang dipakai modul lain sebagai filter
   (payroll, kehadiran, jadwal).
5. Menata struktur kerja lewat papan bagian/pekerjaan tanpa membuka Data Master.
6. Mencatat kontrak kerja beserta riwayat, masa berlaku, impor, dan cetaknya.
7. Mencatat kompensasi kontrak PKWT per periode beserta batch pembayarannya.
8. Menulis dan menelusuri riwayat gaji karyawan (gaji pokok + komponen tetap).

Definisi selesai keseluruhan modul:

- Ketujuh halaman dapat dipakai dengan data lama (241 karyawan, 624 kontrak,
  211 gaji) tanpa kehilangan baris.
- Tidak ada endpoint tanpa resource izin; `cmd/routedump` bersih.
- Setiap halaman menghormati V/C/U/D: tanpa V menu tidak tampil; tanpa C/U/D
  tombol disabled dan backend menolak.
- Dashboard (KPI karyawan, kontrak berakhir, ultah) tetap benar setelah tabel
  dibangun ulang.
- Data yang tidak konsisten di lama diperbaiki secara terkontrol dan
  didokumentasikan, bukan dibiarkan atau ditebak diam-diam.

---

## 2. Batas modul

### 2.1 Termasuk

| Item | Domain | Entitas utama | Resource izin |
|---|---|---|---|
| 1 | Daftar Karyawan | `employees`, `employee_profiles`, `employee_families`, `employee_documents` | `employee`, `employee.family`, `employee.document`, `employee.import`, `employee.export`, `employee.movement` (penempatan awal) |
| 2 | Pengelolaan Karyawan | `employee_work_histories`, `employee_terminations` | `employee.movement`, `employee.termination`, `employee.termination.approve` |
| 3 | Group Karyawan | `employee_groups`, `employee_group_members`, `employee_group_tabs` | `employee.grouping` |
| 4 | Kelompok Kerja | papan atas `departments`, `positions`, `employee_work_histories` | `employee.workgroup` (baru), `employee.movement`, `department`, `position` |
| 5 | Kontrak Kerja | `employee_contracts` | `employee.contract`, `employee.contract.import`, `employee.contract.print` |
| 6 | Kompensasi | `compensation_batches`, `employee_compensations` | `employee.compensation`, `employee.compensation.print`, `employee.compensation.export` |
| 7 | Gaji Karyawan | `employee_salaries` | `employee.salary`, `employee.salary.import`, `employee.salary.export` |

Profil karyawan (tab) bukan item tersendiri: ia bagian dari item 1 dan tumbuh
saat item 2, 5, 6, dan 7 dikerjakan.

### 2.2 Tidak termasuk

| Hal | Dikerjakan di | Alasan |
|---|---|---|
| Periode gaji, `pay_records`, slip, THR, finalisasi payroll | Modul Payroll (F6) | Bukan data karyawan; angka produksi punya siklus sendiri |
| **Pengelolaan Gaji** (hak komponen per periode, grid centang) | Modul Payroll | Tidak ada di tujuh item; sifatnya per periode dan menjadi gerbang payroll |
| Katalog komponen gaji (`salary_components`) | Modul Payroll | Hanya dipakai grid hak komponen |
| Jadwal, shift, pola kerja, roster, kalender | Modul Schedule | Tabel dan alurnya sendiri |
| Kehadiran, lembur, uang makan | Modul Attendance | — |
| Cuti, BPJS, PPh, kasbon, non karyawan | Modul masing-masing | — |
| Karyawan titipan (`extra_employees`) dan insentif/reserve | Fase lanjutan | Bukan di tujuh item; data lama 1 baris titipan, 0 reserve |
| Urutan karyawan (`no_urut`, drag & drop) | Tidak dibangun | Seluruh 241 baris `no_urut` NULL; urutan bisa diwakili kolom urut tabel |
| Impor/ekspor Excel (`.xlsx`) | Ditunda (D2) | Butuh dependensi baru; CSV UTF-8 mencukupi untuk item 1–7 |
| File manager umum, notifikasi push, mobile | Platform / fase lain | — |

### 2.3 Istilah yang harus konsisten

| Istilah | Arti di aplikasi baru | Bukan |
|---|---|---|
| Karyawan | Satu orang dengan `employee_code`, punya 0..n periode penempatan | Akun pengguna (`users`) |
| Penempatan | Satu baris `employee_work_histories` = periode kerja di satu work base/bagian/jabatan | Riwayat jabatan terpisah |
| Mutasi/Pergerakan | Menutup periode berjalan dan membuka periode baru | Mengubah baris lama |
| Group Karyawan | Label/dimensi berisi anggota (mis. PRODUKSI, DRIVER) untuk filter modul lain | Kelompok kerja |
| Kelompok Kerja | Papan yang menampilkan struktur bagian → pekerjaan → karyawan | Tabel grup baru |
| Kontrak | Perjanjian kerja bertanggal (`employee_contracts`) | Penempatan |
| Kompensasi | Pembayaran terkait kontrak PKWT yang berakhir (`employee_compensations`) | Gaji bulanan |
| Gaji Karyawan | Nominal gaji + komponen tetap yang berlaku menurut tanggal (`employee_salaries`) | `pay_records` payroll |

---

## 3. Peta menu lama → baru

Menu lama **Data Karyawan** berisi delapan item. Tujuh item yang dikerjakan
sesuai urutan permintaan; item kedelapan ("Pengelolaan Gaji") di luar cakupan
(D1).

| # | Menu lama | Halaman lama | Halaman baru | Route | Resource |
|---|---|---|---|---|---|
| 1 | Daftar Karyawan | `employees/daftar-karyawan` (tab work base + papan penempatan) | Daftar Karyawan | `/admin/employee/daftar-karyawan` | `employee` |
| 1 | Tambah/Edit/Detail | `employees/create`, `employees/:id`, `employees/:id/edit` | Tambah, Ubah, Profil | `…/tambah`, `…/:id/ubah`, `…/detail/:id` | `employee` |
| 1 | Import karyawan | `employees/import` | Impor Karyawan | `…/import` | `employee.import` |
| 2 | Pengelolaan Karyawan | `employees/pengelolaan-karyawan` | Pengelolaan Karyawan | `/admin/employee/pengelolaan` | `employee.movement` |
| 3 | Group Karyawan | `employees/grouping` | Group Karyawan | `/admin/employee/group-karyawan` | `employee.grouping` |
| 4 | Kelompok Kerja | `employees/kelompok-kerja` | Kelompok Kerja | `/admin/employee/kelompok-kerja` | `employee.workgroup` |
| 5 | Kontrak Kerja | `employees/contracts`, `…/import` | Kontrak Kerja | `/admin/employee/kontrak-kerja` (+`/import`) | `employee.contract` |
| 6 | Kompensasi | `employees/kompensasi` | Kompensasi | `/admin/employee/kompensasi` | `employee.compensation` |
| 7 | Gaji Karyawan | `employees/gaji-karyawan`, `…/:id`, `…/import` | Gaji Karyawan | `/admin/employee/gaji-karyawan` (+`/detail/:id`, `/import`) | `employee.salary` |
| — | Pengelolaan Gaji | `employees/salaries` | **tidak dikerjakan** | — | — |

Profil karyawan (`…/detail/:id`) bertab, dan tabnya bertambah per item:

| Tab | Muncul sejak | Resource |
|---|---|---|
| Profil | item 1 | `employee` |
| Keluarga | item 1 | `employee.family` |
| Dokumen | item 1 | `employee.document` |
| Riwayat Pekerjaan | item 1 (baca), item 2 (tulis) | `employee.movement` |
| Kontrak | item 5 | `employee.contract` |
| Kompensasi | item 6 | `employee.compensation` |
| Gaji | item 7 | `employee.salary` |

Menu sidebar baru (grup **Karyawan**, ikon `bx-group`) mengikuti urutan item.
Setiap item disaring `canView(resource)`; grup tidak tampil bila tidak satu pun
anaknya boleh dilihat.

---

## 4. Keadaan sekarang (fakta)

Diukur dari database `hris` dan kode `D:\hrisserver` pada 1 Desember 2026,
dibandingkan dengan aplikasi lama `D:\hris-goserver`.

### 4.1 Data

| Tabel | Baris | Keadaan |
|---|---:|---|
| `employees` | 241 | 225 aktif, 16 nonaktif, 0 terhubung akun |
| `employee_profiles` | 241 | Profil lengkap ada; banyak kolom kosong (lihat 4.3) |
| `employee_work_histories` | 318 | 235 periode terbuka; 15 karyawan tanpa periode terbuka; 9 karyawan punya **dua** periode terbuka |
| `employee_contracts` | 624 | 153 `is_latest`; 159 karyawan punya kontrak (35 di antaranya 6–7 kontrak); 6 karyawan punya kontrak tanpa `is_latest` |
| `employee_families` (lama) | 211 | Belum diimpor ke `hris`; ada di `hris_go` |
| `employee_documents` (lama) | 0 | Tabel kosong |
| `employee_terminations` (lama) | 17 | 16 `approved` (10 resign, 6 habis kontrak); belum diimpor |
| `employee_salaries` (lama) | 211 | Belum diimpor; 20 karyawan aktif belum punya gaji |
| `employee_compensations` (lama) | 110 | Semua `paid_at` terisi; 110 kontrak berbeda; label grup bebas ("juni", "asdf") |
| `employee_group_masters` (lama) | 24 | 3 kategori: MANAJEMEN GAJI (7), PERHITUNGAN (7), POLA KERJA (10) |
| `employee_group_members` (lama) | 625 | 216 karyawan; 49 karyawan punya >1 keanggotaan pada kategori MANAJEMEN GAJI |
| `employee_group_settings` (lama) | 4 | Tab halaman: PAYROLL GAJI, PERHITUNGAN GAJI, DRIVER |
| `salary_grades` (baru) | 0 | Dari F3; `positions.salary_grade_id` NULL semua |
| `pay_records` | 404 | Periode 10–11/2026, 208 karyawan — dipakai dashboard |

### 4.2 Kode yang sudah ada

- `modules/core/{dashboard,iam,setting,pagesetting,organization,reference,schedule}`;
  pola CRUD + `auth.RequirePermission` + `audit.Record` + delete guard sudah baku.
- Katalog izin sudah memuat 16 resource karyawan (`employee` s.d.
  `employee.termination.approve`) dan matriks 4 role.
- Katalog referensi sudah memuat kode yang dibutuhkan: `contract_type`
  (pkwt/pkwtt/harian_lepas/freelance/alih_daya), `employment_status`,
  `payroll_cycle`, `change_reason`, `salary_change_type`, `termination_type`,
  `gender`, `religion`, `marital_status`, `blood_type`, `bank`, `ptkp`,
  `contract_status`.
- Komponen UI yang ada: `UiActionButton`, `UiAlert`, `UiAvatar`, `UiBadge`,
  `UiButton`, `UiCard`, `UiConfirmDialog`, `UiDataTable`, `UiEmptyState`,
  `UiField`, `UiIcon`, `UiModal`, `UiPageHeader`, `UiPagination`, `UiSelect`,
  `UiStatCard`, `UiStatusBadge`, `UiTooltip`.
- Yang **belum ada** dan dibutuhkan modul ini: `UiTabs` (pita tab + sinkron
  query), `UiStepper`, `UiFileInput`, `UiMoneyInput`, `UiImportWizard`,
  `UiKanban`/`UiKanbanColumn`, `UiDrawer`/offcanvas, `UiPrintFrame`,
  `UiBulkBar`, `stores/workBase.js`.

### 4.3 Masalah data lama yang wajib diselesaikan

| # | Masalah | Jumlah | Rencana |
|---|---|---:|---|
| M1 | Dua periode kerja terbuka untuk satu karyawan | 9 | Perbaiki di migrasi: pertahankan yang `start_date` terbaru (seri → id terbesar), tutup yang lain sehari sebelum periode berikutnya |
| M2 | Karyawan tanpa periode kerja terbuka | 15 | Biarkan (riwayat selesai); tetap muncul di daftar lewat penempatan terakhir, tetapi ditandai tidak berjalan |
| M3 | Kontrak tanpa `is_latest` | 6 | Hitung ulang: kontrak `start_date` terbaru per karyawan jadi `is_latest=1` |
| M4 | Kontrak `active` yang sudah lewat `end_date` | 25 | Status dihitung ulang (expired); status tidak lagi dipercaya sebagai kebenaran |
| M5 | Kontrak tanpa `work_history_id` | 280 | Backfill ke periode yang memuat `start_date`; bila tidak ada, periode terakhir sebelum `start_date`; sisanya NULL |
| M6 | Kode grup duplikat dalam satu kategori ("PRODUKSI GROUP" 2×) | 1 pasang | Kode baru unik per kategori dengan sufiks `-<id>`; nama boleh sama |
| M7 | >1 keanggotaan aktif per karyawan pada satu kategori | 49 | Pertahankan keanggotaan terbaru, tutup yang lama (`end_date`) |
| M8 | Label grup kompensasi bebas & tidak konsisten | 9 label | Petakan ke batch per periode; label yang tidak dikenal tetap disimpan sebagai label batch |
| M9 | Profil kosong: status kawin 233, email 231, telepon 227, bank 40, PTKP 17 | — | Tidak diperbaiki di migrasi; ditampilkan sebagai "—" dan bisa dilengkapi lewat UI |
| M10 | `no_urut` NULL seluruhnya | 241 | Fitur urutan tidak dibangun |

### 4.4 Ketergantungan yang tidak boleh rusak

- `dashboard` membaca `employees.is_active`, `employee_profiles.date_of_birth`,
  `employee_work_histories.start_date/department_id`, `employee_contracts
  .contract_type/end_date/is_latest/work_history_id`, dan `departments`.
  **Nama kolom dan ID harus dipertahankan** saat tabel dibangun ulang.
- `positions.manager_employee_id` dan `departments.manager_employee_id`
  (disiapkan F3) baru bisa diisi setelah karyawan ada. Pemilih karyawan untuk
  form bagian/jabatan dapat ditambahkan setelah item 1, tetapi tidak termasuk
  tujuh item ini.

---

## 5. Keputusan yang perlu dikunci

Keputusan berikut memengaruhi lebih dari satu item. Usulan default ditulis
miring; konfirmasi dilakukan saat review item yang bersangkutan.

| # | Pertanyaan | Usulan (default) | Dampak bila berbeda |
|---|---|---|---|
| D1 | Apakah "Pengelolaan Gaji" (hak komponen per periode) termasuk? | **Tidak.** Tujuh item persis seperti daftar; grid hak komponen masuk modul Payroll | Bila termasuk, ada item 7b dan tabel `salary_components` + `employee_salary_components` |
| D2 | Format impor/ekspor | **CSV UTF-8** berpemisah koma + BOM, templat resmi; `.xlsx` ditunda | Bila harus xlsx, tambah dependensi Go (`excelize`) dan pekerjaan parser |
| D3 | Hapus karyawan | **Arsip (soft delete)**, ditolak bila punya kontrak/gaji/kompensasi/terminasi/pay_records; alternatifnya Nonaktifkan. Kode tidak dipakai ulang | Bila kode boleh dipakai ulang, perlu mekanisme tombstone seperti `0070` |
| D4 | Satu periode kerja terbuka per karyawan | **Ya**, dijaga unique parsial (`open_key`), perbaikan M1 di migrasi | Bila boleh ganda, mesin "penempatan terakhir" harus memilih dan laporan bisa salah |
| D5 | Arti "Kelompok Kerja" | **Papan struktur** (bagian → pekerjaan → karyawan) seperti aplikasi lama; **bukan** tabel grup baru | Bila yang dimaksud tim kerja, perlu tabel `work_groups` baru dan item 4 berubah total |
| D6 | Group Karyawan per periode | **Tidak.** Keanggotaan berlaku menurut tanggal efektif; fitur `period`, `carry-forward`, `import-from-file` lama tidak dibawa | Bila per periode, perlu tabel keanggotaan per `pay_period` dan integrasi payroll |
| D7 | Bentuk kompensasi | Batch baru per periode + label; nominal dibekukan saat dibayar | Bila tetap kolom teks, laporan per batch rapuh |
| D8 | Status kontrak | **Dihitung** dari tanggal (draft/active/expiring_soon/expired/terminated), bukan dipercaya dari kolom | Bila disimpan, butuh job harian dan tetap bisa basi |
| D9 | Komponen gaji | **Delapan kolom tetap** seperti lama (gaji pokok, tunjangan, tunjangan masa kerja, tunjangan lain, premi, insentif, extra 1, extra 2) | Bila dinormalisasi, perlu desain hak komponen lebih dulu (D1) |
| D10 | Izin baru | `employee.workgroup` (full), `employee.compensation.print/export`, `employee.salary.export` (action V) | Bila tidak, papan kelompok kerja memakai `employee.grouping` seperti lama (hak too broad) |
| D11 | Berkas karyawan (foto, dokumen, kontrak) | **Privat**: `storage/private/…`, tidak lewat `/storage/*`, diunduh lewat endpoint ber-izin | Bila publik, KTP/kontrak bisa diakses tanpa login |
| D12 | Cetak kontrak/kompensasi | **HTML siap cetak** (`UiPrintFrame` + CSS print), PDF ditunda | Bila PDF, perlu pustaka tambahan |

Keputusan yang hanya berlaku untuk satu item ditulis di bagian item itu (§9).

---

## 6. Skema & migrasi

### 6.1 Prinsip

1. **Bangun ulang, jangan tambal.** Tabel karyawan lama disalin apa adanya ke
   `legacy_*`, lalu tabel baru dibuat dengan foreign key ke organisasi F3.
   ID lama dipertahankan agar riwayat, kontrak, dan `pay_records` tetap
   menunjuk baris yang benar.
2. **Kolom yang dibaca modul lain dipertahankan namanya** (§4.4).
3. **Uuid + created_by/updated_by + deleted_at** seperti tabel F3.
4. **Soft delete** untuk data induk; hard delete hanya untuk baris anak
   (keluarga, dokumen, anggota grup) bila memang dibatalkan pengguna.
5. **Satu kebenaran per pertanyaan**: periode kerja terbuka, kontrak terbaru,
   gaji terbaru dijaga constraint, bukan hanya kode.
6. **Migrasi idempoten** dan aman untuk instalasi baru tanpa `hris_go`
   (pola `IF(@ada_tabel …)` seperti `0110`/`0111`).

### 6.2 Daftar migrasi

| Berkas | Item | Isi |
|---|---|---|
| `0120_employee_master.sql` | 1–2 | Bangun ulang `employees`, `employee_profiles`, `employee_work_histories`; buat `employee_families`, `employee_documents`, `employee_terminations`; impor data lama + perbaikan M1–M5; FK `users.employee_id` |
| `0121_employee_groups.sql` | 3 | Tabel group karyawan (sudah ada di repo; detail menyusul) |
| `0122_employee_management.sql` | 2 | `previous_employment_status` + unique index pengakhiran approved per periode kerja (K1/K2/K3/K7) |
| `0123_employee_workgroup_permissions.sql` | 4 | Katalog + matriks izin `employee.workgroup` |
| `0124_employee_contracts.sql` | 5 | Bangun ulang `employee_contracts`; backfill `work_history_id` (M5); hitung ulang `is_latest`/status (M3–M4) |
| `0125_employee_compensation.sql` | 6 | `compensation_batches`, `employee_compensations`; impor 110 + pemetaan label (M8); izin cetak/ekspor |
| `0126_employee_salary.sql` | 7 | Bangun ulang/impor `employee_salaries` (211); izin ekspor |

Catatan: item 4 tidak menambah tabel; migrasi `0123` hanya izin. Nomor migrasi item 2–7 disesuaikan dengan nomor bebas setelah `0121_employee_groups.sql` dan `0122_employee_management.sql` terpakai.

### 6.3 Rincian tabel

#### `0120` — data induk karyawan

**`employees`**

| Kolom | Tipe | Aturan |
|---|---|---|
| `id` | BIGINT UNSIGNED PK | ID lama |
| `uuid` | CHAR(36) UNIQUE | |
| `employee_code` | VARCHAR(50) NOT NULL | UNIQUE; **tidak dapat diubah**; dibuat otomatis bila kosong |
| `nip` | VARCHAR(50) NULL | UNIQUE |
| `nik` | VARCHAR(16) NULL | UNIQUE; 16 digit angka bila diisi |
| `name` | VARCHAR(200) NOT NULL | INDEX untuk pencarian |
| `photo` | VARCHAR(255) NULL | path privat |
| `is_active` | TINYINT(1) NOT NULL DEFAULT 1 | status hubungan kerja |
| `created_by`, `updated_by` | BIGINT UNSIGNED NULL | tanpa FK, pola F3 |
| `created_at`, `updated_at`, `deleted_at` | TIMESTAMP | |

`user_id` lama **dibuang**; tautan akun memakai `users.employee_id` yang sudah
ada (keputusan IAM: satu sumber kebenaran). Ditambahkan FK
`users.employee_id → employees.id ON DELETE SET NULL`.

**`employee_profiles`** — 1:1, UNIQUE `employee_id`, FK CASCADE.
Kolom: `gender`, `place_of_birth`, `date_of_birth`, `religion`, `blood_type`,
`marital_status`, `address`, `postal_code`, `phone`, `email`, `npwp`,
`has_npwp`, `ptkp`, `bpjs_ketenagakerjaan`, `bpjs_kesehatan`, `bank_name`,
`bank_account_number`, `bank_account_name`, `bank_cabang`, audit, `deleted_at`.
Kode referensi divalidasi di aplikasi (bukan FK, karena `reference_items.code`
bukan kunci tunggal global).

**`employee_work_histories`** — periode penempatan.

| Kolom | Tipe | Aturan |
|---|---|---|
| `employee_id` | FK employees | ON DELETE RESTRICT |
| `work_base_id` | FK work_bases | ON DELETE RESTRICT |
| `department_id` | FK departments | ON DELETE RESTRICT |
| `position_id` | FK positions | ON DELETE RESTRICT |
| `salary_grade_id` | FK salary_grades | ON DELETE SET NULL |
| `employment_status`, `contract_type`, `payroll_cycle` | VARCHAR | kode referensi |
| `start_date` | DATE NOT NULL | |
| `end_date` | DATE NULL | NULL = periode berjalan |
| `actual_end` | DATE NULL | dipertahankan dari lama |
| `tenure_start_date` | DATE NULL | acuan masa kerja, diwarisi |
| `change_reason` | VARCHAR(40) | kode referensi |
| `notes` | TEXT NULL | |
| `open_key` | TINYINT GENERATED AS (IF(end_date IS NULL,1,NULL)) STORED | UNIQUE (`employee_id`,`open_key`) → satu periode terbuka |

Index: (`employee_id`,`start_date`), (`work_base_id`,`end_date`),
(`department_id`), (`position_id`). Aturan tambahan diuji di aplikasi:
`end_date >= start_date`, tidak ada periode bertumpang tindih.

**`employee_families`** — `employee_id` FK, `relation` (spouse/child/parent/
sibling/other), `name`, `gender`, `nik`, `date_of_birth`, `education`,
`occupation`, `is_dependent`, `is_emergency_contact`, `emergency_phone`, audit,
`deleted_at`.

**`employee_documents`** — `employee_id` FK, `work_history_id` FK NULL,
`document_type` (ktp/kk/npwp/bpjs/ijazah/transkrip/sertifikat/kontrak/sk/other),
`document_number`, `title`, `description`, `file_path`, `file_name`,
`file_size`, `mime_type`, `issue_date`, `expiry_date`, `issued_by`,
`verification_status` (pending/verified/rejected), `verification_notes`,
`verified_by`, `verified_at`, audit, `deleted_at`.

**`employee_terminations`** — `employee_id` FK, `work_history_id` FK NULL,
`termination_type`, `termination_date`, `effective_date`, `reason`,
`settlement_amount`, `settlement_notes`, `is_eligible_for_rehire`,
`clearance_asset/finance/it/notes`, `approval_status`
(pending/approved/rejected), `approved_by`, `approved_at`, `approval_notes`,
`document_path`, audit, `deleted_at`.
Constraint: `approved_key` generated (`IF(approval_status='approved',1,NULL)`)
UNIQUE (`employee_id`,`approved_key`) → satu terminasi disetujui per karyawan.

#### `0121` — Group Karyawan

**`employee_groups`** (menggantikan `employee_group_masters`):
`id`, `uuid`, `category` VARCHAR(50) NOT NULL (kode referensi
`employee_group_category`), `code` VARCHAR(50) NOT NULL, `name` VARCHAR(150),
`description`, `is_active`, `sort_order`, audit, `deleted_at`.
UNIQUE (`category`,`code`); INDEX (`category`,`is_active`,`sort_order`).
Kolom lama `group_label` → `category`; `work_pattern_id` tidak dibawa (pola
kerja belum ada); grup kategori `work_pattern` lama dibiarkan sebagai data
tanpa tautan sampai modul Schedule.

**`employee_group_members`**: `id`, `uuid`, `group_id` FK CASCADE,
`employee_id` FK RESTRICT, `start_date` DATE NULL, `end_date` DATE NULL,
audit, `deleted_at`. INDEX (`group_id`,`end_date`), (`employee_id`).
Aturan: satu keanggotaan aktif per (karyawan, kategori) — dijaga transaksi +
uji; bukan constraint DB karena kategori ada di tabel induk.

**`employee_group_tabs`**: `id`, `uuid`, `tab_key` VARCHAR(50) UNIQUE,
`name`, `category` (menunjuk `employee_groups.category`), `icon`,
`filters` JSON NULL, `sort_order`, `is_active`, audit.
`filters` hanya boleh memuat kunci yang diizinkan: `employment_status`,
`contract_type`, `payroll_cycle`, `department_id`, `work_base_id`,
`position_id`; nilainya array string/angka. Kunci lain ditolak 422.

Referensi baru `employee_group_category`: `payroll_management`,
`payroll_calculation`, `work_pattern`, `other`.

#### `0124` — Kontrak kerja

**`employee_contracts`**: `id`, `uuid`, `employee_id` FK RESTRICT,
`work_history_id` FK SET NULL, `contract_number` VARCHAR(100) UNIQUE NOT NULL,
`contract_type` VARCHAR(50) NOT NULL, `start_date` DATE NOT NULL,
`end_date` DATE NULL, `duration_months` INT NULL, `document_path` VARCHAR(255),
`notes`, `version` INT NOT NULL DEFAULT 1, `is_latest` TINYINT(1) NOT NULL
DEFAULT 1, `status` VARCHAR(30) NOT NULL DEFAULT 'active',
`expiry_notified_at` TIMESTAMP NULL, audit, `deleted_at`.
`latest_key` generated (`IF(is_latest=1,1,NULL)`) UNIQUE (`employee_id`,
`latest_key`). INDEX (`employee_id`,`start_date`), (`contract_type`),
(`status`,`end_date`), (`end_date`).

Status yang dihitung: `draft` (mulai > hari ini), `active`, `expiring_soon`
(berakhir ≤ 90 hari), `expired`, `terminated` (diakhiri pengangkatan/terminasi).
Nilai `terminated` disimpan; sisanya dihitung saat menulis dan saat membaca
daftar.

#### `0125` — Kompensasi

**`compensation_batches`**: `id`, `uuid`, `label` VARCHAR(100) NOT NULL,
`pay_period_id` FK `pay_periods` SET NULL, `paid_at` TIMESTAMP NULL,
`notes`, audit, `deleted_at`. UNIQUE (`pay_period_id`,`label`).

**`employee_compensations`**: `id`, `uuid`, `employee_contract_id` FK UNIQUE
RESTRICT, `batch_id` FK SET NULL, `amount` DECIMAL(15,2) NOT NULL DEFAULT 0,
`deduction` DECIMAL(15,2) NOT NULL DEFAULT 0, `paid_at` TIMESTAMP NULL,
`notes`, audit. INDEX (`batch_id`,`paid_at`).

#### `0126` — Gaji karyawan

**`employee_salaries`**: `id`, `uuid`, `employee_id` FK RESTRICT,
`gaji_pokok`, `tunjangan`, `tunjangan_masa_kerja`, `tunjangan_lain`, `premi`,
`insentif`, `extra_1`, `extra_2` — semua DECIMAL(15,2) NOT NULL DEFAULT 0;
`effective_date` DATE NOT NULL, `end_date` DATE NULL, `change_type` VARCHAR(30),
`letter_number` VARCHAR(255), `reason` TEXT, `is_latest` TINYINT(1),
audit, `deleted_at`.
`latest_key` generated UNIQUE (`employee_id`,`latest_key`);
INDEX (`employee_id`,`effective_date`), (`effective_date`).

### 6.4 Impor & perbaikan data lama

1. **Rename → `legacy_*`** untuk empat tabel yang sudah ada (`employees`,
   `employee_profiles`, `employee_work_histories`, `employee_contracts` pada
   migrasi item 5), dengan penjagaan `information_schema` agar instalasi baru
   tidak gagal.
2. **Salin dengan ID lama**, kolom yang tidak ada diisi NULL/default.
3. **Keluarga/dokumen/terminasi/gaji/kompensasi/grup** diimpor dari `hris_go`
   bila database itu ada (pola `010_import_legacy`), dengan `INSERT IGNORE`.
4. **M1**: untuk tiap karyawan dengan >1 periode terbuka, urutkan
   `start_date, id`; semua kecuali yang terakhir diberi
   `end_date = LEAST(start_date berikutnya - 1 hari, CURDATE())`.
5. **M3**: `is_latest=1` untuk kontrak dengan `start_date` terbesar per
   karyawan; yang lain 0.
6. **M4**: status dihitung ulang dari tanggal.
7. **M5**: backfill `work_history_id` lewat subquery periode yang memuat
   `start_date`; bila tidak ada, periode terakhir sebelum `start_date`.
8. **M6/M7**: kode grup dinormalkan; keanggotaan ganda pada satu kategori
   ditutup (`end_date` = sehari sebelum keanggotaan terbaru).
9. **M8**: label grup kompensasi dipetakan ke batch per periode; label tak
   dikenal menjadi batch `lainnya (<label>)`.
10. Setiap perbaikan yang mengubah baris menulis ringkasannya ke tabel
    `migration_notes`? Tidak — dicatat di `docs/verifikasi.md` (jumlah baris
    sebelum/sesudah dan ID yang diubah) agar tidak menambah tabel sekali pakai.

### 6.5 Soft delete, unik, dan pemakaian

- Kode karyawan, NIP, NIK, nomor kontrak tidak dapat dipakai ulang setelah
  arsip. Penghapusan karyawan ditolak bila masih punya kontrak, gaji,
  kompensasi, terminasi, atau `pay_records`; jalur yang benar adalah
  **Nonaktifkan** atau **Pengakhiran**.
- Delete guard memakai satu helper yang sama untuk semua entitas (menghitung
  pemakaian, membalas 409 dengan pesan yang menyebut tabel pemakainya).

---

## 7. Backend

### 7.1 Struktur modul

```text
api/internal/modules/core/employee/
├── employee.go          # Mount, handler, util (pagination, decode, audit, guard)
├── employees.go         # daftar, detail, tambah, ubah, arsip, opsi, statistik
├── profiles.go          # profil (bagian dari employees)
├── families.go          # keluarga
├── documents.go         # dokumen + unggah + unduh ber-izin
├── placements.go        # papan penempatan awal (item 1)
├── movements.go         # mutasi/pergerakan + riwayat (item 2)
├── terminations.go      # pengakhiran + persetujuan (item 2)
├── importexport.go      # CSV: templat, pratinjau, impor, ekspor (item 1,5,7)
├── contracts.go         # item 5
├── compensations.go     # item 6
├── salaries.go          # item 7
├── grouping.go          # item 3
├── workgroups.go        # item 4
└── employee_test.go     # aturan murni + guard
```

Berkas dipecah per item agar diff tiap sesi kecil dan mudah ditinjau.

### 7.2 Kontrak umum

- Bentuk respons mengikuti `docs/api.md`: `{data}`, `{data,meta}`,
  `{error:{code,message,fields}}`.
- Paginasi: `page`, `per_page` (maks 100), meta `{page,per_page,total,last_page}`.
- Validasi: `httpx.FieldError` dengan kunci nama field; 422 untuk validasi,
  409 untuk konflik (duplikat, pemakaian), 403 untuk izin.
- Semua mutasi dalam **satu transaksi** dan menulis `audit.Record`
  (`Module: "Employee"`, `ModelType` nama entitas, `OldValues`/`NewValues`).
- Endpoint aksi memakai resource aksi (mis. `POST …/import` →
  `employee.import` C; `GET …/export` → `employee.export` V).
- Tidak ada endpoint tanpa `auth.RequirePermission`; `cmd/routedump` dipakai
  untuk membuktikannya.
- Query dinamis memakai placeholder; filter/sort memakai **whitelist kolom**,
  tidak pernah menyisipkan nama kolom dari klien.

### 7.3 Daftar endpoint

**Item 1 — Daftar Karyawan**

| Metode | Path | Izin |
|---|---|---|
| GET | `/core/employees` | `employee` V |
| GET | `/core/employees/stats` | `employee` V |
| GET | `/core/employees/options` | `employee` V |
| GET | `/core/employees/{id}` | `employee` V |
| POST | `/core/employees` | `employee` C |
| PUT | `/core/employees/{id}` | `employee` U |
| PATCH | `/core/employees/{id}/status` | `employee` U |
| DELETE | `/core/employees/{id}` | `employee` D |
| GET/POST | `/core/employees/{id}/families` | `employee.family` V/C |
| PUT/DELETE | `/core/employees/{id}/families/{fid}` | `employee.family` U/D |
| GET/POST | `/core/employees/{id}/documents` | `employee.document` V/C |
| PUT/DELETE | `/core/employees/{id}/documents/{did}` | `employee.document` U/D |
| GET | `/core/employees/{id}/documents/{did}/berkas` | `employee.document` V |
| POST/DELETE | `/core/employees/{id}/photo` | `employee` U |
| GET | `/core/employees/placement` | `employee` V |
| POST | `/core/employees/placement` | `employee.movement` C |
| GET | `/core/employees/import/template` | `employee.import` V |
| POST | `/core/employees/import/preview` | `employee.import` C |
| POST | `/core/employees/import` | `employee.import` C |
| GET | `/core/employees/export` | `employee.export` V |

**Item 2 — Pengelolaan Karyawan**

| Metode | Path | Izin |
|---|---|---|
| GET | `/core/employees/management` | `employee.movement` V |
| GET | `/core/employees/{id}/work-histories` | `employee` V |
| POST | `/core/employees/{id}/movements` | `employee.movement` C |
| PUT | `/core/employees/{id}/work-histories/{hid}` | `employee.movement` U |
| DELETE | `/core/employees/{id}/work-histories/{hid}` | `employee.movement` D |
| GET | `/core/employee-terminations` | `employee.termination` V |
| POST | `/core/employees/{id}/terminations` | `employee.termination` C |
| PUT | `/core/employee-terminations/{tid}` | `employee.termination` U |
| POST | `/core/employee-terminations/{tid}/approve` | `employee.termination.approve` U |
| POST | `/core/employee-terminations/{tid}/reject` | `employee.termination.approve` U |
| DELETE | `/core/employee-terminations/{tid}` | `employee.termination` D |

**Item 3 — Group Karyawan**

| Metode | Path | Izin |
|---|---|---|
| GET | `/core/employee-grouping` | `employee.grouping` V |
| POST | `/core/employee-grouping/bulk-update` | `employee.grouping` C |
| GET/POST | `/core/employee-grouping/groups` | `employee.grouping` V/C |
| PUT/DELETE | `/core/employee-grouping/groups/{id}` | `employee.grouping` U/D |
| GET/POST | `/core/employee-grouping/tabs` | `employee.grouping` V/C |
| PUT/DELETE | `/core/employee-grouping/tabs/{id}` | `employee.grouping` U/D |

**Item 4 — Kelompok Kerja**

| Metode | Path | Izin |
|---|---|---|
| GET | `/core/employee-workgroups` | `employee.workgroup` V |
| POST | `/core/employee-workgroups/positions` | `employee.workgroup` U + `employee.movement` C |
| POST | `/core/employee-workgroups/employees` | `employee.workgroup` U + `employee.movement` C |
| POST | `/core/employee-workgroups/rename` | `employee.workgroup` U + (`department` U atau `position` U sesuai jenis) |

**Item 5 — Kontrak Kerja**

| Metode | Path | Izin |
|---|---|---|
| GET | `/core/employee-contracts` | `employee.contract` V |
| GET | `/core/employee-contracts/expired` | `employee.contract` V |
| GET | `/core/employees/{id}/contracts` | `employee.contract` V |
| POST | `/core/employees/{id}/contracts` | `employee.contract` C |
| PUT/DELETE | `/core/employee-contracts/{id}` | `employee.contract` U/D |
| GET | `/core/employee-contracts/{id}/cetak` | `employee.contract.print` V |
| GET | `/core/employee-contracts/{id}/berkas` | `employee.contract` V |
| GET/POST | `/core/employee-contracts/import/template`, `/import/preview`, `/import` | `employee.contract.import` V/C |
| GET | `/core/employee-contracts/export` | `employee.contract` V |

**Item 6 — Kompensasi**

| Metode | Path | Izin |
|---|---|---|
| GET | `/core/employee-compensations` | `employee.compensation` V |
| POST | `/core/employee-compensations` | `employee.compensation` C |
| PUT | `/core/employee-compensations/{id}` | `employee.compensation` U |
| POST | `/core/employee-compensations/batches` | `employee.compensation` C |
| PUT/DELETE | `/core/employee-compensations/batches/{id}` | `employee.compensation` U/D |
| POST | `/core/employee-compensations/batches/{id}/mark-paid`, `/mark-unpaid` | `employee.compensation` U |
| GET | `/core/employee-compensations/export` | `employee.compensation.export` V |
| GET | `/core/employee-compensations/print` | `employee.compensation.print` V |

**Item 7 — Gaji Karyawan**

| Metode | Path | Izin |
|---|---|---|
| GET | `/core/employee-salaries` | `employee.salary` V |
| GET | `/core/employees/{id}/salaries` | `employee.salary` V |
| POST | `/core/employees/{id}/salaries` | `employee.salary` C |
| PUT/DELETE | `/core/employee-salaries/{id}` | `employee.salary` U/D |
| GET/POST | `/core/employee-salaries/import/template`, `/import/preview`, `/import` | `employee.salary.import` V/C |
| GET | `/core/employee-salaries/export` | `employee.salary.export` V |

### 7.4 Aturan bisnis

#### A. Penempatan & pergerakan (item 1–2)

1. **Satu periode terbuka.** Membuka periode baru menutup periode berjalan
   dengan `end_date = effective_date − 1 hari`; `tenure_start_date` diwarisi
   (bila kosong: `start_date` pertama).
2. **Tanggal berlaku** harus setelah `start_date` periode berjalan; bila sama
   atau lebih awal, tolak 422 dan arahkan ke koreksi periode.
3. **Tidak ada tumpang tindih**; diuji untuk seluruh rantai periode.
4. **Jenis pergerakan** (kode `change_reason`): `promotion`, `demotion`,
   `transfer` (mutasi bagian/jabatan **dan** transfer work base sama-sama
   `transfer`, dibedakan bidang yang berubah), `rotation`, `appointment`,
   `rehire`.
5. **Pengangkatan** wajib mengirim pasangan `employment_status` +
   `contract_type` (PKWT/PKWTT). Sisi server menolak pasangan setengah dan
   menutup kontrak berjalan (`terminated`, `is_latest=0`) sehari sebelum
   tanggal berlaku.
6. **Penempatan awal** (item 1) hanya untuk karyawan yang belum pernah punya
   `work_base_id`; bila sudah, arahkan ke Pengelolaan Karyawan.
7. **Koreksi periode** mengubah tanggal/nama bidang pada baris yang ada tanpa
   memutus rantai; perubahan yang membuat tumpang tindih ditolak.
8. **Pembatalan periode** hanya untuk periode terakhir dan tanpa turunan
   (kontrak/payroll); periode sebelumnya dibuka kembali (`end_date = NULL`).

#### B. Pengakhiran (item 2)

1. Jenis: `resign`, `fired`, `retirement`, `contract_end`, `death`, `other`.
2. Alur: `pending → approved | rejected`. Hanya `employee.termination.approve`
   yang boleh menyetujui; pencatat tidak otomatis menyetujui.
3. Saat **approved**: periode kerja terbuka ditutup
   (`end_date = effective_date − 1`), `employees.is_active = 0`, kontrak
   berjalan `terminated`, dan `users` yang tertaut **tidak** dinonaktifkan
   otomatis (keputusan IAM: akun punya siklus sendiri).
4. Satu karyawan hanya boleh punya satu terminasi disetujui (constraint).
5. Pembatalan terminasi yang sudah disetujui hanya lewat `DELETE` oleh
   pemegang `employee.termination` D, membuka kembali periode dan
   mengaktifkan karyawan; dicatat di audit.

#### C. Group Karyawan (item 3)

1. Papan dibaca per work base (dari penempatan berjalan), per tab
   (`employee_group_tabs`), dengan kolom dari grup sekategori.
2. Kolom **"Belum Ada Grup"** selalu ada dan tidak bisa dihapus.
3. Karyawan nonaktif tetap tampil (ditandai) agar keanggotaan historis bisa
   dirapikan; ada sakelar "Tampilkan nonaktif".
4. Pindah grup = menutup keanggotaan aktif pada kategori itu dan membuka
   keanggotaan baru bertanggal hari ini. Melepas = menutup saja.
5. Bulk update **semua-atau-tidak sama sekali** dalam satu transaksi; bila ada
   satu baris tidak sah, seluruh permintaan 422 dengan galat per baris
   (deviasi dari aplikasi lama yang partial-success; dicatat di
   `verifikasi.md`).
6. `filters` tab hanya kunci whitelist; nilai dicocokkan ke data karyawan.

#### D. Kelompok Kerja (item 4)

1. Papan menampilkan: tab **Bagian** (kolom bagian, kartu pekerjaan) dan tab
   **Pekerjaan** (kolom pekerjaan, kartu karyawan), plus kolom
   "Belum Berposisi"/"Pekerjaan Tidak Aktif".
2. Menggeser pekerjaan ke bagian lain mengubah `positions.department_id` dan
   **mencatat pergerakan** untuk karyawan yang menjabat posisi itu (periode
   baru bertanggal hari ini, `change_reason='transfer'`).
3. Menggeser karyawan ke pekerjaan lain mencatat pergerakan jabatan
   (bagian mengikuti bagian jabatan); work base tidak berubah.
4. "Belum Berposisi" hanya sumber, tidak boleh tujuan.
5. Perubahan disiapkan di klien (staging) dan baru disimpan setelah konfirmasi;
   ringkasan hasil (berhasil/gagal) ditampilkan.
6. Ganti nama bagian/pekerjaan tidak mengubah kode; izin `department`/
   `position` U diperlukan.

#### E. Kontrak (item 5)

1. Satu kontrak terbaru per karyawan (`is_latest`), dijaga constraint.
2. `PKWT` dan `harian_lepas` wajib `end_date`; `PKWTT` `end_date` NULL.
3. Kontrak baru tidak boleh bertumpang tindih dengan kontrak lain karyawan
   yang sama; bila perlu, tutup kontrak lama lebih dulu (kecuali pengangkatan
   yang menutup otomatis).
4. `duration_months` dihitung dari tanggal bila kosong; `version` = jumlah
   kontrak karyawan + 1.
5. Status dihitung (D8). Daftar "Berakhir" memakai `end_date < hari ini`.
6. Cetak memakai identitas cabang (`branch`), tanda tangan PIC
   (`pic_signature_path`), dan data kontrak; setiap cetak dicatat di audit.

#### F. Kompensasi (item 6)

1. Kandidat = kontrak PKWT/harian lepas yang `end_date`-nya jatuh di rentang
   periode, untuk karyawan yang penempatannya di work base itu **pada awal
   periode** (bukan penempatan hari ini).
2. Satu kompensasi per kontrak (UNIQUE).
3. Batch = kelompok pembayaran; menyimpan batch menandai anggotanya dibayar
   (`paid_at`) dan **membekukan** nominal. Mengubah nominal yang sudah dibayar
   memerlukan `employee.compensation` U dan tercatat di audit.
4. Menghapus batch **melepas** anggotanya (bukan menghapus nominal); keputusan
   berbeda dari lama yang ikut menghapus (D7).
5. Cetak/ekspor per batch: rekap berisi karyawan, kontrak, nominal, potongan,
   total, tanggal bayar.

#### G. Gaji Karyawan (item 7)

1. Satu record gaji terbaru per karyawan; menyimpan record baru menutup record
   sebelumnya (`end_date = effective_date − 1`, `is_latest=0`).
2. Delapan komponen, semua ≥ 0; total = jumlah seluruh komponen.
3. Karyawan tanpa record tetap tampil dengan penanda "Belum diisi" (bukan 0).
4. `change_type` dari referensi (`initial`, `adjustment`, `increase`,
   `decrease`); `letter_number` opsional.
5. Koreksi record lama tidak boleh membuat rantai tanggal tumpang tindih.
6. Impor membuat record baru per karyawan (tanggal efektif dari file);
   baris dengan karyawan tidak dikenal dilaporkan, bukan dibatalkan diam-diam.

### 7.5 Berkas privat

- Foto, dokumen, dan kontrak disimpan di bawah `storage/private/…`
  (mis. `storage/private/employees/{id}/documents/{uuid}.pdf`).
- Handler `/storage/*` **menolak** prefix `private/`; berkas hanya dapat
  diunduh lewat endpoint ber-izin (`…/berkas`) yang memeriksa resource,
  mengirim `Content-Disposition: attachment`, dan tidak menebak MIME dari nama.
- Unggah: batas 2 MB (foto) / 10 MB (dokumen), jenis `image/jpeg`,
  `image/png`, `application/pdf`; nama berkas diacak; `mime_type` disimpan
  hasil deteksi isi (`http.DetectContentType`), bukan dari klien.

### 7.6 Impor/ekspor CSV

- Templat: `GET …/import/template` mengembalikan CSV header baku + satu baris
  contoh, `Content-Disposition: attachment`.
- Pemisah koma, UTF-8 dengan BOM, kutip ganda untuk nilai berisi koma.
- **Pratinjau** = urai + validasi tanpa menulis; jawab baris
  `{baris, data, status: ok|invalid, errors}` dan ringkasan.
- **Impor** = unggah berkas yang sama; server memvalidasi ulang dan menulis
  **semua-atau-tidak sama sekali** dalam satu transaksi. Tidak ada state
  pratinjau di server (tanpa tabel staging).
- **Ekspor** mengikuti filter daftar yang aktif; kolom sama dengan templat.
- Nilai uang bertipe `1234567.89` (titik desimal, tanpa pemisah ribuan);
  tanggal `YYYY-MM-DD`; boolean `1/0`.

### 7.7 Kode otomatis

- `employee_code`: `EMP` + 2 digit tahun + 4 digit urut (`EMP260001`).
  Bila kosong, server mengambil nomor terbesar dengan prefiks tahun berjalan
  (`SELECT … FOR UPDATE`) lalu +1; unik dijaga database. Format lama
  dipertahankan apa adanya untuk data yang sudah ada.
- `contract_number`: diisi pengguna (wajib) dengan saran otomatis
  `{kode-cabang}/PKWT/{tahun}/{urut}`; keunikan divalidasi.
- Uuid dibuat server (`UUID()`/Go) untuk setiap baris baru.

---

## 8. Frontend

### 8.1 Menu & route

Sidebar: grup **Karyawan** (`bx-group`) berisi tujuh item sesuai urutan §3.
Setiap item menyatakan `resource` dan disaring `canView`.

```js
// router/core.routes.js — ringkas
{ path: 'employee/daftar-karyawan', name: 'core.employee.index',
  component: () => import('@/pages/admin/employee/daftar-karyawan/index.vue'),
  meta: { title: 'Daftar Karyawan', resource: 'employee' } },
{ path: 'employee/daftar-karyawan/tambah', … resource: 'employee' },
{ path: 'employee/daftar-karyawan/import', … resource: 'employee.import' },
{ path: 'employee/daftar-karyawan/detail/:id', … resource: 'employee' },
{ path: 'employee/daftar-karyawan/:id/ubah', … resource: 'employee' },
{ path: 'employee/pengelolaan', … resource: 'employee.movement' },
{ path: 'employee/group-karyawan', … resource: 'employee.grouping' },
{ path: 'employee/kelompok-kerja', … resource: 'employee.workgroup' },
{ path: 'employee/kontrak-kerja', … resource: 'employee.contract' },
{ path: 'employee/kontrak-kerja/import', … resource: 'employee.contract.import' },
{ path: 'employee/kompensasi', … resource: 'employee.compensation' },
{ path: 'employee/gaji-karyawan', … resource: 'employee.salary' },
{ path: 'employee/gaji-karyawan/detail/:id', … resource: 'employee.salary' },
{ path: 'employee/gaji-karyawan/import', … resource: 'employee.salary.import' },
```

Aturan tambahan: segmen tetap 3–5, kebab-case, satu halaman satu folder,
komponen khas halaman di `components/` folder yang sama.

### 8.2 Halaman

| Item | Halaman | Isi |
|---|---|---|
| 1 | `daftar-karyawan/index.vue` | Pita tab work base + tab "Penempatan"; kartu statistik; grid karyawan (kartu/tabel) dengan pencarian, filter bagian/status; tombol Tambah/Impor/Ekspor |
| 1 | `…/tambah` | Wizard 4 langkah: Data Pribadi → Kepegawaian → Keluarga → Ringkasan; satu permintaan |
| 1 | `…/:id/ubah` | Form identitas + profil |
| 1 | `…/detail/:id` | Kepala profil (foto, status) + tab Profil/Keluarga/Dokumen/Riwayat Kerja (tab lain menyusul) |
| 1 | `…/import` | Unduh templat, unggah, pratinjau dua fase, hasil per baris |
| 2 | `pengelolaan/index.vue` | Pita work base, tabel 5 kolom (kode, nama, status kepegawaian, status keluar, status kontrak), pencarian, urut server, aksi Pengakhiran, klik baris → profil |
| 3 | `group-karyawan/index.vue` | Pita work base + pita tab dimensi; papan kanban; cari; tampilkan nonaktif; bulk pindah; panel Pengaturan Grouping (grup & tab) |
| 4 | `kelompok-kerja/index.vue` | Dua tab: Bagian, Pekerjaan; papan kanban; filter work base + cari; staging + konfirmasi; modal ganti nama |
| 5 | `kontrak-kerja/index.vue` (+`import`) | Pita work base; kartu statistik (total, belum ada kontrak, segera berakhir, berakhir); filter tipe/status; tabel karyawan + kontrak terbaru; modal Kelola (riwayat + form); cetak; impor |
| 6 | `kompensasi/index.vue` | Pita work base + pemilih periode; kartu statistik; tabel kontrak berakhir + nominal/potongan; batch chips; buat/ubah batch; tandai dibayar; cetak/ekspor |
| 7 | `gaji-karyawan/index.vue` (+`detail`, `import`) | Pita work base; pencarian + filter jenis perubahan; tabel karyawan dengan gaji terbaru atau "Belum diisi"; form gaji; riwayat; impor/ekspor |

### 8.3 Komponen yang ditambahkan

| Komponen | Untuk item | Catatan |
|---|---|---|
| `WorkBaseTabs` + `stores/workBase.js` | 1 | Pita tab work base, aktif di `?tab=CODE`; dipakai 1,2,3,5,6,7 |
| `UiTabs` | 1 | Pita tab konten (profil, kelompok kerja, pengaturan) |
| `UiStepper` | 1 | Wizard tambah karyawan |
| `UiFileInput` | 1 | Foto & dokumen; pratinjau, batas ukuran |
| `UiImportWizard` + `UiImportPreviewTable` | 1,5,7 | Unduh templat → unggah → pratinjau → simpan |
| `UiKanban` + `UiKanbanColumn` | 3,4 | Papan seret-lepas dengan staging, pilih banyak |
| `UiDrawer`/offcanvas | 3 | Pengaturan Grouping & tab |
| `UiBulkBar` | 3,4 | Bilah aksi saat banyak baris dipilih |
| `UiMoneyInput` | 6,7 | Input rupiah dengan format ribuan |
| `UiPrintFrame` | 5,6 | Bingkai cetak HTML + CSS print |

Komponen baru didaftarkan di `components/index.js`, tanpa `fetch`, gaya dari
`styles/components.css`; teks tampil Bahasa Indonesia.

### 8.4 Perilaku UI yang mengikat

- **Izin**: menu/route tanpa V → 403 atau tidak tampil; tombol memakai
  `UiActionButton` (`resource` + `action`) sehingga disabled + tooltip bila bit
  tidak ada.
- **Drag & drop**: selalu staging di klien; database hanya berubah setelah
  "Simpan Perubahan" + dialog konfirmasi yang menyebut jumlah dan tujuan.
- **Konfirmasi**: aksi merusak (hapus, arsip, terminasi, tutup kontrak,
  pindah massal) memakai `UiConfirmDialog` dengan kalimat akibat.
- **Angka**: uang diformat `Rp 2.595.368` di tampilan, dikirim sebagai desimal
  tanpa pemisah; kosong ≠ 0.
- **Tanggal**: `dd MMM yyyy` di tampilan, `YYYY-MM-DD` di API.
- **Papan**: scroll horizontal memakai pola pita `sticky` seperti aplikasi
  lama; kolom kosong tetap ditampilkan.
- **Pita tab work base** selalu tampil walau instalasi hanya punya satu work
  base (keputusan lama), dan tab aktif hidup di URL.

### 8.5 Profil karyawan

Kepala: foto, nama, kode, status kepegawaian, work base/bagian/jabatan
berjalan, tombol Ubah, Pengakhiran, dan (bila boleh) Pergerakan.

Tab dimuat malas (satu permintaan per tab) dan hanya dirender bila resource-nya
V. Tab bertambah per item; halaman tidak dirombak, hanya menambah entri tab.

---

## 9. Urutan kerja per item

Setiap item dikerjakan dengan pola yang sama:

1. Review bagian ini (tujuan, keputusan, berkas, kriteria).
2. Konfirmasi keputusan yang masih terbuka untuk item itu.
3. Implementasi: migrasi → backend → frontend → tes.
4. Bukti: tes unit, smoke API, smoke UI, pemeriksaan data.
5. Perbarui §12 dan tambah bagian di `verifikasi.md`.
6. **Berhenti dan tunggu instruksi item berikutnya.**

### Item 1 — Daftar Karyawan

**Status:** ✅ selesai 4 Desember 2026 — migrasi `0120`, backend `modules/core/employee`,
halaman daftar/tambah/ubah/profil/impor/penempatan, smoke API 48 pemeriksaan, smoke UI
6 halaman. Bukti: [`verifikasi.md`](verifikasi.md) §15.

**Tujuan:** daftar karyawan per work base, penempatan awal, profil, keluarga,
dokumen, impor/ekspor, tambah/ubah.

**Prasyarat:** tidak ada (item pertama). Migrasi `0120`.

**Langkah:**

1. Migrasi `0120`: bangun ulang `employees`, `employee_profiles`,
   `employee_work_histories`; buat `employee_families`, `employee_documents`,
   `employee_terminations`; impor data lama; perbaikan M1; FK akun.
2. Backend: daftar + filter + sort + statistik; detail; tambah (satu
   transaksi: karyawan + profil + penempatan awal + keluarga); ubah; arsip
   dengan delete guard; opsi.
3. Backend: keluarga & dokumen CRUD; unggah foto/dokumen; unduh ber-izin;
   papan penempatan (baca + simpan penempatan pertama).
4. Backend: CSV templat/pratinjau/impor/ekspor; uji injeksi CSV dan validasi.
5. Frontend: `WorkBaseTabs`, `UiTabs`, `UiStepper`, `UiFileInput`,
   `UiImportWizard`; halaman daftar, tambah, ubah, detail, impor; menu.
6. Tes + smoke.

**Aturan kunci:** §7.4.A butir 1–2, 6; daftar per work base memakai
**penempatan terakhir** (termasuk yang sudah berakhir) agar karyawan resign
tetap terbaca di bukunya, sedangkan papan penempatan hanya memuat karyawan
tanpa work base; kode otomatis; NIK 16 digit; arsip ditolak bila ada turunan;
kolom dashboard tetap.

**Kriteria selesai:**

- 241 karyawan dapat ditemukan (lewat daftar per work base atau papan
  penempatan); hitungan per work base sama dengan SQL acuan.
- Tambah karyawan menghasilkan tepat satu baris di `employees`, `profiles`,
  dan `work_histories` (transaksi; tidak ada baris yatim saat salah satu
  gagal).
- Keluarga & dokumen tersimpan; dokumen tidak dapat diakses tanpa sesi/izin.
- Impor 10 baris valid menulis semuanya; 1 baris tidak sah membatalkan semua
  dan menyebut barisnya.
- Papan penempatan menolak karyawan yang sudah punya work base.
- Dashboard (KPI karyawan, ultah) tetap identik sebelum/sesudah migrasi.

**Bukti:** `go test ./...`, `employee-smoke.ps1`, `employee-ui-smoke.mjs`,
perbandingan hitungan sebelum/sesudah migrasi dicatat di `verifikasi.md`.

**Catatan implementasi (4 Desember 2026):**

- `0120` memindahkan empat tabel lama ke `legacy_*`, menyalin 241 karyawan,
  241 profil, 318 periode kerja, 211 keluarga, dan 26 terminasi (16 disetujui
  setelah baris terhapus dikecualikan). Sembilan periode ganda diperbaiki:
  periode lebih lama ditutup sehari sebelum periode berikutnya.
- `employees.user_id` dibuang; tautan akun memakai `users.employee_id` yang
  diberi foreign key.
- Impor/ekspor memakai **CSV UTF-8** bertemplat; `.xlsx` tetap ditunda (D2).
  Pratinjau dilakukan tanpa state di server, dan simpan bersifat
  **semua-atau-tidak sama sekali**.
- Wizard tambah mengirim satu permintaan untuk karyawan + profil + penempatan
  + keluarga; foto diunggah menyusul setelah karyawan punya ID (satu permintaan
  tambahan). Bila unggah foto gagal, karyawan tetap tersimpan dan pengguna diberi
  tahu — bukan dibatalkan diam-diam.
- `UiImportWizard` generik belum dibuat; halaman impor memakai `UiFileInput` +
  tabel pratinjau sendiri. `UiTabs`, `UiStepper`, `UiFileInput`, dan
  `stores/workBase.js` dibuat dan dipakai ulang item berikutnya.
- Daftar memakai **penempatan terakhir** (termasuk yang sudah berakhir), jadi
  karyawan resign tetap terbaca di bukunya; papan penempatan hanya memuat
  karyawan yang belum pernah punya work base.
- Berkas foto/dokumen disimpan di `storage/private/…`; `/storage/private/*`
  ditolak dan unduhan lewat endpoint ber-izin.

---

### Item 2 — Pengelolaan Karyawan

**Tujuan:** mencatat pergerakan dan pengakhiran, serta menyajikan daftar
manajemen per work base.

**Prasyarat:** item 1 (tabel & profil).

**Langkah:**

1. Backend: daftar manajemen (5 kolom + status kontrak/terminasi), urut server.
2. Backend: pergerakan 6 jenis; penutupan periode; pengangkatan menutup
   kontrak; koreksi periode; pembatalan periode.
3. Backend: terminasi + persetujuan/penolakan + pembatalan; efek ke
   `employees.is_active` dan kontrak.
4. Frontend: halaman pengelolaan, modal pengakhiran, tombol pergerakan di tab
   Riwayat Pekerjaan, timeline riwayat.
5. Tes + smoke.

**Aturan kunci:** §7.4.A butir 3–8, §7.4.B.

**Kriteria selesai:**

- Satu karyawan selalu punya ≤1 periode terbuka (constraint menolak pelanggaran).
- Mutasi/promosi/demosi/rotasi/transfer/pengangkatan menghasilkan periode baru
  yang benar; tanggal/`change_reason`/bidang sesuai jenis.
- Pengangkatan tanpa pasangan status+kontrak ditolak 422; dengan pasangan,
  kontrak berjalan tertutup.
- Terminasi `pending` tidak mengubah data; setelah `approved`, periode tertutup,
  karyawan nonaktif, dan terminasi kedua ditolak.
- Total karyawan aktif setelah migrasi = 225 (16 nonaktif) dan tidak berubah
  karena item ini.
- Riwayat tidak dapat dibuat tumpang tindih lewat API mana pun.

**Bukti:** tes aturan + `employee-management-smoke.ps1` + UI smoke.

**Catatan implementasi (27 Desember 2026):**

- Spesifikasi rinci yang disetujui: [`docs/modul-karyawan/pengelolaan-karyawan.md`](modul-karyawan/pengelolaan-karyawan.md)
  (K1–K8 memakai default).
- **K1:** pengakhiran langsung efektif (`approval_status = 'approved'`), tanpa
  antrean persetujuan; endpoint approve/reject dan pemakaian
  `employee.termination.approve` tidak dibuat.
- **K2:** `end_date` periode saat pengakhiran = akhir `pay_periods` yang memuat
  tanggal efektif (fallback akhir bulan); `actual_end = effective_date`;
  `employment_status`/`change_reason` diisi `termination_type`.
- **K3:** pengangkatan/demosi/rekrut ulang menulis kontrak baru dan menutup
  kontrak lama; pengakhiran menandai kontrak berjalan `terminated`
  (`is_latest` tetap 1); batal pengakhiran memulihkan status kontrak.
- **K4:** koreksi (`PUT /employees/{id}/work-histories/{hid}`) dan hapus periode
  (`DELETE`) memakai izin `employee.movement` U/D; rekrutmen baru, tambah
  periode lampau (`historical`), dan inline edit cepat ditunda.
- **K5:** tanpa kolom `periode_aktif`; periode terbuka = `end_date IS NULL`.
- **K6:** lima tombol pengakhiran di UI (Resign, PHK, Pensiun, Habis Kontrak,
  Meninggal); `other` tetap diterima API.
- **K7:** migrasi `0122_employee_management.sql` menambah
  `employee_terminations.previous_employment_status` dan mengganti unique
  index pengakhiran approved menjadi per periode kerja (`work_history_id`)
  agar pengakhiran setelah rekrut ulang tidak tertahan index lama.
- **K8:** `salary_grades` ditambahkan di `/core/employees/form-options`.
- Endpoint tambahan dari analisis aplikasi lama: `POST /employees/{id}/rehire`
  dan `GET /core/employee-terminations`; daftar manajemen
  `GET /core/employees/management` memakai filter periode terakhir di work base
  (dalam akses akun), pencarian, urut whitelist, dan paginasi server.
- Bukti: [`verifikasi.md`](verifikasi.md) §19 (`employee-management-smoke.ps1`
  43 OK; `employee-management-ui-smoke.mjs` 10 OK).

---

### Item 3 — Group Karyawan

**Tujuan:** papan pengelompokan karyawan per dimensi, untuk filter modul lain.

**Prasyarat:** item 1 (karyawan & penempatan).

**Langkah:**

1. Migrasi `0121`: tabel grup/anggota/tab + kategori referensi; impor
   24/625/4; perbaikan M6–M7.
2. Backend: papan (karyawan + grup + tab + filter whitelist), bulk update
   transaksional, CRUD grup, CRUD tab.
3. Frontend: `UiKanban`, `UiBulkBar`, `UiDrawer`; halaman papan; panel
   pengaturan grup/tab.
4. Tes + smoke.

**Kriteria selesai:**

- 24 grup dan 625 keanggotaan lama terbaca; 216 karyawan punya grup.
- Setiap karyawan maksimal satu keanggotaan aktif per kategori (dibuktikan
  dengan percobaan kedua yang ditolak).
- Bulk update 50 karyawan: semua tersimpan atau tidak satu pun; ringkasan
  jumlah benar.
- Melepas anggota menutup keanggotaan dan karyawan pindah ke "Belum Ada Grup".
- Filter tab hanya menerima kunci whitelist; kunci asing 422.
- Karyawan nonaktif tetap tampil dan dapat dirapikan.

**Bukti:** tes + `employee-grouping-smoke.ps1` + UI smoke.

---

### Item 4 — Kelompok Kerja

**Tujuan:** menata bagian/pekerjaan dan penempatan karyawan lewat papan, dengan
jejak pergerakan.

**Prasyarat:** item 1 & 2 (periode kerja), Data Master bagian/jabatan.

**Langkah:**

1. Migrasi `0123`: katalog + matriks izin `employee.workgroup`.
2. Backend: baca papan (bagian, pekerjaan, work base, karyawan); pindah
   pekerjaan antar bagian; pindah karyawan antar pekerjaan; ganti nama.
3. Frontend: `UiKanban` dipakai ulang; dua tab; staging + konfirmasi.
4. Tes + smoke.

**Kriteria selesai:**

- Papan menampilkan seluruh bagian/pekerjaan (termasuk yang kosong dan
  "Tanpa Bagian"/"Pekerjaan Tidak Aktif").
- Memindah pekerjaan mengubah `positions.department_id` **dan** mencatat
  periode baru untuk karyawan yang menjabatnya; tanggal = hari ini.
- Memindah karyawan mengubah jabatan (dan bagian mengikuti jabatan) tanpa
  mengubah work base.
- "Belum Berposisi" tidak bisa jadi tujuan.
- Pengguna tanpa `employee.movement` C melihat papan tetapi tidak bisa
  menggeser (tombol disabled + backend 403).
- Ganti nama tidak mengubah kode dan tercatat di audit.

**Bukti:** tes + `employee-workgroup-smoke.ps1` + UI smoke.

---

### Item 5 — Kontrak Kerja

**Tujuan:** daftar kontrak per work base, riwayat per karyawan, impor, cetak.

**Prasyarat:** item 1–2.

**Langkah:**

1. Migrasi `0124`: bangun ulang kontrak, backfill work history, hitung ulang
   `is_latest`/status.
2. Backend: daftar + statistik + filter; riwayat; CRUD; expired; cetak HTML;
   impor/ekspor CSV.
3. Frontend: halaman daftar, modal Kelola, form, pratinjau cetak, halaman impor,
   tab Kontrak di profil.
4. Tes + smoke.

**Kriteria selesai:**

- 624 kontrak terbaca; setelah perhitungan ulang ada 159 karyawan dengan
  tepat satu `is_latest` (153 sebelumnya, 6 diperbaiki).
- PKWT/harian tanpa `end_date` ditolak; PKWTT dengan `end_date` ditolak.
- Kontrak tumpang tindih ditolak 409/422 dengan pesan yang jelas.
- Status daftar: jumlah aktif/segera/berakhir sesuai tanggal hari ini
  (termasuk 25 kontrak yang statusnya basi).
- `work_history_id` terisi untuk kontrak yang periodenya dapat ditemukan;
  sisanya NULL dan dapat dihubungkan lewat form.
- Cetak menampilkan identitas cabang + tanda tangan; tanpa izin cetak → 403.

**Bukti:** tes + `employee-contract-smoke.ps1` + UI smoke.

---

### Item 6 — Kompensasi

**Tujuan:** mencatat dan membayar kompensasi kontrak PKWT per periode,
berkelompok batch.

**Prasyarat:** item 5 (kontrak & tanggal berakhir).

**Langkah:**

1. Migrasi `0125`: batch + kompensasi; impor 110; pemetaan label; izin
   cetak/ekspor.
2. Backend: daftar kandidat per periode + statistik; upsert nominal; batch
   CRUD; tandai bayar/batal; cetak/ekspor.
3. Frontend: halaman, pemilih periode, batch chips, modal grup, cetak.
4. Tes + smoke.

**Kriteria selesai:**

- Untuk periode uji, daftar kandidat = kontrak PKWT yang berakhir dalam
  rentang periode dan penempatannya di work base pada awal periode.
- Satu kontrak hanya punya satu kompensasi (duplikat ditolak).
- Membayar batch membekukan nominal dan mengisi `paid_at` semua anggota.
- Menghapus batch melepas anggota tanpa menghapus nominal.
- 110 kompensasi lama terbaca dengan batch hasil pemetaan; label tak dikenal
  tetap tampil.
- Cetak/ekspor hanya untuk pemegang izin aksi; total batch benar.

**Bukti:** tes + `employee-compensation-smoke.ps1` + UI smoke.

---

### Item 7 — Gaji Karyawan

**Tujuan:** menulis dan menelusuri gaji karyawan (8 komponen) per tanggal
efektif, impor/ekspor.

**Prasyarat:** item 1 (karyawan), item 2 (periode kerja untuk filter).

**Langkah:**

1. Migrasi `0126`: bangun ulang/impor `employee_salaries`; izin ekspor.
2. Backend: daftar per work base (termasuk "Belum diisi"), riwayat, CRUD,
   impor/ekspor CSV.
3. Frontend: `UiMoneyInput`; halaman daftar, form, detail riwayat, impor; tab
   Gaji di profil.
4. Tes + smoke.

**Kriteria selesai:**

- 211 record lama terbaca; 20 karyawan aktif tanpa gaji tampil "Belum diisi"
  (bukan Rp 0).
- Menyimpan record baru menutup record lama dan menjaga satu `is_latest` per
  karyawan.
- Total = jumlah 8 komponen; nilai negatif ditolak.
- Riwayat tidak tumpang tindih; koreksi tanggal yang membuat tumpang tindih
  ditolak.
- Impor menolak berkas dengan karyawan tidak dikenal (422 + daftar baris) dan
  tidak menulis sebagian.
- Ekspor mengikuti filter aktif dan hanya untuk pemegang izin ekspor.

**Bukti:** tes + `employee-salary-smoke.ps1` + UI smoke.

---

## 10. Verifikasi

### 10.1 Per item

| Jenis | Isi |
|---|---|
| Tes unit | Aturan murni: rantai periode, status kontrak, rantai gaji, keanggotaan per kategori, validasi CSV, whitelist filter/sort |
| Tes handler | 403 tanpa izin (V/C/U/D), 422 validasi, 409 konflik, 404, transaksi gagal tidak menulis |
| Tes guard | Setiap route punya resource+bit (pindai tabel route) dan tidak ada mutasi memakai bit V |
| Smoke API | `scripts/verify/employee-*-smoke.ps1` (cookie sesi bertanda tangan, tanpa kata sandi) |
| Smoke UI | `scripts/verify/employee-ui-smoke.mjs` (login nyata, browser port debug 9222, `web/dist` terbaru) |
| Data | Bandingkan jumlah baris & nilai agregat lama vs baru; cek invarian (satu periode terbuka, satu kontrak/gaji terbaru) |
| Regresi | Dashboard, organisasi, kalender, IAM tetap lulus smoke lamanya |

### 10.2 Perintah baku

```powershell
cd api; go test ./...; go vet ./...
cd web; npm run build
go run ./cmd/routedump    # periksa resource+bit setiap route

pwsh scripts/verify/employee-smoke.ps1
pwsh scripts/verify/employee-management-smoke.ps1
pwsh scripts/verify/employee-grouping-smoke.ps1
pwsh scripts/verify/employee-workgroup-smoke.ps1
pwsh scripts/verify/employee-contract-smoke.ps1
pwsh scripts/verify/employee-compensation-smoke.ps1
pwsh scripts/verify/employee-salary-smoke.ps1
```

Smoke UI dijalankan dengan browser headless yang sudah disiapkan
(`tmp/edge-profile`, port 9222) seperti smoke modul sebelumnya.

### 10.3 Pemeriksaan integritas setelah migrasi

Jalankan pemeriksaan yang tabelnya sudah ada (kontrak setelah item 5, gaji
setelah item 7). Semua query harus mengembalikan 0 baris, kecuali disebut lain.

```sql
-- satu periode terbuka per karyawan (harus 0 baris)
SELECT employee_id, COUNT(*) FROM employee_work_histories
WHERE deleted_at IS NULL AND end_date IS NULL GROUP BY employee_id HAVING COUNT(*) > 1;

-- satu kontrak terbaru per karyawan (harus 0 baris)
SELECT employee_id, COUNT(*) FROM employee_contracts
WHERE deleted_at IS NULL AND is_latest = 1 GROUP BY employee_id HAVING COUNT(*) > 1;

-- satu gaji terbaru per karyawan (harus 0 baris)
SELECT employee_id, COUNT(*) FROM employee_salaries
WHERE deleted_at IS NULL AND is_latest = 1 GROUP BY employee_id HAVING COUNT(*) > 1;

-- tidak ada referensi yatim
SELECT COUNT(*) FROM employee_work_histories w
LEFT JOIN work_bases b ON b.id = w.work_base_id WHERE b.id IS NULL;
```

Angka acuan setelah migrasi: karyawan 241 (225 aktif), profil 241, periode 318
(235 terbuka, 226 karyawan), kontrak 624 (159 karyawan punya tepat satu
terbaru), keluarga 211, terminasi 16 disetujui, gaji 211, kompensasi 110, grup
24 / anggota 625 / tab 4.

---

## 11. Risiko & mitigasi

| Risiko | Dampak | Mitigasi |
|---|---|---|
| Tabel dibangun ulang merusak dashboard/payroll | Angka produksi hilang | Pertahankan nama kolom & ID; regresi dashboard tiap item; `legacy_*` disimpan sampai F4 stabil |
| 9 periode ganda & 6 kontrak tanpa terbaru | "Penempatan terakhir" salah | Perbaikan deterministik di migrasi + uji invarian setelah migrasi |
| Status kontrak/terminasi basi | Daftar menyesatkan | Status dihitung dari tanggal; job tidak diperlukan |
| Group Karyawan disalahartikan sebagai tim kerja | Item 3/4 salah bangun | D5 dikonfirmasi sebelum item 3; istilah ditulis di §2.3 |
| Bulk update setengah jalan | Keanggotaan tidak konsisten | Satu transaksi semua-atau-tidak; ringkasan per baris |
| Impor menulis sebagian | Data ganda | Pratinjau + validasi ulang saat simpan + transaksi tunggal |
| Berkas sensitif terbuka | Kebocoran KTP/kontrak | Berkas privat + endpoint ber-izin + uji akses tanpa sesi |
| Izin baru lupa di matriks | Menu/tombol hilang atau terlalu terbuka | Migrasi izin per item + `routedump` + uji 403 per role |
| Refactor besar sekaligus | Sulit ditinjau, risiko regresi | Satu item per sesi, diff kecil, bukti per item |
| Data lama kotor menghambat | Pekerjaan berhenti | Perbaikan terkontrol + laporan baris yang diubah di `verifikasi.md` |

---

## 12. Status item

| # | Item | Status | Migrasi | Bukti |
|---|---|---|---|---|
| 1 | Daftar Karyawan | ✅ selesai 4 Des 2026 | `0120` | `verifikasi.md` §15 |
| 2 | Pengelolaan Karyawan | ✅ selesai 27 Des 2026 | `0122` | `verifikasi.md` §19 |
| 3 | Group Karyawan | ⬜ belum | `0121` | — |
| 4 | Kelompok Kerja | ⬜ belum | `0123` | — |
| 5 | Kontrak Kerja | ⬜ belum | `0124` | — |
| 6 | Kompensasi | ⬜ belum | `0125` | — |
| 7 | Gaji Karyawan | ⬜ belum | `0126` | — |

Legenda: ⬜ belum · 🟡 dikerjakan · ✅ selesai (bukti ada di `verifikasi.md`).

**Cara memperbarui:** setelah satu item selesai, ubah barisnya menjadi ✅,
tambahkan bagian baru di `verifikasi.md` (tanggal, perintah, hasil, deviasi),
lalu berhenti.

---

## 13. Yang harus dikonfirmasi sebelum item 1 dimulai

Cukup empat hal; sisanya boleh mengikuti default:

1. **D1** — "Pengelolaan Gaji" memang di luar tujuh item? (usulan: di luar)
2. **D2** — impor/ekspor CSV diterima untuk item 1? (usulan: ya, xlsx ditunda)
3. **D3** — hapus karyawan = arsip dan kode tidak dipakai ulang? (usulan: ya)
4. **D5** — "Kelompok Kerja" = papan struktur seperti aplikasi lama? (usulan:
   ya, bukan tabel tim kerja baru)

Bila keempatnya disetujui, item 1 dapat dimulai tanpa mengubah plan ini.

**Keputusan yang dipakai item 1 (4 Desember 2026):** D1 di luar cakupan,
D2 CSV, D3 arsip, D4 satu periode terbuka, D5 papan struktur. D6–D12 belum
disentuh karena item yang memerlukannya belum dikerjakan.
