-- 0113 — Kalender kerja & hari libur.
--
-- Kalender bukan katalog kode datar: ia punya tahun, pola akhir pekan, dan
-- daftar tanggal libur. Karena itu tabelnya sendiri, bukan `reference_items`.
--
-- Data lama di `hris_go.sch_working_calendars` (2 baris) dan
-- `hris_go.sch_holidays` (19 baris) disalin dengan ID yang sama bila database
-- lama tersedia. Instalasi baru mendapat satu kalender tahun berjalan.

CREATE TABLE IF NOT EXISTS work_calendars (
  id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid        CHAR(36)        NOT NULL,
  code        VARCHAR(30)     NOT NULL,
  name        VARCHAR(255)    NOT NULL,
  year        SMALLINT UNSIGNED NOT NULL,
  description TEXT            NULL,
  weekend_days JSON           NOT NULL,
  is_default  TINYINT(1)      NOT NULL DEFAULT 0,
  is_active   TINYINT(1)      NOT NULL DEFAULT 1,
  created_by  BIGINT UNSIGNED NULL,
  updated_by  BIGINT UNSIGNED NULL,
  created_at  TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at  TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at  TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY work_calendars_uuid_unique (uuid),
  UNIQUE KEY work_calendars_code_unique (code),
  KEY work_calendars_year_active_index (year, is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS holidays (
  id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid                CHAR(36)        NOT NULL,
  calendar_id         BIGINT UNSIGNED NOT NULL,
  date                DATE            NOT NULL,
  name                VARCHAR(255)    NOT NULL,
  description         VARCHAR(255)    NULL,
  type                ENUM('nasional','cuti_bersama','perusahaan','lainnya')
                      NOT NULL DEFAULT 'nasional',
  is_national_holiday TINYINT(1)      NOT NULL DEFAULT 0,
  is_company_holiday  TINYINT(1)      NOT NULL DEFAULT 0,
  is_active           TINYINT(1)      NOT NULL DEFAULT 1,
  created_by          BIGINT UNSIGNED NULL,
  updated_by          BIGINT UNSIGNED NULL,
  created_at          TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at          TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at          TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY holidays_uuid_unique (uuid),
  UNIQUE KEY holidays_calendar_date_name_unique (calendar_id, date, name),
  KEY holidays_calendar_date_index (calendar_id, date),
  KEY holidays_date_index (date),
  CONSTRAINT holidays_calendar_fk FOREIGN KEY (calendar_id) REFERENCES work_calendars (id)
    ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

/* ------------------------------------------------- impor data lama -- */

SET @ada_sch_cal := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = 'hris_go' AND table_name = 'sch_working_calendars');
SET @ada_sch_hol := (SELECT COUNT(*) FROM information_schema.tables
  WHERE table_schema = 'hris_go' AND table_name = 'sch_holidays');

SET @sql := IF(@ada_sch_cal > 0,
  'INSERT IGNORE INTO work_calendars
     (id, uuid, code, name, year, description, weekend_days, is_default, is_active,
      created_by, updated_by, created_at, updated_at, deleted_at)
   SELECT c.id,
          COALESCE(NULLIF(c.uuid, ""), UUID()),
          CONCAT("CAL-", c.year), c.name, c.year, c.description,
          CASE WHEN c.weekend_days IS NULL OR JSON_VALID(c.weekend_days) = 0
               THEN JSON_ARRAY(7) ELSE c.weekend_days END,
          CASE WHEN c.year = (SELECT MAX(year) FROM hris_go.sch_working_calendars)
               THEN 1 ELSE 0 END,
          c.is_active, c.created_by, c.updated_by, c.created_at, c.updated_at, c.deleted_at
   FROM hris_go.sch_working_calendars c', 'DO 0');
PREPARE salin_kalender FROM @sql;
EXECUTE salin_kalender;
DEALLOCATE PREPARE salin_kalender;

SET @sql := IF(@ada_sch_cal > 0 AND @ada_sch_hol > 0,
  'INSERT IGNORE INTO holidays
     (id, uuid, calendar_id, date, name, description, type,
      is_national_holiday, is_company_holiday, is_active,
      created_by, updated_by, created_at, updated_at, deleted_at)
   SELECT h.id,
          COALESCE(NULLIF(h.uuid, ""), UUID()),
          h.working_calendar_id, h.date,
          COALESCE(NULLIF(h.name, ""), "Hari Libur"),
          LEFT(h.description, 255),
          CASE LOWER(REPLACE(COALESCE(NULLIF(h.type, ""), "nasional"), " ", "_"))
               WHEN "nasional" THEN "nasional"
               WHEN "cuti_bersama" THEN "cuti_bersama"
               WHEN "perusahaan" THEN "perusahaan"
               ELSE "lainnya" END,
          h.is_national_holiday, h.is_company_holiday, 1,
          h.created_by, h.updated_by, h.created_at, h.updated_at, h.deleted_at
   FROM hris_go.sch_holidays h
   JOIN work_calendars c ON c.id = h.working_calendar_id', 'DO 0');
PREPARE salin_libur FROM @sql;
EXECUTE salin_libur;
DEALLOCATE PREPARE salin_libur;

/* ------------------------------------------- bootstrap instalasi baru -- */

INSERT INTO work_calendars
  (uuid, code, name, year, description, weekend_days, is_default, is_active)
SELECT UUID(), CONCAT('CAL-', YEAR(CURDATE())),
       CONCAT('Kalender Kerja ', YEAR(CURDATE())), YEAR(CURDATE()),
       'Dibuat otomatis saat migrasi Data Master.', JSON_ARRAY(7), 1, 1
WHERE NOT EXISTS (SELECT 1 FROM work_calendars);

-- Pastikan hanya satu kalender default per tahun.
UPDATE work_calendars w
JOIN (
  SELECT year, MIN(id) AS keep_id
  FROM work_calendars
  WHERE is_default = 1 AND deleted_at IS NULL
  GROUP BY year
  HAVING COUNT(*) > 1
) d ON d.year = w.year
SET w.is_default = 0
WHERE w.id <> d.keep_id;

