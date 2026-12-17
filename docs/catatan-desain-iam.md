# Catatan Desain — IAM (Pengguna, Role, Scope Work Base)

**Status:** diterapkan 29 November 2026 lewat migrasi `0050_iam.sql`,
`0060_seed_akun.sql`, dan `0070_users_email_tombstone.sql`.
**Cakupan:** tabel `users`, `user_work_bases`, `roles`, `role_permissions`, katalog
`permissions`, API User Manager, dan layar `/admin/platform/pengguna` +
`/admin/platform/role`.
**Belum termasuk:** alur wajib ganti sandi, pemilih karyawan di form pengguna, dan
pencatatan audit untuk aksi IAM.

Dokumen ini mencatat **keputusan**, bukan sekadar bentuk tabel, supaya alasan di
baliknya tidak hilang saat modul berikutnya dibangun di atasnya.

---

## 1. Aplikasi lama hanya referensi

Skema Core saat ini masih berupa salinan skema aplikasi lama (`0010_import_legacy.sql`
memakai `CREATE TABLE ... LIKE hris_go.*`). Itu jalur **data**, bukan desain. Untuk IAM,
bentuk tabel ditentukan dari kebutuhan aplikasi ini, dan yang diambil dari aplikasi lama
hanya arti datanya.

Konsekuensi yang diterima:

| Warisan lama | Keputusan | Alasan |
|---|---|---|
| `uuid` di setiap tabel | dibuang dari `users` | tidak dipakai kode mana pun; ID numerik sudah cukup |
| `remember_token`, `email_verified_at` | dibuang | sisa Laravel; sesi di aplikasi ini cookie HttpOnly bertanda tangan |
| `employee_number` di `users` | dibuang, diganti `employee_id` | nomor karyawan sudah ada di `employees.employee_code`; menyimpannya dua kali membuat dua sumber kebenaran |
| 111 permission bernama | **tidak disalin** | matriks di sini V/C/U/D per resource; memetakan 111 nama lama akan mengunci kita pada struktur lama |
| Role `supervisor` halaman lama | tidak dibangun | pengawas internal = user Core dengan bit V (K5) |

Pemetaan 111 permission lama tetap berguna sebagai **daftar periksa verifikasi**: saat
cutover, pastikan tidak ada kemampuan user nyata yang hilang. Ia bukan cetak biru.

## 2. Tujuh akun dipertahankan apa adanya

Syarat yang diminta: `superadmin@uranop.com`, `hr@`, `hrast@`, `adm@`, `hrbranch@`,
`hrbast@`, `management@` harus tetap ada dengan email dan kata sandi yang sama.

Cara memenuhinya: **nilai hash bcrypt tidak disentuh**. Kolom `password` hanya berganti
nama menjadi `password_hash`; id 1–7 tetap. Tidak ada reset, dan tidak perlu mengetahui
kata sandi aslinya.

Bukti (diukur sebelum dan sesudah migrasi, `SHA256` atas `id|email|hash` berurutan):

```
sebelum : f3763303b29eb5e044dabe431442d1195c3208f311fed2ed1f344a9e6713cd2d
sesudah : f3763303b29eb5e044dabe431442d1195c3208f311fed2ed1f344a9e6713cd2d
```

Id dipertahankan karena cookie sesi menyimpan user id: kalau id berubah, semua sesi
yang sedang berjalan putus (bukan bencana, tapi tidak perlu).

## 3. Work base adalah scope data, bukan daftar bebas

Satu instalasi = satu cabang; satu cabang boleh punya beberapa work base (K3). Work base
menentukan data mana yang boleh dilihat seorang user, jadi keanggotaannya harus eksplisit.

```text
users.work_base_scope_all = 1  → semua work base aktif di cabang ini
user_work_bases (baris)        → hanya work base yang tercatat
daftar kosong + scope_all = 0  → TIDAK boleh melihat data work base mana pun
```

**Daftar kosong sengaja tidak berarti "semua".** Kalau kosong = semua, satu kesalahan
simpan di User Manager langsung membuka seluruh cabang. Karena itu penanda "semua"
dipisah menjadi kolom sendiri, dan tujuh akun lama diberi `scope_all = 1` supaya
perilaku hari ini tidak berubah diam-diam.

Konsekuensi yang harus dijaga saat UI dibuat: akun dengan `scope_all = 0` dan tanpa
penugasan akan ditolak `403 no_work_base` oleh middleware scope, bukan melihat data
kosong. Itu disengaja — lebih baik gagal jelas daripada tampak "tidak ada data".

Penegakan ada di `api/internal/auth/workbase.go`:

| Bagian | Fungsi |
|---|---|
| `AllowedWorkBases` | daftar work base yang boleh diakses satu user |
| `RequireWorkBase` | memvalidasi `?work_base_id=`, menaruh work base aktif di context |
| `WorkBases` | `GET /api/v1/core/work-bases` untuk selector |

Middleware itu **belum dipasang global**. Ia dipasang per kelompok route yang benar-benar
membaca data per work base (mulai modul organisasi, F3). Dashboard cabang tidak memfilternya.

## 4. Katalog izin

`permissions` adalah daftar seluruh resource beserta label, grup, dan jenis bit:

```text
resource, engine, resource_group, label, mode ('full'|'action'), action_bit, sort_order
```

Alasan katalog dibuat tabel, bukan konstanta di kode:

1. Layar matriks izin harus menampilkan checkbox yang **belum** dicentang — daftar itu
   hanya ada di katalog.
2. Satu sumber untuk label Bahasa Indonesia, grup menu, dan urutan tampil.
3. Resource yang salah ketik langsung terlihat (tidak ada di katalog).

`role_permissions` tetap matriks sebenarnya. Katalog tidak menggantikannya.

### 4.1 Resource aksi selalu disimpan dengan V=1

Normalisasi `V=0 → C/U/D=0` berlaku saat memuat izin. Resource aksi seperti
`employee.import` hanya punya bit `create`; kalau `can_view = 0`, normalisasi akan
mematikan `create` juga dan aksinya mati sendiri.

Karena itu baris resource aksi **selalu** `can_view = 1`, ditambah bit aksinya sesuai
katalog. Bit V pada resource aksi tidak membuka halaman apa pun — tidak ada route GET
yang memakai resource itu.

### 4.2 Superadmin tidak bergantung pada baris seed

`roles.all_permissions = 1` membuat role itu mendapat kunci wildcard `"*"` di matriks
izinnya, sehingga resource apa pun lolos tanpa perlu baris matriks.

Tanpa ini, setiap modul baru menuntut penambahan baris seed; kalau lupa, superadmin
diam-diam kehilangan akses ke modul yang baru dibuat. Baris matriks superadmin tetap
disimpan (104 baris) hanya supaya layar matriks menampilkan centang yang sebenarnya.

Wildcard tetap dibatasi `engine_access`: wildcard `core` tidak membuka engine supervisor.

## 5. Matriks empat role (keadaan sekarang)

| Role | engine | Ringkasan |
|---|---|---|
| `superadmin` | core + supervisor | 104 resource, semua bit bermakna; `all_permissions = 1` |
| `management` | core | 65 resource: V hampir semua data + ekspor; **U** hanya `leave.request.approve` dan `employee.termination.approve`. Tanpa `payroll.entry`, `payroll.slip`, `user`, `role` |
| `hrmanager` | core | 85 resource: operasional penuh (karyawan, jadwal, kehadiran, cuti, BPJS, PPh, kasbon, laporan) + seluruh aksi operasional. Payroll tanpa bit hapus (V/C/U). Tanpa `user`/`role`/`permission`/`instance`/`page.setting` |
| `auditor` | supervisor | 12 resource: V semua `sup.*`; C pada `sup.dataset`, `sup.finding`, `sup.setting`; U pada `sup.calculate`, `sup.lock`, `sup.finding`, `sup.setting` |
| `monitoring` | core | hanya V `dashboard`. Dipakai `hr@` dan `hrast@` |
| `pengawas` | supervisor | hanya V `sup.dashboard`. Dipakai `hrbranch@` dan `hrbast@` |
| `kasbon` | core | V/C/U/D `kasbon` + V `dashboard` (halaman pendarat). Dipakai `adm@` |

Role `monitoring`, `pengawas`, dan `kasbon` dibuat karena permintaan pemilik
produk untuk akun lama, **bukan** karena `hrmanager` dipersempit: matriks
`hrmanager` sengaja dibiarkan utuh supaya siap dipakai staf HR sungguhan. Semua
role di atas dapat diubah dari layar matriks izin.

Matriks ini titik awal yang bisa diubah lewat User Manager, bukan harga mati. Yang
diuji sekarang: bentuknya masuk akal dan guard menegakkannya.

## 6. Penghapusan akun dan email

Penghapusan pengguna bersifat soft delete, sehingga baris lama tetap memegang
`users.email` — padahal kolom itu unik. Akibatnya email bekas akun terhapus tidak
pernah bisa dipakai lagi, dan percobaan membuat akun baru gagal di tingkat
database (500), bukan pesan yang bisa dipahami.

Perbaikan (`0070`):

```text
saat dihapus:  deleted_from_email = email
               email              = 'dihapus+<id>+<email asli>'
```

Email asli tetap tersimpan untuk jejak, sementara nilai di `email` menjadi unik
dan tidak mungkin bertabrakan. Login hanya membaca akun `deleted_at IS NULL`,
jadi baris tombstone tidak berpengaruh.

## 7. Pengaman akun

| Aturan | Perilaku |
|---|---|
| Menghapus akun sendiri | `409 self_delete` |
| Mengubah role akun sendiri | `409 self_role_change` — mencegah admin mengunci dirinya sendiri |
| Menyisakan nol superadmin aktif | `409 last_superadmin` (juga saat menonaktifkan) |
| Menghapus role sistem | `409 system_role` |
| Menghapus role yang masih dipakai | `409 role_in_use` |
| `work_base_scope_all = false` tanpa penugasan | `422` pada field `work_base_ids` |
| Email ganda di antara akun aktif | `422` pada field `email` |
| Resource matriks di luar katalog | `422` beserta daftar namanya |

## 9. Layar User Manager

| Halaman | Isi |
|---|---|
| `/admin/platform/pengguna` | Daftar pengguna (cari, saring status, paginasi), status akun, role, work base, terakhir masuk; form tambah/ubah dalam modal; hapus dengan konfirmasi |
| `/admin/platform/role` | Daftar role di kiri; matriks izin V/C/U/D di kanan, dikelompokkan per modul, dengan jumlah izin per grup; tambah/ubah/hapus role |

Komponen yang ditambahkan untuk ini (katalog: [`komponen-ui.md`](komponen-ui.md)):
`UiModal` dan `UiConfirmDialog`, didaftarkan global. Form memakai kelas design system
(`.ui-field`, `.ui-control`, `.ui-switch`, `.ui-checkbox`) sampai komponen pembungkus
form (`UiField`, `UiInput`, `UiSelect`) dibuat.

Aturan yang dipegang layar matriks, sama dengan backend:

1. Menyalakan C/U/D otomatis menyalakan V; mematikan V mematikan C/U/D.
2. Resource aksi hanya punya satu kotak (bit aksinya) dan selalu dikirim dengan V.
3. Tombol simpan nonaktif selama tidak ada perubahan; "Batalkan" memuat ulang matriks
   dari server, bukan menebak keadaan awal.
4. Role `all_permissions` menampilkan peringatan bahwa akses berasal dari wildcard.

Menu sidebar memakai struktur pohon: item induk (mis. **Pengaturan**) bisa
dibuka/tutup, anaknya menjorok dengan garis penghubung. Perilakunya:

| Keadaan | Perilaku |
|---|---|
| Halaman aktif ada di dalam induk | induk dibuka otomatis saat navigasi |
| Pengguna menutup induk | tetap tertutup sampai diklik lagi (pilihan pengguna dihormati) |
| Muat ulang halaman | status buka/tutup diingat (`localStorage['hris:nav:open']`) |
| Sidebar diciutkan | anak dan chevron disembunyikan; klik induk membuka sidebar sekaligus menampilkan anaknya |
| Izin | induk hanya tampil bila minimal satu anaknya boleh dilihat (V) |

Akun `monitoring`, `pengawas`, dan `kasbon` tidak melihat menu Pengaturan sama sekali.

## 10. Yang belum dikerjakan (sengaja)

| Hal | Alasan / rencana |
|---|---|
| `must_change_password` | Kolom ada dan UI dapat menyetelnya; alur memaksa ganti sandi saat login belum |
| Tautan akun ↔ karyawan | `employee_id` ada di skema dan API, tetapi form belum punya pemilih karyawan (menunggu modul karyawan) |
| Audit log untuk aksi IAM | menyusul bersama modul `audit.log`; saat ini perubahan role/pengguna tidak tercatat |
| Filter data per work base di query | middleware `RequireWorkBase` sudah ada tetapi belum dipasang; menyusul bersama modul yang punya data per work base (F3+) |
| KPI sensitif di dashboard | dashboard masih menampilkan total payroll ke siapa pun yang punya V `dashboard` (termasuk role `kasbon`). Perlu dibatasi per izin saat modul payroll dibangun |
| Ganti kata sandi mandiri | belum ada halaman profil; sandi hanya bisa disetel ulang lewat User Manager |
