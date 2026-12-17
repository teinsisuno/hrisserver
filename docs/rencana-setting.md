# Rencana Modul Setting — catatan serah-terima

Dokumen ini dibuat 30 November 2026 untuk melanjutkan pekerjaan di sesi baru.
Tujuannya: sesi berikutnya tidak perlu menebak keadaan kode dan keputusan yang
sudah diambil.

**Kalimat pemicu di sesi baru:** "lanjutkan modul setting".

---

## 1. Keadaan yang sudah selesai

| Bagian | Status | Bukti |
|---|---|---|
| F0 fondasi (config, migrasi, auth sesi, RBAC, engine guard) | ✅ | `docs/verifikasi.md` §1–3 |
| F2 shell UI (layout, sidebar, toggle engine, login) | ✅ | §5 |
| Dashboard core | ✅ | §3, §5 |
| F1 IAM (pengguna, role, matriks izin, scope work base) | ✅ | §6–7 |
| User Manager UI (pengguna + matriks izin) | ✅ | §8 |
| Sidebar bertingkat (induk bisa buka/tutup) | ✅ | §8 |
| **Setting: profil cabang** (`/admin/setting/profil-cabang`, logo) | ✅ | §9 |
| **Setting: identitas instalasi** (`/admin/setting/instalasi`) | ✅ | §9 |

Migrasi terpasang: `0001`, `0010`, `0020`, `0030`, `0040`, `0050_iam`,
`0060_seed_akun`, `0070_users_email_tombstone`, `0080_branch_profile`,
`0090_branch_identity`, `0100_page_settings`, `0110_master_organization`,
`0111_master_reference`, `0112_master_permissions`, `0113_schedule_calendar`,
`0114_employee_references`, `0115_calendar_half_day`.
Modul backend yang ada: `modules/core/dashboard`, `modules/core/iam`,
`modules/core/setting`, `modules/core/pagesetting`, `modules/core/organization`,
`modules/core/reference`, `modules/core/schedule`.
Halaman: `/admin/dashboard`, `/admin/platform/pengguna`, `/admin/platform/role`,
`/admin/setting/profil-cabang`, `/admin/setting/instalasi`, enam halaman
Data Master (`/admin/organization/*`, `/admin/master/referensi`), dan
`/admin/schedule/kalender`.

**Belum ada sama sekali:** modul karyawan, jadwal (selain kalender/libur),
kehadiran, cuti, payroll, BPJS, PPh, kasbon, laporan, serta kebijakan
kerja/cuti/payroll di dalam Setting. Engine supervisor juga belum punya modul
(F5). Modul organisasi/Data Master dan kalender/libur sudah dikerjakan —
lihat [`rencana-data-master.md`](rencana-data-master.md).

## 2. Keputusan yang mengikat untuk Setting

1. **Satu instalasi = satu cabang.** Tidak ada `tenant_id`; identitas cabang ada di
   tabel `branch` (satu baris) dan `BRANCH_ID` di `.env` sebagai pengaman.
2. **Kebijakan milik cabang, bukan work base** (K4). Work base hanya boleh menimpa
   field yang secara eksplisit diizinkan. Daftar field itu belum final — lihat §3.
3. **Work base adalah scope data user** (K3): `users.work_base_scope_all` + tabel
   `user_work_bases`. Middleware `auth.RequireWorkBase` sudah ada tetapi **belum
   dipasang**; pemasangan menunggu modul yang punya data per work base.
4. **Izin adalah data, bukan kode.** Katalog `permissions` (104 resource) + matriks
   `role_permissions`. Superadmin memakai wildcard `all_permissions`.
   Resource aksi selalu disimpan `V=1` + bit aksinya.
5. **Aplikasi lama hanya referensi.** Jangan menyalin skema/nama tabel/111 permission
   lamanya; ambil arti datanya saja (`docs/catatan-desain-iam.md` §1).
6. **Bahasa:** identifier Inggris, label UI Indonesia.

Resource izin yang sudah tersedia di katalog dan relevan untuk modul ini:
`branch.profile`, `work_base`, `work_base.point`, `payroll.config`,
`attendance.config`, `leave.setting`, `bpjs.config`, `pph.config`,
`page.setting`, `instance`.

## 3. Keputusan produk untuk kebijakan

**Bentuk penyimpanan kebijakan — DIJAWAB 30 November 2026: pilihan A.**

| Pilihan | Kelebihan | Kekurangan |
|---|---|---|
| **A. Tabel per domain, berversi** (`effective_from` + versi aturan) — **dipilih** | Payroll periode lalu bisa dihitung ulang dengan aturan yang berlaku saat itu; audit bisa menjelaskan selisih | Lebih banyak tabel dan query "aturan aktif pada tanggal X" |
| B. Satu tabel konfigurasi per grup (JSON) | Cepat dibuat, form fleksibel | Aturan berubah = angka lama tidak reprodusibel; sulit divalidasi dan dilaporkan |

Pola yang harus dipakai:

```text
<domain>_configs (id, effective_from DATE, effective_to DATE NULL, created_by, created_at)
<domain>_config_items (config_id, key, value)   -- atau kolom eksplisit per field
```

Aturan aktif pada tanggal T = baris dengan `effective_from <= T` dan
(`effective_to IS NULL` atau `effective_to >= T`). Diuji: tidak boleh ada dua
konfigurasi yang tumpang tindih untuk domain yang sama.

Implikasi saat membangun domain kebijakan pertama:

- Setiap domain (kerja, cuti, payroll, BPJS, PPh) punya pasangan tabelnya sendiri,
  bukan satu blob JSON.
- Form kebijakan menampilkan **"berlaku sejak"** dan riwayat, bukan satu nilai diam.
- Uji wajib: tumpang tindih ditolak; perhitungan tanggal lampau memakai aturan yang
  berlaku pada tanggal itu.

**Field yang boleh di-override per work base — MASIH TERBUKA.** Usulan tetap
`jam_kerja_default`, `kalender_libur`, `tunjangan_transport`. Perlu keputusan pemilik
produk sebelum form override dibuat — kalau daftar ini tidak dibatasi, dalam beberapa
bulan akan muncul dua kebijakan berbeda tanpa disadari.

## 4. Isi modul Setting (usulan urutan)

1. ✅ **Identitas perusahaan & cabang** — `/admin/setting/profil-cabang` (resource
   `branch.profile`): nama perusahaan vs nama cabang, NPWP, email, telepon, situs,
   alamat, zona waktu, logo, nama PIC/Branch Manager + tanda tangan, nama HR Manager.
2. ⬜ **Kebijakan kerja** — jam kerja default, hari kerja, toleransi keterlambatan,
   pembulatan absensi (resource `attendance.config`), berversi sesuai §3.
3. ⬜ **Kebijakan cuti** — `leave.setting`, berversi.
4. ⬜ **Konfigurasi payroll** — `payroll.config`; bagian terbesar, dipecah lagi.
5. ⬜ **BPJS & PPh** — `bpjs.config`, `pph.config`, berversi.
6. ⬜ **Override per work base** — hanya field yang disetujui (lihat §3), dengan penanda
   mana yang mewarisi cabang.
7. ✅ **Identitas instalasi** — `/admin/setting/instalasi` (resource `instance`):
   kunci instalasi, cabang, versi, database, migrasi terakhir, folder storage & web.

Butir 1 dan 7 dikerjakan lebih dulu karena keduanya menjawab "instalasi ini cabang apa"
dan "kebijakan siapa yang berlaku". Kebijakan (butir 2–6) menyusul dengan pola berversi.

## 5. Pola kerja yang sudah terbukti (ikuti ini)

**Backend**
- Modul: `api/internal/modules/core/<nama>/` dengan `Mount(r chi.Router, deps *core.Deps)`.
- Setiap route wajib `auth.RequirePermission(resource, bit)`; tidak ada endpoint
  tanpa resource (kecuali `health`, `login`, dan `GET /core/work-bases` yang
  dibatasi kepemilikan akun).
- `httpx.Data` / `Page` / `Created` / `FieldError` / `Forbidden` — satu bentuk respons.
- Validasi mengumpulkan `map[string]string` field → `httpx.FieldError` (422).
- Tulis multi-tabel selalu dalam satu transaksi.
- Contoh: `api/internal/modules/core/iam/{iam,users,roles,catalog}.go` dan
  `api/internal/modules/core/setting/{setting,branch,instance,validate}.go`
  (contoh modul kecil: validasi murni + unggah berkas + baca-saja).
- Berkas unggahan disimpan **relatif** di `STORAGE_DIR` (mis. `branch/logo-….png`)
  dan disajikan `/storage/*` oleh router. Jangan menyimpan path absolut di DB, dan
  hapus berkas lama saat mengganti/menghapus.

**Frontend**
- Halaman per folder: `web/src/pages/admin/<modul>/<halaman>/index.vue`, komponen
  khas halaman di `components/` folder yang sama.
- Route eksplisit di `router/core.routes.js` dengan `meta.title` + `meta.resource`.
- Menu di `layouts/Admin/Sidebar.vue` (struktur pohon, induk + `children`).
- Komponen global: `web/src/components/index.js`; gaya hanya dari
  `styles/components.css` (+ `app.css` untuk gaya khas halaman, kelas `.set-*`
  untuk Setting).
- Form memakai kelas `ui-field`, `ui-control`, `ui-switch`, `ui-checkbox`;
  `select` perlu `display: block` (kelas `.set-select`).
- Tombol aksi memakai `UiActionButton` (otomatis disabled tanpa izin).
- Unggah berkas: `api.upload(path, formData)` di `lib/api.js` (multipart, header
  `Content-Type` diserahkan ke browser).

**Verifikasi (wajib, bukan opsional)**
```powershell
cd api; go build ./...; go vet ./...; go test ./...
cd web; npm run build
pwsh scripts/verify/iam-smoke.ps1        # sesi ditandatangani, tanpa kata sandi
pwsh scripts/verify/setting-smoke.ps1
node scripts/verify/iam-ui-smoke.mjs     # browser nyata, butuh port debug 9222
node scripts/verify/setting-ui-smoke.mjs
node scripts/verify/ui-smoke.mjs         # dashboard, regresi
```
Semua skrip membaca `APP_PORT` dari `api/.env` (jangan menulis port di dalam skrip).
Untuk modul baru, buat skrip smoke sendiri mengikuti pola di atas (login nyata, ambil
screenshot ke `docs/screenshots/`, periksa console error dan request gagal).

**Akun yang tersedia** (kata sandi lama, tidak berubah): `superadmin@uranop.com`
(superadmin), `management@uranop.com`, `hr@uranop.com` (monitoring), `adm@`
(kasbon), `hrbranch@` (pengawas, engine supervisor). Sandi superadmin dipakai
`ui-smoke.mjs` lewat `SMOKE_PASSWORD`.

## 6. Jebakan yang sudah pernah kena

| Hal | Pelajaran |
|---|---|
| Email akun soft-delete menahan indeks unik | hapus = tombstone (`0070`); jangan hapus baris user secara hard |
| Resource aksi dengan `V=0` mati sendiri | normalisasi V→C/U/D; simpan aksi selalu `V=1` |
| Tabel `work_bases`/`employees` masih salinan skema lama | boleh dibaca; jangan menambah kolom ke tabel itu tanpa rencana desain ulang |
| `.ui-form-grid` 12 kolom | setiap field wajib `ui-col-6`/`ui-col-12`, kalau tidak menyusut |
| Smoke UI tidak deterministik | bersihkan cookie **dan** `localStorage['hris:nav:open']` sebelum login |
| `cmd/routedump` hanya mencetak path | metadata resource masih inline di router |
| `select` dengan kelas `.ui-control` | `.ui-control` ber-`display: flex`; select perlu `display: block` (kelas `.set-select`) |
| Tombol simpan "tidak bereaksi" di smoke UI | Vue memperbarui `dirty` asinkron; isi input dan klik tombol di dua evaluasi terpisah |
| Port di `.env` berubah, skrip smoke tetap `:8091` | semua skrip verifikasi membaca `APP_PORT` dari `api/.env` |
| Kode cabang terlihat seperti field biasa | `branch.code` = `BRANCH_ID` di `.env`; server menolak start bila beda, jadi jangan dibuat editable |
| Satu kolom dipakai untuk dua arti | `branch.name` dulu berisi nama perusahaan; sejak `0090` dipisah `company_name` vs `name` (cabang). Jangan gabungkan lagi |
| Logo diganti tetapi berkas lama menumpuk | ganti/hapus wajib menghapus berkas lama; tolak path di luar `STORAGE_DIR` |
| Daftar folder `/storage/` terbuka | sajikan berkas saja + `Content-Security-Policy: default-src 'none'` |
| `setPointerCapture` melempar galat di uji otomatis | pointer sintetis tidak aktif; bungkus `try/catch`, gambar tetap berjalan |
| Tanda tangan disimpan transparan | pratinjau memakai latar putih; dokumen cetak juga putih, jadi tinta gelap tetap terbaca |

## 7. Langkah berikutnya (untuk sesi baru)

1. **Kebijakan kerja berversi** — migrasi `0110` dengan `work_configs` +
   `work_config_items` (`effective_from`/`effective_to`), modul
   `modules/core/setting` (lanjutan) + halaman
   `/admin/setting/kebijakan-kerja` (resource `attendance.config`).
   Uji wajib: tumpang tindih ditolak, perhitungan tanggal lampau memakai aturan
   yang berlaku saat itu.
2. **Putuskan field override work base** (§3) sebelum form override dibuat.
3. **Angkat pad tanda tangan** dari `pages/admin/setting/profil-cabang/components/`
   menjadi `components/UiSignaturePad.vue` saat slip gaji/kontrak mulai mencetak
   tanda tangan — jangan menyalin kanvas ke halaman lain.
4. **Panel pengaturan halaman** — backend sudah ada (`/core/page-settings`,
   migrasi `0100`, izin `page.setting`; lihat `docs/api.md`). Yang belum:
   `usePageSetting` + `UiPageSettingsPanel` + kolom tersembunyi di `UiDataTable`.
   Kerjakan saat halaman tabel pertama benar-benar membutuhkannya.
5. Modul organisasi (F3: work base, department, position, salary grade, referensi)
   sudah dikerjakan — lihat [`rencana-data-master.md`](rencana-data-master.md).
   Langkah berikutnya adalah F4 (karyawan → jadwal → kehadiran).
