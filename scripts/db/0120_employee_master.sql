-- 0120 — Modul Karyawan: data induk karyawan.
--
-- Tabel karyawan hasil impor 0010 masih berupa salinan skema lama: tanpa
-- foreign key, tanpa penjagaan satu periode kerja terbuka, dan `user_id`
-- duplikat dari `users.employee_id`. Migrasi ini:
--   1. mengarsipkan tabel lama sebagai `legacy_*` (ID dipertahankan),
--   2. membuat tabel baru yang eksplisit + foreign key ke organisasi F3,
--   3. menyalin data lama apa adanya,
--   4. memperbaiki sembilan karyawan yang punya dua periode kerja terbuka,
--   5. membuat tabel keluarga, dokumen, dan terminasi (impor dari `hris_go`
--      bila database itu ada),
--   6. menautkan `users.employee_id` ke karyawan.
--
-- Aman dijalankan pada instalasi baru tanpa database lama: rename dan
-- penyalinan bersifat kondisional.

/* ------------------------------------------------- 1. arsip tabel lama -- */

SET @ada_emp := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'employees');
SET @ada_legacy_emp := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'legacy_employees');
SET @sql := IF(@ada_emp > 0 AND @ada_legacy_emp = 0,
  'RENAME TABLE `employees` TO `legacy_employees`', 'DO 0');
PREPARE arsip_emp FROM @sql;
EXECUTE arsip_emp;
DEALLOCATE PREPARE arsip_emp;

SET @ada_prof := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'employee_profiles');
SET @ada_legacy_prof := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'legacy_employee_profiles');
SET @sql := IF(@ada_prof > 0 AND @ada_legacy_prof = 0,
  'RENAME TABLE `employee_profiles` TO `legacy_employee_profiles`', 'DO 0');
PREPARE arsip_prof FROM @sql;
EXECUTE arsip_prof;
DEALLOCATE PREPARE arsip_prof;

SET @ada_wh := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'employee_work_histories');
SET @ada_legacy_wh := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = DATABASE() AND table_name = 'legacy_employee_work_histories');
SET @sql := IF(@ada_wh > 0 AND @ada_legacy_wh = 0,
  'RENAME TABLE `employee_work_histories` TO `legacy_employee_work_histories`', 'DO 0');
PREPARE arsip_wh FROM @sql;
EXECUTE arsip_wh;
DEALLOCATE PREPARE arsip_wh;

/* ------------------------------------------------------ 2. tabel baru -- */

CREATE TABLE IF NOT EXISTS employees (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid          CHAR(36)        NOT NULL,
  employee_code VARCHAR(50)     NOT NULL,
  nip           VARCHAR(50)     NULL,
  nik           VARCHAR(16)     NULL,
  name          VARCHAR(200)    NOT NULL,
  photo         VARCHAR(255)    NULL,
  is_active     TINYINT(1)      NOT NULL DEFAULT 1,
  created_by    BIGINT UNSIGNED NULL,
  updated_by    BIGINT UNSIGNED NULL,
  created_at    TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at    TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at    TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY employees_uuid_unique (uuid),
  UNIQUE KEY employees_code_unique (employee_code),
  UNIQUE KEY employees_nip_unique (nip),
  UNIQUE KEY employees_nik_unique (nik),
  KEY employees_name_index (name),
  KEY employees_active_index (is_active, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS employee_profiles (
  id                     BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid                   CHAR(36)        NOT NULL,
  employee_id            BIGINT UNSIGNED NOT NULL,
  gender                 CHAR(1)         NULL,
  place_of_birth         VARCHAR(100)    NULL,
  date_of_birth          DATE            NULL,
  religion               VARCHAR(50)     NULL,
  blood_type             VARCHAR(5)      NULL,
  marital_status         VARCHAR(20)     NULL,
  address                TEXT            NULL,
  postal_code            VARCHAR(20)     NULL,
  phone                  VARCHAR(50)     NULL,
  email                  VARCHAR(200)    NULL,
  npwp                   VARCHAR(50)     NULL,
  has_npwp               TINYINT(1)      NOT NULL DEFAULT 0,
  ptkp                   VARCHAR(10)     NULL,
  bpjs_ketenagakerjaan   VARCHAR(50)     NULL,
  bpjs_kesehatan         VARCHAR(50)     NULL,
  bank_name              VARCHAR(100)    NULL,
  bank_account_number    VARCHAR(100)    NULL,
  bank_account_name      VARCHAR(200)    NULL,
  bank_cabang            VARCHAR(100)    NULL,
  created_by             BIGINT UNSIGNED NULL,
  updated_by             BIGINT UNSIGNED NULL,
  created_at             TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at             TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at             TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY employee_profiles_uuid_unique (uuid),
  UNIQUE KEY employee_profiles_employee_unique (employee_id),
  KEY employee_profiles_email_index (email),
  KEY employee_profiles_npwp_index (npwp),
  CONSTRAINT employee_profiles_employee_fk FOREIGN KEY (employee_id) REFERENCES employees (id)
    ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS employee_work_histories (
  id                 BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid               CHAR(36)        NOT NULL,
  employee_id        BIGINT UNSIGNED NOT NULL,
  work_base_id       BIGINT UNSIGNED NULL,
  department_id      BIGINT UNSIGNED NULL,
  position_id        BIGINT UNSIGNED NULL,
  salary_grade_id    BIGINT UNSIGNED NULL,
  employment_status  VARCHAR(30)     NULL,
  contract_type      VARCHAR(50)     NULL,
  payroll_cycle      VARCHAR(20)     NULL,
  start_date         DATE            NOT NULL,
  end_date           DATE            NULL,
  actual_end         DATE            NULL,
  tenure_start_date  DATE            NULL,
  change_reason      VARCHAR(40)     NULL,
  notes              TEXT            NULL,
  open_key           TINYINT GENERATED ALWAYS AS (IF(end_date IS NULL AND deleted_at IS NULL, 1, NULL)) STORED,
  created_by         BIGINT UNSIGNED NULL,
  updated_by         BIGINT UNSIGNED NULL,
  created_at         TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at         TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at         TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY employee_work_histories_uuid_unique (uuid),
  UNIQUE KEY employee_work_histories_open_unique (employee_id, open_key),
  KEY employee_work_histories_employee_index (employee_id, start_date),
  KEY employee_work_histories_work_base_index (work_base_id, end_date),
  KEY employee_work_histories_department_index (department_id),
  KEY employee_work_histories_position_index (position_id),
  CONSTRAINT employee_work_histories_employee_fk FOREIGN KEY (employee_id) REFERENCES employees (id)
    ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT employee_work_histories_work_base_fk FOREIGN KEY (work_base_id) REFERENCES work_bases (id)
    ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT employee_work_histories_department_fk FOREIGN KEY (department_id) REFERENCES departments (id)
    ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT employee_work_histories_position_fk FOREIGN KEY (position_id) REFERENCES positions (id)
    ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT employee_work_histories_salary_grade_fk FOREIGN KEY (salary_grade_id) REFERENCES salary_grades (id)
    ON DELETE SET NULL ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS employee_families (
  id                    BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid                  CHAR(36)        NOT NULL,
  employee_id           BIGINT UNSIGNED NOT NULL,
  relation              VARCHAR(20)     NOT NULL,
  name                  VARCHAR(200)    NOT NULL,
  gender                CHAR(1)         NULL,
  nik                   VARCHAR(50)     NULL,
  date_of_birth         DATE            NULL,
  education             VARCHAR(100)    NULL,
  occupation            VARCHAR(100)    NULL,
  is_dependent          TINYINT(1)      NOT NULL DEFAULT 0,
  is_emergency_contact  TINYINT(1)      NOT NULL DEFAULT 0,
  emergency_phone       VARCHAR(50)     NULL,
  created_by            BIGINT UNSIGNED NULL,
  updated_by            BIGINT UNSIGNED NULL,
  created_at            TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at            TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at            TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY employee_families_uuid_unique (uuid),
  KEY employee_families_employee_index (employee_id),
  CONSTRAINT employee_families_employee_fk FOREIGN KEY (employee_id) REFERENCES employees (id)
    ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS employee_documents (
  id                    BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid                  CHAR(36)        NOT NULL,
  employee_id           BIGINT UNSIGNED NOT NULL,
  work_history_id       BIGINT UNSIGNED NULL,
  document_type         VARCHAR(30)     NOT NULL,
  document_number       VARCHAR(100)    NULL,
  title                 VARCHAR(200)    NOT NULL,
  description           TEXT            NULL,
  file_path             VARCHAR(255)    NOT NULL,
  file_name             VARCHAR(200)    NOT NULL,
  file_size             VARCHAR(50)     NULL,
  mime_type             VARCHAR(100)    NULL,
  issue_date            DATE            NULL,
  expiry_date           DATE            NULL,
  issued_by             VARCHAR(200)    NULL,
  verification_status   VARCHAR(20)     NOT NULL DEFAULT 'pending',
  verification_notes    TEXT            NULL,
  verified_by           BIGINT UNSIGNED NULL,
  verified_at           TIMESTAMP       NULL,
  created_by            BIGINT UNSIGNED NULL,
  updated_by            BIGINT UNSIGNED NULL,
  created_at            TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at            TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at            TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY employee_documents_uuid_unique (uuid),
  KEY employee_documents_employee_index (employee_id, document_type),
  KEY employee_documents_expiry_index (expiry_date),
  CONSTRAINT employee_documents_employee_fk FOREIGN KEY (employee_id) REFERENCES employees (id)
    ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT employee_documents_work_history_fk FOREIGN KEY (work_history_id) REFERENCES employee_work_histories (id)
    ON DELETE SET NULL ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS employee_terminations (
  id                      BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid                    CHAR(36)        NOT NULL,
  employee_id             BIGINT UNSIGNED NOT NULL,
  work_history_id         BIGINT UNSIGNED NULL,
  termination_type        VARCHAR(30)     NOT NULL,
  termination_date        DATE            NOT NULL,
  effective_date          DATE            NOT NULL,
  reason                  TEXT            NULL,
  settlement_amount       DECIMAL(15,2)   NULL,
  settlement_notes        TEXT            NULL,
  is_eligible_for_rehire  TINYINT(1)      NOT NULL DEFAULT 0,
  clearance_asset         TINYINT(1)      NOT NULL DEFAULT 0,
  clearance_finance       TINYINT(1)      NOT NULL DEFAULT 0,
  clearance_it            TINYINT(1)      NOT NULL DEFAULT 0,
  clearance_notes         TEXT            NULL,
  approval_status         VARCHAR(20)     NOT NULL DEFAULT 'pending',
  approved_by             BIGINT UNSIGNED NULL,
  approved_at             TIMESTAMP       NULL,
  approval_notes          TEXT            NULL,
  document_path           VARCHAR(255)    NULL,
  approved_key            TINYINT GENERATED ALWAYS AS (IF(approval_status = 'approved' AND deleted_at IS NULL, 1, NULL)) STORED,
  created_by              BIGINT UNSIGNED NULL,
  updated_by              BIGINT UNSIGNED NULL,
  created_at              TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at              TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at              TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY employee_terminations_uuid_unique (uuid),
  UNIQUE KEY employee_terminations_approved_unique (employee_id, approved_key),
  KEY employee_terminations_employee_index (employee_id, effective_date),
  KEY employee_terminations_status_index (approval_status),
  CONSTRAINT employee_terminations_employee_fk FOREIGN KEY (employee_id) REFERENCES employees (id)
    ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT employee_terminations_work_history_fk FOREIGN KEY (work_history_id) REFERENCES employee_work_histories (id)
    ON DELETE SET NULL ON UPDATE CASCADE,
  CONSTRAINT employee_terminations_approved_by_fk FOREIGN KEY (approved_by) REFERENCES users (id)
    ON DELETE SET NULL ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

/* ------------------------------------------------- 3. salin data lama -- */

-- Karyawan: `user_id` lama tidak dibawa; tautan akun memakai users.employee_id.
SET @sql := IF((@ada_legacy_emp > 0 OR @ada_emp > 0),
  'INSERT INTO employees
     (id, uuid, employee_code, nip, nik, name, photo, is_active,
      created_by, updated_by, created_at, updated_at, deleted_at)
   SELECT l.id,
          COALESCE(NULLIF(l.uuid, ""), UUID()),
          COALESCE(NULLIF(l.employee_code, ""), CONCAT("EMP", LPAD(l.id, 6, "0"))),
          NULLIF(l.nip, ""), NULLIF(l.nik, ""), l.name, NULLIF(l.photo, ""),
          l.is_active, l.created_by, l.updated_by, l.created_at, l.updated_at, l.deleted_at
   FROM legacy_employees l
   WHERE NOT EXISTS (SELECT 1 FROM employees e WHERE e.id = l.id)', 'DO 0');
PREPARE salin_emp FROM @sql;
EXECUTE salin_emp;
DEALLOCATE PREPARE salin_emp;

SET @sql := IF((@ada_legacy_prof > 0 OR @ada_prof > 0),
  'INSERT INTO employee_profiles
     (id, uuid, employee_id, gender, place_of_birth, date_of_birth, religion,
      blood_type, marital_status, address, postal_code, phone, email, npwp,
      has_npwp, ptkp, bpjs_ketenagakerjaan, bpjs_kesehatan, bank_name,
      bank_account_number, bank_account_name, bank_cabang,
      created_by, updated_by, created_at, updated_at, deleted_at)
   SELECT p.id,
          COALESCE(NULLIF(p.uuid, ""), UUID()), p.employee_id,
          NULLIF(p.gender, ""), p.place_of_birth, p.date_of_birth, NULLIF(p.religion, ""),
          NULLIF(p.blood_type, ""), NULLIF(p.marital_status, ""), p.address, p.postal_code,
          p.phone, NULLIF(p.email, ""), NULLIF(p.npwp, ""), COALESCE(p.has_npwp, 0),
          NULLIF(p.ptkp, ""), NULLIF(p.bpjs_ketenagakerjaan, ""), NULLIF(p.bpjs_kesehatan, ""),
          NULLIF(p.bank_name, ""), NULLIF(p.bank_account_number, ""),
          NULLIF(p.bank_account_name, ""), NULLIF(p.bank_cabang, ""),
          p.created_by, p.updated_by, p.created_at, p.updated_at, p.deleted_at
   FROM legacy_employee_profiles p
   JOIN employees e ON e.id = p.employee_id
   WHERE NOT EXISTS (SELECT 1 FROM employee_profiles x WHERE x.id = p.id)', 'DO 0');
PREPARE salin_prof FROM @sql;
EXECUTE salin_prof;
DEALLOCATE PREPARE salin_prof;

-- Periode kerja: referensi yang tidak ada di organisasi baru dijadikan NULL
-- agar foreign key tidak gagal; data lama memang seluruhnya valid.
SET @sql := IF((@ada_legacy_wh > 0 OR @ada_wh > 0),
  'INSERT INTO employee_work_histories
     (id, uuid, employee_id, work_base_id, department_id, position_id, salary_grade_id,
      employment_status, contract_type, payroll_cycle, start_date, end_date, actual_end,
      tenure_start_date, change_reason, notes,
      created_by, updated_by, created_at, updated_at, deleted_at)
   SELECT w.id,
          COALESCE(NULLIF(w.uuid, ""), UUID()), w.employee_id,
          wb.id, d.id, p.id, sg.id,
          NULLIF(w.employment_status, ""), NULLIF(w.contract_type, ""), NULLIF(w.payroll_cycle, ""),
          COALESCE(w.start_date, DATE(w.created_at), CURDATE()),
          CASE
            WHEN w.end_date IS NULL AND w.next_start IS NOT NULL
              THEN GREATEST(COALESCE(w.start_date, DATE(w.created_at), CURDATE()),
                            DATE_SUB(w.next_start, INTERVAL 1 DAY))
            ELSE w.end_date
          END,
          w.actual_end,
          w.tenure_start_date, NULLIF(w.change_reason, ""), w.notes,
          w.created_by, w.updated_by, w.created_at, w.updated_at, w.deleted_at
   FROM (
     SELECT l.*,
            LEAD(COALESCE(l.start_date, DATE(l.created_at), CURDATE()))
              OVER (PARTITION BY l.employee_id ORDER BY COALESCE(l.start_date, DATE(l.created_at), CURDATE()), l.id)
              AS next_start
     FROM legacy_employee_work_histories l
   ) w
   JOIN employees e ON e.id = w.employee_id
   LEFT JOIN work_bases wb ON wb.id = w.work_base_id AND wb.deleted_at IS NULL
   LEFT JOIN departments d ON d.id = w.department_id AND d.deleted_at IS NULL
   LEFT JOIN positions p ON p.id = w.position_id AND p.deleted_at IS NULL
   LEFT JOIN salary_grades sg ON sg.id = w.salary_grade_id
   WHERE NOT EXISTS (SELECT 1 FROM employee_work_histories x WHERE x.id = w.id)', 'DO 0');
PREPARE salin_wh FROM @sql;
EXECUTE salin_wh;
DEALLOCATE PREPARE salin_wh;

/* ------------------------------------ 4. perbaikan data (M1, masa kerja) -- */

-- Masa kerja diwarisi dari periode paling awal bila belum diisi.
UPDATE employee_work_histories w
JOIN (
  SELECT employee_id, MIN(start_date) AS first_start
  FROM employee_work_histories
  WHERE deleted_at IS NULL
  GROUP BY employee_id
) x ON x.employee_id = w.employee_id
SET w.tenure_start_date = x.first_start
WHERE w.tenure_start_date IS NULL;

-- Sembilan karyawan punya dua periode terbuka. Yang dipertahankan adalah
-- periode dengan start_date terbaru; periode sebelumnya ditutup sehari sebelum
-- periode berikutnya mulai.
UPDATE employee_work_histories w
JOIN (
  SELECT id,
         LEAD(start_date) OVER (PARTITION BY employee_id ORDER BY start_date, id) AS next_start
  FROM employee_work_histories
  WHERE deleted_at IS NULL AND end_date IS NULL
) x ON x.id = w.id
SET w.end_date = GREATEST(w.start_date, DATE_SUB(x.next_start, INTERVAL 1 DAY))
WHERE x.next_start IS NOT NULL AND w.end_date IS NULL;

/* ------------------------------ 5. keluarga, dokumen, terminasi (lama) -- */

SET @ada_fam := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = 'hris_go' AND table_name = 'employee_families');

SET @sql := IF(@ada_fam > 0,
  'INSERT INTO employee_families
     (id, uuid, employee_id, relation, name, gender, nik, date_of_birth,
      education, occupation, is_dependent, is_emergency_contact, emergency_phone,
      created_by, updated_by, created_at, updated_at, deleted_at)
   SELECT f.id,
          COALESCE(NULLIF(f.uuid, ""), UUID()), f.employee_id, f.relation, f.name,
          NULLIF(f.gender, ""), f.nik, f.date_of_birth, f.education, f.occupation,
          COALESCE(f.is_dependent, 0), COALESCE(f.is_emergency_contact, 0), f.emergency_phone,
          f.created_by, f.updated_by, f.created_at, f.updated_at, f.deleted_at
   FROM hris_go.employee_families f
   JOIN employees e ON e.id = f.employee_id
   WHERE NOT EXISTS (SELECT 1 FROM employee_families x WHERE x.id = f.id)', 'DO 0');
PREPARE salin_fam FROM @sql;
EXECUTE salin_fam;
DEALLOCATE PREPARE salin_fam;

SET @ada_doc := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = 'hris_go' AND table_name = 'employee_documents');

SET @sql := IF(@ada_doc > 0,
  'INSERT INTO employee_documents
     (id, uuid, employee_id, work_history_id, document_type, document_number, title,
      description, file_path, file_name, file_size, mime_type, issue_date, expiry_date,
      issued_by, verification_status, verification_notes, verified_by, verified_at,
      created_by, updated_by, created_at, updated_at, deleted_at)
   SELECT d.id,
          COALESCE(NULLIF(d.uuid, ""), UUID()), d.employee_id, wh.id, d.document_type,
          d.document_number, d.title, d.description, d.file_path, d.file_name,
          d.file_size, d.mime_type, d.issue_date, d.expiry_date, d.issued_by,
          COALESCE(d.verification_status, "pending"), d.verification_notes,
          u.id, d.verified_at, d.created_by, d.updated_by, d.created_at, d.updated_at, d.deleted_at
   FROM hris_go.employee_documents d
   JOIN employees e ON e.id = d.employee_id
   LEFT JOIN employee_work_histories wh ON wh.id = d.work_history_id
   LEFT JOIN users u ON u.id = d.verified_by
   WHERE NOT EXISTS (SELECT 1 FROM employee_documents x WHERE x.id = d.id)', 'DO 0');
PREPARE salin_doc FROM @sql;
EXECUTE salin_doc;
DEALLOCATE PREPARE salin_doc;

SET @ada_term := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = 'hris_go' AND table_name = 'employee_terminations');

SET @sql := IF(@ada_term > 0,
  'INSERT INTO employee_terminations
     (id, uuid, employee_id, work_history_id, termination_type, termination_date,
      effective_date, reason, settlement_amount, settlement_notes, is_eligible_for_rehire,
      clearance_asset, clearance_finance, clearance_it, clearance_notes,
      approval_status, approved_by, approved_at, approval_notes, document_path,
      created_by, updated_by, created_at, updated_at, deleted_at)
   SELECT t.id,
          COALESCE(NULLIF(t.uuid, ""), UUID()), t.employee_id, wh.id, t.termination_type,
          t.termination_date, t.effective_date, t.reason, t.settlement_amount,
          t.settlement_notes, COALESCE(t.is_eligible_for_rehire, 0),
          COALESCE(t.clearance_asset, 0), COALESCE(t.clearance_finance, 0),
          COALESCE(t.clearance_it, 0), t.clearance_notes,
          COALESCE(t.approval_status, "pending"), u.id, t.approved_at,
          t.approval_notes, t.document_path, t.created_by, t.updated_by,
          t.created_at, t.updated_at, t.deleted_at
   FROM hris_go.employee_terminations t
   JOIN employees e ON e.id = t.employee_id
   LEFT JOIN employee_work_histories wh ON wh.id = t.work_history_id
   LEFT JOIN users u ON u.id = t.approved_by
   WHERE NOT EXISTS (SELECT 1 FROM employee_terminations x WHERE x.id = t.id)', 'DO 0');
PREPARE salin_term FROM @sql;
EXECUTE salin_term;
DEALLOCATE PREPARE salin_term;

/* ------------------------------------------- 6. tautan akun ↔ karyawan -- */

SET @ada_fk := (SELECT COUNT(*) FROM information_schema.table_constraints
  WHERE constraint_schema = DATABASE() AND table_name = 'users'
    AND constraint_name = 'users_employee_id_fk');
SET @sql := IF(@ada_fk = 0,
  'ALTER TABLE users ADD CONSTRAINT users_employee_id_fk
     FOREIGN KEY (employee_id) REFERENCES employees (id)
     ON DELETE SET NULL ON UPDATE CASCADE', 'DO 0');
PREPARE fk_user FROM @sql;
EXECUTE fk_user;
DEALLOCATE PREPARE fk_user;
