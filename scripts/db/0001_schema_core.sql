-- 0001 — Skema inti: identitas, cabang, dan RBAC V/C/U/D.
-- Tabel core lain (karyawan, kehadiran, payroll) diimpor pada 0010.

CREATE TABLE IF NOT EXISTS users (
  id                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  uuid              CHAR(36)        NULL,
  name              VARCHAR(255)    NOT NULL,
  email             VARCHAR(255)    NOT NULL,
  email_verified_at TIMESTAMP       NULL,
  password          VARCHAR(255)    NOT NULL,
  remember_token    VARCHAR(100)    NULL,
  employee_number   VARCHAR(50)     NULL,
  phone             VARCHAR(50)     NULL,
  is_active         TINYINT(1)      NOT NULL DEFAULT 1,
  last_login_at     TIMESTAMP       NULL,
  last_login_ip     VARCHAR(255)    NULL,
  created_at        TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at        TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at        TIMESTAMP       NULL,
  PRIMARY KEY (id),
  UNIQUE KEY users_email_unique (email),
  KEY users_deleted_at_index (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Satu baris: identitas cabang. BRANCH_ID di .env harus sama dengan code.
CREATE TABLE IF NOT EXISTS branch (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  code       VARCHAR(20)     NOT NULL,
  name       VARCHAR(255)    NOT NULL,
  timezone   VARCHAR(50)     NOT NULL DEFAULT 'Asia/Jakarta',
  address    TEXT            NULL,
  phone      VARCHAR(50)     NULL,
  logo_path  VARCHAR(255)    NULL,
  created_at TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY branch_code_unique (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS roles (
  id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  code          VARCHAR(50)     NOT NULL,
  name          VARCHAR(100)    NOT NULL,
  engine_access JSON            NOT NULL,
  is_system     TINYINT(1)      NOT NULL DEFAULT 0,
  created_at    TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at    TIMESTAMP       NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (id),
  UNIQUE KEY roles_code_unique (code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS role_permissions (
  id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  role_id    BIGINT UNSIGNED NOT NULL,
  resource   VARCHAR(80)     NOT NULL,
  can_view   TINYINT(1)      NOT NULL DEFAULT 0,
  can_create TINYINT(1)      NOT NULL DEFAULT 0,
  can_update TINYINT(1)      NOT NULL DEFAULT 0,
  can_delete TINYINT(1)      NOT NULL DEFAULT 0,
  PRIMARY KEY (id),
  UNIQUE KEY role_permissions_unique (role_id, resource),
  KEY role_permissions_resource_index (resource),
  CONSTRAINT role_permissions_role_fk FOREIGN KEY (role_id) REFERENCES roles (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS user_roles (
  user_id BIGINT UNSIGNED NOT NULL,
  role_id BIGINT UNSIGNED NOT NULL,
  PRIMARY KEY (user_id, role_id),
  KEY user_roles_role_index (role_id),
  CONSTRAINT user_roles_user_fk FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
  CONSTRAINT user_roles_role_fk FOREIGN KEY (role_id) REFERENCES roles (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
