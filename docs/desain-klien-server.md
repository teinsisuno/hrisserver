# Desain — Mode Server & Klien (Offline-First, PostgreSQL Tertanam, Update Otomatis)

Dokumen desain untuk memproyeksikan HRIS v2 (lihat [`arsitektur.md`](arsitektur.md))
menjadi satu bundel aplikasi dengan **dua mode: server dan klien**, klien bisa bekerja
penuh tanpa jaringan, sinkronisasi dua arah pull/push, penyimpanan PostgreSQL tertanam,
instalasi Linux/Windows yang memilih mode, dan pembaruan otomatis dari server updater
sendiri di `https://uptd-apps.tein.my.id`.

**Status:** disetujui arahnya pada sesi 18 Desember 2026. **P0 (migrasi PostgreSQL) dan
P1 (PostgreSQL tertanam & binary dua mode) sudah dikerjakan** — bukti di
[`verifikasi.md`](verifikasi.md) §16–§17; ringkasan di [`arsitektur.md`](arsitektur.md) §8.1.
P2–P6 belum.
**Ukuran:** proyek besar. Fondasi PostgreSQL harus selesai sebelum mesin sinkronisasi
dibangun.

---

## 1. Maksud & alasan

Aplikasi akan dipakai di lapangan dengan jaringan yang tidak selalu tersedia. Karena itu
aplikasi desktop (mode klien) adalah bentuk utama pemakaian sehari-hari: semua modul
bisa dijalankan offline, batasnya hanya RBAC. Mode server menjadi pusat data cabang —
melayani web dan menjadi pasangan sinkronisasi klien. Keduanya berasal dari satu kode,
satu bundel, satu UI.

Selain itu, penyimpanan harus mandiri (tidak menuntut admin memasang database terpisah)
dan aplikasi harus bisa memperbarui dirinya dari server updater milik sendiri.

### Keputusan yang sudah dikunci bersama pemilik produk

| # | Keputusan | Konsekuensi |
|---|---|---|
| D1 | Satu bundel, dua mode: **server** dan **klien**; mode dipilih saat instalasi | Satu kode, satu binary, perbedaan mode hanya peran saat dijalankan |
| D2 | Mode server hanya diakses lewat **web** dan **aplikasi klien**; ada GUI tetapi tidak wajib tampil (boleh headless) | HTTP API satu-satunya pintu; tidak ada port database terbuka; layanan latar belakang tanpa jendela |
| D3 | Mode server **otomatis jalan saat Windows restart** | Terdaftar sebagai Windows service; padanan systemd di Linux |
| D4 | Mode klien adalah **aplikasi desktop GUI** (Go + Wails atau WebView) | Jendela native menampilkan web UI lokal |
| D5 | Klien hanya terhubung ke **satu alamat server** yang didaftarkan | Sinkronisasi selalu 1 pasangan klien ↔ server; tidak ada multi-server |
| D6 | Klien bisa melakukan **semua** saat offline; batas hanya RBAC | Semua tabel (core, supervisor, IAM, setting, berkas) ikut sinkron dua arah |
| D7 | Sinkronisasi dua arah: **pull dan push**; terjadwal dan on-demand (tombol) | Satu mesin sinkron dipakai kedua pemicu |
| D8 | Konflik record **tidak diselesaikan otomatis**; superadmin memilih data mana yang dipakai | Kedua versi disimpan; layar keputusan konflik wajib ada |
| D9 | Penyimpanan bawaan **PostgreSQL tertanam**, dijalankan aplikasi sendiri | Pindah dari MySQL ke PostgreSQL; binary PostgreSQL ikut dalam bundel |
| D10 | Instalasi lewat **script Linux** atau **file `.exe`** Windows, memilih mode | Kedua OS, kedua mode, dari bundel yang sama |
| D11 | **Update otomatis** dari `https://uptd-apps.tein.my.id` | Kontrak manifest + paket bertanda tangan; server updater masih dibangun |
| D12 | Instalasi klien **per komputer** (satu data & `node_id` per mesin; semua akun OS berbagi) | Folder data machine-wide; backend lokal satu instance |
| D13 | Update klien diunduh **langsung dari internet** ke `uptd-apps.tein.my.id`; server bukan cermin paket | Klien butuh akses internet untuk update; rilis menjaga kompatibilitas protokol |
| D14 | Kunci unik bentrok **ditolak di klien asal**, bukan konflik superadmin | Status `unique_violation`; record ditandai perlu perbaikan di klien asal |

### Usulan desain (keputusan saya, bisa dikoreksi saat implementasi)

| # | Usulan | Alasan |
|---|---|---|
| U1 | Sinkronisasi **tingkat aplikasi** (record-level, lewat HTTP API), bukan replikasi PostgreSQL | Konflik bisa ditampilkan & diputuskan superadmin; RBAC dan audit tetap berlaku (lihat §3) |
| U2 | Jendela klien memakai **WebView shell** (`webview_go`) yang menunjuk `http://127.0.0.1:<port>`, bukan Wails | UI sudah dilayani HTTP lokal; kelebihan Wails (bindings/IPC) tidak dipakai; lebih ringan |
| U3 | **Satu binary** dengan subperintah `server` dan `client` | UI, API, auth, migrasi identik di kedua mode |
| U4 | ID global memakai **prefix node_id + counter 64-bit** (bukan UUID sebagai PK) | FKs dan kode `int64` yang sudah ada tetap jalan; ID buatan dua mesin tidak pernah bentrok |
| U5 | Konflik diputuskan **per record (versi utuh)**, bukan per field | Sederhana, mudah dijelaskan; per field bisa menyusul tanpa mengubah data konflik yang tersimpan |
| U6 | Transport sinkronisasi memakai **TLS dengan pinning sertifikat server** saat pairing | Aman di LAN tanpa harus punya CA; klien menolak server yang sertifikatnya berubah |
| U7 | Server menerima push dengan **device token + actor_user_id**, dan **memeriksa ulang RBAC aktor** | Klien yang dimodifikasi tidak bisa melewati RBAC server |
| U8 | Sinkronisasi hanya untuk **satu cabang** (K2 tetap); klien adalah node cabang yang sama | Tidak mengubah model single-branch |

---

## 2. Sasaran, non-sasaran, anti-sasaran

### Sasaran

1. Kedua mode terpasang dari bundel yang sama; installer menanyakan mode.
2. Server berjalan headless sebagai layanan, otomatis hidup saat boot, melayani web di
   LAN dan klien; admin bisa membuka GUI yang sama dari browser lokal kapan saja.
3. Klien desktop menjalankan seluruh aplikasi dengan PostgreSQL lokal tanpa jaringan.
4. Perubahan saat offline (buat/ubah/hapus, semua modul) tersinkron ke server dan
   tersebar ke klien lain lewat pull/push, terjadwal dan lewat tombol.
5. Record yang diubah di dua sisi menjadi konflik; superadmin melihat kedua versi dan
   memilih yang dipakai; tidak ada data yang hilang diam-diam.
6. Tidak ada database yang bisa diakses dari jaringan; satu-satunya komunikasi antar
   mesin adalah HTTP(S) API.
7. Aplikasi memperbarui diri dari server updater bertanda tangan; pembaruan gagal tidak
   merusak data.
8. Semua prinsip [`arsitektur.md`](arsitektur.md) §1 (satu engine per request, angka core
   vs supervisor terpisah, izin V/C/U/D, UI mengikuti izin) tetap berlaku.

### Non-sasaran

- Multi-tenant / multi-cabang dalam satu server (K2 tetap).
- Klien terhubung ke lebih dari satu server, atau server menyinkron ke server lain.
- Sinkronisasi selektif per work base atau per tabel oleh pengguna (semua data cabang
  ikut; scope work base tetap mengatur siapa melihat apa di UI/API).
- Merge otomatis per field / CRDT.
- Mobile app, atau mengubah model RBAC V/C/U/D.
- Mode server tanpa GUI sama sekali untuk administrasi — GUI-nya web UI yang sama.

### Anti-sasaran (kalau terjadi, desain gagal)

- Perubahan klien tertimpa atau hilang tanpa tercatat sebagai konflik.
- RBAC bisa dilewati dengan mengubah data lokal klien lalu mendorongnya.
- Port PostgreSQL terbuka ke jaringan, atau klien konek langsung ke PostgreSQL server.
- Update otomatis merusak database atau meninggalkan aplikasi tidak bisa start.
- Sinkronisasi sebagian merusak relasi antar tabel (mis. detail tanpa induk).

---

## 3. Pendekatan yang dipertimbangkan

### 3.1 Sinkronisasi

| Opsi | Cara kerja | Plus | Minus | Putusan |
|---|---|---|---|---|
| **A. Tingkat aplikasi** | Mesin sync di Go: record punya `rev`; klien punya outbox perubahan lokal dan kursor pull; push mengirim perubahan, pull menarik perubahan sejak kursor; tabrakan revisi → tabel konflik | Konflik terlihat & diputus superadmin; RBAC/audit berlaku; payload kecil; tidak terikat versi PostgreSQL | Perlu skema metadata + trigger/outbox dan penanganan konflik di semua tabel | **Dipilih** |
| B. Replikasi PostgreSQL (logical replication/WAL) | Postgres klien mereplikasi langsung dari Postgres server | Semua tabel otomatis | Tidak ada tempat keputusan superadmin (yang menang otomatis di DB); RBAC dilewati; skema & versi PG harus identik; update PG tersangkut | Ditolak |
| C. Tukar file (dump/CSV) | Ekspor/impor berkala manual | Sederhana | Kasar, tidak inkremental, konflik tak dapat dijelaskan, tidak cocok dengan tombol sinkron | Ditolak |

### 3.2 Bentuk GUI klien

| Opsi | Plus | Minus | Putusan |
|---|---|---|---|
| **WebView shell** (`webview_go` / WebView2 / WebKitGTK) menunjuk server lokal | Jendela native tipis; UI/API tetap HTTP; satu kode dengan mode server; tanpa IPC | Perlu runtime WebView (Windows: WebView2; Linux: paket WebKitGTK) | **Dipilih** |
| Wails | Tooling desktop lengkap, bindings Go↔JS | Bindings tidak terpakai karena UI sudah bicara HTTP; lapisan build/asset tambahan; mode headless server tetap tidak butuh ini | Ditolak; bisa ditinjau ulang bila butuh fitur desktop lanjutan |
| Browser biasa ke `localhost` | Nol dependensi tambahan | Tidak terasa aplikasi desktop (D4) | Ditolak untuk klien; tetap dipakai untuk membuka GUI server |

### 3.3 Database

| Opsi | Putusan |
|---|---|
| **Satu dialek: PostgreSQL untuk semua lingkungan** (server, klien, pengembangan) — driver `pgx`, 19 migrasi ditulis ulang, data MySQL lama dipindahkan sekali jalan | **Dipilih** |
| Dukungan ganda MySQL + PostgreSQL | Ditolak: dua dialek SQL di seluruh modul dan dua jalur uji, padahal PostgreSQL tertanam wajib |

PostgreSQL tertanam dijalankan dari **binary resmi PostgreSQL** yang ikut dalam bundel
(kandidat pustaka: `fergusstrange/embedded-postgres`), sebagai proses anak yang dimulai
dan dihentikan aplikasi. Server tetap boleh diarahkan ke PostgreSQL eksternal lewat
konfigurasi bila suatu saat diperlukan, tetapi bukan keharusan.

### 3.4 Update otomatis

| Opsi | Putusan |
|---|---|
| **Updater di dalam aplikasi** yang membaca manifest bertanda tangan dari `uptd-apps.tein.my.id`, mengunduh paket, memverifikasi hash & tanda tangan, lalu memasang saat restart | **Dipilih** |
| Updater sistem operasi / package manager | Ditolak: tidak seragam antara Windows dan Linux, dan tidak memilih paket per mode/versi sync |

---

## 4. Arsitektur besar

```text
                      ┌──────────────── SERVER (1 mesin, 1 cabang) ────────────────┐
  browser LAN  ─────► │  HTTP(S) API + SPA :8091  (tanpa jendela bila headless)     │
  (web UI)            │        │                                                   │
                      │        ├── engine core      ──► tabel core                │
  aplikasi klien ───► │        ├── engine supervisor ──► sup_*                     │
  (HTTP S + sync)     │        ├── /api/v1/sync/*  (node-to-node, device token)   │
                      │        └── PostgreSQL tertanam (hanya 127.0.0.1/socket)   │
                      │  layanan OS: Windows service / systemd, autostart         │
                      └───────────────┬───────────────────────────────────────────┘
                                      │ HTTPS (sertifikat dipin) — pull/push terjadwal & tombol
                      ┌───────────────┴───────────────┐
                      │  KLIEN (desktop, aplikasi utama)│
                      │  WebView ──► HTTP 127.0.0.1     │
                      │  modul core + supervisor (lokal)│
                      │  worker sinkron (1 alamat server)│
                      │  PostgreSQL tertanam (lokal)    │
                      │  storage berkas lokal           │
                      └─────────────────────────────────┘
```

Prinsip yang dipegang:

- **Kedua mode menjalankan aplikasi yang sama** (router, modul, migrasi, UI). Mode hanya
  mengubah: alamat dengar HTTP, service/autostart, ada tidaknya jendela, dan aktif
  tidaknya worker sinkron.
- **Server tetap satu cabang.** Klien yang dipasangkan adalah node dari cabang yang sama,
  bukan cabang lain.
- **Satu pintu:** klien tidak pernah membuka koneksi database ke server; semua lewat
  HTTP(S) API.

---

## 5. Detail desain

### 5.1 Satu binary, dua peran

```text
hris server     # layanan: HTTP di 0.0.0.0:8091 (config), Postgres tertanam, tanpa jendela
hris client     # desktop: HTTP di 127.0.0.1:<port acak/terpilih>, Postgres tertanam,
                # jendela WebView menunjuk ke http://127.0.0.1:<port>, worker sinkron aktif
hris migrate    # (dipertahankan) migrasi manual; kedua mode juga menjalankan migrasi saat start
```

- Mode disimpan di konfigurasi instalasi (mis. `config.toml` / `.env` di folder data).
  Tidak ada cara pindah mode selain instalasi ulang / reset; mode ditentukan installer.
- Folder data **per komputer** (satu instalasi = satu node, kedua mode): Windows
  `%ProgramData%\HRIS`; Linux `/var/lib/hris` (installer menyetel grup & izin akses
  agar akun pengguna di komputer itu bisa menjalankan aplikasi). Isi: `pgdata/`,
  `storage/`, `config`, `logs/`, `backup/`. Semua akun OS di komputer itu memakai data
  dan `node_id` yang sama — lihat keputusan D12.
- Konfigurasi aplikasi tetap memakai pola `.env` yang sekarang (`APP_PORT`, `BRANCH_ID`,
  `SESSION_SECRET`, `STORAGE_DIR`, dll.), ditambah bagian baru: mode, alamat dengar, data
  dir PostgreSQL tertanam atau DSN eksternal, interval sinkron.
- Server headless: tidak membuka browser/jendela. GUI server = web UI yang sama, dibuka
  admin di `http://127.0.0.1:8091` (atau lewat LAN) memakai browser biasa.
  Opsional belakangan: perintah `hris gui` membuka jendela WebView ke server lokal.
- Klien: saat start, aplikasi menyalakan PostgreSQL tertanam, menjalankan migrasi bila
  perlu, menyalakan HTTP lokal, lalu membuka jendela WebView ke sana. Bila WebView gagal
  (mis. runtime belum ada), tampilkan pesan yang jelas + tawarkan buka di browser.
- Klien **satu instance per komputer**: bila backend lokal sudah berjalan (mis. dibuka
  akun OS lain), peluncur berikutnya hanya membuka jendela WebView ke port lokal yang
  sudah ada (port dicatat di lock file), tidak menyalakan PostgreSQL kedua. Sesi login
  tetap per akun lewat profil WebView/cookie masing-masing.

### 5.2 PostgreSQL tertanam & perpindahan dari MySQL

**Perubahan aplikasi:**

- Driver `github.com/jackc/pgx/v5` (lewat `database/sql` stdlib). `internal/db` membuka
  pool ke PostgreSQL tertanam atau DSN eksternal.
- 19 file migrasi di `scripts/db/` ditulis ulang ke dialek PostgreSQL (tipe, boolean,
  `GENERATED ... AS IDENTITY` atau ID aplikasi §5.3, index, partial index, tanpa
  `ENGINE=InnoDB`/`UNSIGNED`/`ON UPDATE CURRENT_TIMESTAMP` — pakai trigger `updated_at`).
  File `0010_import_legacy.sql` yang memakai `CREATE TABLE ... LIKE hris_go.*` tidak bisa
  dipindah apa adanya; skema hasil impor ditulis eksplisit di PostgreSQL dan jalur impor
  data lama ditangani alat migrasi data (di bawah).
- Seluruh query di modul core/supervisor/domain/auth disesuaikan ke PostgreSQL
  (`$1` placeholder, `RETURNING`, `ILIKE`, tipe `boolean`, `jsonb`, dsb.). `pgx` stdlib
  memakai `$n`, jadi semua query yang memakai `?` harus diubah — ini pekerjaan mekanis
  yang luas; dikerjakan terlebih dahulu sebelum apa pun di dokumen ini.
- `cmd/routedump`, tes, dan skrip verifikasi ikut pindah.

**PostgreSQL tertanam:**

- Binary resmi PostgreSQL (versi mayor dipatok, sama untuk server & klien dan
  platform) ada di bundel; aplikasi mengekstrak/memakainya dari folder instalasi dan
  menjalankan proses anak dengan data dir di folder data aplikasi.
- Proses PostgreSQL **hanya mendengarkan `127.0.0.1` (atau Unix socket)**. Tidak ada
  akses jaringan ke PostgreSQL, di mode mana pun.
- Aplikasi menunggu Postgres siap, menjalankan migrasi yang belum diterapkan, lalu
  menyalakan HTTP. Saat berhenti, aplikasi menghentikan Postgres dengan bersih.
- Jika proses mati mendadak, saat start berikutnya aplikasi menangani lock file/pid dan
  memastikan Postgres bisa start; bila rusak, tawarkan pemulihan dari backup terakhir.
- Mode server boleh memakai PostgreSQL eksternal bila dikonfigurasi (mis. DSN). Mode
  klien selalu tertanam.

**Migrasi data sekali jalan (MySQL → PostgreSQL):**

- Alat `cmd/mysql2pg` membaca database MySQL yang berjalan sekarang, menulis ke
  PostgreSQL dengan ID dipertahankan (termasuk 7 akun lama & hash bcrypt sesuai
  [`catatan-desain-iam.md`](catatan-desain-iam.md)), dan memverifikasi jumlah baris +
  checksum per tabel.
- Bila instalasi belum punya data produksi, cukup inisialisasi PostgreSQL segar lewat
  migrasi + seed.

**Update mayor PostgreSQL** ditangani terpisah oleh updater (§5.9): update minor menukar
binary; update mayor memakai prosedur dump/restore ke data dir baru dengan backup lebih
dulu.

### 5.3 Identitas global: node_id & ID record

Karena server dan klien sama-sama boleh membuat record (termasuk data master), ID
auto-increment yang berdiri sendiri pasti bentrok. Solusi yang dipilih (U4):

- Setiap instalasi punya **`node_id` 16-bit** (0–65535). **Server selalu `node_id = 0`.**
  Klien mendapat `node_id` dari server saat pairing (1, 2, …), unik per server.
- ID record = `(node_id << 46) | counter` dalam BIGINT bertanda (maks < 2^62). Counter
  per node dibagikan untuk semua tabel yang disinkronkan (`sync_node_seq`), diambil
  atomik. Untuk node 0, counter dimulai dari `max(id yang ada setelah migrasi)+1`,
  sehingga data lama tetap memakai ID kecilnya; data baru server memakai counter yang
  sama. Prefix node ≥1 membuat ID klien selalu ≥ 2^46 — tidak mungkin bertabrakan
  dengan ID mana pun di node 0.
- Semua tabel yang disinkronkan memakai ID bulat ini (termasuk `users`, `roles`, tabel
  core, `sup_*`). Kolom `uuid` yang sudah ada di beberapa tabel tetap sebagai penanda
  eksternal, bukan kunci sinkronisasi.
- Nilai `id` tidak pernah dipakai ulang; penghapusan menyisakan tombstone (§5.5).

### 5.4 Pairing, autentikasi node, dan RBAC

**Pairing (sekali per klien):**

1. Superadmin di server membuka layar "Node Terdaftar" dan membuat **kode pairing**
   sekali pakai (berlaku terbatas, mis. 15 menit).
2. Klien pertama kali dibuka menampilkan wizard: alamat server + kode pairing.
3. Klien membuat pasangan kunci (atau meminta sertifikat) dan mengirim permintaan
   pairing; server memverifikasi kode, mencatat node baru (`sync_nodes`), memberi
   `node_id` berikutnya, dan mengembalikan **device token** + identitas server
   (termasuk sidik jari sertifikat untuk pinning).
4. Klien menyimpan alamat server, `node_id`, device token, sidik jari sertifikat. Setelah
   itu klien **hanya** akan menghubungi alamat itu; alamat/pairing hanya bisa diubah
   dengan reset/pairing ulang oleh admin.
5. Klien melakukan bootstrap: menarik snapshot awal seluruh data (§5.6), baru layar login
   lokal muncul. Pengguna login di klien memakai data `users` hasil sinkron.

**Autentikasi antarmesin:**

- Setiap request sinkron memakai **device token** (disimpan di klien, di-hash di server)
  + identitas aktor (`actor_user_id`) untuk tiap perubahan.
- Koneksi wajib HTTPS. Server memakai sertifikat yang sertifikatnya dipin klien saat
  pairing (U6); bila sidik jari berubah, klien menolak dan memberi peringatan. Di server
  headless, sertifikat bisa dibuat otomatis saat instalasi.
- Sesi pengguna tetap cookie HttpOnly **lokal per node** (tidak disinkronkan). Login
  offline klien memakai tabel `users` lokal (hash sandi ikut sinkron).

**RBAC saat push:**

- Server **tidak percaya begitu saja** pada klien (U7). Untuk tiap perubahan yang
  dikirim, payload menyertakan `(actor_user_id, table, op)`; server memetakan tabel ke
  `(engine, resource)` lewat tabel kebijakan sync (`sync_table_policy`, mis.
  `employees` → `employee`, `attendance_logs` → `attendance.log`), lalu memeriksa aktor
  punya bit yang sesuai (`INSERT`→C, `UPDATE`→U, `DELETE`→D) pada data RBAC server.
- Perubahan yang gagal pemeriksaan ditolak dan dicatat sebagai `rejected` (alasan
  `forbidden`) yang tampil di status sinkron klien — bukan error diam-diam.
- Di sisi klien, RBAC ditegakkan seperti biasa pada API lokal sebelum data ditulis ke
  outbox. Login lokal memakai matriks izin yang ikut tersinkron.
- **Otorisasi memakai snapshot RBAC server sebelum batch** — bukan setelah perubahan IAM
  di batch itu diterapkan. Mengubah `roles`/`role_permissions`/`user_roles`/`users`
  lewat push hanya boleh bila aktor punya bit yang sesuai pada resource IAM-nya (`role`,
  `user`, atau wildcard superadmin) menurut snapshot awal tersebut. Perubahan IAM tidak
  pernah memberi izin bagi item lain di batch yang sama (mencegah eskalasi hak lewat
  client yang dimodifikasi).
- Baris IAM dalam batch tetap diterapkan lebih dulu (urutan dependensi: user/role
  sebelum baris yang merujuknya), tetapi setelah izinnya diperiksa dengan snapshot awal.
- Bila aktor belum ada di server (user baru dibuat offline di klien), perubahan oleh
  aktor itu harus dikirim di batch **sesudah** baris `users`-nya diterima server; item
  milik aktor yang belum dikenal ditolak `unknown_actor` dan dicoba lagi pada push
  berikutnya.

**TLS & sertifikat server:**

- Server melayani SPA, API engine, dan endpoint sync di **satu port HTTPS** (default
  `8091` TLS). HTTP polos di LAN tidak dipakai: cookie sesi login dan hash sandi dalam
  payload sync harus terenkripsi. Akses lokal admin di mesin server memakai
  `https://127.0.0.1:8091` dengan sertifikat yang sama.
- Saat instalasi server, dibuat kunci + sertifikat self-signed dengan SAN berisi nama
  host, semua IP lokal, dan `127.0.0.1`; admin boleh menggantinya dengan sertifikat dari
  CA internal. Browser LAN yang belum memercayai sertifikat akan menampilkan peringatan
  (installer menyediakan berkas sertifikat + petunjuk impor ke trust store); klien
  tidak bergantung trust store OS karena memakai pinning sidik jari (U6).
- **Rotasi/regenerasi sertifikat** (mis. IP berubah, kedaluwarsa): superadmin menjalankan
  aksi "Terbitkan sertifikat baru". Sidik jari berubah; klien yang sudah dipin menolak
  koneksi dengan pesan jelas dan berhenti sinkron (data lokal tetap utuh). Superadmin
  membuat kode **re-pin** untuk node itu; klien memasukkan kode re-pin → memperbarui
  sidik jari tanpa bootstrap ulang. Bila server dipasang ulang total (identitas baru),
  klien melakukan pairing ulang; perubahan lokal yang belum terkirim di-push dulu
  selagi server lama masih terjangkau, lalu bootstrap.

### 5.5 Cakupan & apa yang tidak disinkronkan

Ikut sinkron (semua tabel data cabang, kedua engine, dan IAM):

- Tabel core: karyawan, organisasi, jadwal/kalender, absensi, cuti, payroll, PPh,
  BPJS, non-karyawan, kasbon, pengaturan, katalog referensi, page settings, dll.
- Tabel supervisor `sup_*` — klien bisa menjalankan engine supervisor juga.
- IAM: `users`, `roles`, `role_permissions`, `user_roles`, `user_work_bases`,
  `permissions`, `branches`/identitas cabang, dll.
- `audit_logs`: append-only; ikut tersalin (insert-only; tidak ada konflik).
- Berkas di `storage/` (logo, dokumen karyawan, lampiran): lihat §5.8.

Tidak disinkronkan (lokal per node):

- Tabel metadata sync sendiri (`sync_*`).
- Sesi login (cookie bertanda tangan; tanpa tabel sesi).
- Konfigurasi lokal node: port, path, mode, konfigurasi update, device token,
  `node_id` (di file konfigurasi).

Setiap tabel yang boleh disinkronkan harus terdaftar di `sync_table_policy` (nama tabel,
engine, resource, bit untuk insert/update/delete, apakah append-only). Tes memastikan
tidak ada tabel data baru yang lupa didaftarkan (bandingkan daftar tabel di skema
dengan daftar kebijakan).

### 5.6 Mesin sinkronisasi

**Metadata per tabel tersinkron:**

- Kolom `rev BIGINT NOT NULL DEFAULT 1` di setiap tabel tersinkron (rev per record,
  dinaikkan setiap perubahan).
- `sync_tombstones(table_name, row_id, rev, deleted_at, deleted_by, origin_node, snapshot jsonb)`
  — jejak penghapusan; baris dihapus keras di tabel aslinya seperti perilaku sekarang.
- `sync_changes(seq BIGSERIAL, table_name, row_id, op, rev, origin_node, actor_user_id,
  created_at, payload jsonb)` — log perubahan per node. Di server `seq` adalah urutan
  global yang menjadi **kursor pull**; di klien `seq` lokal menandai perubahan yang
  perlu di-push (`pushed_at`/status di tabel pendukung).
- `sync_row_state` (opsional bila diperlukan deteksi konflik delete): `(table_name,
  row_id)` → `rev` terakhir + terhapus/tidak; bisa diturunkan dari tabel + tombstone.
- `sync_nodes`, `sync_paired_tokens`, `sync_pairing_codes`, `sync_conflicts`,
  `sync_conflict_actions`, `sync_blobs`, `sync_node_seq`, `sync_state` (kursor, status).
- Trigger PostgreSQL generik (satu fungsi, dipasang di tiap tabel tersinkron) mengisi
  `rev`, `sync_changes`, dan tombstone pada INSERT/UPDATE/DELETE lokal. Saat mesin sync
  menerapkan perubahan dari remote, trigger melewati pencatatan outbox (`SET LOCAL
  app.sync_apply = 'on'`) dan mesin sync mencatat perubahan itu dengan asal node remote
  agar bisa diteruskan/di-pull.

Ini berarti penulisan langsung lewat SQL modul tetap tertangkap — tidak bergantung pada
disiplin tiap modul memanggil pencatat.

**Push (klien → server):**

1. Klien mengambil perubahan lokal yang belum terkirim dari outbox, diurutkan dengan
   dependensi (IAM/user dulu, lalu induk sebelum anak bila terdeteksi dari FK).
2. Kirim batch ke server: `(group_id, table, row_id, op, base_rev, payload row,
   actor_user_id)`. `base_rev` = `rev` record terakhir yang diketahui klien.
   `group_id` = ID transaksi lokal asal (satu transaksi database klien = satu grup;
   mis. proses generate payroll, tutup periode, impor massal, hapus berantai). Grup
   dikirim utuh dan **tidak pernah dipecah** antar batch push.
3. Server memeriksa seluruh grup dengan snapshot RBAC awal, lalu untuk tiap item: cek
   izin aktor → cek konflik (`base_rev` sama dengan `rev` saat ini, atau record belum
   berubah sejak itu):
   - tidak ada konflik / pelanggaran: seluruh grup diterapkan **atomik** dalam satu
     transaksi PostgreSQL server, dalam urutan dependensi (induk sebelum anak; hapus
     anak sebelum induk). Delete menghapus baris + mencatat tombstone. `rev` naik,
     semuanya masuk `sync_changes` server dengan `group_id` sama, balas `accepted` +
     rev baru;
   - ada konflik: **tidak ada satu item pun dari grup itu yang diterapkan**. Item yang
     bentrok dibuatkan `sync_conflicts` (versi server & versi klien, payload, base_rev,
     aktor, waktu, `group_id`); item lain dalam grup berstatus `blocked_by_group` dan
     menunggu. Setelah semua konflik di grup itu diputuskan superadmin, server
     memvalidasi ulang seluruh grup dan menerapkannya atomik (item yang menjadi basi
     sejak itu menjadi konflik baru);
   - pelanggaran FK yang tidak bisa diurutkan di dalam grup (mis. `customer`/induk sudah
     dihapus node lain): seluruh grup ditahan sebagai konflik FK (`fk_conflict`,
     §5.7), tidak diterapkan sebagian.
4. Klien menandai item terkirim; untuk `accepted` memperbarui `rev` lokal; untuk
   `conflict`/`blocked_by_group` menandai record sebagai "menunggu keputusan superadmin"
   (perubahan lokal tetap ada di mesin lokal tetapi tidak ditimpa).

**Pull (server → klien):**

1. Klien mengirim kursor `last_seq` yang tersimpan.
2. Server mengembalikan perubahan `sync_changes` dengan `seq > last_seq` (urut, dibatasi
   ukuran batch; batas tidak pernah memotong sebuah `group_id` — grup besar dikembalikan
   utuh) termasuk perubahan hasil push klien lain dan hasil keputusan superadmin.
3. Klien menerapkan perubahan ke PostgreSQL lokal dalam satu transaksi per batch:
   upsert/hapus, set `rev` sesuai server, catat di `sync_changes` lokal dengan asal
   remote (tanpa masuk outbox), majukan kursor. Satu `group_id` diterapkan dalam satu
   transaksi lokal, sehingga UI tidak pernah melihat setengah operasi (mis. separuh
   hasil generate payroll). Bila record lokal sedang punya perubahan belum terkirim,
   penerapan server menunggu push selesai (urutan sinkron: push lalu pull) sehingga
   konflik tetap terdeteksi di server.
4. Pull juga membawa status konflik yang melibatkan node ini agar UI menandai record.

**Ketahanan kursor & re-bootstrap:**

- Log `sync_changes` server tidak dipangkas di v1, sehingga klien boleh offline selama
  apa pun selama server tidak dipulihkan dari backup/dibangun ulang.
- Bila kursor klien tidak dikenal server (server di-restore ke titik sebelum kursor,
  atau database server diinisialisasi ulang), server membalas `resync_required`. Klien
  mem-push dulu perubahan lokal yang belum terkirim (agar tidak hilang — masuk
  accepted/konflik), lalu bootstrap ulang: data lokal diganti snapshot server, lalu
  pull dari kursor snapshot. Perubahan lokal yang belum bisa di-push (server tidak
  terjangkau) tetap tersimpan di outbox sampai bisa.
- **Konsistensi bootstrap:** snapshot diambil pada satu titik waktu yang konsisten
  (satu transaksi `REPEATABLE READ` di server dengan posisi `seq` changelog yang
  dipatok), bisa dilanjutkan per batch bila terputus, dan pull sesudahnya mulai tepat
  dari posisi itu. Tidak boleh ada baris yang hilang atau terduplikasi antara snapshot
  dan pull.
- **Skala asumsi v1:** satu cabang, puluhan klien, ratusan–ribuan karyawan, kehadiran
  harian bertahun-tahun. Batching + kursor + blob terpisah dipakai agar tidak butuh
  memuat seluruh data ke memori; pemangkasan changelog/`tombsone` ditunda sampai ada
  kebutuhan nyata (dan menuntut mekanisme re-bootstrap di atas).

**Pemicu & penjadwalan:**

- Worker sinkron di klien: satu sinkronisasi pada satu waktu (lock), urutan **push → pull**.
- Terjadwal: interval tetap (default mis. 5 menit, bisa diubah di setting) saat server
  terjangkau; bila gagal, backoff eksponensial (mis. 30 dtk → 1 → 2 → 5 → 15 menit)
  dan status "offline / menunggu koneksi". Klien tetap berfungsi penuh selama offline.
- On-demand: tombol "Sinkronkan sekarang" di UI memanggil `POST /api/v1/client/sync`
  lokal (yang menjalankan siklus yang sama di luar jadwal dan mengembalikan ringkasan:
  terkirim, diterima, konflik, gagal). Tombol menampilkan status berjalan/selesai/gagal.
- Server tidak pernah memulai koneksi ke klien; server hanya melayani pull/push dan
  menyimpan status node terakhir tersinkron.
- Tombol manual yang membutuhkan keputusan (mis. "Sinkron saat tutup aplikasi") bukan
  bagian desain v1.

**Bootstrap awal:**

- Setelah pairing, klien memanggil endpoint bootstrap: snapshot seluruh tabel tersinkron
  per batch (berurutan seq) dengan kursor yang bisa dilanjutkan bila terputus, lalu
  menyetel `last_seq` ke akhir. Data yang sudah ada di klien baru (kosong setelah
  instalasi) diisi; bila klien punya data lokal sebelum pairing (sepatutnya tidak —
  login belum ada), pairing ditolak/instalasi direset.
- Blob/berkas mengikuti mekanisme §5.8.

**Endpoint (node-to-node, di luar engine core/supervisor):**

```text
POST /api/v1/sync/pair                       (klien → server; kode pairing)
POST /api/v1/sync/push                       (klien → server; batch perubahan)
GET  /api/v1/sync/pull?after_seq=…&limit=…   (klien → server; batch perubahan)
GET  /api/v1/sync/bootstrap?after_seq=…      (klien → server; snapshot)
POST /api/v1/sync/blob/{sha256}              (unggah/unduh isi berkas)
GET  /api/v1/sync/conflicts                  (daftar konflik; §5.7)
POST /api/v1/sync/conflicts/{id}/resolve     (superadmin memilih versi)
POST /api/v1/sync/upgrade-check              (informasi versi protokol; §5.9)
```

Autentikasi endpoint ini adalah device token (bukan cookie sesi), kecuali endpoint
keputusan konflik dari klien yang membawa aktor superadmin dan diperiksa RBAC-nya.
Path `/api/v1/sync/*` adalah pengecualian sadar terhadap aturan "engine selalu di path":
ini protokol antar-node, bukan endpoint engine core/supervisor; tidak memakai matriks
engine, melainkan kebijakan tabel per engine (§5.5). Catat pengecualian ini di
`arsitektur.md` §6 saat diterapkan.

### 5.7 Konflik dan keputusan superadmin

- **Jenis konflik:**
  1. **Konflik revisi (`rev`)** — server menerima perubahan untuk record yang `rev`-nya
     di server sudah berbeda dari `base_rev` klien (diubah/dihapus pihak lain sejak
     klien terakhir sinkron). Termasuk: ubah vs ubah, hapus vs ubah, ubah vs hapus.
  2. **Konflik FK (`fk_conflict`)** — grup push merujuk induk yang sudah dihapus di
     server, atau penghapusan induk bentrok dengan anak yang dibuat node lain. Grup
     ditahan utuh; superadmin memilih membatalkan grup klien atau mempertahankan
     induknya (bila versi induk masih tersedia di `sync_conflicts`/tombstone).
  3. **Kunci unik bentrok** (dua node membuat record berbeda dengan nilai unik sama) —
     **bukan** konflik superadmin; ditolak di klien asal (§5.7.1).
- **Bentuk `sync_conflicts`:** id, table_name, row_id, node_id pengirim, actor_user_id,
  `base_rev`, `server_rev`, `server_row jsonb` (atau penanda terhapus), `client_row
  jsonb` (atau penanda terhapus), status (`open`/`resolved`), dibuat, diputuskan oleh,
  diputuskan pada, `chosen` (`server`/`client`), `resolved_rev`.
- **Tidak ada versi yang hilang.** Kedua versi tersimpan sebagai JSON; setelah diputus,
  catatan konflik tetap ada sebagai jejak audit; record aktif memakai versi terpilih.
- **Siapa & di mana:** hanya user dengan peran superadmin (role `superadmin`/wildcard)
  yang boleh memutuskan. Layar "Konflik sinkronisasi" ada di web UI server; bila
  superadmin memakai aplikasi klien, layar itu tersedia di UI klien dan mengirim
  keputusan ke server (lewat device token + aktor, RBAC diperiksa server). Keputusan
  hanya bisa dilakukan saat online ke server — klien offline menampilkan daftar konflik
  sebagai informasi.
- **Keputusan:** superadmin memilih **versi server** atau **versi klien** (U5, utuh per
  record, dengan tampilan perbandingan nilai kolom). Server lalu:
  1. menerapkan versi terpilih sebagai record baru (rev naik; bila versi terpilih adalah
     "terhapus", record dihapus + tombstone),
  2. mencatat `sync_changes` sehingga tersebar ke semua klien lewat pull,
  3. menandai konflik `resolved`.
- **Perubahan klien yang masih tertunda** pada record yang sama dan berbasis rev lama
  akan menjadi konflik baru saat di-push — perilaku ini benar: keputusan superadmin
  tidak boleh tertimpa diam-diam.
- UI conflict: daftar konflik terbuka (tabel, identitas record yang mudah dikenali,
  node/aktor asal, waktu, ringkasan kolom yang berbeda), layar perbandingan dua versi,
  tombol "Pakai versi server" / "Pakai versi klien" + konfirmasi. Klien menampilkan
  penanda pada record yang sedang berkonflik dan jumlah konflik terbuka di status sinkron.

#### 5.7.1 Kunci unik bentrok (keputusan D14)

Karena klien boleh membuat record baru saat offline, dua node bisa membuat record
**berbeda** dengan nilai yang sama pada kolom unik (NIK, kode karyawan, email/username,
kode role/work base/referensi, "satu default aktif", baris tunggal seperti profil
cabang). Ini bukan konflik revisi — `row_id`-nya berbeda — sehingga tidak masuk layar
konflik superadmin. Penanganannya:

- Server tetap **memegang constraint unik** di PostgreSQL. Saat push, pelanggaran unik
  mengembalikan status `rejected` beralasan `unique_violation` (dengan nama kolom) untuk
  item tersebut; grup yang memuatnya **tidak diterapkan** (atomik, §5.6).
- Record tetap tersimpan di **klien asal** (tidak dihapus), ditandai "perlu perbaikan
  kunci" di daftar status sinkron, dengan pesan yang menyebut nilai & kolom yang bentrok.
  Pengguna klien asal mengganti nilai uniknya di UI lalu push ulang; tindakan perbaikan
  itu sendiri adalah perubahan lokal biasa yang masuk antrean push.
- Record yang sudah ada di server tidak tersentuh. Klien lain tidak melihat record yang
  ditolak sampai diperbaiki dan diterima.
- Validasi unik lokal di klien tetap berjalan seperti biasa; ia hanya mencegah duplikat
  di dalam node sendiri, bukan duplikat lintas node.
- Untuk baris tunggal (mis. profil cabang/identitas), push dari klien yang mengubah baris
  yang sama akan terbaca sebagai konflik `rev` biasa jika baris itu sudah ada — bukan
  `unique_violation` — karena record-nya sama; aturan di atas berlaku untuk insert baru.

### 5.8 Berkas & lampiran (`storage/`)

Record HRIS merujuk berkas (logo cabang, dokumen karyawan, lampiran cuti, dll.). Agar
klien offline bisa membuka/mengunggah dokumen:

- Isi berkas disimpan **content-addressed** dengan nama `sha256` di bawah folder
  `storage/blobs/`; tabel `sync_blobs(sha256, ukuran, mime, created_at)` mencatat
  keberadaan blob; metadata logis (path/nama di record) tetap tersimpan di tabel
  datanya masing-masing dan ikut sinkron seperti data lain.
- Saat record mengunggah berkas baru, klien menyimpan blob lokal + baris `sync_blobs`;
  saat push diterima server, server tahu blob mana yang belum ada di server; klien
  mengunggah isi blob lewat `POST /api/v1/sync/blob/{sha256}` (batch/streaming).
- Saat pull membawa referensi blob yang belum ada di klien, berkas diunduh di latar
  belakang (prioritas saat dibutuhkan UI); UI menampilkan status "berkas belum
  tersinkron" sampai ada.
- Blob tidak pernah diubah (immutable); perubahan berkas = blob baru + perubahan record.
  Penghapusan blob yang tak lagi dirujuk dilakukan GC berkala di tiap node (opsional v1).

### 5.9 Update otomatis

- Aplikasi (server dan klien) punya klien updater di dalam binary. Konfigurasi: URL
  `https://uptd-apps.tein.my.id`, kanal (`stable`), interval cek (default harian +
  tombol "Periksa pembaruan" di UI).
- **Klien mengunduh langsung dari internet** ke `https://uptd-apps.tein.my.id`
  (keputusan D13); server tidak menjadi cermin paket dan tidak meneruskan unduhan.
  Klien yang sedang tidak online tetap bekerja offline; update tertunda sampai ia
  online lagi. Karena itu kebijakan rilis wajib menjaga kompatibilitas: server
  mendukung minimal satu versi `sync_protocol` sebelumnya, dan `min_sync_protocol` di
  manifest server tidak dinaikkan sebelum klien tertarget diperkirakan sudah online &
  terbarui. Klien yang tertinggal hanya tertahan dari sinkron (`upgrade_required`),
  tidak kehilangan data lokal, dan bisa menyelesaikan update begitu online.
- **Kontrak yang diharapkan dari server updater** (dibangun terpisah; disepakati bersama
  pembangunnya):
  - `GET /manifest/{channel}/{os}/{arch}.json` → JSON bertanda tangan (Ed25519):
    `version`, `release_notes`, `published_at`, `min_sync_protocol`, `sync_protocol`,
    `min_from_version` (versi minimum yang bisa langsung update), `artifacts[]`
    (`url`, `sha256`, `size`, `os`, `arch`, untuk bundel server dan klien) dan kunci
    publik/ sidik jari penandatangan.
  - `GET /artifacts/...` → paket unduhan (zip/tar.gz atau installer).
- **Alur:** unduh manifest → verifikasi tanda tangan dengan kunci publik yang tertanam
  di aplikasi → bandingkan versi → unduh paket (lanjutkan bila putus, verifikasi
  sha256) → simpan di `updates/staging/` → pasang saat restart berikutnya (atau saat
  admin menekan "Pasang & mulai ulang"): hentikan layanan, ganti binary/aset/Postgres
  minor (simpan versi sebelumnya di `updates/previous/`), start, jalankan migrasi,
  cek health; bila gagal → **rollback** otomatis ke versi sebelumnya dan laporkan.
- **Database:** sebelum migrasi skema saat update, buat backup logis (`pg_dump`) ke
  `backup/`; update besar PostgreSQL memakai prosedur dump → data dir baru → restore
  dengan backup dan versi lama disimpan.
- **Kompatibilitas protokol sinkron:** setiap handshake sync/pairing membawa
  `sync_protocol` dan `app_version`. Bila klien terlalu lama (di bawah
  `min_sync_protocol` server), server membalas `upgrade_required`; klien menampilkan
  pemberitahuan untuk memperbarui dan menahan sinkron (data lokal tetap aman, aplikasi
  tetap bisa dipakai offline). Klien yang lebih baru dari yang didukung server ditolak
  dengan pesan yang sama. Update server dan klien dijadwalkan agar kompatibel.
- Server mode bisa memperbarui dirinya otomatis (layanan berjalan di bawah service
  manager Windows/systemd yang mengizinkan restart); menu UI server menampilkan versi
  terpasang, versi terbaru, dan tombol pasang.
- Server updater sendiri masih dalam pembangunan; kontrak di atas adalah kebutuhan sisi
  aplikasi dan menjadi bahan koordinasi.

### 5.10 Instalasi & layanan sistem

Satu bundel rilis berisi: binary Go (server/client), aset web Vue, binary PostgreSQL
tertanam + skrip inisialisasi, sertifikat/contoh konfigurasi, installer. Mode dipilih
saat instalasi; installer hanya memasang artefak & registrasi yang relevan dengan mode.

> Bundel dasar (binary `hris`, `web/dist`, `scripts/db`, dan runtime PostgreSQL di `api/pgsql`)
> sudah disusun `go run ./cmd/bundle` untuk kedua mode; aplikasi mendeteksi `pgsql/` di samping
> binary otomatis, tanpa unduhan internet. Installer, layanan OS, dan backup tetap P5.

**Windows (`.exe` installer):**

- Halaman pilih mode: **Server** atau **Klien**.
- Server: salin ke folder program/data, buat PostgreSQL tertanam (initdb), tulis
  konfigurasi (`BRANCH_ID`, port, secret), sertifikat TLS, daftarkan **Windows service**
  dengan start otomatis (otomatis hidup saat restart — D3), buka firewall hanya untuk
  port HTTP(S) bila diminta, jalankan migrasi + seed awal. Tidak ada jendela; admin
  membuka web UI dari browser. Shortcut "Buka HRIS Server" membuka browser ke localhost.
- Klien: pasang aplikasi + PostgreSQL tertanam lokal **per komputer** (data di
  `%ProgramData%\HRIS`, bukan per akun Windows), buat shortcut Start Menu/Desktop untuk
  semua pengguna; saat pertama dibuka tampil wizard pairing (alamat server + kode).
  Launcher memeriksa lock instance yang sedang berjalan (§5.1).
- Update berikutnya oleh updater internal (§5.9), installer hanya untuk pemasangan awal.

**Linux:**

- `install.sh` interaktif atau `install.sh --mode server|client` (juga menerima file
  konfigurasi jawaban). Server: pasang ke `/opt/hris` + data `/var/lib/hris`, unit
  **systemd** enabled (autostart), user sistem khusus; headless (tanpa dependensi GUI).
- Klien: pasang ke `/opt/hris` + launcher `.desktop`; data **per komputer** di
  `/var/lib/hris`, dengan grup `hris` yang anggotanya semua pengguna komputer (installer
  mengatur izin); installer memeriksa WebKitGTK (dan dependensi WebView lain) atau
  memberi instruksi paket.
- Bisa disediakan paket `.deb`/`.rpm` kelak; untuk v1 script cukup.

### 5.11 UI yang bertambah (ringkas)

- **Klien — wizard pairing** pertama kali: alamat server, kode pairing, status
  koneksi/sertifikat; setelah berhasil, layar login lokal.
- **Status sinkron** (di topbar/bilah status, kedua mode): online/offline, terakhir
  sinkron, jumlah perubahan menunggu, konflik terbuka, tombol **"Sinkronkan sekarang"**,
  tombol "Periksa pembaruan" + versi aplikasi. Detail di panel/drawer: riwayat percobaan,
  alasan gagal, antrean ditolak.
- **Konflik sinkronisasi** (superadmin): daftar + layar perbandingan versi server vs
  klien + keputusan.
- **Node terdaftar** (server, superadmin): daftar klien terpasang, node_id, terakhir
  tersinkron, buat kode pairing, cabut pairing.
- **Update** (kedua mode): notifikasi versi baru, catatan rilis, tombol
  pasang/mulai ulang, status rollback.
- Semua tombol/menu mengikuti izin yang sama (`UiActionButton`/`v-can`); menu sinkron &
  konflik tidak memakai resource engine baru yang rumit: cukup izin baru di katalog
  `permissions` (mis. resource platform `sync.node`, `sync.conflict` — diputuskan saat
  implementasi F1-style).

### 5.12 Keamanan & privasi

- PostgreSQL tertanam tidak pernah listen ke jaringan; satu-satunya akses data lintas
  mesin lewat HTTPS API dengan device token + TLS pinning.
- Hash sandi user ikut sinkron (diperlukan login offline) — dilindungi TLS; tidak pernah
  dikirim lewat jalur tanpa TLS. Dokumen ini menandai hash sandi sebagai data sensitif
  di payload sync (tidak ditampilkan di log).
- Device token disimpan terenkripsi/hash di server; bisa dicabut dari layar Node
  Terdaftar (pairing dicabut → klien tidak bisa push/pull lagi).
- Setiap perubahan membawa aktor & asal node; `audit_logs` tiap node tersinkron
  sehingga jejak lintas node bisa ditelusuri.
- Server tetap memeriksa RBAC aktor pada push (§5.4). Di mode klien, API lokal hanya
  listen `127.0.0.1` dan jendela WebView tidak membuka port ke LAN.
- Update hanya dari URL updater yang dikonfigurasi, HTTPS + tanda tangan Ed25519 +
  sha256; tanpa verifikasi paket tidak dipasang.

### 5.13 Backup lokal & pemulihan (usulan desain)

- Kedua mode membuat backup logis otomatis (`pg_dump`) ke `backup/` di folder data
  masing-masing: harian saat aplikasi/layanan berjalan, retensi default 7 backup
  terakhir, dibersihkan otomatis; ditambah backup sebelum migrasi saat update.
- Backup klien penting karena memuat pekerjaan offline yang belum terkirim ke server;
  backup bersifat lokal per node dan tidak ikut sinkron.
- Pemulihan lewat perintah `hris restore --file <backup>` (aplikasi berhenti, data
  diganti, versi skema harus cocok atau dimigrasikan) dengan konfirmasi; setelah restore
  klien menjalankan sinkron biasa (perubahan lokal yang belum terkirim sejak
  backup kembali ada di outbox).
- Bila pemilik produk memilih backup di luar v1, bagian ini bisa dilepas, tetapi
  penghapusan itu harus eksplisit karena risiko kehilangan kerja offline.

---

## 6. Fase kerja & kriteria selesai

Urutan ini menjaga agar pekerjaan berisiko (ganti database) selesai dan terbukti
sebelum di atasnya dibangun sync. Setiap fase punya bukti uji.

| Fase | Isi | Kriteria selesai | Status |
|---|---|---|---|
| **P0 Migrasi PostgreSQL** | Ganti driver ke `pgx`, tulis ulang 19 migrasi & seluruh query modul, `cmd/mysql2pg` untuk data lama, perbarui tes/skrip verifikasi | Semua tes Go lulus di PostgreSQL; smoke API/UI F0–F4 lulus; data MySQL lama (7 akun + master yang ada) pindah utuh dengan ID & hash sama; tidak ada sisa sintaks MySQL | ✅ |
| **P1 PostgreSQL tertanam & satu binary** | Runtime PG tertanam (start/stop/migrasi otomatis, listen lokal), subperintah `server`/`client`, konfigurasi mode, folder data, jendela WebView klien, server headless | Windows/Linux: installer/dev start kedua mode; server berjalan tanpa jendela dan melayani web; klien membuka UI di jendela WebView dengan PG lokal; tanpa MySQL/Postgres eksternal terpasang | ✅ (jendela WebView2 nyata & build Linux belum diverifikasi di mesin pengembangan — lihat `verifikasi.md` §17) |
| **P2 Fondasi sync & pairing** | Skema `sync_*`, ID global node_id, kolom `rev` + trigger + outbox/changelog, TLS + pairing + node_id, bootstrap snapshot, kebijakan tabel + RBAC push | Klien pair ke server → dapat node_id unik & snapshot; ID buatan klien & server tidak bentrok (tes dua instance PG tertanam); push/pull batch dasar untuk satu tabel uji; aktor tanpa izin ditolak server; data core & sup_* tersinkron | ⬜ |
| **P3 Sinkron penuh** | Semua tabel tersinkron + kebijakan RBAC per tabel + urutan dependensi, grup transaksi atomik, delete/tombstone, penanganan kunci unik bentrok (D14), blob berkas, jadwal + tombol sinkron, status sinkron UI, penolakan/retry | Skenario offline penuh (buat/ubah/hapus di klien, lalu online) tersinkron ke server & klien lain; grup multi-baris diterapkan utuh (tidak pernah separuh); record dengan kunci bentrok ditolak di klien asal dan bisa diperbaiki lalu terkirim; berkas ikut; tombol & jadwal bekerja; tes tabel↔kebijakan memastikan tak ada tabel terlewat | ⬜ |
| **P4 Konflik & keputusan superadmin** | Deteksi konflik di server (rev: ubah/ubah, hapus/ubah; FK lintas node), `sync_conflicts`, grup ditahan sampai diputus, layar perbandingan & keputusan (web server + dari klien), distribusi hasil keputusan, penanda konflik di klien | Dua sisi mengubah record yang sama offline → muncul 1 konflik berisi kedua versi; superadmin memilih → semua node konvergen ke versi itu; versi lain tetap tercatat; non-superadmin ditolak; perubahan tertunda lain menjadi konflik baru; grup multi-baris tidak diterapkan sebagian selama ada konflik | ⬜ |
| **P5 Installer & layanan OS** | `.exe` Windows + `install.sh` Linux dengan pilih mode; Windows service autostart; systemd unit; firewall; shortcut; wizard pairing klien; data klien per komputer + instance tunggal; backup lokal harian & `hris restore` | Pasang bersih di Windows (server & klien) → restart Windows → server hidup otomatis & bisa diakses web + klien; pasang bersih Linux server headless via systemd; klien Linux membuka jendela; dua akun OS di satu komputer klien memakai data & `node_id` yang sama dan tidak menyalakan PostgreSQL kedua; restore backup berhasil | ⬜ |
| **P6 Update otomatis** | Klien updater, kontrak manifest (uji dengan server tiruan lokal), verifikasi tanda tangan/hash, staging + pasang saat restart, backup DB sebelum migrasi, rollback, gerbang `upgrade_required` | Uji dengan updater server tiruan: update sukses kedua mode; hash salah/tanda tangan salah ditolak; update gagal → rollback ke versi lama dengan data utuh; klien versi lama ditahan dari sync dengan pesan jelas | ⬜ |

P0–P1 adalah gerbang: jangan mulai P2 sebelum kedua mode terbukti berjalan dengan
PostgreSQL tertanam.

---

## 7. Dampak ke dokumen & kode yang ada

- [`arsitektur.md`](arsitektur.md):
  - §0/model DB: MySQL → PostgreSQL tertanam; tambah keputusan mode klien/server.
  - §4 struktur folder: `cmd/` bertambah subperintah, paket `internal/sync`,
    `internal/pgrt`, `internal/updater`, `web` UI baru; `scripts/db` jadi PostgreSQL.
  - §6 kontrak API: tambah `/api/v1/sync/*` beserta alasannya (protokol antar-node).
  - §8 fase: fase P0–P6 dokumen ini menjadi kelanjutan F0–F4.
- Tes "supervisor mandiri" (`arsitektur.md` §2.7 butir 6) tetap dipertahankan; tabel
  `sync_*` bukan tabel core sehingga tes tetap sah dan perlu disesuaikan daftar
  tabel yang hadir.
- Tes pindai SQL supervisor (`whitelist.go`) diperbarui untuk PostgreSQL & `sync_*`.
- `docs/verifikasi.md`, `docs/api.md`, skrip `scripts/verify` mengikuti PostgreSQL dan
  endpoint baru.
- Kode yang ada (F0–F4a: auth, router, IAM, data master, kalender, karyawan) adalah
  sasaran P0 — belum ada modul payroll/absensi besar yang ikut harus ditulis ulang,
  jadi P0 paling murah dikerjakan sekarang.

---

## 8. Yang diserahkan ke pembangun (bukan keputusan pemilik produk)

- Bentuk persis payload push/pull (JSON per batch), batas ukuran batch, format
  `sync_changes.payload`, dan apakah payload menyimpan baris penuh atau hanya kolom
  berubah (disarankan baris penuh untuk kesederhanaan konflik per record).
- Implementasi trigger generik PostgreSQL, penamaan & isi tabel `sync_*`, perlakuan
  `updated_at`/`deleted_at` yang sudah ada di tabel (tetap dipakai aplikasi; tombstone
  sync terpisah).
- Pustaka runtime PostgreSQL tertanam yang dipilih dan cara ekstraksi binary/initdb di
  tiap OS; penanganan file lock & pemulihan saat proses mati mendadak.
- Nama subperintah/flag CLI, nama file konfigurasi, format wizard pairing, detail
  endpoint & format manifest (dikoordinasikan dengan pembangun server updater).
- Gaya visual halaman status sinkron/konflik/pairing (mengikuti `komponen-ui.md`).
- Alat `mysql2pg` detail (pemetaan tipe MySQL→PostgreSQL, checksum verifikasi).
- Mekanisme rollback update & lokasi penyimpanan versi sebelumnya.
- Strategi GC blob dan kompresi transfer berkas.

---

## 9. Risiko & mitigasi

| Risiko | Dampak | Mitigasi |
|---|---|---|
| Pindah MySQL → PostgreSQL merusak modul yang sudah jalan | F0–F4a regresi; data lama korup | P0 sendiri dengan tes + smoke + verifikasi baris/checksum data lama sebelum P1; dikerjakan selagi modul masih sedikit |
| Trigger/lupa daftar tabel membuat data tidak tersinkron diam-diam | Data klien & server berbeda tanpa disadari | Tes tabel↔kebijakan & tes trigger terhadap seluruh tabel; laporan outbox tertunda terlihat di UI |
| Konflik yang jarang ditangani menumpuk atau keputusan salah pilih menghilangkan data | Audit & kepercayaan rusak | Kedua versi disimpan permanen; perbandingan kolom jelas; versi terpilih tercatat + rev baru; semua lewat pull dapat dipulihkan |
| ID bentrok atau rusak (bit prefix salah) | Relasi salah, data korup lintas node | Satu generator `sync_node_seq`; tes dua node bersamaan; node_id unik dari server; ID tidak pernah dipakai ulang |
| Klien dimodifikasi melewati RBAC | Perubahan tidak sah masuk server | Device token + pemeriksaan ulang RBAC aktor di server; penolakan tercatat |
| Ukuran data/berkas (absensi, dokumen) membuat bootstrap/sync lambat | Sinkron tidak selesai, memori habis | Batch + kursor yang bisa dilanjutkan; blob content-addressed terpisah; batas ukuran batch; streaming |
| Update PG tertanam gagal di tengah jalan | Aplikasi tidak bisa start / data rusak | Backup sebelum migrasi, staging + verifikasi hash, rollback binary + data dir, health check setelah start |
| Server dan klien berbeda versi protokol sinkron; klien tanpa internet tidak bisa update (D13) | Klien tertahan dari sync sampai bisa online & update | `sync_protocol` di handshake, gerbang `upgrade_required`, server mendukung versi protokol sebelumnya, `min_sync_protocol` dinaikkan hati-hati; data lokal aman selama tertahan |
| Perangkat klien hilang/disalin (hash sandi & data ikut) | Kebocoran data | Device token bisa dicabut di server; PG lokal hanya di 127.0.0.1; TLS; pertimbangkan enkripsi disk di panduan operasional |
| Server updater belum siap | P6 tertunda | Kontrak manifest ditetapkan lebih awal; uji dengan server tiruan lokal; kode updater tidak menunggu server jadi |
| Scope tumpang tindih dengan arsitektur lama (prinsip satu engine, satu cabang) | Kebingungan aturan | Dokumen ini memperbarui `arsitektur.md` di §7; `/api/v1/sync/*` dinyatakan pengecualian eksplisit; single branch tetap K2 |

---

## 10. Ringkasan keputusan dalam satu paragraf

Satu binary Go + Vue SPA + PostgreSQL tertanam melayani dua mode: `server` (layanan
headless di LAN, Windows service/systemd, web UI untuk browser lokal, pintu masuk satu-
satunya HTTP API) dan `client` (aplikasi desktop WebView di atas server lokal
`127.0.0.1`, terpasang ke tepat satu alamat server, dapat bekerja penuh offline sesuai
RBAC). Semua tabel data cabang (core, supervisor, IAM, setting, berkas) disinkronkan
lewat mesin sync tingkat aplikasi dengan ID ber-prefix `node_id`, `rev` per record,
outbox + changelog berbasis trigger, push→pull terjadwal dan tombol manual, serta
bootstrap snapshot saat pairing. Tabrakan revisi tidak diselesaikan otomatis — kedua
versi disimpan dan superadmin memilih versi yang dipakai lewat layar konflik, lalu hasil
keputusan tersebar lewat pull. Instalasi lewat installer `.exe` atau `install.sh` yang
memilih mode; pembaruan otomatis memakai manifest bertanda tangan dari
`https://uptd-apps.tein.my.id` dengan verifikasi hash, backup sebelum migrasi, dan
rollback.
