-- 0121 — Modul Karyawan: tabel group karyawan.
--
-- Menyiapkan tabel `employee_group_masters` dan `employee_group_members`
-- dengan nama dan kolom yang sama seperti aplikasi lama, ditambah pola v2
-- (uuid, audit, soft delete, foreign key ke organisasi dan karyawan).
-- Data lama belum diimpor di sini; proses impor akan ditangani terpisah.

CREATE TABLE IF NOT EXISTS employee_group_masters (
  id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid            CHAR(36)        NOT NULL,
  work_base_id    BIGINT UNSIGNED NULL,
  group_label     VARCHAR(255)    NOT NULL,
  name            VARCHAR(255)    NOT NULL,
  code            VARCHAR(255)    NOT NULL,
  description     VARCHAR(255)    NULL,
  work_pattern_id BIGINT UNSIGNED NULL,
  is_active       TINYINT(1)      NOT NULL DEFAULT 1,
  created_by      BIGINT UNSIGNED NULL,
  updated_by      BIGINT UNSIGNED NULL,
  synced_at       TIMESTAMP       NULL,
  created_at      TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at      TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at      TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY employee_group_masters_uuid_unique (uuid),
  UNIQUE KEY egm_base_code_unique (work_base_id, code),
  UNIQUE KEY egm_base_pattern_unique (work_base_id, work_pattern_id),
  KEY employee_group_masters_work_base_id_is_active_index (work_base_id, is_active),
  CONSTRAINT employee_group_masters_work_base_fk FOREIGN KEY (work_base_id) REFERENCES work_bases (id)
    ON DELETE SET NULL ON UPDATE CASCADE,
  CONSTRAINT employee_group_masters_created_by_fk FOREIGN KEY (created_by) REFERENCES users (id)
    ON DELETE SET NULL ON UPDATE CASCADE,
  CONSTRAINT employee_group_masters_updated_by_fk FOREIGN KEY (updated_by) REFERENCES users (id)
    ON DELETE SET NULL ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS employee_group_members (
  id                      BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid                    CHAR(36)        NOT NULL,
  employee_id             BIGINT UNSIGNED NOT NULL,
  employee_group_master_id BIGINT UNSIGNED NOT NULL,
  work_base_id            BIGINT UNSIGNED NULL,
  start_date              DATE            NULL,
  end_date                DATE            NULL,
  created_by              BIGINT UNSIGNED NULL,
  updated_by              BIGINT UNSIGNED NULL,
  created_at              TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at              TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at              TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY employee_group_members_uuid_unique (uuid),
  UNIQUE KEY egm_employee_group_start_unique (employee_id, employee_group_master_id, start_date),
  KEY employee_group_members_employee_id_start_date_index (employee_id, start_date),
  KEY employee_group_members_group_index (employee_group_master_id),
  KEY egm_base_group_idx (work_base_id, employee_group_master_id),
  CONSTRAINT employee_group_members_employee_fk FOREIGN KEY (employee_id) REFERENCES employees (id)
    ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT employee_group_members_master_fk FOREIGN KEY (employee_group_master_id) REFERENCES employee_group_masters (id)
    ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT employee_group_members_work_base_fk FOREIGN KEY (work_base_id) REFERENCES work_bases (id)
    ON DELETE SET NULL ON UPDATE CASCADE,
  CONSTRAINT employee_group_members_created_by_fk FOREIGN KEY (created_by) REFERENCES users (id)
    ON DELETE SET NULL ON UPDATE CASCADE,
  CONSTRAINT employee_group_members_updated_by_fk FOREIGN KEY (updated_by) REFERENCES users (id)
    ON DELETE SET NULL ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
