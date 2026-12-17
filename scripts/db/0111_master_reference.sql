-- 0111 — Modul Data Master: katalog referensi.
--
-- `konstanta` lama adalah tabel kunci-nilai dengan `grup` berupa string bebas.
-- Tabel baru memisahkan grup dan item, memberi kode unik per grup, dan
-- menyimpan label/warna/urutan yang bisa diubah tanpa mengubah kode.
--
-- Data lama disalin apa adanya. Bila `konstanta` tidak ada (instalasi baru),
-- baseline 8 grup/52 item di bawah ini yang menjadi isi awal — kode-kode itu
-- dipakai modul karyawan, kontrak, dan payroll.

/* ------------------------------------------------- 1. arsip tabel lama -- */

SET @ada_konstanta := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'konstanta');
SET @ada_legacy_konstanta := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'legacy_konstanta');
SET @sql := IF(@ada_konstanta > 0 AND @ada_legacy_konstanta = 0,
  'RENAME TABLE `konstanta` TO `legacy_konstanta`', 'DO 0');
PREPARE arsip_konstanta FROM @sql;
EXECUTE arsip_konstanta;
DEALLOCATE PREPARE arsip_konstanta;

/* ------------------------------------------------------ 2. tabel baru -- */

CREATE TABLE IF NOT EXISTS reference_groups (
  code        VARCHAR(50)  NOT NULL,
  name        VARCHAR(100) NOT NULL,
  description TEXT         NULL,
  is_system   TINYINT(1)   NOT NULL DEFAULT 0,
  sort_order  INT          NOT NULL DEFAULT 0,
  created_at  TIMESTAMP    NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  TIMESTAMP    NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS reference_items (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  group_code  VARCHAR(50)     NOT NULL,
  code        VARCHAR(50)     NOT NULL,
  label       VARCHAR(150)    NOT NULL,
  description TEXT            NULL,
  color       VARCHAR(20)     NOT NULL DEFAULT 'neutral',
  sort_order  INT             NOT NULL DEFAULT 0,
  is_active   TINYINT(1)      NOT NULL DEFAULT 1,
  created_by  BIGINT UNSIGNED NULL,
  updated_by  BIGINT UNSIGNED NULL,
  created_at  TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at  TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY reference_items_group_code_unique (group_code, code),
  KEY reference_items_active_sort_index (group_code, is_active, sort_order),
  CONSTRAINT reference_items_group_fk FOREIGN KEY (group_code) REFERENCES reference_groups (code)
    ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

/* --------------------------------------------------------- 3. grup awal -- */

INSERT INTO reference_groups (code, name, description, is_system, sort_order) VALUES
  ('change_reason',       'Alasan Perubahan',       'Alasan mutasi/penempatan karyawan', 1, 10),
  ('contract_status',     'Status Kontrak',         'Status siklus kontrak kerja',       1, 20),
  ('contract_type',       'Tipe Kontrak',           'Jenis perjanjian kerja',            1, 30),
  ('employment_status',   'Status Kepegawaian',     'Status hubungan kerja',             1, 40),
  ('payroll_cycle',       'Siklus Payroll',         'Frekuensi penggajian',              1, 50),
  ('salary_change_type',  'Jenis Perubahan Gaji',   'Alasan perubahan nominal gaji',     1, 60),
  ('shift_external_code', 'Kode Shift Eksternal',   'Pemetaan kode shift mesin absensi', 1, 70),
  ('termination_type',    'Jenis Terminasi',        'Alasan berakhirnya hubungan kerja', 1, 80)
ON DUPLICATE KEY UPDATE
  name = VALUES(name), description = VALUES(description), is_system = 1, sort_order = VALUES(sort_order);

-- Grup tambahan yang mungkin ada di data lama (bukan bagian baseline).
SET @ada_legacy_konstanta := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'legacy_konstanta');
SET @sql := IF(@ada_legacy_konstanta > 0,
  'INSERT IGNORE INTO reference_groups (code, name, is_system, sort_order)
     SELECT DISTINCT grup, grup, 0, 0 FROM legacy_konstanta', 'DO 0');
PREPARE grup_lama FROM @sql;
EXECUTE grup_lama;
DEALLOCATE PREPARE grup_lama;

/* ------------------------------------------- 4. salin item dari data lama -- */

SET @sql := IF(@ada_legacy_konstanta > 0,
  'INSERT IGNORE INTO reference_items
     (group_code, code, label, description, color, sort_order, is_active,
      created_by, updated_by, created_at, updated_at, deleted_at)
   SELECT k.grup, k.kode, k.label, NULL,
          CASE WHEN k.warna IN (''primary'',''success'',''warning'',''danger'',''info'',''neutral'')
               THEN k.warna ELSE ''neutral'' END,
          k.urutan, k.is_active, k.created_by, k.updated_by,
          k.created_at, k.updated_at, NULL
   FROM legacy_konstanta k', 'DO 0');
PREPARE item_lama FROM @sql;
EXECUTE item_lama;
DEALLOCATE PREPARE item_lama;

/* --------------------------------- 5. baseline untuk instalasi baru -- */

INSERT IGNORE INTO reference_items
  (group_code, code, label, color, sort_order, is_active) VALUES
  ('change_reason','initial','Penempatan Awal','primary',10,1),
  ('change_reason','transfer','Mutasi','info',20,1),
  ('change_reason','appointment','Pengangkatan','success',25,1),
  ('change_reason','promotion','Promosi','success',30,1),
  ('change_reason','demotion','Demosi','warning',40,1),
  ('change_reason','rotation','Rotasi','info',50,1),
  ('change_reason','restructuring','Restrukturisasi','warning',60,1),
  ('change_reason','suspended','Skorsing','warning',70,1),
  ('change_reason','unpaid_leave','Cuti Tanpa Gaji','info',80,1),
  ('change_reason','idle','Idle','neutral',90,1),
  ('change_reason','rehire','Rekrut Ulang','primary',100,1),
  ('change_reason','no_status','Tanpa Status','neutral',110,1),
  ('contract_status','draft','Draft','neutral',10,1),
  ('contract_status','active','Aktif','success',20,1),
  ('contract_status','expiring_soon','Segera Berakhir','warning',30,1),
  ('contract_status','expired','Berakhir','danger',40,1),
  ('contract_status','terminated','Dihentikan','neutral',50,1),
  ('contract_type','pkwt','PKWT','warning',10,1),
  ('contract_type','pkwtt','PKWTT','success',20,1),
  ('contract_type','harian_lepas','Harian Lepas','info',30,1),
  ('contract_type','freelance','Freelance','neutral',40,1),
  ('contract_type','alih_daya','Alih Daya','neutral',50,1),
  ('employment_status','permanent','Tetap','success',10,1),
  ('employment_status','contract','Kontrak','warning',20,1),
  ('employment_status','utusan','Utusan','info',30,1),
  ('employment_status','magang','Magang','neutral',40,1),
  ('payroll_cycle','monthly','Bulanan','primary',10,1),
  ('payroll_cycle','weekly','Mingguan','info',20,1),
  ('payroll_cycle','daily','Harian','warning',30,1),
  ('salary_change_type','initial','Gaji Awal','primary',10,1),
  ('salary_change_type','adjustment','Penyesuaian','info',20,1),
  ('salary_change_type','increase','Kenaikan Gaji','success',30,1),
  ('salary_change_type','decrease','Penurunan Gaji','warning',40,1),
  ('shift_external_code','P','Pagi','primary',10,1),
  ('shift_external_code','P1','Pagi 1','primary',20,1),
  ('shift_external_code','P2','Pagi 2','primary',30,1),
  ('shift_external_code','S','Siang/Sore','warning',40,1),
  ('shift_external_code','S2','Siang/Sore (S2)','warning',50,1),
  ('shift_external_code','S4','Siang/Sore (S4)','warning',60,1),
  ('shift_external_code','ML','Malam','success',70,1),
  ('shift_external_code','ML1','Malam 1','success',80,1),
  ('shift_external_code','ML2','Malam 2','success',90,1),
  ('shift_external_code','ML3','Malam 3','success',100,1),
  ('shift_external_code','ML4','Malam 4','success',110,1),
  ('shift_external_code','M','Minggu','neutral',120,1),
  ('shift_external_code','L','Libur/Off','danger',130,1),
  ('termination_type','resign','Resign','neutral',10,1),
  ('termination_type','retirement','Pensiun','info',20,1),
  ('termination_type','fired','PHK','danger',30,1),
  ('termination_type','contract_end','Habis Kontrak','warning',40,1),
  ('termination_type','death','Meninggal','neutral',50,1),
  ('termination_type','other','Lainnya','neutral',60,1);
