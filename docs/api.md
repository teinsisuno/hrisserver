# Kontrak API v1

Basis URL: `http://127.0.0.1:<APP_PORT>/api/v1` (port dibaca dari `api/.env`).

Dua engine berbagi satu proses dan satu database, dipisahkan oleh path:

| Engine | Path API | Halaman |
|---|---|---|
| core | `/api/v1/core/*` | `/admin/*` |
| supervisor | `/api/v1/supervisor/*` | `/supervisor/*` |

Engine **tidak** dikirim lewat header. Path adalah otoritas.

Kontrak ini berlaku sama untuk kedua mode binary (`hris server` dan `hris client`); di mode
klien, basis URL tetap loopback `http://127.0.0.1:<APP_PORT>`. Database di belakangnya adalah
PostgreSQL (tertanam per node, atau eksternal untuk server bila `PG_EMBEDDED=false`).

## Bentuk respons

```jsonc
// satu objek
{ "data": { "id": 1 } }

// daftar ter-paginasi (menyusul saat modul daftar ada)
{ "data": [ … ], "meta": { "page": 1, "per_page": 20, "total": 38, "last_page": 2 } }

// error
{ "error": { "code": "forbidden", "message": "…", "resource": "payroll.run", "bit": "update" } }

// validasi (422)
{ "error": { "code": "validation_error", "message": "…", "fields": { "email": "…" } } }
```

Status yang dipakai: `200`, `201`, `204`, `401`, `403`, `404`, `409`, `422`,
`500`.

## Sesi

Sesi disimpan di cookie `hris_session` (HttpOnly, SameSite=Lax, HMAC-SHA256).
TTL mengikuti `SESSION_TTL_HOURS` (default 12 jam). Klien tidak pernah memegang
token. Tidak ada CSRF token karena hanya cookie same-origin yang diterima.

| Metode | Path | Keterangan |
|---|---|---|
| POST | `/auth/login` | Body `{ "email", "password" }`. Memasang cookie; membalas objek user. |
| POST | `/auth/logout` | Menghapus cookie. `204`. |
| GET | `/auth/me` | Identitas + akses engine + matriks izin. |

Login gagal: `401 {"error":{"code":"invalid_credentials", …}}`.
Akun nonaktif: `403 account_inactive`. Tanpa akses engine: `403 no_engine_access`.

### Objek user (`/auth/me` dan respons login)

```json
{
  "data": {
    "id": 1,
    "name": "Super Admin",
    "email": "superadmin@uranop.com",
    "employee_id": null,
    "phone": null,
    "is_active": true,
    "work_base_scope_all": true,
    "roles": [{ "code": "superadmin", "name": "Super Admin", "all_permissions": true }],
    "engine_access": ["core", "supervisor"],
    "permissions": {
      "core": {
        "*":          { "v": true, "c": true,  "u": true,  "d": true  },
        "dashboard":  { "v": true, "c": false, "u": false, "d": false },
        "employee":   { "v": true, "c": true,  "u": true,  "d": true  }
      },
      "supervisor": {
        "*":             { "v": true, "c": true,  "u": true,  "d": true  },
        "sup.dashboard": { "v": true, "c": true,  "u": true,  "d": true  }
      }
    }
  }
}
```

Aturan bit:

- `v=false` memaksa `c/u/d` menjadi `false` (normalisasi saat memuat).
- Kunci `*` adalah **wildcard** untuk role dengan `roles.all_permissions = 1`
  (sekarang: superadmin). Bila ada, ia berlaku untuk resource apa pun — termasuk
  resource yang belum terdaftar. Klien wajib memeriksa `resource` lebih dulu, lalu
  jatuh ke `*`.
- Wildcard terikat engine: wildcard `core` tidak membuka engine `supervisor`.
- Engine sebuah resource diambil dari katalog `permissions`; awalan `sup.` hanya
  dipakai sebagai cadangan bila resource belum ada di katalog.
- Aksi proses/generate/sync/approve memakai bit `c` atau `u` pada resource
  aksinya (mis. `payroll.run.generate`, `attendance.sync`). Resource aksi selalu
  dikirim dengan `v = true` meskipun tidak punya halaman — tanpa itu normalisasi
  akan mematikan bit aksinya.

## Health

| Metode | Path | Keterangan |
|---|---|---|
| GET | `/health` | `{ "data": { "status": "ok", "time": "…" } }`, tanpa auth |

## Core

Semua endpoint di bawah memerlukan sesi + `engine_access` berisi `core`.

| Metode | Path | Resource / bit | Keterangan |
|---|---|---|---|
| GET | `/core/work-bases` | — (dibatasi kepemilikan akun) | Work base yang boleh diakses user |
| GET | `/core/dashboard` | `dashboard` / `v` | Ringkasan dashboard |

### `GET /core/work-bases`

Tidak memakai resource izin karena isinya sudah dibatasi oleh scope akun itu sendiri,
dan selector work base dibutuhkan halaman mana pun — termasuk halaman yang tidak
memberi izin `work_base`.

```json
{
  "data": {
    "scope_all": true,
    "items": [{ "id": 1, "code": "BASE-01", "name": "Utama" }]
  }
}
```

`scope_all = true` berarti akun melihat seluruh work base aktif di cabang ini;
`false` berarti hanya work base di `items`. Daftar kosong + `scope_all = false`
berarti akun belum ditugaskan ke work base mana pun — bukan "boleh semua".

### `GET /core/dashboard`

```json
{
  "data": {
    "stats": {
      "total_karyawan": 225,
      "cuti_periode_ini": 27,
      "izin_periode_ini": 0,
      "total_payroll": 0,
      "total_payroll_mode": "on_record"
    },
    "payroll_chart": [
      { "period_id": 10, "period_name": "Oktober 2026", "label": "Okt 26",
        "total_kotor": 1200000, "total_bersih": 1100000, "count": 201 }
    ],
    "contracts_expiring": [
      { "id": 1, "employee_name": "…", "department": "…",
        "contract_type": "PKWT", "end_date": "05 Des 2026", "days_left": 7 }
    ],
    "recent_audit_logs": [
      { "id": 1, "user_name": "Super Admin", "action": "update",
        "module": "Schedule", "model_type": "EmployeeShiftRoster",
        "created_at": "24 Nov 2026 08:51" }
    ],
    "birthdays": [
      { "id": 1, "name": "…", "department": "…", "dob": "05 Nov" }
    ]
  }
}
```

`total_payroll_mode`:

- `on_record` — realisasi dari `pay_records` pada periode yang memuat hari ini.
- `on_the_fly` — estimasi berjalan (belum dipakai; menunggu modul payroll).

### User Manager (IAM)

Mengelola pengguna, role, dan matriks izin. Setiap endpoint menyatakan resource
dan bit-nya; tidak ada endpoint IAM yang hanya butuh sesi.

| Metode | Path | Resource / bit | Keterangan |
|---|---|---|---|
| GET | `/core/users` | `user` / `v` | Daftar pengguna. Query: `search`, `status=active\|inactive`, `role`, `page`, `per_page` |
| POST | `/core/users` | `user` / `c` | Buat pengguna |
| GET | `/core/users/{id}` | `user` / `v` | Detail + role + work base |
| PUT | `/core/users/{id}` | `user` / `u` | Ubah; field yang tidak dikirim tidak berubah |
| DELETE | `/core/users/{id}` | `user` / `d` | Soft delete; email dibebaskan lewat tombstone |
| POST | `/core/users/{id}/password` | `user` / `u` | Setel ulang kata sandi |
| GET | `/core/roles` | `role` / `v` | Daftar role + jumlah pengguna & izin |
| POST | `/core/roles` | `role` / `c` | Buat role |
| GET | `/core/roles/{id}` | `role` / `v` | Detail role + matriks izin |
| PUT | `/core/roles/{id}` | `role` / `u` | Ubah nama, `engine_access`, `all_permissions` |
| DELETE | `/core/roles/{id}` | `role` / `d` | Ditolak untuk role sistem atau role yang masih dipakai |
| GET | `/core/roles/{id}/permissions` | `permission` / `v` | Matriks izin role |
| PUT | `/core/roles/{id}/permissions` | `permission` / `u` | Ganti seluruh matriks |
| GET | `/core/permissions` | `permission` / `v` | Katalog izin (datar + berkelompok per engine/grup) |

Body pengguna:

```jsonc
{
  "name": "…", "email": "…", "password": "minimal 8 karakter",
  "phone": null, "employee_id": null,
  "is_active": true, "must_change_password": false,
  "work_base_scope_all": false,
  "role_ids": [5], "work_base_ids": [1]
}
```

Aturan yang ditegakkan server:

- `work_base_scope_all = false` wajib disertai minimal satu `work_base_ids` (422).
- Email unik di antara akun aktif; email akun terhapus dibebaskan lewat tombstone
  (`deleted_from_email` menyimpan nilai aslinya).
- Menghapus akun sendiri, mengubah role akun sendiri, dan menyisakan nol
  superadmin aktif ditolak `409`.

Body matriks:

```jsonc
{ "items": [ { "resource": "employee", "v": true, "c": true, "u": false, "d": false } ] }
```

- Resource aksi (`mode = 'action'`) selalu disimpan `v = true` + bit aksinya saja.
- Resource di luar katalog ditolak `422` beserta daftar namanya.
- `PUT` mengganti seluruh matriks role (bukan menambah), sesuai perilaku layar
  centang.

### Setting

Identitas cabang dan identitas instalasi. Kebijakan kerja, cuti, dan payroll belum ada
di sini — bentuk penyimpanannya sudah diputuskan berversi per domain dan akan ditambahkan
bersama modul yang memakainya (`docs/rencana-setting.md` §3–4).

| Metode | Path | Resource / bit | Keterangan |
|---|---|---|---|
| GET | `/core/setting/branch` | `branch.profile` / `v` | Profil perusahaan & cabang (satu baris) |
| PUT | `/core/setting/branch` | `branch.profile` / `u` | Ubah profil; field yang tidak dikirim tidak berubah |
| POST | `/core/setting/branch/logo` | `branch.profile` / `u` | Unggah logo (`multipart/form-data`, field `file`) |
| DELETE | `/core/setting/branch/logo` | `branch.profile` / `u` | Hapus logo |
| POST | `/core/setting/branch/signature` | `branch.profile` / `u` | Unggah tanda tangan PIC (`multipart`, field `file`) |
| DELETE | `/core/setting/branch/signature` | `branch.profile` / `u` | Hapus tanda tangan PIC |
| GET | `/core/setting/instance` | `instance` / `v` | Identitas instalasi (baca saja) |

Contoh `GET /core/setting/branch`:

```json
{
  "data": {
    "id": 1,
    "code": "KSM",
    "company_name": "PT KEMILAU SURYA MANDIRI",
    "name": "KSM MAJALENGKA",
    "timezone": "Asia/Jakarta",
    "address": "Jl. Raya Majalengka No. 1\nMajalengka 45411",
    "phone": "0233 123-456",
    "email": "hr@uranop.com",
    "website": "https://uranop.com",
    "npwp": "012345678901000",
    "pic_name": "Budi Santoso",
    "hr_manager_name": "Sari Dewi",
    "pic_signature_path": "branch/signature-1796008345527962800.png",
    "pic_signature_url": "/storage/branch/signature-1796008345527962800.png",
    "logo_path": "branch/logo-1796007428118925500.jpg",
    "logo_url": "/storage/branch/logo-1796007428118925500.jpg",
    "env": { "branch_id": "KSM", "timezone": "Asia/Jakarta", "matches": true },
    "updated_at": "2026-11-30 10:10",
    "updated_by": { "id": 1, "name": "Super Admin" }
  }
}
```

`company_name` adalah badan hukum (kop dokumen); `name` adalah nama cabang/unit kerja.
Keduanya dipisah sejak migrasi `0090_branch_identity.sql`. `code` tidak dapat diubah lewat
API: ia terikat `BRANCH_ID` di `.env` dan dipakai server sebagai pengaman saat start.

Body `PUT` (semua field opsional, minimal satu):

```jsonc
{
  "company_name": "PT KEMILAU SURYA MANDIRI",
  "name": "KSM MAJALENGKA",
  "timezone": "Asia/Jakarta",
  "address": "…", "phone": "…", "email": "…",
  "website": "https://…",
  "npwp": "01.234.567.8-901.000",
  "pic_name": "Budi Santoso",
  "hr_manager_name": "Sari Dewi"
}
```

Aturan yang ditegakkan server:

- `company_name` dan `name` wajib bila dikirim; `timezone` wajib bila dikirim dan harus bisa
  dimuat Go (`Asia/Jakarta`, `Asia/Makassar`, …).
- `email`, `website` (harus diawali `http://` atau `https://`), dan `phone` divalidasi
  bentuknya, bukan hanya panjangnya.
- `npwp` disimpan sebagai angka saja: 15 digit (NPWP lama) atau 16 digit (berbasis NIK).
- `pic_name` dan `hr_manager_name` boleh kosong (cabang tanpa HR Manager) → `NULL`.
- String kosong pada kolom opsional disimpan sebagai `NULL`.
- Field asing ditolak `422` pada kunci `body`.

Logo & tanda tangan:

- `multipart/form-data` dengan field `file`. Logo maksimal **2 MB**, tanda tangan **1 MB**.
- Isi berkas harus PNG/JPG/WebP, ditentukan dari isinya (`http.DetectContentType`), bukan
  ekstensi.
- Disimpan di `STORAGE_DIR/branch/` (`logo-…`, `signature-…`) dan disajikan sebagai
  `/storage/branch/…`.
- Mengganti gambar menghapus berkas lama; `DELETE` mengosongkan kolom dan menghapus berkas.

Contoh `GET /core/setting/instance` (diringkas):

```json
{
  "data": {
    "instance": {
      "key": "KSM@127.0.0.1:5432/hris",
      "branch_code": "KSM",
      "company_name": "PT KEMILAU SURYA MANDIRI",
      "branch_name": "KSM MAJALENGKA",
      "branch_id_env": "KSM",
      "branch_match": true,
      "branch_timezone": "Asia/Jakarta",
      "app_timezone": "Asia/Jakarta",
      "logo_url": ""
    },
    "app": {
      "version": "dev", "revision": "", "modified": false,
      "go_version": "go1.27.1", "platform": "windows/amd64",
      "env": "local", "port": "8070",
      "started_at": "2026-11-30 08:55:23", "uptime_seconds": 600,
      "server_time": "2026-11-30 09:06:09", "session_ttl_hours": 12
    },
    "database": {
      "name": "hris", "server": "17.5", "tables": 22, "migrations": 19,
      "latest_migration": { "version": "0121_employee_groups.sql", "applied_at": "2026-12-17 21:00" },
      "recent_migrations": [
        { "version": "0121_employee_groups.sql", "applied_at": "2026-12-17 21:00" }
      ]
    },
    "storage": {
      "path": "D:\\hrisserver\\storage", "exists": true, "writable": true,
      "files": 0, "bytes": 0, "truncated": false
    },
    "web": {
      "dir": "D:\\hrisserver\\web\\dist", "exists": true,
      "index_built_at": "2026-11-30 09:01", "assets": 14
    }
  }
}
```

Semua nilai diturunkan dari konfigurasi proses dan query ringan; tidak ada tabel baru.
`instance.key` membedakan instalasi yang kode cabangnya sama tetapi host atau database-nya
berbeda. `storage.writable` diuji dengan menulis lalu menghapus berkas kecil.

### Pengaturan Halaman (page settings)

Preferensi tampilan per halaman — kolom tabel tersembunyi, jumlah baris per halaman, urutan —
disimpan **satu baris per halaman untuk seluruh cabang**. Nilai default tidak disimpan:
halaman mendeklarasikan defaultnya sendiri, tabel `page_settings` hanya menyimpan
penyimpangan. Karena itu `GET` selalu menjawab `200`, dengan `is_default = true` bila halaman
belum pernah diatur.

| Metode | Path | Resource / bit | Keterangan |
|---|---|---|---|
| GET | `/core/page-settings` | `page.setting` / `v` | Semua halaman yang punya pengaturan |
| GET | `/core/page-settings/{pageKey}` | `page.setting` / `v` | Satu halaman (default bila belum ada) |
| PUT | `/core/page-settings/{pageKey}` | `page.setting` / `u` | Simpan/ganti pengaturan halaman |
| DELETE | `/core/page-settings/{pageKey}` | `page.setting` / `d` | Hapus pengaturan → kembali ke default |

`pageKey` adalah nama route halaman, mis. `core.platform.pengguna`. Bentuk yang diterima:
huruf kecil, angka, titik, garis bawah, tanda hubung; maksimal 150 karakter. Kunci lain
ditolak `422` pada `fields.page_key`.

Contoh `PUT /core/page-settings/core.platform.pengguna`:

```jsonc
{ "settings": { "columns": ["nama", "email"], "per_page": 25 } }
```

```json
{
  "data": {
    "page_key": "core.platform.pengguna",
    "settings": { "columns": ["nama", "email"], "per_page": 25 },
    "is_default": false,
    "updated_at": "2026-11-30 17:16",
    "updated_by": { "id": 1, "name": "Super Admin" }
  }
}
```

Aturan:

- `settings` wajib berupa objek JSON; array, `null`, angka, atau string ditolak `422`.
- Ukuran maksimal 16 KB setelah dipadatkan.
- `PUT` mengganti seluruh nilai, bukan menggabungkan.
- Field asing di body ditolak `422` (`fields.body`); `page_key` hanya diambil dari URL.
- `DELETE` idempotent dan membalas bentuk default (`is_default: true`, `settings: {}`).

### Data Master (Organisasi & Referensi)

Modul F3. Semua endpoint berada di `/api/v1/core/organization/*` atau
`/api/v1/core/reference*`, memakai resource katalog V/C/U/D, dan menulis jejak
ke `audit_logs` dalam transaksi yang sama.

| Resource | Dipakai untuk |
|---|---|
| `work_base` | Work base |
| `work_base.point` | Titik absen per work base |
| `department` | Bagian berhierarki |
| `position` | Jabatan |
| `salary_grade` | Golongan gaji |
| `reference` | Katalog referensi |

Aturan umum:

- `code` tidak dapat diubah setelah dibuat (422 pada `fields.code`).
- `department_id` jabatan tidak dapat diubah (409 `immutable_field`).
- Hapus = *soft delete* (`deleted_at`); kode tetap terpakai dan tidak boleh
  dipakai ulang.
- Hapus master yang masih dipakai membalas 409 `in_use`.
- Work base aktif terakhir tidak boleh dinonaktifkan/dihapus (409 `last_active`).
- `page`, `per_page` (maks. 100), `search` (maks. 100 karakter), dan
  `status=active|inactive` mengikuti aturan daftar lain.
- Body dengan field asing ditolak 422 (`fields.body`); `PUT` hanya mengubah field
  yang dikirim.

#### Work base

| Metode | Path | Bit | Keterangan |
|---|---|---|---|
| GET | `/core/organization/work-bases` | `work_base` V | Daftar + paginasi |
| POST | `/core/organization/work-bases` | `work_base` C | Buat |
| GET | `/core/organization/work-bases/{id}` | `work_base` V | Detail + jumlah titik/karyawan |
| PUT | `/core/organization/work-bases/{id}` | `work_base` U | Ubah; `is_primary` menurunkan primary lain |
| DELETE | `/core/organization/work-bases/{id}` | `work_base` D | Soft delete; 409 bila dipakai |
| GET | `/core/organization/work-bases/{id}/points` | `work_base.point` V | Titik absen |
| POST | `/core/organization/work-bases/{id}/points` | `work_base.point` C | Tambah titik |
| PUT | `/core/organization/work-bases/{id}/points/{pointId}` | `work_base.point` U | Ubah titik |
| DELETE | `/core/organization/work-bases/{id}/points/{pointId}` | `work_base.point` D | Hapus titik |

Body work base:

```jsonc
{
  "code": "BASE-02", "name": "Gudang Timur", "type": "warehouse",
  "address": "…", "timezone": "Asia/Jakarta",
  "is_primary": false, "is_active": true, "sort_order": 20
}
```

`type` ∈ `plant|office|warehouse|client|other`. `branch_id` diisi server dari
baris tunggal `branch`.

Body titik:

```jsonc
{
  "name": "Gerbang Utama",
  "latitude": -6.8366, "longitude": 108.2274,
  "radius_meters": 120, "is_primary": true, "is_active": true
}
```

`latitude`/`longitude` harus berpasangan (422 bila hanya salah satu); radius
10–5000 meter.

#### Bagian

| Metode | Path | Bit | Keterangan |
|---|---|---|---|
| GET | `/core/organization/departments` | `department` V | Semua baris (maks. 500), urut `path` |
| POST | `/core/organization/departments` | `department` C | Buat |
| GET | `/core/organization/departments/{id}` | `department` V | Detail + hitungan pemakaian |
| PUT | `/core/organization/departments/{id}` | `department` U | Ubah/pindah induk lewat `parent_id` |
| DELETE | `/core/organization/departments/{id}` | `department` D | 409 bila punya anak/jabatan/riwayat |

Respons memuat `level`, `path`, `parent_name`, `children_count`,
`position_count`, `employee_count`. Path baru berbentuk `/1/`, `/1/4/`.
Pindah induk memperbarui path/level seluruh turunan dalam satu transaksi; induk
yang membentuk siklus atau melewati 5 level ditolak 422.

Body:

```jsonc
{
  "parent_id": null, "code": "PRD", "name": "Printing Production",
  "description": "…", "cost_center": "CC-PRD",
  "sort_order": 10, "is_active": true
}
```

#### Jabatan

| Metode | Path | Bit | Keterangan |
|---|---|---|---|
| GET | `/core/organization/positions` | `position` V | `department_id`, `search`, `status`, paginasi |
| POST | `/core/organization/positions` | `position` C | Buat |
| GET | `/core/organization/positions/{id}` | `position` V | Detail |
| PUT | `/core/organization/positions/{id}` | `position` U | Ubah; bagian/kode tidak boleh berubah |
| DELETE | `/core/organization/positions/{id}` | `position` D | 409 bila dipakai riwayat/menjadi atasan |

Body:

```jsonc
{
  "department_id": 1, "code": "POS-MANAGER-PRD", "name": "Manager Produksi",
  "description": "…", "job_grade": "M1", "salary_grade_id": 2,
  "reports_to_position_id": null, "is_managerial": true,
  "max_incumbents": 1, "requirements": "…",
  "is_active": true, "sort_order": 10
}
```

`reports_to_position_id` tidak boleh membentuk siklus (422).

#### Golongan gaji

| Metode | Path | Bit | Keterangan |
|---|---|---|---|
| GET | `/core/organization/salary-grades` | `salary_grade` V | Daftar + paginasi |
| POST | `/core/organization/salary-grades` | `salary_grade` C | Buat |
| GET | `/core/organization/salary-grades/{id}` | `salary_grade` V | Detail |
| PUT | `/core/organization/salary-grades/{id}` | `salary_grade` U | Ubah |
| DELETE | `/core/organization/salary-grades/{id}` | `salary_grade` D | 409 bila dipakai jabatan/riwayat |

Body:

```jsonc
{
  "code": "G1", "name": "Golongan 1",
  "min_salary": 3000000, "max_salary": 4500000,
  "description": "…", "is_active": true, "sort_order": 10
}
```

`min_salary <= max_salary`; keduanya tidak boleh negatif.

#### Referensi

| Metode | Path | Bit | Keterangan |
|---|---|---|---|
| GET | `/core/reference-groups` | `reference` V | Daftar grup + jumlah item |
| GET | `/core/references?group=…` | `reference` V | Item per grup; `search`, `status` |
| POST | `/core/references` | `reference` C | Tambah item |
| PUT | `/core/references/{id}` | `reference` U | Ubah label/warna/urutan/status |
| DELETE | `/core/references/{id}` | `reference` D | 409 bila kode masih dipakai |

Body:

```jsonc
{
  "group_code": "employment_status", "code": "contract",
  "label": "Kontrak", "description": null, "color": "warning",
  "sort_order": 20, "is_active": true
}
```

`color` ∈ `primary|success|warning|danger|info|neutral`. `code` adalah nilai
yang disimpan di tabel karyawan/kontrak, sehingga tidak boleh diubah. Grup
sistem hanya bisa dibaca; item boleh dikelola.

### Kalender & Hari Libur

Data induk jadwal untuk kehadiran, lembur, dan payroll. Semua endpoint memakai
resource `schedule.calendar` (satu resource untuk kalender dan hari libur).

| Metode | Path | Bit | Keterangan |
|---|---|---|---|
| GET | `/core/schedule/calendars` | `schedule.calendar` V | Daftar; `year`, `search`, `status`, paginasi |
| POST | `/core/schedule/calendars` | `schedule.calendar` C | Buat |
| GET | `/core/schedule/calendars/{id}` | `schedule.calendar` V | Detail + jumlah hari libur |
| PUT | `/core/schedule/calendars/{id}` | `schedule.calendar` U | Ubah; kode/tahun tidak berubah |
| DELETE | `/core/schedule/calendars/{id}` | `schedule.calendar` D | 409 bila masih punya hari libur |
| GET | `/core/schedule/calendars/{id}/holidays` | `schedule.calendar` V | Hari libur kalender; `search`, `status` |
| POST | `/core/schedule/calendars/{id}/holidays` | `schedule.calendar` C | Tambah hari libur |
| PUT | `/core/schedule/calendars/{id}/holidays/{holidayId}` | `schedule.calendar` U | Ubah hari libur |
| DELETE | `/core/schedule/calendars/{id}/holidays/{holidayId}` | `schedule.calendar` D | Soft delete |

Body kalender:

```jsonc
{
  "code": "CAL-2026", "name": "Kalender Kerja 2026", "year": 2026,
  "description": "Kalender default tahun 2026",
  "weekend_days": [7],
  "half_day_days": [6],
  "is_default": true, "is_active": true
}
```

`weekend_days` berisi hari libur rutin; `half_day_days` berisi hari kerja
setengah hari. Keduanya memakai angka ISO 1 (Senin) sampai 7 (Minggu), tanpa
duplikat, dan tidak boleh beririsan. Daftar kosong berarti tidak ada. Default
kalender baru: Minggu libur (`[7]`), tanpa setengah hari. Hanya satu kalender
default per tahun; menetapkan default baru menurunkan yang lama.

Body hari libur:

```jsonc
{
  "date": "2026-12-25", "name": "Hari Raya Natal",
  "description": "Kelahiran Yesus Kristus", "type": "nasional",
  "is_national_holiday": true, "is_company_holiday": false,
  "is_active": true
}
```

`type` ∈ `nasional|cuti_bersama|perusahaan|lainnya`. Tanggal boleh berada di
luar tahun kalender (mis. periode lintas tahun); format wajib `YYYY-MM-DD`.
Kombinasi `(calendar_id, date, name)` unik; duplikat dibalas 409
`duplicate_holiday`. Kalender yang masih memiliki hari libur tidak dapat
dihapus (409 `in_use`).

Data lama: 2 kalender (2025, 2026) dan 19 hari libur disalin dari `hris_go`
dengan ID yang sama. Kalender 2026 menjadi default.

### Karyawan — item 1: Daftar Karyawan

Semua endpoint memakai katalog izin V/C/U/D dan dibatasi work base akun.

| Metode | Path | Izin | Keterangan |
|---|---|---|---|
| GET | `/core/employees` | `employee` V | Daftar per `work_base_id`; filter `search`, `department_id`, `position_id`, `is_active`, `sort`, `direction`, `page`, `per_page` |
| GET | `/core/employees/stats` | `employee` V | Ringkasan total/aktif/nonaktif/tetap/kontrak |
| GET | `/core/employees/options` | `employee` V | Pilihan ringkas untuk combobox |
| GET | `/core/employees/form-options` | `employee` V | Work base, bagian, jabatan, referensi, hubungan keluarga, jenis dokumen |
| GET | `/core/employees/{id}` | `employee` V | Detail + profil + penempatan + kontrak terbaru + statistik anak |
| POST | `/core/employees` | `employee` C | Karyawan + profil + penempatan awal + keluarga dalam satu transaksi |
| PUT | `/core/employees/{id}` | `employee` U | Identitas & profil; kode tidak dapat diubah |
| PATCH | `/core/employees/{id}/status` | `employee` U | `{is_active}` |
| DELETE | `/core/employees/{id}` | `employee` D | Arsip; 409 bila punya kontrak/payroll/terminasi |
| GET | `/core/employees/{id}/work-histories` | `employee` V | Riwayat periode kerja (baca) |
| GET/POST | `/core/employees/{id}/families` | `employee.family` V/C | |
| PUT/DELETE | `/core/employees/{id}/families/{fid}` | `employee.family` U/D | |
| GET/POST | `/core/employees/{id}/documents` | `employee.document` V/C | Unggah multipart `file` + metadata |
| PUT/DELETE | `/core/employees/{id}/documents/{did}` | `employee.document` U/D | |
| GET | `/core/employees/{id}/documents/{did}/berkas` | `employee.document` V | Unduhan ber-izin |
| GET/POST/DELETE | `/core/employees/{id}/photo` | `employee` V/U | Foto privat |
| GET | `/core/employees/placement` | `employee` V | Papan penempatan awal |
| POST | `/core/employees/placement` | `employee.movement` C | `{changes:[{employee_id, work_base_id}]}` |
| GET | `/core/employees/import/template` | `employee.import` V | CSV templat |
| POST | `/core/employees/import/preview` | `employee.import` C | Pratinjau tanpa menulis |
| POST | `/core/employees/import` | `employee.import` C | Semua-atau-tidak sama sekali |
| GET | `/core/employees/export` | `employee.export` V | CSV mengikuti filter daftar |

Bentuk payload tambah:

```jsonc
{
  "employee": { "employee_code": null, "nip": null, "nik": "3201010101010001", "name": "Nama" },
  "profile": { "gender": "L", "date_of_birth": "1990-01-02", "ptkp": "K0", "bank_name": "BCA" },
  "placement": {
    "work_base_id": 1, "department_id": 1, "position_id": 32,
    "employment_status": "contract", "contract_type": "pkwt",
    "payroll_cycle": "monthly", "start_date": "2026-12-01"
  },
  "families": [{ "relation": "spouse", "name": "…", "is_dependent": true }]
}
```

- Kode kosong dibuat otomatis `EMP{YY}{NNNN}`; kode tidak dapat diubah setelah dibuat.
- NIK 16 digit dan unik; NIP unik bila diisi; email tidak unik.
- Status kontrak di daftar dihitung dari tanggal (`active`, `expiring_soon`,
  `expired`, `terminated`), bukan dari kolom status yang bisa basi.
- Foto/dokumen disimpan di `storage/private/…`; `/storage/private/*` ditolak
  publik dan berkas hanya keluar lewat endpoint `…/berkas` atau `…/photo`.
- Impor CSV: header baku, UTF-8 (BOM boleh), maksimal 2000 baris/5 MB.
  Pratinjau mengembalikan `{rows:[{line,data,status,errors}],summary}`; simpan
  menolak 422 bila ada satu baris tidak sah dan tidak menulis apa pun.

## Supervisor

Belum ada endpoint. Grup `/api/v1/supervisor/*` sudah memasang guard
(`RequireAuth` → `RequireEngine("supervisor")`), sehingga user tanpa akses
supervisor ditolak `403 engine_forbidden`. Modul audit dipasang pada fase F5.

## Protokol antar-node (belum tersedia)

Endpoint `/api/v1/sync/*` (pair, push, pull, bootstrap, blob, conflicts, upgrade-check) adalah
protokol sinkron klien ↔ server, bukan endpoint engine core/supervisor: autentikasinya device
token (bukan cookie sesi) dan otorisasinya memeriksa ulang RBAC aktor per tabel. Belum
diimplementasikan (fase P2–P4); rencana kontraknya ada di
[`desain-klien-server.md`](desain-klien-server.md) §5.4–§5.6.

## Statis

| Path | Keterangan |
|---|---|
| `/` dan path non-API | `web/dist/index.html` (SPA fallback) |
| `/assets/*`, `/fonts/*`, `/vendor/*` | hasil build & aset lokal |
| `/storage/*` | berkas publik dari `STORAGE_DIR` (logo cabang, lampiran). Daftar folder tidak disajikan, respons diberi `Content-Security-Policy: default-src 'none'`, dan prefix `private/` **selalu 404** |
| `/api/*` yang tidak cocok | `404 {"error":{"code":"not_found", …}}` (bukan HTML) |
