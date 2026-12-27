# Dokumen Pembuatan — Submenu Pengelolaan Karyawan

**Tanggal:** 27 Desember 2026
**Status:** disetujui 27 Desember 2026 (semua default K1–K8 dipakai); bukti implementasi di [`docs/verifikasi.md`](../verifikasi.md) §19.
**Acuan:**
- Rencana keseluruhan: [`docs/rencana-karyawan.md`](../rencana-karyawan.md), terutama §7.4.A/B, §8, §9 Item 2.
- Aplikasi lama: `D:\hris-goserver`
  - `web/src/Pages/Admin/Employees/PengelolaanKaryawan/Index.vue`
  - `Components/ModalPengakhiran.vue`, `ModalRekrutUlang.vue`, `ModalPergerakan.vue`
  - `web/src/Pages/Admin/Employees/Karyawan/Components/TabRiwayatKerja.vue`, `ModalKoreksiPeriode.vue`
  - `web/src/Pages/Admin/Employees/Karyawan/Show.vue`
  - `internal/modules/employees/management_ordering.go`, `workhistory_service.go`, `workhistory_handlers.go`, `terminations.go`, `rehire.go`

---

## 1. Ringkasan

Submenu **Pengelolaan Karyawan** adalah pusat informasi satu work base untuk
siklus hidup karyawan: daftar karyawan beserta status kepegawaian, status
keluar, dan status kontraknya; pencatatan **pengakhiran**; **rekrut ulang**;
serta **pergerakan** dan koreksi **periode kerja** yang dijangkau dari tab
Riwayat Pekerjaan di profil karyawan.

Dokumen ini memuat hasil analisis aplikasi lama, keadaan aplikasi baru setelah
item 1 (Daftar Karyawan), pendekatan yang dipilih, desain data/backend/frontend,
urutan pengerjaan, dan kriteria bukti. **Keputusan yang masih terbuka ditulis
di §4; angka-angka di dokumen memakai usulan default sampai Anda memutuskan.**

---

## 2. Hasil analisis aplikasi lama

### 2.1 Halaman `/admin/employees/pengelolaan-karyawan`

Bentuk halaman yang dikunci pemilik produk di aplikasi lama (`Index.vue`):

- **Pita tab work base** di atas (`?tab=CODE`); tab aktif disimpan di URL.
  Pindah tab mengosongkan pencarian dan memuat ulang dari halaman 1.
- **Penyaring hanya pencarian** (tanpa filter status): placeholder
  "Cari nama, kode, NIP, atau NIK…", debounce 300 ms, bekerja di server.
- **Tabel 5 kolom + Aksi**, semuanya dilayani server
  (`GET /api/v1/employees/management`):
  1. **Kode** — `employee_code`, bisa diurut.
  2. **Nama** — nama + baris kecil `NIP … · Jabatan`, bisa diurut.
  3. **Employee Status** — badge status kepegawaian dari periode terakhir;
     bila kosong tetapi karyawan punya pengakhiran, tampilkan badge jenis
     pengakhiran; bila tidak ada, "—". Bisa diurut.
  4. **Resign Status** — badge jenis pengakhiran + tanggal efektif, atau teks
     "Masih aktif". Tidak bisa diurut.
  5. **Kontrak Status** — badge tipe kontrak (dari periode terakhir), lalu
     penanda kontrak: `Habis` bila `end_date` lewat, `Berlaku` bila ada
     kontrak berjalan, `Belum ada berkas` bila tipe kontrak ada tetapi baris
     kontrak tidak ada, `Belum diunggah` bila keduanya tidak ada. Tidak bisa
     diurut.
  6. **Aksi** — dropdown **Pengakhiran** (Resign, PHK, Pensiun, Habis Kontrak,
     Meninggal) untuk karyawan aktif yang belum punya pengakhiran; tombol
     **Rekrut Ulang** (ikon) untuk karyawan nonaktif; tombol panah **Buka
     profil**.
- **Klik baris** pindah halaman ke profil karyawan, langsung di tab
  **Riwayat Pekerjaan** (`?tab=riwayat-kerja`). Bukan panel inline.
- **Paginasi dan pengurutan di server.** Urutan default di aplikasi lama
  memakai `no_urut` lalu nama; di aplikasi baru `no_urut` tidak dipakai
  (seluruhnya NULL), jadi default mengikuti daftar item 1 (`name`, lalu `id`).
- Pencarian mencakup nama, `employee_code`, NIP, NIK (pola `LIKE %…%`).
- Izin halaman lama: lihat `employee_movements`; tombol Pengakhiran memakai
  create `employee_movements`; tombol Rekrut Ulang membutuhkan view
  `employees` + create `employee_movements` + create `employee_contracts`.
- Aplikasi lama juga mengalihkan query lama `?work_base=CODE` menjadi
  `?tab=CODE`; di aplikasi baru URL halaman masih baru sehingga pengalihan ini
  tidak diperlukan.

### 2.2 Modal Pengakhiran (`ModalPengakhiran.vue`)

Satu modal dipakai untuk **lima** jenis pengakhiran; jenis ditentukan tombol
yang diklik (bukan pilihan di dalam modal).

- **Tanpa antrean persetujuan**: begitu disimpan, periode kerja langsung
  ditutup pada tanggal efektif dan karyawan menjadi nonaktif. Modal memperingatkan
  hal ini lebih dulu.
- Isian:
  - `termination_date` (tanggal keputusan, default hari ini, wajib);
  - `effective_date` (tanggal efektif/hari kerja terakhir, default besok,
    wajib; tidak boleh mendahului `termination_date`);
  - `reason` (alasan, wajib diisi di UI);
  - blok **Uang Pisah / Settlement**: `settlement_amount` (input rupiah
    berformat ribuan, dikirim angka), `settlement_notes`;
  - blok **Exit Clearance**: `clearance_asset`, `clearance_finance`,
    `clearance_it`, `clearance_notes`;
  - `is_eligible_for_rehire` (boleh dipekerjakan kembali).
- Jenis yang tersedia dari refereksi `termination_type`:
  `resign`, `fired`, `retirement`, `contract_end`, `death` (dan `other` ada di
  data referensi).
- Efek di backend lama (`recordTermination` + `recordTermination` service):
  dalam satu transaksi, mengunci karyawan, menolak bila karyawan sudah
  nonaktif (kecuali jalur perbaikan superadmin), mencari periode terakhir,
  memvalidasi tanggal efektif terhadap periode, lalu:
  - menutup periode: `end_date = akhir periode payroll yang memuat
    effective_date` (`pay_periods`; fallback akhir bulan), `actual_end =
    effective_date`, `employment_status = termination_type`,
    `change_reason = termination_type`, `notes = reason` atau
    `settlement_notes`;
  - menulis baris `employee_terminations` berstatus `approved` (dengan
    `approved_by`/`approved_at` = pencatat, `previous_employment_status`);
  - `employees.is_active = 0`.
- Aplikasi lama **tidak menutup baris kontrak** saat pengakhiran; status
  kontrak tetap dibaca dari tanggal (`is_expired`).
- Backend lama punya endpoint `PUT`, `POST …/approve`, `POST …/reject`,
  `DELETE`, tetapi alur UI Pengelolaan Karyawan tidak memakai antrean
  persetujuan; yang dipakai hanya `POST` dan `DELETE` (pembatalan).

### 2.3 Modal Rekrut Ulang (`ModalRekrutUlang.vue`)

- Tombol hanya muncul untuk karyawan **nonaktif**; syarat izin: create
  `employee_movements` + create `employee_contracts` + view karyawan.
- Prefill saat dibuka: mengambil periode terakhir karyawan
  (`GET …/work-histories`), mengisi base kerja, bagian, jabatan, status
  kepegawaian (hanya status aktif; bila status terakhir adalah status keluar,
  pakai status aktif periode sebelumnya), tipe kontrak, siklus payroll, grade
  gaji; `start_date` default **sehari setelah `end_date` periode terakhir atau
  hari ini, mana yang lebih lambat**.
- Isian: `start_date` (wajib), `work_base_id` (wajib), `employment_status`
  (wajib, status aktif), `contract_type` (wajib), `department_id`,
  `position_id`, `contract_duration_months` (wajib untuk PKWT), `contract_number`
  (opsional; kosong = otomatis), `payroll_cycle`, `salary_grade_id`, `notes`.
- Efek backend lama (`recordRehire`), satu transaksi:
  - karyawan harus nonaktif; periode terakhir harus ada dan sudah ditutup
    (`end_date` terisi); `start_date` harus setelah `end_date` periode terakhir;
  - `employment_status` harus status aktif (bukan status keluar); tanpa
    tumpang tindih dengan periode lain;
  - membuat periode kerja baru: `change_reason = 'rehire'`,
    `tenure_start_date = start_date` (masa kerja dihitung ulang),
    `end_date`/`actual_end` NULL, field penempatan diwarisi dari periode
    terakhir bila tidak dikirim;
  - membuat kontrak baru: semua kontrak lama `is_latest = 0`; kontrak baru
    `is_latest = 1`, `status = 'active'`, `start_date` = tanggal mulai, `end_date`
    = tanggal mulai + durasi (bila durasi diisi; aturan bulan sama, hari
    dipotong ke hari terakhir bulan tujuan), `version = max + 1`, nomor otomatis
    `AUTO-<kode-karyawan>-<YYYYMMDD>` (suffix `-2`, `-3`, … bila bentrok) bila
    nomor kosong;
  - `employees.is_active = 1`. Pengakhiran dan periode lama tetap sebagai
    riwayat.

### 2.4 Pergerakan & Riwayat Pekerjaan (`ModalPergerakan.vue`, `TabRiwayatKerja.vue`)

Tombol pergerakan ada di **tab Riwayat Pekerjaan pada halaman profil**, bukan
di halaman Pengelolaan Karyawan. Enam tombol:

| Tombol | `change_reason` dikirim | Bidang khas |
|---|---|---|
| Promosi | `promotion` | bagian, jabatan |
| Demosi | `demotion` | bagian, jabatan, status + tipe kontrak (turun tangga) |
| Mutasi | `transfer` | bagian, jabatan |
| Rotasi | `rotation` | bagian, jabatan |
| Transfer | `transfer` | work base tujuan (bagian/jabatan tidak berubah) |
| Pengangkatan | `appointment` | status + tipe kontrak (naik tangga); bagian/jabatan opsional |

- **Mutasi dan Transfer** sama-sama tersimpan `change_reason = 'transfer'`;
  yang membedakan adalah bidang yang berubah.
- **Tangga Pengangkatan/Demosi** (dihitung di UI dari `employee.placement`):
  - Magang/Utusan → Kontrak (PKWT);
  - Kontrak + Harian Lepas → Kontrak (PKWT) (satu langkah);
  - Kontrak + PKWT → Tetap (PKWTT);
  - Kontrak + tipe kosong → tawarkan Kontrak (PKWT) atau Tetap (PKWTT);
  - Tetap → tidak ada tujuan (tombol Pengangkatan nonaktif);
  - Demosi adalah kebalikannya: PKWTT → PKWT, PKWT → Harian Lepas.
- Modal: `effective_date` (default besok; untuk pengangkatan/demosi diisi
  sehari setelah `end_date` kontrak terakhir), `work_base_id` untuk Transfer,
  `department_id`/`position_id` untuk jenis lain, `status_tujuan` (pasangan
  status + tipe kontrak), `contract_duration_months` untuk tujuan PKWT,
  `notes`.
- Aturan backend lama (`recordMovement` + `replaceContract`):
  - karyawan harus aktif; `effective_date` wajib dan harus sah;
  - minimal satu perubahan bidang penempatan/status/kontrak;
  - tanggal berlaku harus setelah `start_date` periode berjalan (sama dengan
    `start_date` ditolak); bila periode berjalan sudah punya `end_date` dan
    `end_date < effective_date`, ditolak ("lakukan penempatan awal terlebih
    dahulu");
  - periode sebelumnya ditutup dengan `end_date = effective_date - 1`;
    periode baru mewarisi field yang tidak dikirim; bila periode lama punya
    `end_date` di masa depan yang ≥ `effective_date`, `end_date` itu diwariskan
    ke periode baru;
  - `tenure_start_date`: diwarisi untuk alasan yang meneruskan masa kerja
    (`transfer`, `promotion`, `demotion`, `rotation`, `restructuring`,
    `suspended`, `unpaid_leave`, `idle`, `appointment`); direset ke
    `effective_date` untuk `initial`, `rehire`, `no_status`;
  - tanpa periode sebelumnya, `recordMovement` membuat periode pertama
    (perilaku lama; di aplikasi baru titik masuk ini diarahkan ke penempatan
    awal — lihat §6.3);
  - **Pengangkatan/Demosi** wajib mengirim pasangan `employment_status` +
    `contract_type`; tanpa pasangan lengkap ditolak 422. Server juga memeriksa
    izin create kontrak. `replaceContract`:
    - menutup kontrak `is_latest = 1` milik karyawan: `end_date = min(effective
      - 1 hari, end_date lama)` tetapi tidak sebelum `start_date` kontrak,
      `status = 'expired'`, `is_latest = 0`;
    - `effective_date` non-superadmin harus sama dengan **sehari setelah
      `end_date` kontrak terakhir**;
    - membuat kontrak baru `is_latest = 1`, `status = 'active'`, tipe dari
      payload, `start_date = effective_date`, `end_date` = tanggal mulai +
      durasi bila diisi (durasi wajib untuk PKWT), nomor otomatis `AUTO-…`
      bila kosong, `version = max + 1`.
- Tab Riwayat Pekerjaan lama menampilkan tabel periode: Base Kerja, Jabatan,
  Bagian, Status, Tipe Kontrak, Siklus Payroll, Mulai, Berakhir, Actual End,
  Acuan Masa Kerja, Alasan, Periode Aktif, Aksi.
  - Di aplikasi lama, **superadmin** punya jalur perbaikan: Rekrutmen Baru
    (periode pertama, `change_reason = 'initial'`), Tambah Periode Lampau
    (`change_reason = 'historical'`), edit cepat (inline), Koreksi lengkap
    (`correctPeriod`), hapus periode (`deletePeriod`), dan sakelar manual
    `periode_aktif`.
  - HR biasa hanya mendapat tombol pergerakan; pembatalan pengakhiran tampil
    sebagai banner di tab ini (lihat §2.5).
- **Koreksi periode** (`correctPeriod`): field yang bisa dikoreksi adalah
  `work_base_id`, `department_id`, `position_id`, `employment_status`,
  `contract_type`, `payroll_cycle`, `salary_grade_id`, `change_reason`,
  `notes`, `start_date`, `end_date`, `tenure_start_date`; `actual_end` dan
  `periode_aktif` lewat jalur repair superadmin. Aturan:
  - `historical` tidak boleh dipilih lewat koreksi;
  - periode yang ditutup pengakhiran tidak boleh diubah `end_date`/`status`-nya;
  - status keluar tidak boleh ditulis lewat koreksi (hanya lewat pengakhiran);
  - selain `notes`, perubahan diblokir bila periode dirujuk terminasi,
    roster, kehadiran, atau pay record; tanggal tidak boleh tumpang tindih;
    celah tanggal diizinkan;
  - periode nonaktif tidak boleh dibuka kembali menjadi periode berjalan.
- **Hapus periode**: hanya periode terakhir (bukan punya penerus), tidak
  terbuka (`end_date` terisi), bukan satu-satunya periode karyawan, dan tidak
  punya turunan (terminasi/roster/kehadiran/payroll/gaji/hak komponen).
  Periode `historical` dikecualikan dari aturan penerus dan pemeriksaan turunan.
- **Periode aktif**: aplikasi lama menyimpan kolom boolean `periode_aktif` per
  periode. Aplikasi baru **tidak memiliki kolom ini**; skema baru memakai
  `end_date IS NULL` sebagai periode terbuka dengan unique index parsial
  `employee_work_histories_open_unique` (keputusan D4).

### 2.5 Pembatalan pengakhiran (banner di tab Riwayat Pekerjaan)

- Banner muncul bila pengakhiran terakhir masih berlaku untuk periode terakhir
  yang tertutup; tombol **Batalkan Pengakhiran** memakai izin update
  `employee_movements` dan konfirmasi.
- `cancelTermination`:
  - hanya pengakhiran **terakhir** yang bisa dibatalkan;
  - pengakhiran harus menunjuk periode yang masih ada;
  - tidak boleh ada periode penerus (mis. setelah rekrut ulang);
  - tanggal berakhir periode harus cocok dengan tanggal efektif pengakhiran;
  - tidak boleh menimbulkan tumpang tindih bila periode dibuka kembali;
  - membuka kembali periode (`end_date = NULL`, `actual_end = NULL`), memulihkan
    `employment_status` dari `previous_employment_status` (atau status aktif
    periode sebelumnya), soft-delete pengakhiran, dan `employees.is_active = 1`.

### 2.6 Respons daftar manajemen lama (`GET /api/v1/employees/management`)

- Wajib `work_base_id`; menolak work base tidak valid.
- Filter: periode **terbaru** karyawan (berdasarkan `start_date`, `id`)
  berada di work base itu; `deleted_at IS NULL`.
- Pencarian nama/kode/NIP/NIK; urutan whitelist: `employee_code`, `name`,
  `employment_status_label` (subquery status periode terakhir); arah `asc`/`desc`;
  default `no_urut`, `name`.
- Baris memuat field identitas, penempatan terakhir (status, tipe kontrak,
  jabatan, bagian, work base), `contract` terbaru (`is_latest = 1`), dan
  `termination` terakhir untuk karyawan yang **nonaktif** (setelah rekrut ulang
  `is_active = 1`, pengakhiran lama tidak lagi dikembalikan).
- Status kontrak lama dihitung `Habis` bila `end_date < hari ini`.

---

## 3. Keadaan aplikasi baru sekarang

Sudah ada dari item 1 (`docs/verifikasi.md` §15):

| Bagian | Berkas | Isi |
|---|---|---|
| Skema | `scripts/db/0120_employee_master.sql` | `employees`, `employee_profiles`, `employee_work_histories` (termasuk unique index periode terbuka), `employee_families`, `employee_documents`, `employee_terminations` (kolom approval & clearance, unique approved per karyawan) |
| Kontrak | `scripts/db/0005_legacy_tables.sql` | `employee_contracts` warisan; kolom yang ada sekarang: `id, uuid, employee_id, work_history_id, contract_type, contract_number, start_date, end_date, status, is_latest, notes, created_by, updated_by, created_at, updated_at, deleted_at` — **belum ada** `duration_months`/`version` (dibangun item 5) |
| Referensi | `scripts/db/0111_master_reference.sql` | `change_reason` (termasuk `rehire`, `appointment`, `promotion`, `demotion`, `rotation`, `transfer`), `contract_type`, `employment_status`, `payroll_cycle`, `termination_type`; **belum ada** `historical` |
| Izin | `scripts/db/0050_iam.sql` | `employee.movement` (full), `employee.termination` (full), `employee.termination.approve` (action update), `employee.contract` (full), plus matriks role superadmin/management/hrmanager |
| Backend | `api/internal/modules/core/employee/` | `employee.go` (router), `employees.go` (daftar/detail/opsi/statistik), `employees_write.go`, `profiles.go`, `families.go`, `files.go`, `importexport.go`, `placements.go`, `workhistories.go` (hanya baca) |
| Endpoint | `employee.go` | Daftar, statistik, opsi, form-options, papan & simpan penempatan awal, impor/ekspor, CRUD karyawan, foto, keluarga, dokumen, **GET `/employees/{id}/work-histories`** |
| Frontend | `web/src/pages/admin/employee/daftar-karyawan/` | Halaman daftar, tambah, ubah, detail (profil + tab Riwayat/Keluarga/Dokumen), impor, papan penempatan |
| Komponen | `web/src/components/` | `WorkBaseTabs`, `UiTabs`, `UiModal`, `UiDataTable` (server sort), `UiActionButton`, `UiConfirmDialog`, `UiStatusBadge`, `UiBadge`, `UiSelect`, `UiField`, dll. |
| Menu | `web/src/layouts/Admin/Sidebar.vue` | Grup **Karyawan** baru berisi **Daftar Karyawan** |

Yang belum ada dan menjadi isi item 2:

- Endpoint daftar manajemen dan seluruh tulis periode kerja/pengakhiran/rekrut
  ulang.
- Halaman `/admin/employee/pengelolaan` dan menu sidebar.
- Modal Pengakhiran, Rekrut Ulang, Pergerakan, Koreksi Periode.
- Aksi pengakhiran/pembatalan di profil dan tombol pergerakan di tab Riwayat.
- Kolom `previous_employment_status` di `employee_terminations`.
- Pengembalian `salary_grades` di `/core/employees/form-options` (opsional
  untuk grade gaji di modal rekrut ulang).

Catatan: `scripts/db/0121_employee_groups.sql` sudah ada di repo (dari commit
`706adf3`), jadi nomor migrasi berikutnya yang bebas untuk item 2 adalah
**`0122`**. Dokumen ini mengusulkan `0122_employee_management.sql`.

---

## 4. Pendekatan & keputusan yang perlu dikonfirmasi

### 4.1 Pendekatan

Tiga kemungkinan:

| Pendekatan | Isi | Trade-off |
|---|---|---|
| **A. Parity penuh aplikasi lama** | Bawa semua perilaku lama: `periode_aktif`, antrean approval yang ada di backend lama, jalur superadmin lengkap (rekrutmen baru, periode lampau, inline edit, repair), `end_date` akhir periode payroll | Paling mirip aplikasi lama, tetapi `periode_aktif` bertentangan dengan D4/skema baru, dan sebagian fitur itu justru tidak dipakai di halaman lama |
| **B. Rencana apa adanya** | Hanya endpoint di `rencana-karyawan.md` §7.3 Item 2: approval `pending → approved/rejected`, `end_date = effective - 1`, tanpa endpoint rekrut ulang khusus dan tanpa penulisan kontrak pada pengangkatan | Konsisten dengan rencana awal, tetapi tidak bisa memenuhi halaman lama (tombol Rekrut Ulang, kontrak baru pada pengangkatan/demosi) dan perilaku pengakhiran berbeda dari produk |
| **C. Hibrida (usulan)** | Ikuti **perilaku produk** halaman lama (daftar manajemen, pengakhiran langsung tanpa antrean, rekrut ulang, 6 pergerakan, koreksi/hapus, batal pengakhiran), tetapi pakai aturan teknis baru (PostgreSQL, izin V/C/U/D katalog baru, tanpa `periode_aktif`, status kontrak dihitung dari tanggal) | Diff lebih kecil dari A, halaman setara aplikasi lama, tidak membawa kolom mati |

**Rekomendasi: C (hibrida).** Detail keputusan yang masih terbuka ada di
§4.2. Bila Anda setuju dengan usulan default, bagan di §4.2 tidak perlu diubah.

### 4.2 Keputusan yang perlu dikonfirmasi

| # | Pertanyaan | Usulan default | Bila berbeda |
|---|---|---|---|
| **K1** | Alur pengakhiran: langsung efektif atau antrean persetujuan? | **Langsung efektif** seperti aplikasi lama: `POST` menulis `approval_status = 'approved'`, menutup periode, menonaktifkan karyawan. Endpoint approve/reject dan pemakaian `employee.termination.approve` tidak dibangun di item ini. | Bila antrean: `POST` menulis `pending`; butuh UI status & tombol setujui/tolak untuk role management; perubahan data baru terjadi setelah approve |
| **K2** | `end_date` periode saat pengakhiran | **Ikuti aplikasi lama**: `end_date` = akhir `pay_periods` yang memuat `effective_date`, fallback akhir bulan; `actual_end = effective_date`; `employment_status`/`change_reason` diisi `termination_type`. Menjaga kesinambungan dengan data hasil impor lama. | Bila mengikuti rencana lama (`end_date = effective_date − 1`), baris lama dan aturan periode jadi tidak seragam; perlu catat deviasi di `verifikasi.md` |
| **K3** | Kontrak pada pengangkatan/demosi/rekrut ulang/pengakhiran | **Pengangkatan/demosi/rekrut ulang menulis kontrak baru** (menutup `is_latest` lama, kontrak baru `is_latest = 1`) memakai kolom kontrak yang ada; **pengakhiran** menandai kontrak berjalan `status = 'terminated'` (tetap `is_latest = 1` karena tidak ada pengganti); **batal pengakhiran** mengembalikan status kontrak (`active`/`expired` sesuai tanggal). Kolom `duration_months`/`version` kontrak tetap menjadi lingkup item 5. | Bila menunggu item 5: pengangkatan/demosi hanya menutup kontrak lama tanpa membuat baris kontrak baru; halaman profil akan menampilkan kontrak lama sementara periode berjalan berbeda tipe |
| **K4** | Cakupan jalur perbaikan periode | **Koreksi penuh** (`PUT /core/employees/{id}/work-histories/{hid}`) + **hapus periode** (`DELETE`) + **batal pengakhiran** ikut item 2, memakai izin `employee.movement` U/D sesuai rencana, **bukan** khusus superadmin. Rekrutmen Baru, Tambah Periode Lampau (`historical`), dan inline edit cepat **ditunda** ke item berikutnya. | Bila harus setara aplikasi lama: tambah endpoint rekrutmen baru (`POST work-histories`), periode lampau (`POST …/historical` + referensi `historical`), dan batasi tulis manual ke role superadmin |
| **K5** | Kolom/flag `periode_aktif` | **Tidak dibawa.** Periode aktif = `end_date IS NULL`; satu periode terbuka per karyawan dijaga unique index (D4). Tabel profil tetap menampilkan "Periode Aktif" turunan `end_date`. | Bila harus membawa switch manual: perlu migrasi menambah kolom `periode_aktif` dan menyesuaikan unique index potongan |
| **K6** | Jenis pengakhiran di UI | **5 tombol** seperti aplikasi lama: Resign, PHK, Pensiun, Habis Kontrak, Meninggal. `other` tetap diterima API karena ada di referensi. | Bila ditambah tombol "Lainnya": tampilkan juga `other` di dropdown |
| **K7** | Kolom `previous_employment_status` di `employee_terminations` | **Ya**, lewat migrasi `0122`: menyimpan status periode sebelum ditimpa `termination_type`, agar pembatalan mengembalikan status yang benar. Bila kolom kosong (data lama), cari status aktif periode sebelumnya. | Tanpa kolom: selalu turunkan dari periode sebelumnya; lebih rapuh bila urutan riwayat diedit |
| **K8** | Grade gaji di modal Rekrut Ulang | Tampilkan bila user punya izin view `salary_grade`; tambahkan `salary_grades` (id, name) ke `/core/employees/form-options`. | Bila ditunda: sembunyikan field grade sampai modul gaji siap |

---

## 5. Desain data & migrasi

### 5.1 Migrasi `0122_employee_management.sql`

Isi minimal:

```sql
-- 0122 — Pengelolaan Karyawan: status sebelum pengakhiran untuk pembatalan.
ALTER TABLE employee_terminations
  ADD COLUMN IF NOT EXISTS previous_employment_status VARCHAR(30) NULL;

-- Rekrut ulang membuka siklus kerja baru sementara pengakhiran lama tetap
-- menjadi riwayat; keunikan pengakhiran approved dijaga per periode kerja.
DROP INDEX IF EXISTS employee_terminations_approved_unique;
CREATE UNIQUE INDEX IF NOT EXISTS employee_terminations_work_history_approved_unique
  ON employee_terminations (work_history_id)
  WHERE approval_status = 'approved' AND deleted_at IS NULL AND work_history_id IS NOT NULL;
```

- Tidak ada tabel baru; tabel periode, terminasi, dan kontrak sudah ada dari
  `0120`/`0005`.
- Tidak ada izin baru; katalog `0050` sudah memuat `employee.movement`,
  `employee.termination`, `employee.termination.approve`, `employee.contract`.
  Matriks role: superadmin penuh, hrmanager penuh (termasuk movement/termination),
  management hanya view + approve (tidak mendapat create/update/delete).
- Tidak ada referensi baru bila K4 default (tanpa `historical`).
- Migrasi idempoten (`IF NOT EXISTS`), aman untuk instalasi baru tanpa data
  `hris_go`.

### 5.2 Invarian yang dijaga database

| Invarian | Penjaga |
|---|---|
| Satu periode terbuka per karyawan | `employee_work_histories_open_unique` (partial unique `WHERE end_date IS NULL AND deleted_at IS NULL`) |
| Satu pengakhiran `approved` per periode kerja (bukan per karyawan — rekrut ulang membuka siklus baru) | `employee_terminations_work_history_approved_unique` (partial unique `WHERE approval_status = 'approved' AND deleted_at IS NULL AND work_history_id IS NOT NULL`) |
| Tidak ada periode tumpang tindih | Validasi transaksi `assertNoOverlap` pada setiap tulis (tidak ada constraint rentang di PostgreSQL) |
| Kontrak terbaru tunggal | Kode: semua kontrak lama `is_latest = 0` sebelum insert kontrak baru (item 5 akan menegakkan sepenuhnya) |

### 5.3 Tabel yang disentuh

| Operasi | `employee_work_histories` | `employee_terminations` | `employees` | `employee_contracts` | `pay_periods` |
|---|---|---|---|---|---|
| Pergerakan | tutup lama, buka baru | — | — | tulis untuk appointment/demotion | — |
| Pengakhiran | tutup periode terakhir | insert approved | `is_active=0` | `status=terminated` | baca |
| Batal pengakhiran | buka kembali | soft delete | `is_active=1` | status dikembalikan | — |
| Rekrut ulang | buka periode baru | — | `is_active=1` | tutup `is_latest` lama, insert baru | — |
| Koreksi periode | update baris | cek rujukan | — | cek `work_history_id` | — |
| Hapus periode | soft delete | cek rujukan | — | cek `work_history_id` | — |

`pay_periods` di skema baru sudah ada (tabel warisan `0005`); dipakai hanya
untuk menghitung `end_date` pengakhiran (K2).

---

## 6. Desain backend

### 6.1 Berkas

Semua di `api/internal/modules/core/employee/`:

```text
employee.go          # tambah route item 2 (sebelum /employees/{id})
management.go        # GET /employees/management
movements.go         # POST /employees/{id}/movements, POST …/rehire, aturan periode & kontrak
terminations.go      # GET/POST/PUT/DELETE terminasi, batal pengakhiran
workhistories.go     # perluas: PUT/DELETE periode, helper label/validasi
employee_test.go / management_test.go  # aturan murni (tanggal, tangga, validasi)
```

Tanggung jawab detail:

- `movements.go`: mesin periode (`recordMovement`, `replaceContract`,
  `recordRehire`), validasi tanggal/tumpang tindih, pewarisan field,
  `tenure_start_date`, penentuan akhir periode.
- `terminations.go`: `recordTermination`, `cancelTermination`,
  `periodEndFor`.
- `workhistories.go`: `correctPeriod`, `deletePeriod`, blocker checking.

Semua mutasi dalam **satu transaksi** (`deps.DB.BeginTx`) dan memanggil
`audit.Record` dengan `Module: "Employee"`, `ModelType` `employee_work_history`
/ `employee_termination` / `employee_contract`, `OldValues` dan `NewValues`.
Gunakan `SELECT … FOR UPDATE` pada karyawan/periode/kontrak seperti aplikasi
lama untuk mencegah balapan.

### 6.2 Daftar endpoint

Semua path di bawah prefix engine core (`/api/v1/core`).

| Metode | Path | Izin | Guna |
|---|---|---|---|
| GET | `/employees/management` | `employee.movement` V | Daftar manajemen per work base |
| GET | `/employees/{id}/work-histories` | `employee` V | **sudah ada**; dipakai modal & tab |
| POST | `/employees/{id}/movements` | `employee.movement` C (+ `employee.contract` C untuk appointment/demotion) | Catat pergerakan |
| POST | `/employees/{id}/rehire` | `employee.movement` C + `employee.contract` C | Rekrut ulang |
| PUT | `/employees/{id}/work-histories/{hid}` | `employee.movement` U | Koreksi periode |
| DELETE | `/employees/{id}/work-histories/{hid}` | `employee.movement` D | Hapus periode terakhir |
| GET | `/employees/{id}/terminations` | `employee.termination` V | Riwayat & pengakhiran berlaku (banner) |
| GET | `/employee-terminations` | `employee.termination` V | Daftar lintas karyawan (sesuai rencana §7.3; opsional filter `work_base_id`, `termination_type`, `approval_status`) |
| POST | `/employees/{id}/terminations` | `employee.termination` C | Catat pengakhiran |
| PUT | `/employee-terminations/{tid}` | `employee.termination` U | Koreksi data pengakhiran |
| DELETE | `/employee-terminations/{tid}` | `employee.termination` D | Batalkan pengakhiran |

Bila K1 memilih antrean persetujuan, tambah:
`POST /employee-terminations/{tid}/approve` dan `POST /employee-terminations/{tid}/reject`
dengan izin `employee.termination.approve` U. **Default (K1 langsung): tidak
dibangun.**

Path terminal tetap mengikuti rencana §7.3 (bukan path bersarang lama
`/employees/{id}/terminations/{tid}`), supaya konsisten dengan pengelolaan
resource; endpoint membuka terminasi lewat ID dan memeriksa kepemilikan
karyawan bila perlu.

### 6.3 Aturan bisnis

#### A. Daftar manajemen (`GET /employees/management`)

- Query wajib `work_base_id`; work base harus ada dan **berada dalam akses
  work base akun** (pakai `AllowedWorkBases`; beda dari aplikasi lama yang
  hanya memeriksa keberadaan).
- Filter baris: `e.deleted_at IS NULL` dan periode **terakhir** karyawan
  (subquery yang sama dengan daftar item 1: urut `(end_date IS NULL) DESC,
  start_date DESC, id DESC LIMIT 1`) memiliki `work_base_id = diminta`.
- `search` (maks 100 karakter): `name`, `employee_code`, `nip`, `nik` dengan
  `ILIKE` yang di-escape (`likePattern`).
- `sort` whitelist: `employee_code`, `name`, `employment_status_label`;
  selain itu default `name`. `direction`: `asc`/`desc`. Default urut:
  `e.name ASC, e.id ASC`. Pengurutan `employment_status_label` memakai
  subquery label status periode terakhir (label dari `reference_items` grup
  `employment_status`, fallback kode).
- Paginasi `page`/`per_page` (default 20, maks 100) memakai `readPagination`;
  meta `{page, per_page, total, last_page}`.
- Bentuk item:

```jsonc
{
  "id": 1,
  "employee_code": "EMP260001",
  "nip": "…",
  "name": "Nama",
  "is_active": true,
  "employment_status": "contract",
  "employment_status_label": "Kontrak",
  "employment_status_warna": "warning",
  "position": "Jabatan",
  "department": "Bagian",
  "work_base": { "id": 1, "code": "KSM", "name": "…" },
  "contract_type": "pkwt",
  "contract_type_label": "PKWT",
  "contract_type_warna": "warning",
  "termination": null, // atau objek pengakhiran terakhir karyawan nonaktif
  "contract": null    // atau objek kontrak terakhir
}
```

- `contract` diambil dari kontrak terakhir karyawan (`is_latest = TRUE`,
  `deleted_at IS NULL`, urut `start_date DESC, id DESC LIMIT 1`). Status
  dihitung ulang dari tanggal dengan aturan `contractStatus` yang sudah ada
  (`terminated` bila tersimpan; `active` bila `end_date` NULL; `expired` bila
  `end_date < hari ini`; `expiring_soon` bila < 90 hari), bukan mempercayai
  kolom status. Sertakan `is_expired`, `days_left`, `status`,
  `status_label`, `status_warna`, `contract_number`, `start_date`, `end_date`.
- `termination` hanya diisi untuk karyawan `is_active = FALSE`: pengakhiran
  terakhir (`deleted_at IS NULL`, urut `effective_date DESC, id DESC LIMIT 1`)
  dengan `id`, `termination_type`, `termination_type_label`,
  `termination_type_warna`, `termination_date`, `effective_date`, `reason`.
  Untuk karyawan aktif selalu `null` (sama dengan perilaku lama setelah
  rekrut ulang).
- Bila karyawan punya `employment_status` kosong, UI memakai badge
  `termination` sebagai status (perilaku lama §2.1); API tetap mengirim
  `employment_status: null`.

#### B. Pergerakan (`POST /employees/{id}/movements`)

Payload:

```jsonc
{
  "change_reason": "promotion", // promotion|demotion|transfer|rotation|appointment
  "effective_date": "2027-01-01",
  "work_base_id": null,
  "department_id": null,
  "position_id": null,
  "employment_status": null,
  "contract_type": null,
  "contract_duration_months": null,
  "contract_number": null,
  "notes": null
}
```

Validasi & langkah:

1. Karyawan ada dan **aktif**; selain itu 422 `employee`.
2. `change_reason` wajib salah satu dari daftar di atas dan ada di referensi
   `change_reason`.
3. `effective_date` wajib, format `YYYY-MM-DD`.
4. Minimal satu bidang perubahan terisi (`work_base_id`, `department_id`,
   `position_id`, `employment_status`, `contract_type`).
5. Referensi `work_base_id` (dalam akses akun), `department_id`, `position_id`,
   `salary_grade_id` valid; `employment_status`, `contract_type`,
   `payroll_cycle` ada di referensi jika diisi.
6. Periode terakhir karyawan harus ada. Bila tidak ada periode sama sekali,
   tolak 422 dan arahkan ke papan penempatan awal item 1 (deviasi dari
   `recordMovement` lama yang membuat periode pertama; lihat K4/risiko §10).
7. Tanggal berlaku terhadap periode terakhir (`assertEffectiveDateFits`
   versi lama, `allowEqual = false`):
   - `effective_date` tidak boleh lebih awal dari `start_date`;
   - `effective_date` tidak boleh sama dengan `start_date`;
   - bila periode terakhir sudah punya `end_date` dan `end_date <
     effective_date`, tolak ("tanggal berlaku setelah periode terakhir
     berakhir — lakukan penempatan/awal lebih dahulu").
8. Bila periode lama punya `end_date` di masa depan ≥ `effective_date`,
   `end_date` itu diwariskan ke periode baru.
9. Tutup periode lama: `end_date = effective_date − 1 hari`.
10. Pastikan tidak ada tumpang tindih dengan periode lain (`assertNoOverlap`).
11. Buat periode baru: field yang tidak dikirim diwarisi dari periode lama
    (company, work_base, department, position, salary_grade, employment_status,
    contract_type, payroll_cycle); `start_date = effective_date`, `end_date =
    warisan` (bila ada), `actual_end = NULL`, `tenure_start_date =
    resolveTenureStart` (mewarisi untuk alasan yang meneruskan masa kerja;
    reset untuk `initial`/`rehire`/`no_status`), `change_reason`, `notes`.
12. Untuk `appointment` / `demotion`:
    - wajib `employment_status` + `contract_type`; tanpa salah satu → 422;
    - `contract_duration_months` wajib > 0 bila `contract_type = 'pkwt'`;
    - pemanggil harus punya izin create `employee.contract` (403);
    - jalankan `replaceContract`:
      - tutup semua kontrak `is_latest = 1` karyawan: `end_date =
        min(effective − 1, end_date lama)` tetapi ≥ `start_date` kontrak,
        `status = 'expired'`, `is_latest = 0`;
      - bila ada kontrak lama dengan `end_date`, `effective_date` harus sama
        dengan `end_date + 1`; selain itu 422 `effective_date`;
      - buat kontrak baru: `uuid`, `employee_id`, `work_history_id` = periode
        baru, `contract_number` = payload atau otomatis
        `AUTO-<kode-karyawan>-<YYYYMMDD>` + suffix bila bentrok, `contract_type`,
        `start_date = effective_date`, `end_date` = tanggal mulai + durasi
        (wajib untuk pkwt; aturan bulan sama, hari dipotong ke hari terakhir
        bulan tujuan), `status = 'active'`, `is_latest = 1`, `notes`.
        Kolom `duration_months`/`version` belum ditulis (menyusul item 5).
13. Jalankan `replaceContract` juga disiapkan agar dapat dipanggil oleh
    rekrut ulang (tanpa syarat tanggal setelah kontrak terakhir? lihat C).
14. `tenure_start_date`, field warisan, dan perubahan tanggal dihitung dalam
    satu transaksi; tulis audit.

Catatan: tangga status/tipe kontrak (magang → kontrak → tetap, dan
sebaliknya) **dihitung di UI** seperti aplikasi lama; server menolak pasangan
setengah dan nilai referensi tidak dikenal, tetapi tidak memaksa satu langkah
tangga.

#### C. Rekrut ulang (`POST /employees/{id}/rehire`)

Payload: `start_date` (wajib), `work_base_id` (wajib), `employment_status`
(wajib, status aktif), `contract_type` (wajib), `department_id`,
`position_id`, `payroll_cycle`, `salary_grade_id`, `contract_duration_months`,
`contract_number`, `notes`.

Validasi & langkah:

1. Karyawan ada, **nonaktif**; bila masih aktif → 422 `employee`.
2. Periode terakhir ada dan sudah ditutup (`end_date` terisi); bila masih
   terbuka → 422 ("tutup lewat Pengakhiran Kerja lebih dulu").
3. `start_date` setelah `end_date` periode terakhir (bukan sama), dan tidak
   tumpang tindih dengan periode lain.
4. `employment_status` harus status aktif (`permanent`, `contract`, `utusan`,
   `magang` — sesuai referensi `employment_status` yang aktif); status keluar
   ditolak. `contract_type` wajib ada di referensi; `pkwt` mewajibkan
   `contract_duration_months > 0`.
5. Referensi work base/bagian/jabatan/grade valid; work base wajib.
6. Buat periode baru: field dari payload, field lain (department, position,
   payroll_cycle, salary_grade) diwarisi dari periode terakhir bila kosong,
   `start_date`, `end_date = NULL`, `actual_end = NULL`, `tenure_start_date =
   start_date`, `change_reason = 'rehire'`.
7. Kontrak: semua kontrak karyawan `is_latest = 0`; buat kontrak baru
   `is_latest = 1`, `status = 'active'`, `start_date` = `start_date`, `end_date`
   = mulai + durasi bila diisi (pkwt wajib durasi), nomor manual (unik) atau
   otomatis `AUTO-<kode>-<YYYYMMDD>`; `work_history_id` = periode baru.
8. `employees.is_active = 1`; pengakhiran lama tidak dihapus (riwayat).
9. Audit dan transaksi tunggal.

#### D. Pengakhiran (`POST /employees/{id}/terminations`)

Payload:

```jsonc
{
  "termination_type": "resign",
  "termination_date": "2026-12-27",
  "effective_date": "2026-12-31",
  "reason": "…",
  "settlement_amount": 1500000,
  "settlement_notes": null,
  "clearance_asset": true,
  "clearance_finance": false,
  "clearance_it": true,
  "clearance_notes": null,
  "is_eligible_for_rehire": true
}
```

Validasi & langkah:

1. Karyawan ada.
2. Bila K1 langsung: karyawan harus aktif; bila sudah nonaktif tolak 422
   `employee` (jalur perbaikan superadmin lama tidak dibawa — lihat §10).
3. `termination_type` wajib, ada di referensi `termination_type`.
4. `termination_date` dan `effective_date` wajib dan sah; `effective_date >=
   termination_date`.
5. `settlement_amount` bila diisi harus angka ≥ 0; kosong/`null` disimpan NULL.
6. `reason` wajib di UI; server menerima string kosong sebagai `null` (sama
   seperti aplikasi lama; frontend memvalidasi wajib).
7. Periode terakhir harus ada; `effective_date` harus memenuhi
   `assertEffectiveDateFits(period, effective_date, allowEqual = true)`
   (boleh sama dengan `start_date`, tidak boleh sebelum start, tidak boleh
   setelah `end_date` periode yang sudah tertutup).
8. Dalam transaksi:
   - `end_date = periodEndFor(effective_date)` (K2: akhir `pay_periods` yang
     memuat tanggal efektif; fallback akhir bulan);
   - `actual_end = effective_date`;
   - `employment_status = termination_type`;
   - `change_reason = termination_type`;
   - `notes = reason` (fallback `settlement_notes`);
   - insert `employee_terminations` dengan `approval_status = 'approved'`,
     `approved_by = approved_at = aktor/waktu sekarang`,
     `previous_employment_status = status periode sebelum ditimpa`,
     `work_history_id = periode.ID`, semua field clearance/settlement;
   - kontrak karyawan `is_latest = 1`: `status = 'terminated'` (K3; `is_latest`
     dipertahankan 1 karena tidak ada kontrak pengganti);
   - `employees.is_active = 0`;
   - audit.
9. Respons 201 `{data: termination, message: "Pengakhiran karyawan berhasil dicatat."}`.

#### E. Koreksi & batal pengakhiran

**Batal pengakhiran** (`DELETE /employee-terminations/{tid}`):

1. Cari terminasi `tid` (`deleted_at IS NULL`), kunci; harus milik karyawan
   yang ada.
2. Hanya pengakhiran **terakhir** karyawan yang boleh dibatalkan; bila ada
   pengakhiran lebih baru → 422.
3. `work_history_id` harus menunjuk periode yang ada; bila NULL/terhapus → 422.
4. Tidak boleh ada periode penerus (`start_date`/`id` lebih besar); bila ada
   (sudah rekrut ulang) → 422.
5. Tanggal berakhir periode tercatat harus cocok dengan `effective_date`
   (`actual_end` bila ada, selain itu `end_date`); bila tidak → 422.
6. Bila periode dibuka kembali (`end_date = NULL`) tidak boleh bertumpang tindih
   dengan periode lain.
7. Pulihkan status: `previous_employment_status` bila ada; bila NULL/status
   tidak aktif, pakai status aktif periode sebelumnya; bila tidak ada, biarkan.
8. `UPDATE employee_work_histories SET end_date = NULL, actual_end = NULL,
   employment_status = <pulih> WHERE id = periode`.
9. Soft delete terminasi (`deleted_at = NOW()`).
10. Kembalikan status kontrak terakhir yang `status = 'terminated'` ke `active`
    bila `end_date` NULL atau ≥ hari ini, atau `expired` bila lewat; pertahankan
    `is_latest = 1`.
11. `employees.is_active = 1`; audit.
12. Respons 200
    `{data: {employee_id, is_active: true}, message: "Pengakhiran dibatalkan. Karyawan kembali aktif dan periode terakhirnya berjalan lagi."}`.

**Koreksi periode** (`PUT /employees/{id}/work-histories/{hid}`):

- Perilaku `correctPeriod` lama diadaptasi ke PostgreSQL:
  - field yang boleh diubah: `work_base_id`, `department_id`, `position_id`,
    `employment_status`, `contract_type`, `payroll_cycle`, `salary_grade_id`,
    `change_reason`, `notes`, `start_date`, `end_date`, `tenure_start_date`;
  - tidak ada perubahan → 422 `notes`;
  - `historical` tidak boleh dipilih;
  - periode yang dirujuk terminasi aktif (`work_history_id`, `deleted_at IS
    NULL`) tidak boleh diubah `end_date`/`employment_status`; pesan arahkan ke
    batal pengakhiran;
  - `employment_status` yang ditulis harus status aktif; status keluar hanya
    lewat pengakhiran;
  - selain `notes`, tolak bila periode dirujuk: terminasi, kontrak
    (`employee_contracts.work_history_id`), `pay_records` pada rentang tanggal,
    tabel kehadiran/roster/gaji yang ada di skema saat item dikerjakan (saat ini
    hanya `employee_terminations`, `employee_contracts`, `pay_records`,
    `pay_periods`);
  - validasi tanggal; `end_date >= start_date`; tidak boleh membuka periode
    berjalan bila karyawan nonaktif; `assertNoOverlap` mengabaikan periode ini;
  - audit; respons 200 `{data: periode, message: "Periode kerja berhasil dikoreksi."}`.

**Hapus periode** (`DELETE /employees/{id}/work-histories/{hid}`):

- Hanya periode terakhir (tidak ada periode penerus), sudah tertutup
  (`end_date` terisi), bukan satu-satunya periode karyawan; tanpa rujukan
  terminasi/kontrak/pay record (blocker yang sama dengan koreksi);
- soft delete (`deleted_at = NOW()`), audit; respons 200
  `{message: "Periode kerja berhasil dihapus."}`.

**PUT `/employee-terminations/{tid}`** (opsional, sesuai rencana §7.3): bawah
izin `employee.termination` U untuk mengoreksi data pengakhiran (jenis, tanggal,
alasan, settlement, clearance, eligible rehire). Bila `effective_date` berubah
pada pengakhiran `approved`, tutup periode terkait ikut disesuaikan
(`end_date = periodEndFor`, `actual_end`, status); tolak bila periode punya
penerus. Endpoint ini tidak punya UI di halaman Pengelolaan Karyawan; bisa
disediakan untuk kebutuhan perbaikan.

### 6.4 Format respons & error

- Sukses: `{data: …}`; daftar: `{data: [...], meta: {page, per_page, total,
  last_page}}`; mutasi menyertakan `message` berbahasa Indonesia seperti
  aplikasi lama.
- Validasi: 422 `httpx.FieldError` dengan kunci nama field; konflik: 409;
  izin: 403; tidak ditemukan: 404.
- Semua endpoint baru memakai `auth.RequirePermission`; buktikan dengan
  `cmd/routedump` (tidak ada endpoint tanpa resource).

---

## 7. Desain frontend

### 7.1 Route & menu

- `web/src/router/core.routes.js` tambah:

```js
{
  path: 'employee/pengelolaan',
  name: 'core.employee.management',
  component: () => import('@/pages/admin/employee/pengelolaan/index.vue'),
  meta: { title: 'Pengelolaan Karyawan', resource: 'employee.movement' },
}
```

- `web/src/layouts/Admin/Sidebar.vue` grup **Karyawan** tambah item
  **Pengelolaan Karyawan** (`icon: 'bx-transfer-alt'`, resource
  `employee.movement`), urutan setelah Daftar Karyawan. Grup tetap disaring
  `canSee` seperti sekarang.
- Halaman profil tetap di `/admin/employee/daftar-karyawan/detail/:id`; klik
  baris pengelolaan mengarah ke sana dengan `?tab=riwayat` (bukan
  `riwayat-kerja` seperti route lama — memakai kunci tab halaman baru yang
  sudah ada).

### 7.2 Halaman `pengelolaan/index.vue`

Struktur mengikuti halaman Daftar Karyawan (`daftar-karyawan/index.vue`) dan
aplikasi lama:

- `<WorkBaseTabs>` di atas (`?tab=CODE`); pindah tab → reset pencarian,
  halaman 1, muat ulang.
- `<UiPageHeader title="Pengelolaan Karyawan">` dengan subjudul dinamis:
  work base aktif → "Daftar karyawan {code} — {name}. Klik baris untuk membuka
  profil, riwayat pekerjaan, gaji, kontrak, dan kompensasinya."; tanpa work
  base → subjudul umum.
- Kartu pencarian (`UiCard`) dengan input cari (ikon `bx-search`, placeholder
  "Cari nama, kode, NIP, atau NIK…", debounce 300 ms). **Tanpa filter status**
  (K1 aplikasi lama).
- `UiDataTable` dengan `server-sort`, `:columns`:
  - `Kode` (key `employee_code`, sortable, width ~130)
  - `Nama` (key `name`, sortable; sel menampilkan nama + `NIP … · Jabatan`)
  - `Status Kepegawaian` (key `employment_status_label`, sortable, width ~150;
    `UiStatusBadge` bila ada; fallback badge terminasi bila status kosong;
    fallback "—")
  - `Status Keluar` (key `resign_status`, `sortable: false`; badge jenis
    pengakhiran + tanggal efektif, atau "Masih aktif")
  - `Status Kontrak` (key `contract_status`, `sortable: false`; badge tipe
    kontrak + status kontrak: `Habis`/`Berlaku`/`Segera berakhir`/
    `Dihentikan`/`Belum ada berkas`/`Belum diunggah`)
  - `Aksi` (key `actions`, align right, `sortable: false`)
- Aksi baris:
  - dropdown **Pengakhiran** (5 jenis) untuk karyawan aktif tanpa terminasi;
    tombol/tombol dropdown tampil bila `canCreate('employee.termination')`;
  - tombol **Rekrut Ulang** (ikon `bx-user-plus`) untuk karyawan nonaktif bila
    `canCreate('employee.movement') && canCreate('employee.contract')` dan
    `canView('employee')`;
  - tombol panah buka profil (selalu; arahkan ke detail `?tab=riwayat`, bila
    tidak punya `employee` V tombol tetap diarahkan ke route guard 403 atau
    disembunyikan — usulan: tampilkan hanya bila `canView('employee')`).
- Klik baris (`@row-click`) → `router.push('/admin/employee/daftar-karyawan/detail/' + id + '?tab=riwayat')`.
- Paginasi memakai `UiPagination`/meta `api.page`; urut server: klik kepala
  kolom → `sort` & `direction` dikirim ke query, kembali ke halaman 1.
- Data opsi (departemen, posisi, referensi label/warna) dari
  `GET /core/employees/form-options` (sudah ada; perluas dengan `salary_grades`
  bila K8 ya). `referenceLabel` dan warna status memakai referensi tersebut.
- Muat ulang daftar setelah pengakhiran/rekrut ulang berhasil (halaman aktif
  dipertahankan).

### 7.3 Komponen baru

Diletakkan di `web/src/pages/admin/employee/pengelolaan/components/` (dipakai
pula oleh halaman profil):

| Komponen | Isi |
|---|---|
| `ModalPengakhiran.vue` | Satu modal untuk 5 jenis; `termination_type` dari prop; field sesuai §2.2; input rupiah berformat ribuan; `effective_date` default besok; koreksi otomatis bila tanggal keputusan diubah; ringkasan peringatan di atas; validasi `reason` wajib; memanggil `POST /core/employees/{id}/terminations` |
| `ModalRekrutUlang.vue` | Prefill dari `GET /core/employees/{id}/work-histories` (periode terbaru) + opsi form-options; default `start_date` = sehari setelah `end_date` terakhir atau hari ini; field sesuai §2.3; durasi wajib untuk PKWT; `contract_number` opsional dengan helper "Kosongkan agar sistem membuat nomor otomatis"; memanggil `POST /core/employees/{id}/rehire` |
| `ModalPergerakan.vue` | Prop `reason` (`promotion`/`demotion`/`mutation`/`rotation`/`transfer`/`appointment`); judul & bidang sesuai §2.4; daftar opsi bagian/jabatan/work base dari form-options; load posisi per bagian; tangga tujuan pengangkatan/demosi dari `employee.placement`; `effective_date` default besok (untuk appointment/demotion: sehari setelah `contract.end_date`); durasi wajib untuk tujuan PKWT; memanggil `POST /core/employees/{id}/movements` |
| `ModalKoreksiPeriode.vue` | Form koreksi penuh periode (semua field yang diizinkan server) + peringatan celah/tumpang tindih; memanggil `PUT /core/employees/{id}/work-histories/{hid}` |

Komponen memakai `UiModal`, `UiField`, `UiButton`, `UiSelect`, `UiConfirmDialog`,
`UiTooltip` yang sudah ada. Tidak ada `fetch` di komponen presentasi; panggilan
API di halaman/komponen pemilik state (mengikuti pola repo).

### 7.4 Perubahan di halaman profil (`daftar-karyawan/detail/[id].vue`)

- **Kepala halaman** (toolbar):
  - dropdown **Pengakhiran** (5 jenis, sama dengan daftar) bila
    `canCreate('employee.termination')` dan `detail.is_active`;
  - tombol **Rekrut Ulang** bila `!detail.is_active` + izin movement C +
    contract C + view employee;
  - setelah sukses, muat ulang `loadDetail()` dan segarkan tab aktif.
- **Tab Riwayat Pekerjaan**:
  - tombol 6 pergerakan bila `canCreate('employee.movement')` (kecuali
    Pengangkatan nonaktif bila status sudah `permanent`, dengan tooltip
    penjelasan; tetapi tetap tampil disabled seperti aplikasi lama);
  - banner pengakhiran berlaku (bila ada terminasi yang menunjuk periode
    terakhir dan periode itu tertutup): jenis, tanggal efektif, alasan, tombol
    **Batalkan Pengakhiran** (bila `canDelete('employee.termination')` atau
    izin update? usulan ikuti rencana: `employee.termination` D) dengan
    `UiConfirmDialog` yang menjelaskan periode dibuka kembali, karyawan aktif
    kembali, dan catatan pengakhiran dihapus;
  - kolom aksi baris (bila `canUpdate('employee.movement')` dan/atau
    `canDelete('employee.movement')`): **Koreksi** (buka modal koreksi) dan
    **Hapus** (konfirmasi; pesan menyebut aturan periode terakhir & blocker);
  - tabel memakai `UiDataTable` yang ada; kolom Periode Aktif tetap ada tetapi
    nilainya diturunkan dari `end_date` (bukan flag terpisah).
- **Tab lain tidak berubah.** Tab Kontrak/Gaji/Kompensasi tetap menyusul item 5–7.
- Setelah pergerakan, koreksi, hapus, batal pengakhiran, atau rekrut ulang:
  segarkan daftar riwayat dan detail karyawan (status aktif & penempatan).

### 7.5 Perilaku UI yang mengikat

- Izin memakai `canCreate/canUpdate/canDelete/canView` dan `UiActionButton`
  (`resource` + `action`) agar tombol nonaktif + tooltip alasan bila bit
  tidak ada; backend tetap menolak 403.
- Konfirmasi aksi merusak memakai `UiConfirmDialog` dengan kalimat akibat
  (pengakhiran, batal pengakhiran, hapus periode).
- Tanggal tampil `dd MMM yyyy` (`formatDateShort`), API `YYYY-MM-DD`; uang
  tampil `Rp 1.500.000`, API angka desimal.
- Modal menonaktifkan tombol tutup saat menyimpan; error 422 dipetakan ke
  field (`cause.fields`).
- Pindah tab work base atau halaman tidak meninggalkan state modal terbuka.

---

## 8. Urutan pengerjaan

1. **Review dokumen ini** dan putuskan K1–K8 (§4.2). Setelah disetujui:
   perbarui [`docs/rencana-karyawan.md`](../rencana-karyawan.md) §9 Item 2 dan
   status §12 bila ada perubahan keputusan.
2. **Migrasi `0122_employee_management.sql`** (`previous_employment_status`),
   jalankan `go run ./cmd/migrate`, verifikasi kolom ada dan data 26 terminasi
   lama tidak berubah.
3. **Backend aturan & endpoint**:
   - helper periode/tanggal murni + tes unit (tangga tidak di server, tetapi
     pewarisan field, tenure, akhir periode, overlap, validasi pasangan);
   - `GET /employees/management` + tes (pencarian, urut, paginasi, work base
     akses, kontrak/terminasi);
   - `POST /employees/{id}/movements` + `replaceContract` (termasuk tes
     pengangkatan/demosi);
   - `POST /employees/{id}/rehire`;
   - `POST/GET/.../terminations`, `DELETE /employee-terminations/{tid}`;
   - `PUT/DELETE /employees/{id}/work-histories/{hid}`;
   - `routedump` bersih; uji izin 403.
4. **Frontend**:
   - halaman `pengelolaan/index.vue`, route, sidebar;
   - 4 modal;
   - perubahan halaman profil (toolbar, banner, tombol riwayat, aksi koreksi/
     hapus);
   - opsi `salary_grades` di form-options bila K8 ya.
5. **Tes & smoke**:
   - `go test ./...` (unit + integrasi bila `TEST_DATABASE_DSN` tersedia);
   - skrip API `scripts/verify/employee-management-smoke.ps1`;
   - skrip UI `scripts/verify/employee-management-ui-smoke.mjs` (atau perluas
     `employee-ui-smoke.mjs`);
   - pemeriksaan data sebelum/sesudah: 241 karyawan, 225 aktif, 16 nonaktif,
     318 periode (tidak berubah karena item ini; data uji dibersihkan setelah
     smoke);
   - regresi dashboard (KPI karyawan, ultah).
6. **Dokumentasi**: tambahkan bagian bukti di
   [`docs/verifikasi.md`](../verifikasi.md), perbarui status item 2 di
   `rencana-karyawan.md`, lalu berhenti menunggu item berikutnya.

---

## 9. Kriteria selesai & bukti

- `GET /core/employees/management` per work base mengembalikan baris yang
  sama jumlahnya dengan daftar item 1 untuk work base itu (241 karyawan dapat
  ditemukan lewat pilihannya masing-masing; karyawan yang pindah work base
  tampil di work base penempatan terakhirnya), dengan kolom status keluar dan
  status kontrak terisi benar.
- Pergerakan:
  - setiap jenis menghasilkan periode baru dengan tanggal/`change_reason`/
    bidang yang benar; periode lama tertutup sehari sebelum tanggal berlaku;
  - `appointment`/`demotion` tanpa pasangan status+kontrak ditolak 422; dengan
    pasangan, kontrak berjalan tertutup dan kontrak baru terbentuk;
  - tidak ada rantai periode yang tumpang tindih (uji untuk semua arah
    tanggal).
- Pengakhiran:
  - `pending` tidak ada (K1 langsung); setelah `POST`, periode tertutup,
    `employees.is_active = 0`, baris terminasi `approved`, riwayat kerja tetap
    utuh;
  - pengakhiran kedua untuk karyawan yang sama ditolak (constraint + validasi);
  - batal pengakhiran membuka periode, memulihkan status, mengaktifkan
    karyawan, dan menolak bila sudah ada periode penerus.
- Rekrut ulang: karyawan nonaktif mendapat periode baru `rehire` dengan
  `tenure_start_date = start_date` dan kontrak baru `is_latest = 1`;
  karyawan aktif ditolak 422; tanggal mulai ≤ `end_date` terakhir ditolak.
- Koreksi/hapus: perubahan yang membuat tumpang tindih ditolak; periode yang
  dirujuk data lain tidak bisa diubah selain catatan; hapus hanya periode
  terakhir yang tertutup dan tanpa turunan.
- Izin: management (tanpa create/update/delete) mendapat 403 pada semua
  endpoint tulis; tanpa sesi 401; `cmd/routedump` menunjukkan setiap route
  memakai resource.
- UI: halaman pengelolaan tampil dengan pita work base, pencarian, urut server,
  paginasi, aksi Pengakhiran/Rekrut Ulang; klik baris membuka profil di tab
  Riwayat; modal-modal berfungsi tanpa console error; screenshot tersimpan di
  `docs/screenshots/`.
- Data uji dibersihkan; hitungan data acuan kembali 241/225/16/318.

---

## 10. Risiko, catatan, dan deviasi yang perlu dicatat

| Hal | Rencana penanganan |
|---|---|
| Aplikasi lama tidak menutup kontrak saat pengakhiran; usulan K3 menandai `terminated` | Catat sebagai deviasi di `verifikasi.md`; bila K3 memilih menunggu item 5, catat juga |
| `end_date` pengakhiran K2 memakai akhir periode payroll; rencana lama menulis `effective − 1` | Bila usulan diterima, perbarui `rencana-karyawan.md` §7.4.B.3 agar dokumen acuan tidak bertentangan |
| Tabel `employee_contracts` warisan belum punya `duration_months`/`version` | Item 2 menulis kontrak dengan kolom yang ada; item 5 menambah kolom dan mengisi/menyelaraskan; catat di rencana item 5 |
| Karyawan tanpa periode kerja sama sekali | `movements` menolak dan mengarahkan ke penempatan awal (item 1); aplikasi lama membuat periode pertama di `recordMovement`. Bila perlu paritas, tambahkan `POST /employees/{id}/work-histories` (K4) |
| `periode_aktif` lama tidak dibawa | Data lama yang bersih (M1 sudah diperbaiki di `0120`: 226 periode terbuka) tidak membutuhkannya; bila ada kasus impor aneh, gunakan koreksi/hapus periode |
| Blocker koreksi/hapus terbatas tabel yang sudah ada | Modul kehadiran/roster/gaji belum ada di skema baru; saat modul itu ditambahkan, tambahkan pemeriksaan rujukannya di `correctionBlockers`/`deleteBlockers` |
| Uji integrasi butuh PostgreSQL nyata | Ikuti pola `api/internal/integration` (schema uji unik); tanpa `TEST_DATABASE_DSN`, uji integrasi ter-skip seperti P0 |
| Rujukan lama `notes`/`reason` nullable | UI mewajibkan alasan pengakhiran; server menerima kosong sebagai NULL agar kompatibel dengan data lama |
| Nomor kontrak otomatis sementara `AUTO-…` | Aturan penomoran resmi (`{kode-cabang}/PKWT/{tahun}/{urut}`) tetap menjadi lingkup item 5; jangan menambah logika penomoran cabang di item 2 |

---

## 11. Berkas yang akan disentuh (ringkas)

**Backend:** `api/internal/modules/core/employee/employee.go`,
`management.go` (baru), `movements.go` (baru), `terminations.go` (baru),
`workhistories.go`, `employees.go` (opsi `salary_grades` bila K8),
`employee_test.go`/`management_test.go` (baru).

**Migrasi:** `scripts/db/0122_employee_management.sql` (baru).

**Frontend:** `web/src/pages/admin/employee/pengelolaan/index.vue` (baru),
`pengelolaan/components/{ModalPengakhiran,ModalRekrutUlang,ModalPergerakan,ModalKoreksiPeriode}.vue`
(baru), `web/src/pages/admin/employee/daftar-karyawan/detail/[id].vue`,
`web/src/router/core.routes.js`, `web/src/layouts/Admin/Sidebar.vue`.

**Verifikasi & dokumentasi:** `scripts/verify/employee-management-smoke.ps1`
(baru), `scripts/verify/employee-management-ui-smoke.mjs` (baru),
`docs/verifikasi.md`, `docs/rencana-karyawan.md`.
