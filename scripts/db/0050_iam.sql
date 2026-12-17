-- 0050 — IAM: redesain pengguna, scope work base, katalog izin, matriks role.
--
-- Alasan singkat (lihat docs/arsitektur.md §3 dan docs/catatan-desain-iam.md):
--   1. Tabel `users` adalah salinan skema aplikasi lama (uuid, remember_token,
--      email_verified_at, employee_number). Kolom itu warisan Laravel dan tidak
--      dipakai lagi, jadi dibuang. `password` diganti `password_hash`.
--   2. Tujuh akun hasil impor HARUS tetap bisa masuk dengan email & kata sandi
--      yang sama. Karena itu id dan nilai hash bcrypt tidak disentuh: kolomnya
--      hanya diganti nama. Tidak ada reset kata sandi.
--   3. Work base adalah scope data user (K3), tetapi belum ada tabel penghubung.
--      `user_work_bases` mengisi lubang itu; `users.work_base_scope_all`
--      membedakan "semua work base" (dipakai akun lintas unit) dari "hanya yang
--      ditugaskan" — supaya tidak ada arti ganda untuk daftar kosong.
--   4. `permissions` adalah katalog izin: tanpa katalog, UI matriks tidak bisa
--      menampilkan checkbox yang belum dicentang dan penulisan resource salah
--      ketik tidak terdeteksi.
--   5. `roles.all_permissions` membuat superadmin tidak bergantung pada baris
--      seed. Modul baru tidak akan membuat superadmin kehilangan akses.
--
-- Catatan bit: resource aksi (`mode = 'action'`) selalu disimpan dengan
-- can_view = 1. Normalisasi V=0 → C/U/D=0 berlaku saat memuat izin, jadi tanpa
-- V=1 aksi seperti `employee.import` (bit create) akan mati sendiri.

/* ------------------------------------------------ 1. pengguna ---------- */

ALTER TABLE users
  CHANGE COLUMN password password_hash VARCHAR(255) NOT NULL,
  DROP COLUMN uuid,
  DROP COLUMN email_verified_at,
  DROP COLUMN remember_token,
  DROP COLUMN employee_number,
  ADD COLUMN employee_id BIGINT UNSIGNED NULL AFTER id,
  ADD COLUMN must_change_password TINYINT(1) NOT NULL DEFAULT 0 AFTER is_active,
  ADD COLUMN work_base_scope_all TINYINT(1) NOT NULL DEFAULT 0 AFTER must_change_password,
  MODIFY COLUMN phone VARCHAR(50) NULL,
  MODIFY COLUMN last_login_ip VARCHAR(45) NULL,
  ADD KEY users_employee_id_index (employee_id);

-- Akun yang sudah ada tetap melihat semua work base: perilaku hari ini tidak
-- boleh berubah diam-diam. Akun baru dibuat dengan scope_all = 0.
UPDATE users SET work_base_scope_all = 1;

-- Sambungkan akun ke karyawannya lewat tautan yang sudah dipakai aplikasi lama
-- (employees.user_id), supaya identitas user ↔ karyawan tidak hilang.
-- Dijaga kondisional: pada instalasi baru tanpa database lama, tabel employees
-- belum ada dan migrasi ini tidak boleh gagal karena itu.
SET @ada_employees := (
  SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'employees'
);
SET @tautkan := IF(@ada_employees > 0,
  'UPDATE users u JOIN employees e ON e.user_id = u.id AND e.deleted_at IS NULL
   SET u.employee_id = e.id WHERE u.employee_id IS NULL',
  'DO 0');
PREPARE tautkan FROM @tautkan;
EXECUTE tautkan;
DEALLOCATE PREPARE tautkan;

CREATE TABLE IF NOT EXISTS user_work_bases (
  user_id      BIGINT UNSIGNED NOT NULL,
  work_base_id BIGINT UNSIGNED NOT NULL,
  created_at   TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (user_id, work_base_id),
  KEY user_work_bases_work_base_index (work_base_id),
  CONSTRAINT user_work_bases_user_fk FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
  -- Sengaja tanpa FK ke work_bases: tabel itu masih salinan skema lama dan akan
  -- didesain ulang bersama modul organisasi (F3).
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

/* ------------------------------------------------------------ 2. role -- */

ALTER TABLE roles
  ADD COLUMN all_permissions TINYINT(1) NOT NULL DEFAULT 0 AFTER is_system;

UPDATE roles SET all_permissions = 1 WHERE code = 'superadmin';

/* ------------------------------------------------- 3. katalog izin ----- */

CREATE TABLE IF NOT EXISTS permissions (
  resource       VARCHAR(80)  NOT NULL,
  engine         ENUM('core','supervisor') NOT NULL,
  resource_group VARCHAR(40)  NOT NULL,
  label          VARCHAR(120) NOT NULL,
  mode           ENUM('full','action') NOT NULL DEFAULT 'full',
  action_bit     ENUM('view','create','update','delete') NULL,
  sort_order     INT          NOT NULL DEFAULT 0,
  PRIMARY KEY (resource),
  KEY permissions_group_index (engine, resource_group, sort_order),
  KEY permissions_label_index (label)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO permissions (resource, engine, resource_group, label, mode, action_bit, sort_order) VALUES
  -- Organisasi
  ('branch.profile',        'core', 'Organisasi', 'Profil Cabang',            'full',   NULL,     10),
  ('work_base',             'core', 'Organisasi', 'Work Base',                'full',   NULL,     11),
  ('work_base.point',       'core', 'Organisasi', 'Titik Absen Work Base',    'full',   NULL,     12),
  ('department',            'core', 'Organisasi', 'Bagian',                   'full',   NULL,     13),
  ('position',              'core', 'Organisasi', 'Jabatan',                  'full',   NULL,     14),
  ('salary_grade',          'core', 'Organisasi', 'Golongan Gaji',            'full',   NULL,     15),
  -- Karyawan
  ('employee',              'core', 'Karyawan',   'Karyawan',                 'full',   NULL,     20),
  ('employee.movement',     'core', 'Karyawan',   'Mutasi',                   'full',   NULL,     21),
  ('employee.termination',  'core', 'Karyawan',   'Terminasi',                'full',   NULL,     22),
  ('employee.contract',     'core', 'Karyawan',   'Kontrak',                  'full',   NULL,     23),
  ('employee.document',     'core', 'Karyawan',   'Dokumen',                  'full',   NULL,     24),
  ('employee.family',       'core', 'Karyawan',   'Keluarga',                 'full',   NULL,     25),
  ('employee.salary',       'core', 'Karyawan',   'Gaji Karyawan',            'full',   NULL,     26),
  ('employee.compensation', 'core', 'Karyawan',   'Kompensasi',               'full',   NULL,     27),
  ('employee.grouping',     'core', 'Karyawan',   'Grup Karyawan',            'full',   NULL,     28),
  ('employee.reserve',      'core', 'Karyawan',   'Karyawan Titipan',         'full',   NULL,     29),
  ('employee.import',              'core', 'Karyawan', 'Impor Karyawan',      'action', 'create', 40),
  ('employee.contract.import',     'core', 'Karyawan', 'Impor Kontrak',       'action', 'create', 41),
  ('employee.salary.import',       'core', 'Karyawan', 'Impor Gaji Karyawan', 'action', 'create', 42),
  ('employee.export',              'core', 'Karyawan', 'Ekspor Karyawan',     'action', 'view',   43),
  ('employee.contract.print',      'core', 'Karyawan', 'Cetak Kontrak',       'action', 'view',   44),
  ('employee.termination.approve', 'core', 'Karyawan', 'Setujui Terminasi',   'action', 'update', 45),
  -- Jadwal
  ('schedule.pattern',        'core', 'Jadwal', 'Pola Kerja',           'full',   NULL,     50),
  ('schedule.shift',          'core', 'Jadwal', 'Shift',                'full',   NULL,     51),
  ('schedule.calendar',       'core', 'Jadwal', 'Kalender Kerja',       'full',   NULL,     52),
  ('schedule.roster',         'core', 'Jadwal', 'Jadwal Kerja (Roster)', 'full',  NULL,     53),
  ('schedule.roster.import',   'core', 'Jadwal', 'Impor Roster',        'action', 'create', 60),
  ('schedule.roster.generate', 'core', 'Jadwal', 'Generate Roster',     'action', 'create', 61),
  -- Kehadiran
  ('attendance',                   'core', 'Kehadiran', 'Kehadiran',             'full',   NULL,     70),
  ('attendance.log',               'core', 'Kehadiran', 'Log Absensi',            'full',   NULL,     71),
  ('attendance.overtime',          'core', 'Kehadiran', 'Lembur',                 'full',   NULL,     72),
  ('attendance.consecutive',       'core', 'Kehadiran', 'Hari Kerja Berurutan',   'full',   NULL,     73),
  ('attendance.config',            'core', 'Kehadiran', 'Konfigurasi Kehadiran',  'full',   NULL,     74),
  ('attendance.detect',            'core', 'Kehadiran', 'Deteksi Kehadiran',      'full',   NULL,     75),
  ('attendance.log.import',        'core', 'Kehadiran', 'Impor Log Absensi',      'action', 'create', 80),
  ('attendance.sync',              'core', 'Kehadiran', 'Sinkronisasi Absensi',   'action', 'update', 81),
  ('attendance.overtime.calculate','core', 'Kehadiran', 'Hitung Lembur',          'action', 'update', 82),
  ('attendance.lock',              'core', 'Kehadiran', 'Kunci Kehadiran',        'action', 'update', 83),
  ('attendance.export',            'core', 'Kehadiran', 'Ekspor Kehadiran',       'action', 'view',   84),
  -- Cuti
  ('leave.type',             'core', 'Cuti', 'Jenis Cuti',        'full',   NULL,     90),
  ('leave.policy',           'core', 'Cuti', 'Kebijakan Cuti',    'full',   NULL,     91),
  ('leave.period',           'core', 'Cuti', 'Periode Cuti',      'full',   NULL,     92),
  ('leave.request',          'core', 'Cuti', 'Pengajuan Cuti',    'full',   NULL,     93),
  ('leave.balance',          'core', 'Cuti', 'Saldo Cuti',        'full',   NULL,     94),
  ('leave.document',         'core', 'Cuti', 'Dokumen Cuti',      'full',   NULL,     95),
  ('leave.setting',          'core', 'Cuti', 'Pengaturan Cuti',   'full',   NULL,     96),
  ('leave.request.import',   'core', 'Cuti', 'Impor Pengajuan Cuti', 'action', 'create', 100),
  ('leave.request.approve',  'core', 'Cuti', 'Setujui Cuti',         'action', 'update', 101),
  ('leave.accrual',          'core', 'Cuti', 'Akrual Cuti',          'action', 'create', 102),
  ('leave.export',           'core', 'Cuti', 'Ekspor Cuti',          'action', 'view',   103),
  -- Payroll
  ('payroll.period',          'core', 'Payroll', 'Periode Gaji',           'full',   NULL,     110),
  ('payroll.run',             'core', 'Payroll', 'Proses Penggajian',      'full',   NULL,     111),
  ('payroll.entry',           'core', 'Payroll', 'Rincian Gaji Karyawan',  'full',   NULL,     112),
  ('payroll.thr',             'core', 'Payroll', 'THR',                    'full',   NULL,     113),
  ('payroll.config',          'core', 'Payroll', 'Konfigurasi Payroll',    'full',   NULL,     114),
  ('payroll.run.generate',    'core', 'Payroll', 'Generate Penggajian',    'action', 'create', 120),
  ('payroll.thr.generate',    'core', 'Payroll', 'Generate THR',           'action', 'create', 121),
  ('payroll.run.lock',        'core', 'Payroll', 'Kunci Penggajian',       'action', 'update', 122),
  ('payroll.run.unlock',      'core', 'Payroll', 'Buka Kunci Penggajian',  'action', 'update', 123),
  ('payroll.run.close',       'core', 'Payroll', 'Tutup Periode',          'action', 'update', 124),
  ('payroll.export',          'core', 'Payroll', 'Ekspor Penggajian',      'action', 'view',   125),
  ('payroll.slip',            'core', 'Payroll', 'Cetak Slip Gaji',        'action', 'view',   126),
  -- BPJS
  ('bpjs.membership',   'core', 'BPJS', 'Kepesertaan BPJS',   'full',   NULL,     130),
  ('bpjs.contribution', 'core', 'BPJS', 'Iuran BPJS',         'full',   NULL,     131),
  ('bpjs.config',       'core', 'BPJS', 'Konfigurasi BPJS',   'full',   NULL,     132),
  ('bpjs.export',       'core', 'BPJS', 'Ekspor BPJS',        'action', 'view',   136),
  -- PPh
  ('pph.roster',          'core', 'PPh', 'Daftar PPh 21',      'full',   NULL,     140),
  ('pph.annual',          'core', 'PPh', 'PPh 21 Tahunan',     'full',   NULL,     141),
  ('pph.config',          'core', 'PPh', 'Konfigurasi PPh',    'full',   NULL,     142),
  ('pph.roster.generate', 'core', 'PPh', 'Generate Daftar PPh', 'action', 'create', 145),
  ('pph.export',          'core', 'PPh', 'Ekspor PPh',          'action', 'view',   146),
  -- Non karyawan
  ('nonemployee',        'core', 'Non Karyawan', 'Non Karyawan',      'full',   NULL,     150),
  ('nonemployee.pph',    'core', 'Non Karyawan', 'PPh Non Karyawan',  'full',   NULL,     151),
  ('nonemployee.export', 'core', 'Non Karyawan', 'Ekspor Non Karyawan', 'action', 'view', 155),
  -- Kasbon
  ('kasbon', 'core', 'Kasbon', 'Kasbon', 'full', NULL, 160),
  -- Laporan
  ('report',           'core', 'Laporan', 'Laporan',             'full',   NULL,     170),
  ('report.payroll',   'core', 'Laporan', 'Laporan Payroll',     'full',   NULL,     171),
  ('report.config',    'core', 'Laporan', 'Konfigurasi Laporan', 'full',   NULL,     172),
  ('report.export',    'core', 'Laporan', 'Ekspor Laporan',      'action', 'view',   175),
  -- Platform
  ('user',          'core', 'Platform', 'Pengguna',              'full',   NULL,     180),
  ('role',          'core', 'Platform', 'Role',                   'full',   NULL,     181),
  ('permission',    'core', 'Platform', 'Matriks Izin',           'full',   NULL,     182),
  ('audit.log',     'core', 'Platform', 'Log Audit',              'full',   NULL,     183),
  ('notification',  'core', 'Platform', 'Notifikasi',             'full',   NULL,     184),
  ('filemanager',   'core', 'Platform', 'File Manager',           'full',   NULL,     185),
  ('instance',      'core', 'Platform', 'Identitas Instalasi',    'full',   NULL,     186),
  ('push',          'core', 'Platform', 'Push Notification',      'full',   NULL,     187),
  ('page.setting',  'core', 'Platform', 'Pengaturan Halaman',     'full',   NULL,     188),
  ('dashboard',     'core', 'Platform', 'Dashboard',              'full',   NULL,     189),
  ('statistic',     'core', 'Platform', 'Statistik',              'full',   NULL,     190),
  ('engine.switch', 'core', 'Platform', 'Pindah Ruang Kerja',     'action', 'view',   191),
  -- Supervisor
  ('sup.dashboard',  'supervisor', 'Supervisor', 'Dashboard Audit',       'full', NULL, 200),
  ('sup.dataset',    'supervisor', 'Supervisor', 'Dataset Audit',         'full', NULL, 201),
  ('sup.calculate',  'supervisor', 'Supervisor', 'Hitung Ulang Audit',    'full', NULL, 202),
  ('sup.lock',       'supervisor', 'Supervisor', 'Bekukan Hasil Audit',   'full', NULL, 203),
  ('sup.employee',   'supervisor', 'Supervisor', 'Karyawan (Audit)',      'full', NULL, 204),
  ('sup.attendance', 'supervisor', 'Supervisor', 'Kehadiran (Audit)',     'full', NULL, 205),
  ('sup.payroll',    'supervisor', 'Supervisor', 'Payroll (Audit)',       'full', NULL, 206),
  ('sup.pph',        'supervisor', 'Supervisor', 'PPh (Audit)',           'full', NULL, 207),
  ('sup.reconcile',  'supervisor', 'Supervisor', 'Rekonsiliasi',          'full', NULL, 208),
  ('sup.finding',    'supervisor', 'Supervisor', 'Temuan Audit',          'full', NULL, 209),
  ('sup.report',     'supervisor', 'Supervisor', 'Laporan Audit',         'full', NULL, 210),
  ('sup.setting',    'supervisor', 'Supervisor', 'Aturan & Tarif Audit',  'full', NULL, 211);

/* ------------------------------------------------- 4. matriks role ----- */

-- Dibangun ulang dari katalog supaya tidak ada baris yatim (resource yang tidak
-- ada di katalog) dan tidak ada resource baru yang terlewat.
DELETE rp FROM role_permissions rp
  JOIN roles r ON r.id = rp.role_id
WHERE r.code IN ('superadmin', 'management', 'hrmanager', 'auditor');

-- 4a. Superadmin: semua resource, semua bit yang bermakna.
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, p.resource,
       1,
       p.mode = 'full' OR p.action_bit = 'create',
       p.mode = 'full' OR p.action_bit = 'update',
       p.mode = 'full' OR p.action_bit = 'delete'
FROM roles r
JOIN permissions p ON TRUE
WHERE r.code = 'superadmin';

-- 4b. Management: melihat hampir semua, mengubah terbatas (menyetujui, mengekspor).
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, p.resource, 1, 0, 0, 0
FROM roles r
JOIN permissions p ON p.engine = 'core' AND (
     p.resource IN (
       'branch.profile', 'work_base', 'work_base.point', 'department', 'position', 'salary_grade',
       'employee', 'employee.movement', 'employee.termination', 'employee.contract',
       'employee.document', 'employee.family', 'employee.salary', 'employee.compensation',
       'employee.grouping', 'employee.reserve',
       'schedule.pattern', 'schedule.shift', 'schedule.calendar', 'schedule.roster',
       'attendance', 'attendance.log', 'attendance.overtime', 'attendance.consecutive',
       'attendance.config', 'attendance.detect',
       'leave.type', 'leave.policy', 'leave.period', 'leave.request', 'leave.balance',
       'leave.document', 'leave.setting',
       'payroll.period', 'payroll.run', 'payroll.thr', 'payroll.config',
       'bpjs.membership', 'bpjs.contribution', 'bpjs.config',
       'pph.roster', 'pph.annual', 'pph.config',
       'nonemployee', 'nonemployee.pph', 'kasbon',
       'report', 'report.payroll', 'report.config',
       'dashboard', 'statistic', 'audit.log', 'notification', 'filemanager'
     )
     OR p.resource IN (
       'employee.export', 'attendance.export', 'leave.export', 'payroll.export',
       'bpjs.export', 'pph.export', 'nonemployee.export', 'report.export'
     )
  )
WHERE r.code = 'management';

-- Management: bit yang benar-benar dipakai (approval), selalu V=1.
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, p.resource, 1, 0, 1, 0
FROM roles r
JOIN permissions p ON p.resource IN ('leave.request.approve', 'employee.termination.approve')
WHERE r.code = 'management';

-- 4c. HR Manager: operasional penuh, kecuali pengelolaan pengguna/role dan
--     identitas instalasi. Payroll tidak diberi bit hapus (proses tidak dibatalkan
--     dengan DELETE; pakai unlock/tutup periode).
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, p.resource, 1, 1, 1, 1
FROM roles r
JOIN permissions p ON p.engine = 'core' AND p.resource IN (
     'employee', 'employee.movement', 'employee.termination', 'employee.contract',
     'employee.document', 'employee.family', 'employee.salary', 'employee.compensation',
     'employee.grouping', 'employee.reserve',
     'schedule.pattern', 'schedule.shift', 'schedule.calendar', 'schedule.roster',
     'attendance', 'attendance.log', 'attendance.overtime', 'attendance.consecutive',
     'attendance.config', 'attendance.detect',
     'leave.type', 'leave.policy', 'leave.period', 'leave.request', 'leave.balance',
     'leave.document', 'leave.setting',
     'bpjs.membership', 'bpjs.contribution', 'bpjs.config',
     'pph.roster', 'pph.annual', 'pph.config',
     'nonemployee', 'nonemployee.pph', 'kasbon',
     'report', 'report.payroll', 'report.config',
     'department', 'position', 'salary_grade',
     'filemanager'
   )
WHERE r.code = 'hrmanager';

INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, p.resource, 1, 1, 1, 0
FROM roles r
JOIN permissions p ON p.resource IN (
     'payroll.period', 'payroll.run', 'payroll.entry', 'payroll.thr', 'payroll.config'
   )
WHERE r.code = 'hrmanager';

INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, p.resource, 1, 0, 0, 0
FROM roles r
JOIN permissions p ON p.resource IN (
     'branch.profile', 'work_base', 'work_base.point',
     'dashboard', 'statistic', 'notification', 'audit.log'
   )
WHERE r.code = 'hrmanager';

-- HR Manager: seluruh aksi operasional, mengikuti bit yang ditetapkan katalog.
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, p.resource,
       1,
       p.action_bit = 'create',
       p.action_bit = 'update',
       p.action_bit = 'delete'
FROM roles r
JOIN permissions p ON p.engine = 'core' AND p.mode = 'action'
WHERE r.code = 'hrmanager' AND p.resource <> 'engine.switch';

-- 4d. Auditor: hanya engine supervisor. Membaca hasil audit, mengelola dataset,
--     menghitung ulang, membekukan, dan mencatat temuan.
INSERT INTO role_permissions (role_id, resource, can_view, can_create, can_update, can_delete)
SELECT r.id, p.resource,
       1,
       p.resource IN ('sup.dataset', 'sup.finding', 'sup.setting'),
       p.resource IN ('sup.calculate', 'sup.lock', 'sup.finding', 'sup.setting'),
       0
FROM roles r
JOIN permissions p ON p.engine = 'supervisor'
WHERE r.code = 'auditor';
