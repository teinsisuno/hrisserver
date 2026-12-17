

### Tahap 1 — Daftar karyawan (GET `/manual-sync/employees`) dan Tahap 2 — Kirim Fetch (POST `/manual-sync/fetch`)
- ini harus dipastikan bahwa hanya untuk karyawan yang masuk di "karyawan periode" dari periode yang di pilih yang akan di proses.

### Tahap 3 — Persiapan data
- ini sudah pas

### Tahap 4 — Per karyawan+tanggal: deteksi
Untuk setiap roster ([manualsync.go:854-943](internal/modules/attendance/manualsync.go#L854-L943)):

1. **`raw_logs`** = semua scan karyawan pada tanggal itu, dicocokkan lewat `employee_code` dan NIP, dedupe, urut waktu. Tanpa filter jendela.
Setelah Tahap satu ini, aku ingin proses deteksi menggunakan template atau file helper per pola.
2. **Pola** = `work_pattern_type` (fallback employee_type pola kerja, default `FIXED`).
3. **Jendela** `detectionWindow(config, employee_type, external_code)`:
   - keluarga shift dari `shift.external_code` via tabel konstanta (`P`, `S`, `ML`, `M`, `L`);
   - aturan `detection_windows[employee_type][keluarga]`; kalau tidak ada → `detection_default` (05:00–23:00);
   - khusus keluarga `M`/`L` tanpa aturan → 06:00–19:00.
4. **`window_logs`**: subset `raw_logs` di dalam jendela. Bila jendela overnight (`end ≤ start`), scan tanggal berikutnya ikut diambil lalu disaring.
5. **Deteksi** (`detectWithinWindow`, [manualsync.go:191](internal/modules/attendance/manualsync.go#L191)), hanya bila roster punya `shift_id`:
   - IN = scan di `window_logs` yang **jarak absolutnya paling dekat** ke `work_hour_start`;
   - OUT = scan **setelah IN** yang paling dekat ke `work_hour_end` (+1 hari untuk overnight);
   - tidak ada shift → IN/OUT nil.
6. `auto_detect` disimpan bila ada `window_logs`.
7. `time_scan_result` = `raw_logs`, `window_logs`, `auto_detect`, `detection_window {start,end,overnight}`; penanda `manual_in`/`manual_out` lama dipertahankan.

### Tahap 5 — Simpan ke `att_manual_detect`
Masih di loop yang sama:

1. **Nilai yang dipakai**:
   - baris baru → hasil deteksi;
   - baris lama + `overwrite` → jam manual yang valid dipertahankan, selain itu hasil deteksi;
   - baris lama tanpa `overwrite` → jam lama yang valid dipertahankan, yang kosong diisi hasil deteksi.
2. **Skip**: baris lama berstatus `lengkap` dan `overwrite` tidak dicentang → dilewati sebelum deteksi.
3. **Status**: `draft` bila IN dan OUT ada; `perhatian` bila salah satu kosong. Baris lama `lengkap` tetap `lengkap` bila jamnya sama, atau bila M/L tanpa scan (penyelesaian status-only).
4. Baris lama → UPDATE; baris baru → INSERT (`uuid`, karyawan, tanggal, roster, pola, shift, jam, TSR, status, `created_by`).
5. Kegagalan DB dihitung `failed`, tidak ditelan.

### Tahap 6 — Respons dan tampilan
1. Respons fetch: `{success, message, stats{inserted, updated, skipped, failed}}`. Modal tetap terbuka bila `success=false`.
2. Frontend menutup modal, reset ke halaman 1, memuat ulang tabel, lalu menampilkan banner hasil.
3. **GET `/manual-sync/data`** ([manualsync.go:100](internal/modules/attendance/manualsync.go#L100) → `returnManualRecords`):
   - filter tanggal, **work base lewat `employee_work_histories`** (bukan membership periode), `employee_id`, pencarian, `group_codes[]` dari tab tampilan;
   - paginasi per **karyawan** (`COUNT(DISTINCT employee_id)`), bukan per baris;
   - menyegarkan jam scan dari `att_raw_logs`, menyusun `logs` dari `window_logs` (fallback `all_logs` untuk baris lama), menandai `check_in_log_id`/`check_out_log_id` dengan mencocokkan jam;
   - `manual_in`/`manual_out` dari TSR, atau diturunkan bila jam ada tetapi log tidak cocok;
   - `excp` = kode cuti atau label hari beruntun.
4. Tabel menampilkan radio IN/OUT dari `logs`, detail "Raw scan (N)" dari `raw_logs`, dan status `draft/perhatian/lengkap`.

## Tiga hal yang perlu Anda putuskan untuk perbaikan deteksi

1. **Deteksi "terdekat" bisa salah peran.** Scan tunggal sore (mis. 17:00 untuk shift 08:00–17:00) akan dianggap IN karena paling dekat ke jam mulai, lalu OUT kosong. Tidak ada batas "scan ini harus berada di jendela check-in".
2. **Fetch dan tampilan memakai scope work base yang berbeda** (membership periode vs riwayat penempatan). Baris bisa ter-fetch tapi tidak tampil, atau sebaliknya.
3. **Log mentah dicocokkan lewat `employee_code`** (NIP hanya berhasil bila nilainya sama dengan `employee_code` pada log), bukan lewat `pin`.

Apakah alur di atas sudah sesuai pemahaman Anda? Kalau ada bagian yang ingin diubah, sebutkan bagiannya — kalau sudah cocok, saya lanjut menyusun pendekatan deteksi (opsi ekstrak murni / engine strategi / satukan dengan Sync Kehadiran) yang tadi.



```json

{"all_logs": [{"scan_time": "07:55:00", "raw_log_id": 21495, "machine_name": "Fingerprint", "scan_datetime": "2026-09-25 07:55:00"}, {"scan_time": "17:29:00", "raw_log_id": 21496, "machine_name": "Fingerprint", "scan_datetime": "2026-09-25 17:29:00"}], "auto_detect": {"method": "FIXED", "check_in_time": "2026-09-25 07:55:00", "check_out_time": "2026-09-25 17:29:00", "check_in_log_id": 21495, "check_out_log_id": 21496}}

```


di tabel att_manual_detect aku mau tambahkan kolom hari_kerja, waktu_kerja, overtime, 
kemudian status dan review_status. di pengaturan halaman  gunakan setengah hari kerja (jika ada hitungan setengah hari kerja, di tambahkan toleransi waktu kerja, toleransi keterlambatan, kemudian template hitungan waktu lembur, dan dropdown kektor waktu lembur ke template hitungan waktu lembur.

Penjelasan :
1. hari_kerja isinya nanti -1, 0, 0.5 dan 1, 
2. waktu_kerja hitungan jumlah waktu kerja
3. overtime jumlah waktu overtime
4. status = status kejadiran yaitu = off, lembur, absent, izin, sakit, cuti (semua tipe cuti kecuali ITM, IMT, IPC, SKT)
5. review_status = status pemeriksaan otomatis yaitu = perhatian, over_hour, under_hour, lengkap.


template hitungan waktu kerja dan overtime (waktu lembur)
1. rule_1
    - hitung keterlambatan, late_minutest = jarak check_in ke (roster.shift.schedule_in dikurangi toleransi keterlambatan di pengaturan), jika nilai positif tulis nilai nol, jika nilai negatif maka tulis nilai dikalikan -1. (atau ada cara yang lebih baik ?)
    - ambil waktu kerja wajib, work_hour = roster.work_patterns.work_day_hours
    - raw_work_hours = jarak roster.shift.schedule_in ke check_out dikurangi late_minutes
    - over_hour = raw_work_hours > 15 jam kerja
    - under_hour = raw_work_hour < work_hour yang di kurangi toleransi waktu kerja di pengaturan. 
    - jika di pengaturan halaman "gunakan setengah hari kerja" di centang, hitungan under_hour 0 = under_hour < (work_hour / 2), under_hour 0.5 = under_hour > (work_hour / 2)
    - overtime = raw_work_hours - work_hour

2. rule_2
    - ambil waktu kerja wajib, work_hour = roster.work_patterns.work_day_hours
    - raw_work_hours = jarak check_in ke check_out
    - over_hour = raw_work_hours > 15 jam kerja
    - under_hour = raw_work_hour < work_hour yang di kurangi toleransi waktu kerja di pengaturan. 
    - jika di pengaturan halaman "gunakan setengah hari kerja" di centang, hitungan under_hour 0 = under_hour < (work_hour / 2), under_hour 0.5 = under_hour > (work_hour / 2)
    - overtime = raw_work_hours - work_hour

3. rule_longshift (satpam majalengka)
    - hitung keterlambatan, late_minutest = jarak check_in ke (roster.shift.schedule_in dikurangi toleransi keterlambatan di pengaturan), jika nilai positif tulis nilai nol, jika nilai negatif maka tulis nilai dikalikan -1. (atau ada cara yang lebih baik ?)
    - ambil waktu kerja wajib, work_hour = roster.work_patterns.work_day_hours
    - raw_work_hours = jarak roster.shift.schedule_in ke check_out dikurangi late_minutes
    - over_hour = raw_work_hours > 15 jam kerja
    - under_hour = raw_work_hour < work_hour yang di kurangi toleransi waktu kerja di pengaturan. 
    - jika di pengaturan halaman "gunakan setengah hari kerja" di centang, hitungan under_hour 0 = under_hour < (work_hour / 2), under_hour 0.5 = under_hour > (work_hour / 2)
    - overtime =    a. hari senin sampai jumat = 3 jam dikurangi late_minutes
                    b. hari sabtu = 5 jam dikurangi late_minutes
                    c. hari minggu dan holiday = 8 jam dikurangi late_minutes.

4. rule_longshift_nolate
    - ambil waktu kerja wajib, work_hour = roster.work_patterns.work_day_hours
    - raw_work_hours = jarak check_in ke check_out
    - over_hour = raw_work_hours > 15 jam kerja
    - under_hour = raw_work_hour < work_hour yang di kurangi toleransi waktu kerja di pengaturan. 
    - jika di pengaturan halaman "gunakan setengah hari kerja" di centang, hitungan under_hour 0 = under_hour < (work_hour / 2), under_hour 0.5 = under_hour > (work_hour / 2)
    - overtime =    a. hari senin sampai jumat = 3 jam dikurangi 
                    b. hari sabtu = 5 jam dikurangi 
                    c. hari minggu dan holiday = 8 jam dikurangi .

5. rule_shift (satpam ungaran)
    - hitung keterlambatan, late_minutest = jarak check_in ke (roster.shift.schedule_in dikurangi toleransi keterlambatan di pengaturan), jika nilai positif tulis nilai nol, jika nilai negatif maka tulis nilai dikalikan -1. (atau ada cara yang lebih baik ?)
    - ambil waktu kerja wajib, work_hour = roster.work_patterns.work_day_hours
    - raw_work_hours = jarak roster.shift.schedule_in ke check_out dikurangi late_minutes
    - over_hour = raw_work_hours > 15 jam kerja
    - under_hour = raw_work_hour < work_hour yang di kurangi toleransi waktu kerja di pengaturan. 
    - jika di pengaturan halaman "gunakan setengah hari kerja" di centang, hitungan under_hour 0 = under_hour < (work_hour / 2), under_hour 0.5 = under_hour > (work_hour / 2)
    - overtime =    a. hari senin sampai jumat = 0 
                    b. hari sabtu = 2 jam dikurangi late_minutes
                    c. hanya holiday = 8 jam dikurangi late_minutes.

6. rule_shift (satpam ungaran)
    - ambil waktu kerja wajib, work_hour = roster.work_patterns.work_day_hours
    - raw_work_hours = jarak check_out ke check_out
    - over_hour = raw_work_hours > 15 jam kerja
    - under_hour = raw_work_hour < work_hour yang di kurangi toleransi waktu kerja di pengaturan. 
    - jika di pengaturan halaman "gunakan setengah hari kerja" di centang, hitungan under_hour 0 = under_hour < (work_hour / 2), under_hour 0.5 = under_hour > (work_hour / 2)
    - overtime =    a. hari senin sampai jumat = 0 
                    b. hari sabtu = 2 jam dikurangi 
                    c. hanya holiday = 8 jam dikurangi




Berikut draf perbaikan untuk ke-6 rule kamu berdasarkan struktur aslinya, dengan pemisahan variabel yang lebih rapi (`shortfall_hours` untuk selisih jam kurang kerja, `half_day_cut` bernilai `0` atau `0.5` untuk status setengah hari, dan `late_minutes` >= 0).

> **Catatan asumsi bisnis:** Karena beberapa bagian di teks awal belum lengkap (seperti `toleransi keterlambatan`, `toleransi waktu kerja`, bagian terpotong pada rumus overtime di poin 4 & 6, serta apakah lembur `longshift`/`satpam` adalah lembur flat per hari atau lembur aktual), bagian bertanda `[...]` di bawah ini perlu disesuaikan dengan kebijakan resmi perusahaan/shift masing-masing.

---

### Dasar Perhitungan Bersama (Semua Rule)

* **`late_minutes` (menit):**
* Untuk rule yang menghitung telat: `max(0, (check_in - (schedule_in + toleransi_telat)) dalam menit)` — jika masuk lebih awal atau masih dalam toleransi, hasilnya `0`; jika lewat batas toleransi, bernilai positif sesuai menit keterlambatannya.
* Untuk rule `*_nolate` / tanpa hitung telat: `0`.


* **`work_hour` (jam):** diambil dari `roster.work_patterns.work_day_hours`.
* **`shortfall_hours` (jam):** `max(0, (work_hour - toleransi_jam_kerja) - raw_work_hours)`.
* **`half_day_cut` (hari: `0` atau `0.5`):** jika opsi *"gunakan setengah hari kerja"* aktif dan `raw_work_hours < (work_hour / 2)`, maka `0.5`; selain itu `0`.
* **`over_hour` (flag / status):** menandai apakah `raw_work_hours > 15` jam (cek ulang apakah `15` jam adalah batas maksimal lembur/shift atau penanda anomali).

---

### Hasil Perbaikan 6 Rule

#### 1. `rule_1`

* **`late_minutes`:** `max(0, (check_in - (schedule_in + toleransi_telat)) dalam menit)`.
* **`work_hour`:** `roster.work_patterns.work_day_hours`.
* **`raw_work_hours`:** `(check_out - check_in) dalam jam` *(diperbaiki dari sebelumnya yang memakai `schedule_in` lalu dikurangi `late_minutes` lagi)*.
* **`over_hour`:** `raw_work_hours > 15` jam.
* **`shortfall_hours`:** `max(0, (work_hour - toleransi_jam_kerja) - raw_work_hours)`.
* **`half_day_cut`:** jika centang aktif & `raw_work_hours < (work_hour / 2)` -> `0.5`, selain itu `0`.
* **`overtime`:** `max(0, raw_work_hours - work_hour)` *(atau `max(0, (check_out - schedule_in) - work_hour)` jika lembur diukur dari jadwal masuk; pastikan konsisten dengan kebijakan perusahaan)*.

#### 2. `rule_2`

* **`late_minutes`:** `0` (tidak menghitung keterlambatan).
* **`work_hour`:** `roster.work_patterns.work_day_hours`.
* **`raw_work_hours`:** `(check_out - check_in) dalam jam`.
* **`over_hour`:** `raw_work_hours > 15` jam.
* **`shortfall_hours`:** `max(0, (work_hour - toleransi_jam_kerja) - raw_work_hours)`.
* **`half_day_cut`:** jika centang aktif & `raw_work_hours < (work_hour / 2)` -> `0.5`, selain itu `0`.
* **`overtime`:** `max(0, raw_work_hours - work_hour)`.

#### 3. `rule_longshift` (Satpam Majalengka)

* **`late_minutes`:** `max(0, (check_in - (schedule_in + toleransi_telat)) dalam menit)`.
* **`work_hour`:** `roster.work_patterns.work_day_hours`.
* **`raw_work_hours`:** `(check_out - check_in) dalam jam`.
* **`over_hour`:** `raw_work_hours > 15` jam.
* **`shortfall_hours`:** `max(0, (work_hour - toleransi_jam_kerja) - raw_work_hours)`.
* **`half_day_cut`:** jika centang aktif & `raw_work_hours < (work_hour / 2)` -> `0.5`, selain itu `0`.
* **`overtime`:** *(konversi `late_minutes` ke jam dengan membagi `60` agar satuannya sama)*
* Senin–Jumat: `max(0, 3 - (late_minutes / 60))` jam.
* Sabtu: `max(0, 5 - (late_minutes / 60))` jam.
* Minggu & Holiday: `max(0, 8 - (late_minutes / 60))` jam.



#### 4. `rule_longshift_nolate`

* **`late_minutes`:** `0`.
* **`work_hour`:** `roster.work_patterns.work_day_hours`.
* **`raw_work_hours`:** `(check_out - check_in) dalam jam`.
* **`over_hour`:** `raw_work_hours > 15` jam.
* **`shortfall_hours`:** `max(0, (work_hour - toleransi_jam_kerja) - raw_work_hours)`.
* **`half_day_cut`:** jika centang aktif & `raw_work_hours < (work_hour / 2)` -> `0.5`, selain itu `0`.
* **`overtime`:** *(sebelumnya terpotong; sesuaikan dengan skema flat longshift tanpa potongan telat)*
* Senin–Jumat: `3` jam.
* Sabtu: `5` jam.
* Minggu & Holiday: `8` jam.



#### 5. `rule_shift` (Satpam Ungaran - Dengan Hitung Telat)

* **`late_minutes`:** `max(0, (check_in - (schedule_in + toleransi_telat)) dalam menit)`.
* **`work_hour`:** `roster.work_patterns.work_day_hours`.
* **`raw_work_hours`:** `(check_out - check_in) dalam jam`.
* **`over_hour`:** `raw_work_hours > 15` jam.
* **`shortfall_hours`:** `max(0, (work_hour - toleransi_jam_kerja) - raw_work_hours)`.
* **`half_day_cut`:** jika centang aktif & `raw_work_hours < (work_hour / 2)` -> `0.5`, selain itu `0`.
* **`overtime`:**
* Senin–Jumat: `0` jam.
* Sabtu: `max(0, 2 - (late_minutes / 60))` jam.
* Hanya Holiday *(cek ulang apakah Minggu juga masuk atau hanya tanggal merah/holiday)*: `max(0, 8 - (late_minutes / 60))` jam.



#### 6. `rule_shift` (Satpam Ungaran - Tanpa Hitung Telat / `nolate`)

* **`late_minutes`:** `0`.
* **`work_hour`:** `roster.work_patterns.work_day_hours`.
* **`raw_work_hours`:** `(check_out - check_in) dalam jam` *(diperbaiki dari typo `check_out` ke `check_out`)*.
* **`over_hour`:** `raw_work_hours > 15` jam.
* **`shortfall_hours`:** `max(0, (work_hour - toleransi_jam_kerja) - raw_work_hours)`.
* **`half_day_cut`:** jika centang aktif & `raw_work_hours < (work_hour / 2)` -> `0.5`, selain itu `0`.
* **`overtime`:** *(sebelumnya terpotong; disarankan beri nama pembeda seperti `rule_shift_nolate`)*
* Senin–Jumat: `0` jam.
* Sabtu: `2` jam.
* Hanya Holiday: `8` jam.