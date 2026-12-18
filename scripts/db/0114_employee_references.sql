-- 0114 — Paket konstanta untuk modul karyawan.
INSERT INTO reference_groups (code, name, description, is_system, sort_order) VALUES
  ('gender',         'Jenis Kelamin',      'Jenis kelamin karyawan',                   TRUE, 90),
  ('religion',       'Agama',              'Agama yang tercatat pada profil karyawan', TRUE, 100),
  ('marital_status', 'Status Perkawinan',  'Status perkawinan karyawan',               TRUE, 110),
  ('blood_type',     'Golongan Darah',     'Golongan darah karyawan',                  TRUE, 120),
  ('bank',           'Bank',               'Bank pembayaran gaji karyawan',            TRUE, 130),
  ('ptkp',           'Status PTKP',        'Status PTKP untuk perhitungan PPh 21',     TRUE, 140)
ON CONFLICT (code) DO UPDATE SET
  name = EXCLUDED.name, description = EXCLUDED.description, is_system = TRUE, sort_order = EXCLUDED.sort_order;

INSERT INTO reference_items
  (group_code, code, label, color, sort_order, is_active) VALUES
  ('employment_status', 'contract_end', 'Kontrak Berakhir', 'warning', 25, TRUE)
ON CONFLICT (group_code, code) DO UPDATE SET
  label = EXCLUDED.label, color = EXCLUDED.color, sort_order = EXCLUDED.sort_order;

INSERT INTO reference_items
  (group_code, code, label, color, sort_order, is_active) VALUES
  ('gender', 'L', 'Laki-laki', 'info', 10, TRUE),
  ('gender', 'P', 'Perempuan', 'danger', 20, TRUE),
  ('religion', 'islam', 'Islam', 'success', 10, TRUE),
  ('religion', 'kristen', 'Kristen', 'info', 20, TRUE),
  ('religion', 'katolik', 'Katolik', 'info', 30, TRUE),
  ('religion', 'hindu', 'Hindu', 'warning', 40, TRUE),
  ('religion', 'buddha', 'Buddha', 'warning', 50, TRUE),
  ('religion', 'konghucu', 'Konghucu', 'warning', 60, TRUE),
  ('religion', 'lainnya', 'Lainnya', 'neutral', 70, TRUE),
  ('marital_status', 'single', 'Belum Menikah', 'neutral', 10, TRUE),
  ('marital_status', 'married', 'Menikah', 'success', 20, TRUE),
  ('marital_status', 'divorced', 'Cerai Hidup', 'warning', 30, TRUE),
  ('marital_status', 'widowed', 'Cerai Mati', 'neutral', 40, TRUE),
  ('blood_type', 'A', 'A', 'danger', 10, TRUE),
  ('blood_type', 'B', 'B', 'info', 20, TRUE),
  ('blood_type', 'AB', 'AB', 'warning', 30, TRUE),
  ('blood_type', 'O', 'O', 'success', 40, TRUE),
  ('bank', 'BCA', 'BCA', 'neutral', 10, TRUE),
  ('bank', 'BJB', 'BJB', 'neutral', 20, TRUE),
  ('bank', 'BNI', 'BNI', 'neutral', 30, TRUE),
  ('bank', 'BRI', 'BRI', 'neutral', 40, TRUE),
  ('bank', 'CIMB_NIAGA', 'CIMB Niaga', 'neutral', 50, TRUE),
  ('bank', 'MANDIRI', 'Mandiri', 'neutral', 60, TRUE),
  ('bank', 'UOB', 'UOB', 'neutral', 70, TRUE),
  ('ptkp', 'TK0', 'TK/0', 'info', 10, TRUE),
  ('ptkp', 'K0', 'K/0', 'info', 20, TRUE),
  ('ptkp', 'K1', 'K/1', 'info', 30, TRUE),
  ('ptkp', 'K2', 'K/2', 'info', 40, TRUE),
  ('ptkp', 'K3', 'K/3', 'info', 50, TRUE)
ON CONFLICT (group_code, code) DO NOTHING;
