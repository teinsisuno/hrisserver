-- 0090 — Identitas perusahaan/cabang dan penandatangan dokumen.
--
-- Sebelumnya satu kolom `name` dipakai untuk dua hal sekaligus. Sekarang
-- dipisah: `company_name` = badan hukum (tercetak di kop), `name` = nama
-- cabang (tercetak di dokumen sebagai unit kerja).
--
-- Penandatangan: PIC/Branch Manager dan HR Manager disimpan sebagai nama.
-- Tanda tangan PIC disimpan sebagai berkas di STORAGE_DIR/branch/ dan hanya
-- path relatifnya yang dicatat di sini.

ALTER TABLE branch
  ADD COLUMN company_name       VARCHAR(255) NULL AFTER code,
  ADD COLUMN pic_name           VARCHAR(255) NULL AFTER website,
  ADD COLUMN hr_manager_name    VARCHAR(255) NULL AFTER pic_name,
  ADD COLUMN pic_signature_path VARCHAR(255) NULL AFTER hr_manager_name;

-- Data lama: nilai di `name` sebenarnya nama perusahaan.
UPDATE branch SET company_name = name WHERE company_name IS NULL;

-- Hanya instalasi KSM yang nama cabangnya sudah diketahui. Bersyarat, supaya
-- nama yang sudah diubah admin sebelum migrasi ini berjalan tidak ditimpa.
UPDATE branch
   SET name = 'KSM MAJALENGKA'
 WHERE code = 'KSM'
   AND name = 'PT KEMILAU SURYA MANDIRI';
