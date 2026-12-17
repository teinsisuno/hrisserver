# SPESIFIKASI MODUL LEAVE (CUTI & IZIN)

Modul **Leave** merupakan modul terpusat yang mengelola seluruh ketidakhadiran karyawan yang terencana maupun tidak terencana, yang terbagi ke dalam dua kategori utama: **Leave (Cuti & Sakit)** dan **Permit (Izin)**. Keduanya dibedakan melalui atribut `category` pada master data `leave_type`.

---

## 1. Master Data: Jenis Cuti & Izin (`leave_type`)

Tabel berikut mendefinisikan seluruh tipe pengajuan beserta aturan pemotongan saldo (*balance behavior*) dan status pemotongan gaji (*payroll impact*):


| Nama Cuti | Kode | Kategori | Tipe - Saldo | Paid | Keterangan (Standar Indonesia) |
| --- | --- | --- | --- | --- | --- |
| **Cuti Hajatan** | `CHJ` | `leave` | `none - 0` | `paid` | Standar izin penting keluarga/acara hajatan sesuai kebijakan internal/PKB perusahaan (umumnya 1–2 hari per acara; pada aturan ketenagakerjaan baku tercatat untuk menikahkan/mengkhitankan/membaptiskan anak 2 hari). |
| **Cuti Hamil** | `CTH` | `leave` | `none - 0` | `paid` | Istirahat/cuti terkait kehamilan atau kondisi medis kehamilan sebelum persalinan berdasarkan surat keterangan dokter/bidan dan kebijakan perusahaan/UU KIA. |
| **Cuti Ibadah** | `CTI` | `leave` | `none - 0` | `paid` | Cuti menjalankan kewajiban/ibadah agama sesuai regulasi ketenagakerjaan dan kebijakan perusahaan (misalnya ibadah haji/umrah, durasi dan frekuensi diatur kebijakan internal/perjanjian kerja). |
| **Cuti Keguguran** | `CTK` | `leave` | `none - 0` | `paid` | Waktu istirahat/cuti bagi pekerja perempuan yang mengalami keguguran selama **1,5 bulan** (atau sesuai surat keterangan dokter kandungan/bidan) menurut UU No. 4 Tahun 2024 (UU KIA); untuk suami mendampingi istri keguguran standar **2 hari**. |
| **Cuti Keluarga Meninggal** | `CMD` | `leave` | `none - 0` | `paid` | Cuti kedukaan/alasan penting: **2 hari** jika suami/istri, orang tua/mertua, atau anak/menantu meninggal dunia; **1 hari** jika anggota keluarga dalam satu rumah meninggal dunia. |
| **Cuti Melahirkan** | `CTM` | `leave` | `none - 0` | `paid` | Cuti persalinan bagi ibu pekerja paling singkat **3 bulan pertama** (upah penuh) dan dapat diperpanjang paling lama **3 bulan berikutnya** (total hingga 6 bulan) bila ada kondisi khusus sesuai surat dokter berdasarkan UU KIA; untuk suami mendampingi persalinan standar **2 hari** (dapat ditambah hingga 3 hari sesuai kesepakatan/aturan). |
| **Cuti Menikah** | `CTN` | `leave` | `none - 0` | `paid` | Cuti pernikahan pekerja yang bersangkutan selama **3 hari**. |
| **Cuti Tahunan** | `CT` | `leave` | `decrement - 12` | `paid` | Minimal **12 hari kerja** per tahun setelah pekerja memiliki masa kerja 1 tahun; sisa yang tidak terpakai hangus/diatur sesuai periode yang ditentukan HR. |
| **Cuti Sakit** | `SKT` | `leave` | `increment - 0` | `paid` | Ketidakhadiran karena sakit berdasarkan keterangan dokter (lampiran `surat izin.jpg/png` bisa menyusul); upah dibayar sesuai ketentuan bertingkat regulasi ketenagakerjaan bila sakit berkepanjangan. |
| **Izin Masuk Terlambat** | `IMT` | `permit` | `none - 0` | `paid` | Izin datang terlambat pada jam kerja karena alasan yang disetujui atasan/HR sesuai kebijakan kehadiran perusahaan. |
| **Izin Pulang Awal** | `IPA` | `permit` | `none - 0` | `paid` | Izin pulang sebelum jam kerja berakhir dengan persetujuan atasan/HR sesuai kebijakan perusahaan. |
| **Izin Tidak Masuk** | `ITM` | `permit` | `none - 0` | `unpaid` | Izin tidak masuk kerja di luar hak cuti/ketentuan upah penuh sehingga bersifat *unpaid* (berdampak pada pemotongan/perhitungan upah di *payroll*). |

> **Catatan Tipe Saldo (`balance_type`):**
> * **`decrement`**: Kuota awal diberikan (12 hari) dan berkurang setiap kali pengajuan disetujui.
> * **`increment`**: Dimulai dari 0 dan bertambah setiap kali pengajuan disetujui (untuk pencatatan histori/akumulasi).
> * **`none`**: Tidak memiliki kuota tetap maupun pencatatan saldo berjalan.

> **Catatan Cuti hamil dan cuti melahirkan hanya untuk wanita/perempuan saja, (employee->gender === "P"), dan :**

---

## 2. Halaman Generate Cuti (Periode & Kuota Tahunan)

Halaman ini digunakan oleh tim **HR** untuk membuka periode cuti baru dan mendistribusikan kuota cuti tahunan kepada karyawan yang memenuhi syarat.

* **Pengaturan Periode Fleksibel:** HR dapat menentukan `start_date` dan `end_date` periode cuti secara mandiri sesuai kebijakan kalender perusahaan.
* **Cakupan Generate:** Proses *generate* hanya berlaku khusus untuk jenis **Cuti Tahunan (`CT`)**.
* **Validasi Kelayakan:** Sistem otomatis memfilter karyawan yang telah memenuhi masa kerja minimal **1 tahun** dan mengalokasikan kuota sebanyak **12 hari**. Sisa saldo dari periode sebelumnya otomatis di-reset (hangus).

---

## 3. Halaman Pengajuan Cuti & Izin (*Leave Request*)

Halaman ini menjadi pusat operasional karyawan untuk mengajukan dan memantau status persetujuan (*approval*) ketidakhadiran.

* **Pemisahan Tab Tampilan:**
1. **Tab Cuti & Sakit:** Hanya menampilkan data pengajuan dengan `leave_request -> leave_type -> category === 'leave'`. Tombol aksi **"Ajukan Cuti"** di tab ini hanya menampilkan pilihan `leave_type` berkategori `leave`.
2. **Tab Izin:** Hanya menampilkan data pengajuan dengan `leave_request -> leave_type -> category === 'permit'`. Tombol aksi **"Ajukan Izin"** di tab ini hanya menampilkan pilihan `leave_type` berkategori `permit`.


* **Aturan Lampiran Dokumen:**
* Kolom/input unggah lampiran **hanya diaktifkan** untuk pengajuan dengan kode **`SKT` (Cuti Sakit)**.
* Format file yang diterima adalah gambar (`.jpg` / `.png`) dengan standar penamaan file `surat izin.jpg` atau `surat izin.png`.
* Karena sifat sakit yang mendadak, lampiran surat dokter **bersifat fleksibel (boleh menyusul)** — karyawan tetap dapat mengirim pengajuan terlebih dahulu dan melengkapi unggahan file kemudian.



---

## 4. Halaman Pembatalan Cuti (*Leave Cancellation*)

Halaman ini berfungsi untuk membatalkan jadwal cuti/izin yang sudah terlanjur disetujui namun batal digunakan oleh karyawan.

* **Daftar Histori Pembatalan:** Menampilkan seluruh riwayat pengajuan cuti maupun izin yang telah berstatus *Cancelled* beserta alasan pembatalannya.
* **Alur Pengajuan Pembatalan:**
1. Karyawan memilih transaksi cuti yang berstatus **Approved** (sudah disetujui HR).
2. Karyawan mengisi alasan pembatalan dan mengirimkan permohonan batal.
3. Setelah pembatalan disetujui oleh HR, status transaksi berubah menjadi *Cancelled* dan **saldo cuti otomatis dikembalikan** (khusus untuk tipe `decrement` seperti Cuti Tahunan `CT`).



---

## 5. Halaman Saldo Cuti (*Leave Balance*)

Halaman monitoring sisa kuota cuti aktif seluruh karyawan pada periode berjalan.

* **Filter Data:** Hanya menampilkan jenis cuti yang memiliki mekanisme saldo (`balance_type === 'decrement'`), yaitu **Cuti Tahunan (`CT`)**.
* **Tombol Kalibrasi Cuti:**
* Fitur rekonsiliasi data yang dijalankan oleh HR untuk menyelaraskan ulang sisa saldo **Cuti Tahunan (`CT`)** seluruh karyawan.
* Sistem akan menghitung ulang saldo dari kuota awal berdasarkan kronologi/urutan seluruh transaksi yang berstatus *Approved* maupun *Cancelled*, lalu memperbarui nilai sisa saldo pada setiap baris riwayat pengajuan agar konsisten.


* *(Catatan Teknis: Proses **Normalisasi Periode** dihapus sepenuhnya dari halaman dan sistem karena tidak lagi digunakan dalam alur kerja HR).*

---

## 6. Halaman Rekap Cuti (*Leave Report & Summary*)

Halaman pelaporan dan rekapitulasi ketidakhadiran karyawan untuk kebutuhan evaluasi HR dan pemrosesan *Payroll*.

* **Filter & Pencarian:** HR dapat menyaring data berdasarkan rentang tanggal, periode cuti, departemen/divisi, nama karyawan, maupun kategori (`leave` / `permit`).
* **Ringkasan Per Karyawan:** Menampilkan matriks total hari/frekuensi masing-masing kode cuti dan izin per karyawan dalam satu periode, termasuk pemisahan jelas antara total ketidakhadiran **Paid** dan **Unpaid** (`ITM`).
* **Ekspor Data:** Menyediakan tombol ekspor laporan ke format **Excel (`.xlsx`) / CSV** agar mudah diintegrasikan dengan perhitungan potongan gaji bulanan.

---

## 7. Kalender Cuti (*Leave Calendar*)

Halaman visualisasi jadwal ketidakhadiran karyawan dalam tampilan kalender interaktif (bulanan/mingguan).

* **Visualisasi Jadwal:** Menampilkan daftar karyawan yang sedang mengambil **Leave** maupun **Permit** berdasarkan rentang tanggal pengajuan (`start_date` hingga `end_date`).
* **Pembeda Warna & Status:** Membedakan tampilan antara pengajuan yang sudah *Approved* dan yang masih *Pending*, serta membedakan kategori Cuti (`leave`) dan Izin (`permit`) untuk memudahkan manajer dan HR mengecek ketersediaan tim (*manpower planning*) sebelum menyetujui pengajuan baru.

---