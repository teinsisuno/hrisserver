# Arsitektur HRIS v2 — Satu Aplikasi, Dua Engine

Dokumen desain yang menjadi acuan kerja. Diturunkan dari `docs/catatanku.md` + keputusan
pada sesi 26 November 2026, dengan bahan pembanding `docs/aplikasi-lama-hris-goserver.md`.
Proyeksi mode **server & klien desktop**, sinkronisasi, dan update otomatis dirinci di
[`desain-klien-server.md`](desain-klien-server.md); dokumen ini memuat ringkasan yang
mengikat untuk keduanya.

**Status:** sebagian sudah diterapkan (F0–F4a, P0–P1); status per fase dan bukti ada di §8.
**Sasaran:** fondasi (F0–F2) selesai dan terbukti sebelum modul bisnis ditulis.

---

## 0. Keputusan yang sudah dikunci

| # | Keputusan | Pilihan | Konsekuensi yang diterima |
|---|---|---|---|
| K1 | Jumlah engine | 2: `core` dan `supervisor` | Dua jalur middleware, dua set modul, dua matriks izin |
| K2 | Satu aplikasi | Satu cabang per instalasi (`BRANCH_ID`) | Tidak ada multi-tenant; cabang lain = instalasi lain |
| K3 | Work base | Satu aplikasi boleh banyak `work_base` | Work base jadi *scope data* user dan filter default query |
| K4 | Kebijakan | Satu aturan cabang; work base hanya boleh override field yang diizinkan | Daftar field override harus eksplisit (lihat §9 butir 5) |
| K5 | Pengawas cabang lama | **Dibuang** | 43 halaman Supervisor lama tidak dibangun ulang; pengawas = user Core dengan izin V |
| K6 | Isolasi supervisor | **Satu database, tabel terpisah** (prefix `sup_`) | Tidak ada grant/pool kedua; pemisahan ditegakkan kode + tes pindai SQL |
| K7 | Perhitungan supervisor | **100% independen, termasuk rumus** | `modules/shared` bebas rumus; rekonsiliasi wajib ada |
| K8 | Model izin | **V/C/U/D per resource**; aksi istimewa = resource sendiri | Tidak ada lagi 111 permission bernama; butuh migrasi peta izin |
| K9 | Route frontend | **Tabel route eksplisit per engine** | `core.routes.js` & `supervisor.routes.js`; folder halaman tetap Nuxt-style |
| K10 | Sesi | Cookie HttpOnly (dipertahankan dari aplikasi baru) | Engine tidak butuh token/header tambahan |
| K11 | Kemandirian supervisor | **Tabel, hitungan, dan mekanisme sendiri** | Supervisor berjalan tanpa Core; Core hanya salah satu sumber data yang boleh ditarik |
| K12 | Mode deployment | **Satu bundel, dua mode**: `server` (headless, LAN, melayani web + klien) dan `client` (desktop WebView, loopback, bisa offline); mode dipilih saat instalasi | Satu binary `hris server\|client`; mode hanya mengubah alamat dengar, layanan OS, ada tidaknya jendela, dan aktifnya worker sinkron — bukan engine, route, atau RBAC (desain D1–D4) |
| K13 | Database | **PostgreSQL untuk semua lingkungan**, tertanam per node (server boleh memakai PostgreSQL eksternal); MySQL hanya sumber migrasi sekali jalan | Satu dialek (`pgx`); tidak ada MySQL/PostgreSQL eksternal yang wajib dipasang; PostgreSQL tertanam hanya mendengarkan `127.0.0.1`/socket (desain D9, U3) |
| K14 | Sinkronisasi klien ↔ server | **Tingkat aplikasi, record-level**: push→pull dua arah terjadwal & manual; ID global berprefix `node_id`, `rev` per record; konflik tidak diresolve otomatis — superadmin memilih versi | Tabel `sync_*`, trigger outbox/changelog, layar konflik; semua data cabang (core, `sup_*`, IAM, berkas) ikut sinkron; klien terpasang ke tepat satu server (desain D5–D8, D12, D14, U1–U8) |
| K15 | Update otomatis | Aplikasi memperbarui diri dari `https://uptd-apps.tein.my.id`: manifest bertanda tangan Ed25519 + sha256, backup sebelum migrasi, rollback bila gagal | Updater di dalam binary; klien mengunduh langsung dari internet, server bukan cermin paket (desain D11, D13) |

> Rincian keputusan mode server/klien (D1–D14) dan usulan teknisnya (U1–U8) ada di
> [`desain-klien-server.md`](desain-klien-server.md). Tabel di atas hanya ringkasan yang
> berlaku bersama dokumen ini.

---

## 1. Prinsip yang mengikat

1. **Satu engine per request.** Tidak ada request yang boleh menyentuh dua engine sekaligus.
   Engine ditentukan oleh path (`/api/v1/core/*` atau `/api/v1/supervisor/*`), bukan header.
2. **Engine supervisor tidak pernah menulis tabel Core.** Ditegakkan tiga lapis: route
   (tidak dimount di engine supervisor), tes pindai SQL (whitelist tabel), dan review.
3. **Angka Core dan angka Supervisor dihitung terpisah.** Perbedaan hasil adalah *temuan*,
   bukan bug — yang bug adalah perbedaan yang tidak bisa dijelaskan.
4. **Tidak ada endpoint tanpa resource izin.** Setiap route wajib menyatakan
   `(resource, bit)`; route tanpa izin hanya `health` dan `login`.
5. **UI mengikuti izin, bukan sebaliknya.** Menu, route, dan tombol dirender dari matriks izin
   yang sama dengan yang dipakai backend.
6. **Data yang diaudit dibekukan sebagai milik auditor.** Supervisor menyimpan datanya sendiri di
   `sup_*` (salinan dari Core atau hasil impor Excel). Perubahan di Core tidak mengubah angka
   audit; yang terjadi hanyalah penandaan `stale` (lihat §2.4).
7. **Satu pintu data lintas mesin: HTTP(S) API.** Klien tidak pernah membuka koneksi database ke
   server; sinkronisasi lewat `/api/v1/sync/*` dengan device token dan TLS bersertifikat dipin.
   PostgreSQL tertanam (server maupun klien) hanya mendengarkan `127.0.0.1`/socket.
8. **Kedua mode menjalankan aplikasi yang sama.** Mode (`server`/`client`) hanya mengubah alamat
   dengar, layanan OS/autostart, ada tidaknya jendela, dan aktif tidaknya worker sinkron — bukan
   engine, modul, migrasi, UI, atau matriks izin.

---

## 2. Model dua engine

### 2.1 Definisi

| | Engine **core** | Engine **supervisor** |
|---|---|---|
| Persona | HR/Admin cabang | Auditor eksternal (dan pengawas internal read-only) |
| Path halaman | `/admin/...` | `/supervisor/...` |
| Path API | `/api/v1/core/...` | `/api/v1/supervisor/...` |
| Tabel yang ditulis | tabel Core (tanpa prefix) | **hanya** tabel `sup_*` |
| Sumber data | operasional cabang (input harian) | **ditentukan auditor**: tarik dari Core, atau impor Excel mentah |
| Kemandirian | bergantung pada alur operasional | **berdiri sendiri**: tabel, perhitungan, periode, aturan, mekanisme impor, dan laporan miliknya |
| Periode | `pay_periods` (milik Core) | `sup_periods` (milik supervisor; dipetakan ke periode Core hanya saat menarik data) |
| Fitur | penuh (CRUD, proses, generate, payroll real) | terbatas: tarik/impor data, hitung ulang, bandingkan, ekspor, catat temuan |
| Perhitungan | aturan produksi | aturan audit, implementasi sendiri (100% independen) |
| Toggle | tampil bila user punya akses 2 engine + izin `engine.switch` | idem |

### 2.2 Satu database, tabel terpisah

```text
        satu aplikasi (1 biner Go: mode server / mode client)
                   │
                   │  satu koneksi  (*sql.DB via pgx)
                   ▼
        satu database PostgreSQL: hris
        ├── tabel CORE          (tanpa prefix)
        │   employees, pay_periods, att_prepares, employee_overtime, employee_pph, …
        └── tabel SUPERVISOR    (prefix sup_)
            sup_periods, sup_work_bases, sup_datasets, sup_employees, sup_employee_links,
            sup_attendance, sup_payroll_inputs, sup_payroll_results, sup_pph_results,
            sup_settings, sup_reconciliations, sup_findings, sup_import_logs
```

- **Satu koneksi, satu user database.** Tidak ada pool kedua, tidak ada grant terpisah.
- Yang membedakan engine adalah **tabel mana yang disentuh**, bukan identitas koneksi.
- `core.Deps` dan `supervisor.Deps` menerima pool yang sama; hanya modul yang tepat yang memakai
  tabel yang tepat.
- **PostgreSQL tertanam per node** (klien selalu, server secara default) berjalan sebagai proses
  anak di `DATA_DIR/pgdata/` dan hanya mendengarkan `127.0.0.1` atau socket. Server boleh memakai
  PostgreSQL eksternal lewat `DATABASE_DSN` (`PG_EMBEDDED=false`); skema dan kodenya sama.
- Tabel `sync_*` (§2.8) adalah metadata protokol sinkron antar-node, bukan tabel engine; keduanya
  berada di database yang sama.

Karena database tidak lagi menahan apa pun, pemisahan ditegakkan di kode dan diuji:

| Pagar | Bentuk |
|---|---|
| `Deps` per engine | modul supervisor tidak diberi helper tulis tabel Core |
| Batas impor | `modules/supervisor/*` tidak boleh mengimpor `modules/core/*` (tes `go/packages`) |
| **Pindai SQL** | setiap nama tabel di `modules/supervisor/**` harus ada di whitelist: `sup_*`, atau tabel Core yang boleh **dibaca** (tes, jalan di CI) |
| Review | perubahan yang menulis tabel Core dari modul supervisor ditolak |

Whitelist bacaan Core disimpan di `internal/engine/supervisor/whitelist.go` — satu tempat,
mudah diperiksa.

> Opsi hardening (belum dipakai): memberi user PostgreSQL kedua khusus supervisor dengan `SELECT`
> pada tabel Core. Dicatat sebagai rencana cadangan bila kelak butuh jaminan di level database,
> bukan di level kode.

### 2.3 Dataset supervisor: dua sumber, satu bentuk

Auditor memilih sumber datanya sendiri, per periode supervisor dan per work base:

```text
pilih periode supervisor (sup_periods) + work base
        │
        ├── (a) TARIK DARI CORE ─────► salin ke sup_*        (snapshot)
        │
        └── (b) IMPOR EXCEL MENTAH ──► validasi kolom
                                       pratinjau baris gagal
                                       simpan ke sup_*       (impor dua fase)
                        │
                        ▼
        sup_* adalah SATU-SATUNYA bahan perhitungan auditor
                        │
                        ▼
        hitung ulang (rumus & urutan sendiri) → sup_payroll_results / sup_pph_results
                        │
                        ▼
        rekonsiliasi vs CORE → sup_reconciliations + sup_findings
```

| Sumber | Cara isi | Yang dibandingkan | Nilai audit |
|---|---|---|---|
| `core` | salin tabel Core yang diperlukan untuk periode itu | data sama, **rumus/aturan beda** | menguji **perhitungan**: selisih = beda rumus atau aturan |
| `excel` | impor file mentah (absensi, rekap gaji) dengan pemetaan kolom | **data beda** + rumus beda | menguji **data dan perhitungan**: selisih = data salah, atau rumus salah |

Keduanya berakhir di bentuk tabel yang sama, sehingga pipeline perhitungan auditor hanya ada satu.

| Tabel `sup_*` | Isi |
|---|---|
| `sup_periods` | periode milik supervisor: bulan, tahun, rentang tanggal, status, versi |
| `sup_work_bases` | work base versi supervisor (dari Core atau dari Excel) |
| `sup_datasets` | satu baris per (periode, work base, sumber, versi): `source ∈ {core, excel}`, file, hash, status, pembuat |
| `sup_employees` | identitas minimal yang dipakai auditor: kode, NIK, nama, work base |
| `sup_employee_links` | peta identitas supervisor ↔ Core (untuk rekonsiliasi; boleh kosong saat audit murni Excel) |
| `sup_attendance` | kehadiran per karyawan per tanggal: masuk, pulang, shift, status, lembur |
| `sup_payroll_inputs` | komponen dasar hitung: gaji pokok, tunjangan, potongan, BPJS, kasbon |
| `sup_payroll_results` | hasil hitung per karyawan per komponen |
| `sup_pph_results` | hasil hitung PPh per karyawan per masa |
| `sup_settings` | aturan audit milik supervisor (versi aturan yang dipakai saat menghitung) |
| `sup_reconciliations` | pasangan nilai Core vs Supervisor + selisih + status |
| `sup_findings` | catatan temuan: kategori, tingkat, bukti, rekomendasi, tindak lanjut |
| `sup_import_logs` | jejak impor: baris gagal, alasan, file asal |

### 2.4 Status dataset (kebekuan audit)

```text
draft ──► imported ──► calculated ──► locked
                            │            │
                            └── stale ◄──┘   (sumber berubah setelah dihitung)
```

1. `draft` — dataset dibuat, sumber belum ditarik/diimpor.
2. `imported` — data sudah ada di `sup_*`, belum dihitung.
3. `calculated` — hasil hitung tersimpan; boleh dihitung ulang (versi baru).
4. `locked` — hasil dibekukan untuk pelaporan; koreksi = **dataset versi baru**, bukan menimpa.
5. `stale` — sumber berubah setelah dihitung: untuk sumber `core` dibandingkan `core_version`
   (checksum ringkas + `updated_at` periode); untuk sumber `excel` dibandingkan `sha256` file.
   Auditor harus menghitung ulang bila hasil itu dipakai sebagai bukti.

### 2.5 Rekonsiliasi (wajib, bukan opsional)

| Keluaran | Isi |
|---|---|
| `sup_reconciliations` | satu baris per (periode supervisor, karyawan, komponen): nilai Core, nilai Supervisor, selisih, status (`match`, `diff`, `unexplained`) |
| `sup_findings` | catatan auditor: kategori, tingkat, bukti, rekomendasi, status tindak lanjut |
| Laporan rekonsiliasi | ringkasan per work base + daftar selisih terbesar + ekspor |

Selisih yang **tidak bisa dijelaskan** adalah temuan. Karena itu setiap perbedaan aturan
antara Core dan Supervisor harus terdokumentasi di `docs/aturan-core-vs-supervisor.md`
(dokumen baru, dibuat pada fase F5).

### 2.6 Siapa yang menentukan sumber

- Menarik dari Core dan mengimpor Excel adalah **tindakan manual user berwenang** — bukan proses
  otomatis atau terjadwal. Tidak ada penarikan diam-diam.
- Izin: `sup.dataset` (C = tarik/impor), `sup.calculate` (U = hitung/hitung ulang), `sup.lock`
  (U = bekukan).
- Setiap dataset mencatat `created_by`, waktu, sumber, file (bila Excel), dan `core_version`
  (bila Core) — jejak yang dibutuhkan bila angka dipertanyakan.

### 2.7 Kemandirian supervisor: apa yang ia miliki sendiri

| Komponen | Milik supervisor | Ketergantungan pada Core |
|---|---|---|
| Periode | `sup_periods` | tidak ada (dipetakan hanya saat menarik data) |
| Work base & karyawan | `sup_work_bases`, `sup_employees` | tidak ada |
| Data kehadiran | `sup_attendance` | tidak ada |
| Komponen gaji | `sup_payroll_inputs` | tidak ada |
| Aturan & tarif | `sup_settings` (ber-versi, ikut tercatat di hasil) | tidak ada |
| Perhitungan | `modules/supervisor/*` (rumus sendiri) | tidak ada |
| Siklus data | `sup_datasets` (draft → locked) | tidak ada |
| Laporan & ekspor | `sup_*` + ekspor sendiri | tidak ada |
| Berkas | `storage/supervisor/` | tidak ada |

Aturan yang mengikat:

1. **Supervisor harus bisa berjalan tanpa Core sama sekali** — hanya dengan Excel. Tidak boleh
   ada satu pun jalur wajib di modul supervisor yang membaca tabel Core untuk bisa menghitung.
2. Karena itu **tidak ada foreign key** ke tabel Core. Identitas dihubungkan lewat
   `sup_employee_links` (diisi saat tarik dari Core, atau dipetakan manual saat impor Excel).
3. Bila memilih sumber Core, Core hanya dibaca **pada saat tarik**. Setelah data ada di `sup_*`,
   supervisor tidak lagi bergantung pada Core.
4. **Rekonsiliasi** satu-satunya fitur yang membutuhkan keduanya. Bila data Core untuk periode
   itu tidak ada, fitur ini dinonaktifkan dengan pesan jelas — bukan error.
5. Mekanisme supervisor **tidak mengikuti status periode Core**. Core belum menutup periode pun,
   audit berbasis Excel tetap bisa dijalankan.
6. Diuji: pipeline supervisor harus lulus pada database yang **hanya berisi tabel `sup_*`**
   (tanpa tabel Core). Tes ini yang menjaga kemandirian tetap nyata, bukan sekadar niat.

### 2.8 Mode deployment: server dan klien desktop

Aplikasi yang sama diproyeksikan berjalan dalam **dua mode deployment** dari satu bundel dan satu
binary `hris` (K12–K15). Ini bukan engine ketiga: dua engine (`core`, `supervisor`), modul,
migrasi, UI, dan matriks izinnya tetap sama di kedua mode. Rincian lengkap ada di
[`desain-klien-server.md`](desain-klien-server.md); fase pengerjaannya di §8.1.

| | Mode `server` | Mode `client` (desktop) |
|---|---|---|
| Peran | pusat data cabang; melayani web LAN dan para klien | aplikasi desktop utama untuk kerja di lapangan/offline |
| Bentuk | `hris server` — headless, tanpa jendela (data tetap bisa dibuka lewat browser ke `http://127.0.0.1:APP_PORT` atau LAN) | `hris client` — HTTP lokal + jendela WebView menunjuk `http://127.0.0.1:<port>` |
| Alamat dengar | `0.0.0.0:APP_PORT` | **hanya loopback** `127.0.0.1` (`HTTP_ADDR` non-loopback dipaksa loopback) |
| Database | PostgreSQL tertanam di `DATA_DIR`; PostgreSQL eksternal opsional (`PG_EMBEDDED=false` + `DATABASE_DSN`) | PostgreSQL tertanam lokal, satu per komputer |
| Akses fitur | penuh | **penuh saat offline**; batasnya hanya RBAC |
| Sinkronisasi | melayani `/api/v1/sync/*`; tidak pernah memulai koneksi ke klien | worker sinkron push→pull ke **tepat satu** alamat server hasil pairing |
| Layanan OS | nanti Windows service / unit systemd, autostart saat boot | dijalankan pengguna; satu instance per komputer (`client.lock`) |
| Folder data | `DATA_DIR` (default `%ProgramData%\HRIS` / `/var/lib/hris`) berisi `pgdata/`, `storage/`, `logs/`, konfigurasi | sama, **per komputer** — semua akun OS memakai data dan `node_id` yang sama |

Aturan yang mengikat untuk kedua mode:

1. **Bukan engine baru.** Path engine tetap `/api/v1/core/*` dan `/api/v1/supervisor/*`. Klien
   adalah node dari cabang yang sama (K2 tetap); ia tidak membuka cabang kedua dan tidak terhubung
   ke lebih dari satu server.
2. **API HTTP satu-satunya pintu.** Klien tidak pernah konek ke PostgreSQL server; server tidak
   pernah memulai koneksi ke klien. Komunikasi antar-mesin wajib HTTPS dengan sertifikat server
   yang dipin klien saat pairing.
3. **Data yang diaudit dan data produksi sama di kedua mode.** Semua tabel data cabang (core,
   `sup_*`, IAM, setting, berkas) ikut sinkron; yang tidak ikut hanya metadata sync lokal, cookie
   sesi, dan konfigurasi node.
4. **Mode ditentukan saat instalasi** dan disimpan di konfigurasi; tidak ada perpindahan mode
   tanpa instalasi ulang/reset. Satu binary yang sama menjalankan keduanya (`hris server`,
   `hris client`, `hris migrate`).
5. **Konflik sinkron bukan bug otomatis.** Bila record diubah di dua node, kedua versi disimpan
   dan superadmin memilih versi yang dipakai lewat layar konflik; tidak ada data yang hilang
   diam-diam. Pelanggaran kunci unik ditolak di klien asal (`unique_violation`).
6. **Runtime PostgreSQL ikut bundel untuk kedua mode.** Bundel (`go run ./cmd/bundle` → `bundle/`)
   berisi `api/pgsql/` di samping binary; aplikasi mendeteksinya otomatis, sehingga mode klien
   dan server tidak memasang PostgreSQL terpisah dan tidak mengunduh apa pun saat instalasi.
   Urutan pencarian: `PG_BINARIES_DIR` → `pgsql/` di samping binary → `DATA_DIR/pgsql` →
   unduh otomatis (khusus pengembangan).

**Status:** P0 (PostgreSQL) dan P1 (PostgreSQL tertanam + binary dua mode) sudah dikerjakan;
sinkronisasi/pairing (P2–P4), installer & layanan OS (P5), dan update otomatis (P6) belum.

---

## 3. RBAC: View / Create / Update / Delete

### 3.1 Skema

```sql
roles (
  id, code, name,
  engine_access JSON,        -- ["core"] | ["supervisor"] | ["core","supervisor"]
  is_system TINYINT(1),      -- tidak bisa dihapus lewat UI
  created_at, updated_at
)

role_permissions (
  id, role_id,
  resource VARCHAR(80),      -- "employee", "payroll.run.lock"
  can_view   TINYINT(1) NOT NULL DEFAULT 0,
  can_create TINYINT(1) NOT NULL DEFAULT 0,
  can_update TINYINT(1) NOT NULL DEFAULT 0,
  can_delete TINYINT(1) NOT NULL DEFAULT 0,
  UNIQUE KEY (role_id, resource)
)

user_roles (user_id, role_id)
-- users tetap tabel yang sudah ada
```

Tabel pendukung yang ditambahkan bersama IAM (`0050_iam.sql`):

```sql
roles.all_permissions TINYINT(1)   -- 1 = wildcard "*" (superadmin), tidak butuh baris seed

user_work_bases (user_id, work_base_id)
-- scope data per user (K3). Daftar kosong BUKAN "semua"; "semua" ditandai
-- users.work_base_scope_all = 1. Rincian: docs/catatan-desain-iam.md.

permissions (resource PK, engine, resource_group, label, mode, action_bit, sort_order)
-- katalog izin: sumber label, grup, dan jenis bit untuk layar matriks izin
```

Role bawaan: `superadmin` (semua bit, dua engine), `management` (V penuh + C/U terbatas),
`hrmanager` (operasional penuh), `auditor` (engine supervisor, V + U hanya untuk catatan audit).

### 3.2 Normalisasi (dijalankan saat memuat izin, bukan saat menyimpan)

```text
untuk setiap (role_permissions):
    jika can_view = 0  →  can_create = can_update = can_delete = 0
```

- Disimpan apa adanya (supaya terlihat apa yang pernah dicentang), dinormalisasi saat dipakai.
- **Pengecualian:** resource aksi (`mode = 'action'`) disimpan `V=1` + bit aksinya. Tanpa V,
  normalisasi akan mematikan bit aksinya sehingga tombol Proses/Generate/Impor ikut mati.
- Hasil normalisasi dipakai bersama oleh backend (guard) dan `/api/v1/*/me` (frontend).
- **Tidak ada cache lintas-request** di v1; cache per-request (satu kali load per request).

### 3.3 Dua jenis resource

**A. Resource data** — punya 4 bit penuh.

| Modul | Resource |
|---|---|
| Organisasi | `branch.profile`, `work_base`, `work_base.point`, `department`, `position`, `salary_grade` |
| Karyawan | `employee`, `employee.movement`, `employee.termination`, `employee.contract`, `employee.document`, `employee.family`, `employee.salary`, `employee.compensation`, `employee.grouping`, `employee.reserve` |
| Jadwal | `schedule.pattern`, `schedule.shift`, `schedule.calendar`, `schedule.roster` |
| Kehadiran | `attendance`, `attendance.log`, `attendance.overtime`, `attendance.consecutive`, `attendance.config`, `attendance.detect` |
| Cuti | `leave.type`, `leave.policy`, `leave.period`, `leave.request`, `leave.balance`, `leave.document`, `leave.setting` |
| Payroll | `payroll.period`, `payroll.run`, `payroll.entry`, `payroll.thr`, `payroll.config` |
| BPJS | `bpjs.membership`, `bpjs.contribution`, `bpjs.config` |
| PPh | `pph.roster`, `pph.annual`, `pph.config` |
| Non karyawan | `nonemployee`, `nonemployee.pph` |
| Kasbon | `kasbon` |
| Laporan | `report`, `report.payroll`, `report.config` |
| Platform | `user`, `role`, `permission`, `audit.log`, `notification`, `filemanager`, `instance`, `push`, `page.setting`, `dashboard`, `statistic` |
| Engine | `engine.switch` |
| Supervisor | `sup.dashboard`, `sup.dataset`, `sup.employee`, `sup.attendance`, `sup.payroll`, `sup.pph`, `sup.reconcile`, `sup.finding`, `sup.report`, `sup.setting` |

**B. Resource aksi** — hanya satu bit yang bermakna; bit lain diabaikan dan disimpan 0.

| Aksi | Resource | Bit | Contoh endpoint |
|---|---|---|---|
| Import | `employee.import`, `employee.contract.import`, `employee.salary.import`, `attendance.log.import`, `leave.request.import`, `schedule.roster.import` | **C** | `POST …/import`, `POST …/import/preview` |
| Generate | `payroll.run.generate`, `schedule.roster.generate`, `leave.accrual`, `pph.roster.generate`, `payroll.thr.generate` | **C** | `POST …/generate` |
| Proses / hitung | `attendance.overtime.calculate`, `payroll.run.process`, `pph.calculate`, `attendance.detect` | **U** | `POST …/hitung-lembur`, `POST …/process` |
| Sync | `attendance.sync` | **U** | `POST …/sync`, `POST …/manual-sync` |
| Approve / reject | `leave.request.approve`, `employee.termination.approve` | **U** | `POST …/approve` |
| Lock / unlock / close | `payroll.run.lock`, `payroll.run.unlock`, `payroll.run.close`, `attendance.lock` | **U** | `POST …/finalisasi`, `…/lock` |
| Ekspor | `employee.export`, `attendance.export`, `leave.export`, `payroll.export`, `bpjs.export`, `pph.export`, `report.export`, `nonemployee.export` | **V** | `GET …/export` |
| Cetak | `employee.contract.print`, `payroll.slip` | **V** | `GET …/print`, `GET …/payslip` |
| Tarik data audit dari Core | `sup.dataset` | **C** | `POST /api/v1/supervisor/dataset/{id}/pull` |
| Impor data audit (Excel) | `sup.dataset` | **C** | `POST …/dataset/{id}/import[/preview]` |
| Hitung ulang audit | `sup.calculate` | **U** | `POST …/dataset/{id}/calculate` |
| Bekukan hasil audit | `sup.lock` | **U** | `POST …/dataset/{id}/lock` |
| Toggle engine (tampil tombol) | `engine.switch` | **V** | tidak ada endpoint — toggle hanya navigasi; akses engine ditegakkan `engine_access` |

> **Catatan penting:** `payroll.slip` (cetak slip) sengaja resource terpisah dari `payroll.entry`.
> Di aplikasi lama `print payslip` terpisah dari `view payroll`; kalau digabung, semua yang bisa
> melihat gaji otomatis bisa mencetak slip — kebocoran data sensitif.

### 3.4 Pemetaan endpoint → bit (default, anti-lupa)

Alih-alih menulis izin manual di 400 route (seperti aplikasi lama), pemetaan dilakukan
**berdasarkan HTTP verb**, dengan pengecualian eksplisit:

| Verb | Bit default |
|---|---|
| `GET` | V |
| `POST` | C |
| `PUT`, `PATCH` | U |
| `DELETE` | D |

Pengecualian wajib dideklarasikan di tabel route (contoh: `POST /…/sync` → `attendance.sync` U,
bukan `attendance` C). `cmd/routedump` mencetak **setiap route + resource + bit + sumber**
(default/override) sehingga route yang lupa dianotasi langsung terlihat.

Aturan tambahan: **tidak ada route mutasi yang boleh memakai bit V.** Diuji oleh tes
`TestNoMutatingRouteUsesView`.

### 3.5 Perilaku: UI dan backend

| Kondisi izin | UI | Backend |
|---|---|---|
| `V=0` | Menu, tab, route, tombol **tidak dirender**; akses URL langsung → halaman 403 | Semua endpoint resource → **403** |
| `V=1, C=U=D=0` | Halaman tampil; tombol Tambah/Edit/Hapus/Proses/Generate/Sync/Approve **disabled** (bukan hilang) | `GET` lolos; semua `POST/PUT/PATCH/DELETE` + endpoint aksi → **403** |
| `V=1, C=1, U=0` | Tambah aktif; Edit/Hapus/Proses disabled | `POST` lolos; `PUT/PATCH/DELETE` + aksi → 403 |
| `V=1, C=U=D=1` | Semua aktif | Semua lolos |

Bentuk 403 standar:

```json
{ "error": { "code": "forbidden", "message": "Anda tidak memiliki izin untuk aksi ini.",
             "resource": "payroll.run.lock", "bit": "update" } }
```

Halaman `Errors/Forbidden.vue` dipakai untuk navigasi langsung ke route tanpa V; **bukan**
halaman kosong dan bukan redirect diam-diam.

### 3.6 Peta izin: tidak menyalin 111 permission lama

Aplikasi lama hanya **referensi**, bukan cetak biru. Matriks izin diturunkan dari katalog
resource kita sendiri:

1. **Katalog** `permissions` memuat setiap resource: engine, grup, label, mode
   (`full` / `action`), dan bit aksi. Satu sumber untuk layar matriks, label UI, dan
   deteksi resource yang salah ketik.
2. **Matriks** tetap di `role_permissions` (V/C/U/D per role per resource). Katalog tidak
   menggantikannya.
3. **Resource aksi selalu disimpan `V=1`.** Normalisasi `V=0 → C/U/D=0` berlaku saat
   memuat; tanpa V=1, aksi seperti `employee.import` (bit C) akan mati sendiri.
4. **Superadmin memakai wildcard.** `roles.all_permissions = 1` memberi kunci `"*"`,
   sehingga modul baru tidak menuntut penambahan baris seed. Baris matriksnya tetap ada
   agar layar izin menampilkan centang sebenarnya.
5. **Peta 111 permission lama** dipakai sebagai daftar periksa cutover — memastikan tidak
   ada kemampuan user nyata yang hilang — bukan sebagai daftar resource baru.

Keputusan lengkap, termasuk alasan bentuk tabel `users` dan aturan scope work base:
[`catatan-desain-iam.md`](catatan-desain-iam.md).

---

## 4. Struktur Folder Backend

```text
D:\hrisserver\
├── api/
│   ├── cmd/
│   │   ├── hris/                 # binary utama: `hris server|client|migrate` (P1)
│   │   ├── server/               # alias lama mode server (dipakai skrip/uji lama)
│   │   ├── migrate/              # runner migrasi mandiri (kompatibel lama)
│   │   ├── mysql2pg/             # alat sekali jalan: salin data MySQL lama → PostgreSQL + verifikasi
│   │   ├── bundle/               # susun bundel client/server: hris.exe + web/dist + migrasi + runtime PostgreSQL (api/pgsql)
│   │   └── routedump/            # cetak route × resource × bit × engine
│   ├── internal/
│   │   ├── app/                  # siklus hidup server/client: PG → migrasi → HTTP → jendela → shutdown
│   │   ├── pgrt/                 # runtime PostgreSQL tertanam (127.0.0.1, data dir di DATA_DIR/pgdata)
│   │   ├── desktop/              # jendela WebView per OS (Windows go-webview2; Linux webview_go/xdg-open)
│   │   ├── instancelock/         # kunci instance klien tunggal per komputer (`client.lock`)
│   │   ├── migrate/              # runner migrasi PostgreSQL + pagar dialek
│   │   ├── testdb/ · integration/ # harness uji terhadap PostgreSQL nyata (gated TEST_DATABASE_DSN)
│   │   ├── auth/                 # login, sesi cookie, muat user + izin, engine access
│   │   │   ├── manager.go        # Manager: issue/parse sesi, Require
│   │   │   ├── permission.go     # Bits{V,C,U,D}, normalisasi, Require(resource, bit)
│   │   │   ├── engine.go         # RequireEngine("core"|"supervisor"), RequireSwitch
│   │   │   └── handlers.go       # login/logout/me (me memuat matriks izin + engine)
│   │   ├── config/
│   │   │   └── config.go         # BRANCH_ID, mode, DATA_DIR, PG_EMBEDDED/DATABASE_DSN, HTTP_ADDR, WEB_DIR, STORAGE_*
│   │   ├── db/
│   │   │   └── db.go             # satu pool PostgreSQL (pgx) per node
│   │   ├── engine/
│   │   │   ├── engine.go         # konstanta Engine, Context, From(ctx)
│   │   │   ├── core/             # core.Deps{DB, Cfg, Auth}, kebijakan cabang
│   │   │   └── supervisor/       # supervisor.Deps{DB, Cfg, Auth}, whitelist tabel Core
│   │   ├── httpx/                # Data, Error, Validation, Forbidden, Page, dsb.
│   │   ├── audit/                # penulis audit_logs (dipakai modul core)
│   │   ├── domain/               # periode, work_base scope, penempatan (dipakai Core)
│   │   ├── sync/                 # (P2–P4, belum ada) mesin sinkron + protokol /api/v1/sync/*
│   │   ├── updater/              # (P6, belum ada) update otomatis: manifest bertanda tangan, staging, rollback
│   │   ├── router/
│   │   │   └── router.go         # middleware + mount dua engine + SPA (+ /api/v1/sync/* di P2)
│   │   │                         # (dipecah core.go/supervisor.go saat modul bertambah)
│   │   └── modules/
│   │       ├── core/
│   │       │   ├── dashboard/    # ringkasan operasional
│   │       │   ├── organization/ # work_base, department, position, salary_grade
│   │       │   ├── reference/    # katalog referensi (pengganti konstanta)
│   │       │   ├── iam/          # user, role, permission (V/C/U/D)
│   │       │   ├── employee/     # data induk, mutasi, kontrak, dokumen, keluarga, terminasi
│   │       │   ├── employeedata/ # gaji, grid gaji, karyawan periode, kompensasi
│   │       │   ├── schedule/     # pola kerja, shift, kalender, roster
│   │       │   ├── attendance/   # log, sync, prepare, audit, lembur, rekap
│   │       │   ├── detect/       # engine deteksi (subpackage murni)
│   │       │   ├── leave/        # cuti
│   │       │   ├── payroll/      # periode, gaji, THR, slip, BPJS
│   │       │   ├── pph/          # PPh 21
│   │       │   ├── nonemployee/  # non karyawan
│   │       │   ├── kasbon/       # kasbon
│   │       │   ├── report/       # laporan + ekspor + cetak
│   │       │   ├── setting/      # kebijakan cabang, konfigurasi payroll
│   │       │   └── platform/     # notifikasi, file manager, audit log, instance
│   │       ├── supervisor/
│   │       │   ├── dashboard/    # ringkasan hasil audit
│   │       │   ├── dataset/      # periode supervisor, buat dataset, tarik Core, impor Excel
│   │       │   ├── employee/     # master karyawan versi supervisor
│   │       │   ├── attendance/   # data kehadiran + hitung ulang (rumus sendiri)
│   │       │   ├── payroll/      # data gaji + hitung ulang (rumus sendiri)
│   │       │   ├── pph/          # hitung ulang PPh (rumus sendiri)
│   │       │   ├── reconcile/    # bandingkan Core vs Supervisor, temuan
│   │       │   ├── report/       # laporan & ekspor auditor
│   │       │   └── setting/      # aturan & tarif versi audit (ber-versi)
│   │       └── shared/           # TANPA RUMUS: format tanggal/uang, enum, konstanta,
│   │                             # validasi murni, parser xlsx
│   ├── go.mod                    # module github.com/hris-majalengka/api
│   └── .env
├── web/
├── scripts/
│   ├── db/                       # 19 migrasi PostgreSQL (core, sup, IAM, seed, data uji)
│   ├── migrate/                  # rbac-map.json, migrasi data, laporan diff
│   └── verify/                   # smoke, sweep, page-sweep
├── docs/ · README.md
└── DATA_DIR (di luar repo)       # pgdata/, storage/, logs/, konfigurasi — %ProgramData%\HRIS / /var/lib/hris
```

### 4.1 Batas kepemilikan file (aturan kerja)

- `modules/core/*` hanya boleh mengimpor `engine/core`, `shared`, `httpx`, `auth`, `domain`.
- `modules/supervisor/*` hanya boleh mengimpor `engine/supervisor`, `shared`, `httpx`, `auth`.
- `modules/shared/*` **tidak boleh** mengimpor `db`, `engine`, atau `modules` mana pun.
- `modules/core/*` tidak boleh mengimpor `modules/supervisor/*`, dan sebaliknya.
- Diuji otomatis: `go test ./internal/modules/... -run TestImportBoundaries` memakai
  `go/packages` untuk memeriksa daftar import. Aturan yang tidak diuji akan dilanggar.

---

## 5. Struktur Folder Frontend

### 5.1 Pohon

```text
web/
├── index.html
├── vite.config.js                 # alias @ → src, proxy /api & /storage
├── package.json
├── public/                        # favicon, templat xlsx, sw.js
└── src/
    ├── main.js                    # createApp + Pinia + Router + directive izin
    ├── App.vue
    ├── styles/
    │   ├── tokens.css             # token; beda aksen visual Core vs Supervisor
    │   ├── components.css         # kelas komponen (dari design-system/)
    │   └── app.css
    ├── lib/
    │   ├── api.js                 # fetch + cookie + prefix engine otomatis
    │   ├── session.js             # muat /me, simpan matriks izin
    │   ├── theme.js · toast.js
    ├── router/
    │   ├── index.js               # root + guard (auth, engine, izin)
    │   ├── core.routes.js         # SEMUA route engine core
    │   └── supervisor.routes.js   # SEMUA route engine supervisor
    ├── stores/
    │   ├── auth.js                # user, roles, engine access
    │   ├── engine.js              # activeEngine, activeWorkBase, switchEngine() — navigasi + preferensi lokal
    │   └── permission.js          # matriks V/C/U/D untuk engine aktif
    ├── composables/
    │   ├── usePermission.js       # can(resource, bit), canView, canCreate, canUpdate, canDelete, canProcess
    │   ├── useEngine.js · useWorkBase.js
    │   └── useTable.js · useForm.js · useExport.js
    ├── components/                # katalog lengkap: docs/komponen-ui.md
    │   ├── index.js               # installUi(app) — semua komponen didaftarkan global
    │   ├── foundation/            # UiIcon, UiTooltip, UiPopover, UiMenu, UiTeleport
    │   ├── form/                  # UiField, UiInput, UiSelect, UiCombobox, UiMultiSelect,
    │   │                          # UiCheckbox, UiSwitch, UiDateInput, UiMonthPicker,
    │   │                          # UiMoneyInput, UiFileInput, UiSearchInput
    │   ├── overlay/               # UiModal, UiConfirmDialog, UiDrawer, UiToastHost,
    │   │                          # UiProgressOverlay
    │   ├── data/                  # UiDataTable, UiPagination, UiBulkBar, UiToolbar,
    │   │                          # UiBadge, UiStatusBadge, UiChip, UiAvatar, UiStatCard,
    │   │                          # UiKvList, UiTimeline, UiTabs
    │   ├── navigation/            # UiPageHeader, UiBreadcrumb, UiStepper, EngineToggle,
    │   │                          # WorkBaseSelect, UiPeriodPicker, UiPageSettingsPanel
    │   ├── report/                # UiReportShell, UiExportMenu, UiPrintFrame
    │   └── domain/                # UiActionButton, UiEmployeePicker, UiImportWizard,
    │                              # UiImportPreviewTable, UiReconcileTable, UiDatasetStatus,
    │                              # UiApprovalActions, UiReasonDialog, UiTerbilang
    ├── layouts/
    │   ├── RootLayout.vue
    │   ├── Admin/                 # AdminLayout, Sidebar, Topbar, Footer
    │   └── Supervisor/            # SupervisorLayout (badge AUDIT), Sidebar, Topbar
    └── pages/
        ├── Index.vue · Auth/LoginPage.vue
        ├── Errors/ForbiddenPage.vue, NotFoundPage.vue
        ├── admin/                 # per-halaman berfolder (gaya Nuxt), kebab-case
        │   ├── dashboard/index.vue
        │   ├── employee/
        │   │   ├── daftar-karyawan/{index.vue,components/}
        │   │   ├── detail/[id].vue
        │   │   └── import/index.vue
        │   ├── payroll/gaji-karyawan/{index.vue,components/}
        │   └── ...
        └── supervisor/
            ├── dashboard/index.vue
            ├── dataset/index.vue           # periode, sumber (Core/Excel), status
            ├── dataset/[id].vue            # rincian dataset: tarik/impor/hitung/kunci
            ├── reconcile/index.vue
            └── laporan/{index.vue,components/}
```

### 5.2 Aturan route

- **Engine:** segmen pertama wajib, hanya `admin` (engine `core`) atau `supervisor`.
- **Module:** satu kata, tunggal, kebab-case — `employee`, `payroll`, `attendance`, `leave`,
  `schedule`, `organization`, `master`, `setting`, `report`, `nonemployee`, `kasbon`, `pph`, `bpjs`,
  `platform`, `reconcile`.
- **Halaman:** kebab-case, wajib.
- **Sub-halaman:** opsional — detail (`detail/[id]`), anak proses (`generate`, `import`).
- Jumlah segmen 3–5. Tidak ada route dengan 2 segmen kecuali `/{engine}/dashboard`.
- **Halaman = satu folder.** `pages/admin/employee/daftar-karyawan/index.vue`; komponen khas
  halaman di `components/` dalam folder yang sama. Komponen yang dipakai ≥2 halaman naik ke
  `src/components/`.
- **Route tetap ditulis eksplisit** di `core.routes.js`/`supervisor.routes.js` (K9), walau
  foldernya mengikuti konvensi. Route menyatakan: `path`, `name`, `component`, `meta.title`,
  `meta.resource`.

Contoh tabel route:

```js
// router/core.routes.js
export default [
  { path: '/admin', redirect: '/admin/dashboard' },
  {
    path: '/admin/employee/daftar-karyawan',
    name: 'core.employee.index',
    component: () => import('@/pages/admin/employee/daftar-karyawan/index.vue'),
    meta: { title: 'Daftar Karyawan', resource: 'employee' },
  },
  {
    path: '/admin/payroll/gaji-karyawan/detail/:id',
    name: 'core.payroll.entry.detail',
    component: () => import('@/pages/admin/payroll/gaji-karyawan/detail/[id].vue'),
    meta: { title: 'Detail Gaji Karyawan', resource: 'payroll.entry' },
  },
]
```

### 5.3 Guard dan tampilan

```text
beforeEach:
  1. belum login            → /login
  2. muat /me bila kosong    → matriks izin + engine_access
  3. engine pada path        → tidak ada di engine_access?  → /403
  4. meta.resource           → canView? tidak → /403
  5. work base aktif         → disuntik ke query semua request data
```

- **Menu** difilter dengan `canView(resource)` — item tanpa V tidak dirender sama sekali.
- **Tombol aksi** memakai `UiActionButton` (`resource` + `action`): otomatis `disabled` bila bit
  tidak ada, plus tooltip alasan. Elemen lain memakai directive `v-can`
  (`v-can:create="'employee'"`) untuk disembunyikan.
- **EngineToggle** hanya dirender bila `engine_access` memuat dua engine **dan**
  `canView('engine.switch')`. Auditor (`["supervisor"]`) tidak pernah melihat toggle.
- **WorkBaseSelect** hanya dirender bila user punya >1 work base.
- Aksen visual berbeda antara Core dan Supervisor (badge/topbar), supaya auditor tidak salah
  mengira sedang melihat data produksi.

### 5.4 Katalog komponen

Rincian lengkap ada di dokumen terpisah: **[`komponen-ui.md`](komponen-ui.md)** — status,
katalog per kategori (fondasi, form, overlay, data, navigasi, laporan, domain), kontrak
komponen kunci, pola halaman baku, konvensi z-index/teleport/aksesibilitas, dan pemetaan
komponen ke fase kerja.

Ringkasnya:

| Kebutuhan | Komponen |
|---|---|
| Dialog & konfirmasi | `UiModal`, `UiConfirmDialog` (+ `useConfirm()`), `UiDrawer` |
| Penjelasan singkat | `UiTooltip` (wajib untuk tombol ikon & tombol disabled), `v-tip` untuk sel tabel |
| Panel mengambang | `UiPopover`, `UiMenu` |
| Umpan balik | `useToast()`, `UiAlert`, `UiEmptyState`, `UiErrorState`, `UiSkeleton`, `UiProgressOverlay` |
| Tabel & daftar | `UiDataTable` (server-side, kolom dari pengaturan halaman), `UiBulkBar`, `UiPagination` |
| Formulir | `UiField` + `UiInput`/`UiSelect`/`UiCombobox`/`UiMultiSelect`/`UiDateInput`/`UiMoneyInput`, `UiFormSection` |
| Izin di UI | `UiActionButton`, `v-can`, `usePermission()` |
| Engine & scope | `EngineToggle`, `WorkBaseSelect`, `UiEngineBadge`, `UiBranchBadge` |
| Laporan & impor | `UiReportShell`, `UiExportMenu`, `UiPrintFrame`, `UiImportWizard` |
| Audit (supervisor) | `UiDatasetStatus`, `UiReconcileTable`, `UiFindingForm` |

Aturan yang mengikat: komponen **tidak memanggil API** dan **tidak menyimpan logika bisnis**;
gaya hanya dari `styles/components.css`; semua komponen didaftarkan global lewat
`components/index.js`, sehingga halaman tidak menulis blok `import`.

### 5.5 UI tambahan untuk mode klien & sinkron (rencana P2–P6)

Kedua mode memakai SPA yang sama. Yang direncanakan bertambah, mengikuti
[`desain-klien-server.md`](desain-klien-server.md) §5.11:

- **Wizard pairing** saat klien pertama dibuka: alamat server + kode pairing, status
  koneksi/sertifikat; setelah berhasil, baru layar login lokal.
- **Status sinkron** (topbar/bilah status, kedua mode): online/offline, waktu sinkron terakhir,
  jumlah perubahan menunggu, konflik terbuka, tombol **"Sinkronkan sekarang"**, versi aplikasi
  + tombol "Periksa pembaruan".
- **Layar konflik sinkronisasi** (khusus superadmin): daftar konflik, perbandingan versi server
  vs klien per kolom, tombol "Pakai versi server" / "Pakai versi klien".
- **Node terdaftar** (server, superadmin): daftar klien, `node_id`, sinkron terakhir, buat kode
  pairing, cabut pairing.
- **Update**: notifikasi versi baru, catatan rilis, tombol pasang/mulai ulang, status rollback.

Semua tombol/menu mengikuti izin yang sama (`UiActionButton`/`v-can`); resource izin barunya
diajukan lewat katalog `permissions` (mis. `sync.node`, `sync.conflict`) — bukan engine baru.

---

## 6. Kontrak API & middleware

### 6.1 Path

```text
GET    /api/v1/health                       (tanpa auth, tanpa engine)
POST   /api/v1/auth/login                   (tanpa auth)
POST   /api/v1/auth/logout
GET    /api/v1/auth/me                      (auth; user + roles + engine_access + izin per engine)
GET    /api/v1/core/employee?work_base_id=…
POST   /api/v1/core/payroll/run/generate
POST   /api/v1/supervisor/dataset                  (buat dataset: sumber core|excel)
POST   /api/v1/supervisor/dataset/{id}/pull        (tarik dari Core → sup_*)
POST   /api/v1/supervisor/dataset/{id}/import      (impor Excel; ada /preview)
POST   /api/v1/supervisor/dataset/{id}/calculate   (hitung ulang)
POST   /api/v1/supervisor/dataset/{id}/lock        (bekukan hasil)
GET    /api/v1/supervisor/reconcile?period_id=…    (bandingkan dengan Core)

# Protokol antar-node klien ↔ server (P2–P4; bukan endpoint engine — lihat catatan di bawah)
POST   /api/v1/sync/pair
POST   /api/v1/sync/push
GET    /api/v1/sync/pull?after_seq=…
GET    /api/v1/sync/bootstrap?after_seq=…
POST   /api/v1/sync/blob/{sha256}
GET    /api/v1/sync/conflicts
POST   /api/v1/sync/conflicts/{id}/resolve
POST   /api/v1/sync/upgrade-check
```

- Engine **selalu** ada di path API. Tidak ada header `X-Engine-Mode` (path sudah otoritatif);
  header hanya dipakai aplikasi mobile bila nanti dibutuhkan.
- `/storage/{core|supervisor}/...` mengikuti pemisahan yang sama.
- **`/api/v1/sync/*` adalah pengecualian sadar** atas aturan "engine selalu di path": ia
  protokol antar-node (klien ↔ server), bukan endpoint engine core/supervisor. Autentikasinya
  device token (bukan cookie sesi); otorisasinya memeriksa ulang RBAC aktor di server memakai
  kebijakan tabel per engine (`sync_table_policy` → resource + bit). Detail kontrak:
  [`desain-klien-server.md`](desain-klien-server.md) §5.4–§5.6.
- Antara klien dan server hanya lewat **HTTPS** dengan sertifikat server yang dipin klien saat
  pairing; klien tidak pernah membuka koneksi database ke server (K13, K14).
- Di mode klien, seluruh endpoint engine dilayani proses lokal yang sama di `127.0.0.1`; UI
  tidak membedakan mode.

### 6.2 Rantai middleware

```text
recoverer → requestLog → securityHeaders → cors
  → [auth: sesi cookie]                        → 401
  → [engineGuard: path engine ∈ engine_access] → 403
  → [workBaseScope: validasi work_base_id]     → 403
  → [permission: resource + bit]               → 403
  → handler
```

Urutan ini mengikat: engine harus diperiksa sebelum izin, karena matriks izin berbeda per engine.

Pengecualian: `/api/v1/sync/*` (P2–P4) dipasang di luar group `/core` dan `/supervisor`, tidak
melewati middleware sesi cookie/engine guard, dan memakai device token + kebijakan tabel (§6.1).

### 6.3 Bentuk respons

Satu bentuk saja (tidak mengulang empat varian aplikasi lama):

```jsonc
{ "data": { … } }                                   // 200 satu objek
{ "data": [ … ], "meta": { "page":1, "per_page":20, "total":38, "last_page":2 } }
{ "error": { "code":"forbidden", "message":"…", "fields": {…} } }
```

Status: `200`, `201`, `204`, `400`, `401`, `403`, `404`, `409` (konflik/duplikat), `422`
(validasi), `500`.

---

## 7. Alur bisnis

### 7.1 Core (produksi)

```text
kebijakan cabang (setting) ─┐
work_base / bagian / posisi ─┴─► employee ──► penempatan ──► kontrak ──► karyawan periode
                                                             │
shift / pola kerja / kalender ──► roster ◄── cuti            │
                                    │                        │
                    import log ──► attendance ◄──────────────┘
                                    │
                        lembur & uang makan (hitung)
                                    │
        payroll ◄── BPJS ◄── PPh ◄──┴── kasbon ──► slip ──► TUTUP PERIODE
                                                                  │
                                                                  ▼ (opsional: ditarik auditor)
                                                            engine supervisor
```

### 7.2 Supervisor (audit)

Core **tidak mengirim apa pun** ke supervisor. Bila auditor ingin memakai data Core, ia yang
melakukan penarikan (sumber `core`, §2.3) — atau ia impor Excel sendiri tanpa menyentuh Core.

```text
sumber ditentukan auditor — periode supervisor (sup_periods) + work base
        │
        ├─ (a) tarik dari Core  ──► salin ke sup_*   (snapshot, core_version dicatat)
        └─ (b) impor Excel      ──► validasi + pemetaan kolom ──► sup_*
                        │
                        ▼
        sup_* = bahan tunggal perhitungan auditor
                        │
                        ├─► hitung ulang kehadiran/lembur (rumus sendiri)
                        ├─► hitung ulang payroll & PPh (rumus sendiri)
                        ├─► simpan hasil → sup_payroll_results / sup_pph_results
                        ├─► rekonsiliasi Core vs Supervisor → sup_reconciliations
                        └─► temuan → sup_findings → laporan & ekspor
```

Kedua mode menjalankan alur yang sama. Di mode klien, seluruh alur di atas berjalan penuh secara
offline terhadap PostgreSQL lokal; perubahan masuk outbox dan tersinkron ke server lewat protokol
§6.1, lalu tersebar ke klien lain lewat pull. RBAC tetap berlaku di klien dan diperiksa ulang di
server saat push.

---

## 8. Fase kerja

Setiap fase punya kriteria selesai yang bisa diuji. Tidak ada fase yang dianggap selesai tanpa
bukti.

| Fase | Isi | Kriteria selesai |
|---|---|---|
| **F0 Fondasi** | config (1 DSN + `BRANCH_ID`), store, auth V/C/U/D + engine access, httpx, router chi, `/api/v1/auth/me`, 403 | (a) login 3 role; (b) role core-only ditolak di `/api/v1/supervisor/*`; (c) role V-saja: GET 200, POST/PUT/DELETE 403; (d) `go test ./...` lulus |
| **F1 RBAC & migrasi** | tabel `roles`/`role_permissions`, seed 4 role, peta 111 permission lama, laporan diff | semua role lama punya kapabilitas setara; diff tanpa kehilangan; matriks izin ditinjau pemilik produk |
| **F2 Shell UI** | layout, sidebar berbasis izin, EngineToggle, WorkBaseSelect, halaman 403, tombol disabled | 3 akun demo (full, read-only, auditor) melihat shell yang berbeda; audit UI: tidak ada tombol aktif tanpa izin |
| **F3 Modul pilot** | `organization` (work_base, titik absen, department, position, salary_grade) + katalog `reference` end-to-end | ✅ CRUD + guard + UI sesuai matriks; data lama utuh; smoke API/UI lulus (`verifikasi.md` §13) |
| **F4a Kalender** | `schedule.calendar`: kalender kerja + pola hari (kerja/setengah/libur) + hari libur, impor data lama | ✅ 2 kalender/19 libur tersalin; CRUD + guard + UI; smoke API/UI lulus (`verifikasi.md` §14) |
| **F4 Modul Core inti** | employee → schedule → attendance | alur jadwal→kehadiran berjalan dengan data nyata; lembur terhitung |
| **F5 Engine supervisor** | skema `sup_*`, dataset dua sumber (tarik Core + impor Excel), hitung ulang 1 komponen (lembur/UM), rekonsiliasi | dataset dari Excel dan dari Core menghasilkan bentuk tabel yang sama; laporan selisih per karyawan per komponen; selisih tak terjelaskan = 0 pada data uji |
| **F6 Sisa modul** | payroll, PPh, BPJS, cuti, nonemployee, kasbon, report, platform | bertahap per domain, masing-masing dengan uji + sweep |

F0–F3 adalah gerbang: kalau pola di F3 belum nyaman, jangan lanjut ke F4.

**Status saat ini:** F0 (setup, migrasi, auth, RBAC, engine guard, 403), F2 (layout, toggle
engine, login), dashboard, F1 (katalog izin, matriks 4 role, scope work base per user),
F3 Data Master (work base, titik absen, bagian, jabatan, golongan gaji, katalog referensi),
F4a Kalender & Hari Libur, dan **F4 Karyawan item 1 (Daftar Karyawan)** sudah dikerjakan.
Selanjutnya **P0 migrasi MySQL→PostgreSQL** dan **P1 PostgreSQL tertanam & binary
`hris server|client`** sudah dikerjakan (lihat
[`desain-klien-server.md`](desain-klien-server.md) dan `verifikasi.md` §16–§17);
uji integrasi P0 berjalan pada PostgreSQL tertanam yang dinyalakan `internal/pgrt`.
Bukti ada di [`verifikasi.md`](verifikasi.md); keputusan IAM di
[`catatan-desain-iam.md`](catatan-desain-iam.md); rencana & deviasi F3 di
[`rencana-data-master.md`](rencana-data-master.md); rencana tujuh item karyawan di
[`rencana-karyawan.md`](rencana-karyawan.md). Item karyawan 2–7 belum.

### 8.1 Fase mode server & klien (PostgreSQL tertanam → sinkron → installer → updater)

Rincian isi & kriteria selesai tiap fase ada di [`desain-klien-server.md`](desain-klien-server.md) §6.
Fase ini melanjutkan F0–F4; modul bisnis F4–F6 boleh berjalan paralel, tetapi P2 tidak dimulai
sebelum P0–P1 terbukti di kedua mode.

| Fase | Isi | Status |
|---|---|---|
| P0 Migrasi PostgreSQL | Driver `pgx`, 19 migrasi & kueri modul ditulis ulang, `cmd/mysql2pg` untuk data lama | ✅ |
| P1 PostgreSQL tertanam & satu binary | `internal/pgrt`, `hris server\|client\|migrate`, jendela WebView, lock instance klien | ✅ |
| P2 Fondasi sync & pairing | Skema `sync_*` + kolom `rev` + trigger/outbox, ID global `node_id`, TLS + pairing, bootstrap snapshot, kebijakan tabel + RBAC push | ⬜ |
| P3 Sinkron penuh | Semua tabel tersinkron, grup transaksi atomik, tombstone, `unique_violation` di klien asal, blob berkas, jadwal + tombol sinkron, status sinkron UI | ⬜ |
| P4 Konflik & keputusan superadmin | `sync_conflicts`, grup ditahan sampai diputus, layar perbandingan & keputusan, distribusi keputusan, penanda konflik di klien | ⬜ |
| P5 Installer & layanan OS | `.exe` Windows + `install.sh` Linux dengan pilih mode, Windows service/systemd, firewall, shortcut, wizard pairing, data klien per komputer, backup lokal & `hris restore` | ⬜ |
| P6 Update otomatis | Updater, kontrak manifest bertanda tangan, staging + pasang saat restart, backup sebelum migrasi, rollback, gerbang `upgrade_required` | ⬜ |

> Bundel awal untuk kedua mode — `hris.exe`, `web/dist`, `scripts/db`, dan runtime PostgreSQL
> (`api/pgsql`) — sudah dapat dibuat dengan `go run ./cmd/bundle` (lihat README). Installer
> `.exe`/`install.sh`, layanan OS, dan backup tetap bagian P5.

---

## 9. Asumsi yang perlu dikonfirmasi

Ditulis eksplisit supaya bisa dikoreksi sebelum F0. Nomor 1 dan 2 yang paling menentukan.

1. **Templat Excel per jenis data** (kehadiran, komponen gaji, PPh) dan pemetaan kolomnya. Usulan:
   templat resmi disediakan sistem, pemetaan disimpan per dataset sehingga auditor bisa
   menyesuaikan sendiri, dan pemetaan yang dipakai ikut tercatat di `sup_datasets`.
2. **Pencocokan identitas karyawan lintas sumber**: lewat `employee_code` lebih dulu, lalu NIK.
   Yang tidak cocok masuk daftar `unmatched` di rekonsiliasi — bukan error yang menggagalkan
   seluruh proses.
3. **Daftar tabel Core yang boleh ditarik** bersifat tetap (whitelist), bukan dipilih bebas oleh
   auditor. Tujuannya agar "tarik dari Core" tidak menjadi pintu akses ke seluruh database.
4. **Auditor memakai tabel `users` yang sama** dengan role `auditor` + `engine_access`
   `["supervisor"]`, bukan tabel user terpisah.
5. **`BRANCH_ID` di `.env` bersifat pengaman**, bukan sumber kebenaran; identitas cabang
   sebenarnya di tabel `branch` (satu baris). Server menolak start bila keduanya tidak cocok.
6. **Field yang boleh di-override per work base** belum ditetapkan. Usulan awal: hanya
   `jam_kerja_default`, `kalender_libur`, `tunjangan_transport`. Sisanya milik cabang.
7. **`modules/shared` bebas rumus.** Kalau nanti muncul kebutuhan rumus bersama, itu tanda
   K7 dilanggar — harus dibahas, bukan ditambahkan diam-diam.
8. **Bahasa kode:** identifier Inggris, label UI Indonesia (konsisten dengan aplikasi lama).
9. **Periode supervisor tidak terikat periode Core.** Pemetaan `sup_periods` → `pay_periods`
   hanya diperlukan saat menarik data atau merekonsiliasi, dan boleh kosong.
10. **Detail protokol sinkron & kemasan** belum ditetapkan pemilik produk (diserahkan ke
    pembangun): bentuk payload push/pull, batas batch, isi trigger & tabel `sync_*`, format
    file konfigurasi & subperintah CLI, pustaka runtime PostgreSQL tertanam, mekanisme
    rollback update, serta gaya UI halaman pairing/sinkron/konflik. Daftar lengkap:
    [`desain-klien-server.md`](desain-klien-server.md) §8.

---

## 10. Risiko & mitigasi

| Risiko | Dampak | Mitigasi |
|---|---|---|
| Dua implementasi perhitungan menyimpang karena bug | Auditor membandingkan angka yang sama-sama salah, atau selisih palsu | Dokumen aturan Core vs Supervisor; rekonsiliasi dijalankan tiap periode; uji dengan data produksi |
| 111 permission lama hilang saat migrasi | User kehilangan akses, operasional berhenti | Laporan diff wajib; uji login per role sebelum cutover |
| Route berubah | Bookmark & tautan lama mati | Peta redirect dari URL lama ke baru; diuji otomatis |
| Modul supervisor menulis tabel Core | Data produksi rusak tanpa terlihat | Tes pindai SQL + whitelist tabel per modul; review menolak perubahan semacam itu |
| Impor Excel tidak konsisten (kolom berubah, baris ganda) | Angka audit salah sejak input | Templat resmi + pratinjau dua fase + laporan baris gagal; hash file dicatat |
| Snapshot basi dipakai sebagai bukti | Kesimpulan audit menyesatkan | Status `stale` wajib tampil di layar & di laporan; hasil `locked` diberi tanggal hitung |
| Supervisor tanpa data Core tidak teruji | Kemandirian hanya klaim | Tes pipeline pada database yang hanya berisi tabel `sup_*` |
| Dokumen aturan tidak diperbarui | Selisih tidak bisa dijelaskan | Setiap perubahan aturan perhitungan wajib menyertakan perubahan dokumen di PR yang sama |
| Cakupan modul terlalu besar sekaligus | Mengulang kegagalan sprint sebelumnya | F0–F3 sebagai gerbang; modul per domain, bukan sekaligus |
| Konflik sinkron klien ↔ server / kunci unik bentrok | Data antar-node tidak konsisten atau hilang | Push/pull atomik per grup; dua versi konflik disimpan & diputus superadmin; `unique_violation` ditolak di klien asal lalu diperbaiki (`desain-klien-server.md` §5.6–§5.7) |
| Klien dimodifikasi melewati RBAC | Perubahan tidak sah masuk server | Device token + pemeriksaan ulang RBAC aktor di server; penolakan tercatat dan tampil di status sinkron |
| Update otomatis gagal di tengah jalan | Aplikasi tidak bisa start / data rusak | Manifest bertanda tangan + sha256, staging, backup sebelum migrasi, rollback ke versi sebelumnya (`desain-klien-server.md` §5.9) |

Risiko khusus mode klien, sinkronisasi, PostgreSQL tertanam, dan kompatibilitas protokol versi
selengkapnya ada di [`desain-klien-server.md`](desain-klien-server.md) §9.
