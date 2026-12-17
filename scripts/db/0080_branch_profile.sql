-- 0080 — Profil cabang: identitas legal & kontak untuk dokumen resmi.
--
-- Tabel `branch` tetap satu baris (satu instalasi = satu cabang). Kolom yang
-- ditambahkan di sini dipakai slip gaji, kontrak, dan surat: nama, NPWP,
-- alamat, telepon, email, situs, serta logo.
--
-- `code` sengaja tidak boleh diubah dari layar: ia terikat `BRANCH_ID` di
-- .env dan dipakai server sebagai pengaman saat start.

ALTER TABLE branch
  ADD COLUMN npwp       VARCHAR(30)     NULL AFTER phone,
  ADD COLUMN email      VARCHAR(255)    NULL AFTER npwp,
  ADD COLUMN website    VARCHAR(255)    NULL AFTER email,
  ADD COLUMN updated_by BIGINT UNSIGNED NULL AFTER logo_path,
  ADD CONSTRAINT branch_updated_by_fk FOREIGN KEY (updated_by) REFERENCES users (id) ON DELETE SET NULL;
