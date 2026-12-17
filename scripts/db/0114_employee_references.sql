-- 0114 — Paket konstanta untuk modul karyawan.
--
-- `konstanta` lama hanya memuat status/tipe kontrak dan alasan perubahan.
-- Modul karyawan juga membutuhkan daftar jenis kelamin, agama, status
-- perkawinan, golongan darah, bank, dan status PTKP. Semua ditambahkan sebagai
-- item referensi; kode sengaja dipilih agar cocok dengan data lama.

INSERT INTO reference_groups (code, name, description, is_system, sort_order) VALUES
  ('gender',         'Jenis Kelamin',      'Jenis kelamin karyawan',                 1, 90),
  ('religion',       'Agama',              'Agama yang tercatat pada profil karyawan',1, 100),
  ('marital_status', 'Status Perkawinan',  'Status perkawinan karyawan',             1, 110),
  ('blood_type',     'Golongan Darah',     'Golongan darah karyawan',                1, 120),
  ('bank',           'Bank',               'Bank pembayaran gaji karyawan',          1, 130),
  ('ptkp',           'Status PTKP',        'Status PTKP untuk perhitungan PPh 21',   1, 140)
ON DUPLICATE KEY UPDATE
  name = VALUES(name), description = VALUES(description), is_system = 1, sort_order = VALUES(sort_order);

-- Status `contract_end` sudah dipakai satu riwayat karyawan tetapi belum ada
-- di katalog lama. Tanpa baris ini, form karyawan akan menolak data lama.
INSERT INTO reference_items
  (group_code, code, label, color, sort_order, is_active) VALUES
  ('employment_status', 'contract_end', 'Kontrak Berakhir', 'warning', 25, 1)
ON DUPLICATE KEY UPDATE
  label = VALUES(label), color = VALUES(color), sort_order = VALUES(sort_order);

INSERT IGNORE INTO reference_items
  (group_code, code, label, color, sort_order, is_active) VALUES
  ('gender', 'L', 'Laki-laki', 'info', 10, 1),
  ('gender', 'P', 'Perempuan', 'danger', 20, 1),

  ('religion', 'islam', 'Islam', 'success', 10, 1),
  ('religion', 'kristen', 'Kristen', 'info', 20, 1),
  ('religion', 'katolik', 'Katolik', 'info', 30, 1),
  ('religion', 'hindu', 'Hindu', 'warning', 40, 1),
  ('religion', 'buddha', 'Buddha', 'warning', 50, 1),
  ('religion', 'konghucu', 'Konghucu', 'warning', 60, 1),
  ('religion', 'lainnya', 'Lainnya', 'neutral', 70, 1),

  ('marital_status', 'single', 'Belum Menikah', 'neutral', 10, 1),
  ('marital_status', 'married', 'Menikah', 'success', 20, 1),
  ('marital_status', 'divorced', 'Cerai Hidup', 'warning', 30, 1),
  ('marital_status', 'widowed', 'Cerai Mati', 'neutral', 40, 1),

  ('blood_type', 'A', 'A', 'danger', 10, 1),
  ('blood_type', 'B', 'B', 'info', 20, 1),
  ('blood_type', 'AB', 'AB', 'warning', 30, 1),
  ('blood_type', 'O', 'O', 'success', 40, 1),

  ('bank', 'BCA', 'BCA', 'neutral', 10, 1),
  ('bank', 'BJB', 'BJB', 'neutral', 20, 1),
  ('bank', 'BNI', 'BNI', 'neutral', 30, 1),
  ('bank', 'BRI', 'BRI', 'neutral', 40, 1),
  ('bank', 'CIMB_NIAGA', 'CIMB Niaga', 'neutral', 50, 1),
  ('bank', 'MANDIRI', 'Mandiri', 'neutral', 60, 1),
  ('bank', 'UOB', 'UOB', 'neutral', 70, 1),

  ('ptkp', 'TK0', 'TK/0', 'info', 10, 1),
  ('ptkp', 'K0', 'K/0', 'info', 20, 1),
  ('ptkp', 'K1', 'K/1', 'info', 30, 1),
  ('ptkp', 'K2', 'K/2', 'info', 40, 1),
  ('ptkp', 'K3', 'K/3', 'info', 50, 1);
