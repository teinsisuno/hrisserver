-- 0110 — Modul Data Master: organisasi.
--
-- Tabel organisasi hasil impor 0010 masih berupa salinan skema lama: tanpa
-- foreign key, tanpa hierarki yang bisa dipakai, dan `departments.path` berisi
-- "/" untuk semua baris. Migrasi ini:
--   1. mengarsipkan tabel lama sebagai `legacy_*` (ID dipertahankan),
--   2. membuat tabel baru yang eksplisit,
--   3. menyalin data lama dengan ID yang sama,
--   4. menghitung ulang level/path bagian,
--   5. menambah foreign key yang selama ini ditunda.
--
-- File ini aman dijalankan pada instalasi baru tanpa database lama: rename dan
-- penyalinan bersifat kondisional, dan work base bootstrap dibuat bila kosong.

/* ------------------------------------------------- 1. arsip tabel lama -- */

SET @ada_wb := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'work_bases');
SET @ada_legacy_wb := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'legacy_work_bases');
SET @sql := IF(@ada_wb > 0 AND @ada_legacy_wb = 0,
  'RENAME TABLE `work_bases` TO `legacy_work_bases`', 'DO 0');
PREPARE arsip_wb FROM @sql;
EXECUTE arsip_wb;
DEALLOCATE PREPARE arsip_wb;

SET @ada_dept := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'departments');
SET @ada_legacy_dept := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'legacy_departments');
SET @sql := IF(@ada_dept > 0 AND @ada_legacy_dept = 0,
  'RENAME TABLE `departments` TO `legacy_departments`', 'DO 0');
PREPARE arsip_dept FROM @sql;
EXECUTE arsip_dept;
DEALLOCATE PREPARE arsip_dept;

SET @ada_pos := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'positions');
SET @ada_legacy_pos := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'legacy_positions');
SET @sql := IF(@ada_pos > 0 AND @ada_legacy_pos = 0,
  'RENAME TABLE `positions` TO `legacy_positions`', 'DO 0');
PREPARE arsip_pos FROM @sql;
EXECUTE arsip_pos;
DEALLOCATE PREPARE arsip_pos;

/* ------------------------------------------------------ 2. tabel baru -- */

CREATE TABLE IF NOT EXISTS salary_grades (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid        CHAR(36)        NOT NULL,
  code        VARCHAR(50)     NOT NULL,
  name        VARCHAR(200)    NOT NULL,
  min_salary  DECIMAL(15,2)   NOT NULL DEFAULT 0,
  max_salary  DECIMAL(15,2)   NOT NULL DEFAULT 0,
  description TEXT            NULL,
  is_active   TINYINT(1)      NOT NULL DEFAULT 1,
  sort_order  INT             NOT NULL DEFAULT 0,
  created_by  BIGINT UNSIGNED NULL,
  updated_by  BIGINT UNSIGNED NULL,
  created_at  TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at  TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY salary_grades_uuid_unique (uuid),
  UNIQUE KEY salary_grades_code_unique (code),
  KEY salary_grades_active_sort_index (is_active, sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS work_bases (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid        CHAR(36)        NOT NULL,
  branch_id   BIGINT UNSIGNED NOT NULL,
  code        VARCHAR(20)     NOT NULL,
  name        VARCHAR(255)    NOT NULL,
  type        ENUM('plant','office','warehouse','client','other') NOT NULL DEFAULT 'plant',
  address     TEXT            NULL,
  timezone    VARCHAR(50)     NOT NULL,
  is_primary  TINYINT(1)      NOT NULL DEFAULT 0,
  is_active   TINYINT(1)      NOT NULL DEFAULT 1,
  sort_order  INT             NOT NULL DEFAULT 0,
  created_by  BIGINT UNSIGNED NULL,
  updated_by  BIGINT UNSIGNED NULL,
  created_at  TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at  TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY work_bases_uuid_unique (uuid),
  UNIQUE KEY work_bases_branch_code_unique (branch_id, code),
  KEY work_bases_active_sort_index (is_active, sort_order),
  CONSTRAINT work_bases_branch_fk FOREIGN KEY (branch_id) REFERENCES branch (id)
    ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS work_base_points (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid          CHAR(36)        NOT NULL,
  work_base_id  BIGINT UNSIGNED NOT NULL,
  name          VARCHAR(255)    NOT NULL,
  latitude      DECIMAL(10,7)   NULL,
  longitude     DECIMAL(10,7)   NULL,
  radius_meters INT UNSIGNED    NULL DEFAULT 100,
  is_primary    TINYINT(1)      NOT NULL DEFAULT 0,
  is_active     TINYINT(1)      NOT NULL DEFAULT 1,
  created_by    BIGINT UNSIGNED NULL,
  updated_by    BIGINT UNSIGNED NULL,
  created_at    TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at    TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at    TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY work_base_points_uuid_unique (uuid),
  UNIQUE KEY work_base_points_name_unique (work_base_id, name),
  KEY work_base_points_active_index (work_base_id, is_active, is_primary),
  CONSTRAINT work_base_points_work_base_fk FOREIGN KEY (work_base_id) REFERENCES work_bases (id)
    ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS departments (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid                CHAR(36)        NOT NULL,
  parent_id           BIGINT UNSIGNED NULL,
  code                VARCHAR(50)     NOT NULL,
  name                VARCHAR(200)    NOT NULL,
  description         TEXT            NULL,
  manager_employee_id BIGINT UNSIGNED NULL,
  cost_center         VARCHAR(50)     NULL,
  level               INT             NOT NULL DEFAULT 1,
  path                VARCHAR(500)    NOT NULL DEFAULT '/',
  sort_order          INT             NOT NULL DEFAULT 0,
  is_active           TINYINT(1)      NOT NULL DEFAULT 1,
  created_by          BIGINT UNSIGNED NULL,
  updated_by          BIGINT UNSIGNED NULL,
  created_at          TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at          TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at          TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY departments_uuid_unique (uuid),
  UNIQUE KEY departments_code_unique (code),
  KEY departments_parent_index (parent_id),
  KEY departments_path_index (path),
  KEY departments_active_sort_index (is_active, sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS positions (
  id                       BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid                     CHAR(36)        NOT NULL,
  department_id            BIGINT UNSIGNED NOT NULL,
  code                     VARCHAR(50)     NOT NULL,
  name                     VARCHAR(200)    NOT NULL,
  description              TEXT            NULL,
  job_grade                VARCHAR(20)     NULL,
  salary_grade_id          BIGINT UNSIGNED NULL,
  reports_to_position_id   BIGINT UNSIGNED NULL,
  is_managerial            TINYINT(1)      NOT NULL DEFAULT 0,
  max_incumbents           INT             NOT NULL DEFAULT 1,
  requirements             TEXT            NULL,
  sort_order               INT             NOT NULL DEFAULT 0,
  is_active                TINYINT(1)      NOT NULL DEFAULT 1,
  created_by               BIGINT UNSIGNED NULL,
  updated_by               BIGINT UNSIGNED NULL,
  created_at               TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at               TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at               TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY positions_uuid_unique (uuid),
  UNIQUE KEY positions_code_unique (code),
  KEY positions_department_active_index (department_id, is_active),
  KEY positions_salary_grade_index (salary_grade_id),
  KEY positions_reports_to_index (reports_to_position_id),
  CONSTRAINT positions_department_fk FOREIGN KEY (department_id) REFERENCES departments (id)
    ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT positions_salary_grade_fk FOREIGN KEY (salary_grade_id) REFERENCES salary_grades (id)
    ON DELETE SET NULL ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

/* ---------------------------------------------------- 3. salin data lama -- */

-- Work base: branch_id lama NULL; isi dari baris tunggal branch.
-- Penyalinan dibungkus IF karena instalasi baru tidak punya legacy_work_bases.
SET @sql := IF(@ada_wb > 0 OR @ada_legacy_wb > 0,
  'INSERT IGNORE INTO work_bases
     (id, uuid, branch_id, code, name, type, address, timezone, is_primary,
      is_active, sort_order, created_by, updated_by, created_at, updated_at, deleted_at)
   SELECT w.id,
          COALESCE(NULLIF(w.uuid, ""), UUID()),
          (SELECT b.id FROM branch b ORDER BY b.id LIMIT 1),
          w.code, w.name,
          CASE WHEN w.type IN ("plant","office","warehouse","client","other")
               THEN w.type ELSE "other" END,
          w.address,
          COALESCE(NULLIF(w.timezone, ""),
                   (SELECT b.timezone FROM branch b ORDER BY b.id LIMIT 1),
                   "Asia/Jakarta"),
          w.is_primary, w.is_active, w.sort_order,
          w.created_by, w.updated_by, w.created_at, w.updated_at, w.deleted_at
   FROM legacy_work_bases w', 'DO 0');
PREPARE salin_wb FROM @sql;
EXECUTE salin_wb;
DEALLOCATE PREPARE salin_wb;

-- Bagian: manajer lama (users) tidak dibawa; kolom baru menunggu modul karyawan.
SET @sql := IF(@ada_dept > 0 OR @ada_legacy_dept > 0,
  'INSERT IGNORE INTO departments
     (id, uuid, parent_id, code, name, description, manager_employee_id, cost_center,
      level, path, sort_order, is_active, created_by, updated_by, created_at, updated_at, deleted_at)
   SELECT d.id,
          COALESCE(NULLIF(d.uuid, ""), UUID()),
          d.parent_id, d.code, d.name, d.description, NULL, d.cost_center,
          1, CONCAT("/", d.id, "/"), 0, d.is_active,
          d.created_by, d.updated_by, d.created_at, d.updated_at, d.deleted_at
   FROM legacy_departments d
   ORDER BY d.parent_id IS NULL DESC, d.id', 'DO 0');
PREPARE salin_dept FROM @sql;
EXECUTE salin_dept;
DEALLOCATE PREPARE salin_dept;

-- Jabatan: salary_grade_id lama dibiarkan NULL karena tabel golongan baru kosong.
-- reports_to_position_id disalin; baris yatim dibersihkan sebelum FK dipasang.
SET @sql := IF(@ada_pos > 0 OR @ada_legacy_pos > 0,
  'INSERT IGNORE INTO positions
     (id, uuid, department_id, code, name, description, job_grade, salary_grade_id,
      reports_to_position_id, is_managerial, max_incumbents, requirements, sort_order,
      is_active, created_by, updated_by, created_at, updated_at, deleted_at)
   SELECT p.id,
          COALESCE(NULLIF(p.uuid, ""), UUID()),
          p.department_id, p.code, p.name, p.description, p.job_grade, NULL,
          p.reports_to_position_id, p.is_managerial, p.max_incumbents, p.requirements, 0,
          p.is_active, p.created_by, p.updated_by, p.created_at, p.updated_at, p.deleted_at
   FROM legacy_positions p', 'DO 0');
PREPARE salin_pos FROM @sql;
EXECUTE salin_pos;
DEALLOCATE PREPARE salin_pos;

/* --------------------------------------------- 4. rapikan relasi & path -- */

-- Induk/atasan yatim tidak boleh menghalangi pemasangan FK.
UPDATE departments d
LEFT JOIN departments p ON p.id = d.parent_id
SET d.parent_id = NULL
WHERE d.parent_id IS NOT NULL AND p.id IS NULL;

UPDATE positions p
LEFT JOIN positions r ON r.id = p.reports_to_position_id
SET p.reports_to_position_id = NULL
WHERE p.reports_to_position_id IS NOT NULL AND r.id IS NULL;

-- Pengguna yang menunjuk work base yang tidak ada tidak boleh menghalangi FK.
DELETE uwb FROM user_work_bases uwb
LEFT JOIN work_bases w ON w.id = uwb.work_base_id
WHERE w.id IS NULL;

-- Work base tanpa cabang (instalasi lama) diarahkan ke baris branch tunggal.
UPDATE work_bases w
LEFT JOIN branch b ON b.id = w.branch_id
SET w.branch_id = (SELECT b2.id FROM branch b2 ORDER BY b2.id LIMIT 1)
WHERE b.id IS NULL;

-- Path/level baru: "/" -> "/id/" untuk akar, lalu turun per level (maks. 5).
UPDATE departments SET level = 1, path = CONCAT('/', id, '/') WHERE parent_id IS NULL;

UPDATE departments d
JOIN departments p ON p.id = d.parent_id
SET d.level = p.level + 1, d.path = CONCAT(p.path, d.id, '/')
WHERE d.parent_id IS NOT NULL AND p.level = 1;

UPDATE departments d
JOIN departments p ON p.id = d.parent_id
SET d.level = p.level + 1, d.path = CONCAT(p.path, d.id, '/')
WHERE d.parent_id IS NOT NULL AND p.level = 2;

UPDATE departments d
JOIN departments p ON p.id = d.parent_id
SET d.level = p.level + 1, d.path = CONCAT(p.path, d.id, '/')
WHERE d.parent_id IS NOT NULL AND p.level = 3;

UPDATE departments d
JOIN departments p ON p.id = d.parent_id
SET d.level = p.level + 1, d.path = CONCAT(p.path, d.id, '/')
WHERE d.parent_id IS NOT NULL AND p.level = 4;

-- Instalasi baru: pastikan selalu ada satu work base agar selector dan scope
-- user tidak kosong.
INSERT INTO work_bases (uuid, branch_id, code, name, type, timezone, is_primary, is_active, sort_order)
SELECT UUID(), b.id, 'BASE-01', 'Utama', 'plant',
       COALESCE(NULLIF(b.timezone, ''), 'Asia/Jakarta'), 1, 1, 0
FROM branch b
WHERE NOT EXISTS (SELECT 1 FROM work_bases)
ORDER BY b.id
LIMIT 1;

-- Bila belum ada primary sama sekali, angkat work base aktif pertama.
UPDATE work_bases
SET is_primary = 1
WHERE id = (
    SELECT id FROM (
      SELECT id FROM work_bases
      WHERE is_active = 1 AND deleted_at IS NULL
      ORDER BY sort_order, id LIMIT 1
    ) calon
  )
  AND NOT EXISTS (
    SELECT 1 FROM (SELECT id FROM work_bases WHERE is_primary = 1 AND deleted_at IS NULL) p
  );

/* --------------------------------------------------------- 5. foreign key -- */

SET @fk := (SELECT COUNT(*) FROM information_schema.table_constraints
  WHERE constraint_schema = DATABASE() AND table_name = 'departments'
    AND constraint_name = 'departments_parent_fk');
SET @sql := IF(@fk = 0,
  'ALTER TABLE `departments` ADD CONSTRAINT `departments_parent_fk`
     FOREIGN KEY (`parent_id`) REFERENCES `departments` (`id`)
     ON DELETE RESTRICT ON UPDATE CASCADE', 'DO 0');
PREPARE fk_dept FROM @sql;
EXECUTE fk_dept;
DEALLOCATE PREPARE fk_dept;

SET @fk := (SELECT COUNT(*) FROM information_schema.table_constraints
  WHERE constraint_schema = DATABASE() AND table_name = 'positions'
    AND constraint_name = 'positions_reports_to_fk');
SET @sql := IF(@fk = 0,
  'ALTER TABLE `positions` ADD CONSTRAINT `positions_reports_to_fk`
     FOREIGN KEY (`reports_to_position_id`) REFERENCES `positions` (`id`)
     ON DELETE SET NULL ON UPDATE CASCADE', 'DO 0');
PREPARE fk_pos FROM @sql;
EXECUTE fk_pos;
DEALLOCATE PREPARE fk_pos;

SET @fk := (SELECT COUNT(*) FROM information_schema.table_constraints
  WHERE constraint_schema = DATABASE() AND table_name = 'user_work_bases'
    AND constraint_name = 'user_work_bases_work_base_fk');
SET @sql := IF(@fk = 0,
  'ALTER TABLE `user_work_bases` ADD CONSTRAINT `user_work_bases_work_base_fk`
     FOREIGN KEY (`work_base_id`) REFERENCES `work_bases` (`id`)
     ON DELETE RESTRICT ON UPDATE CASCADE', 'DO 0');
PREPARE fk_uwb FROM @sql;
EXECUTE fk_uwb;
DEALLOCATE PREPARE fk_uwb;
