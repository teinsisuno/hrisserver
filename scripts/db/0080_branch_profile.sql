-- 0080 — Profil cabang: identitas legal & kontak untuk dokumen resmi.
ALTER TABLE branch
  ADD COLUMN npwp       VARCHAR(30)  NULL,
  ADD COLUMN email      VARCHAR(255) NULL,
  ADD COLUMN website    VARCHAR(255) NULL,
  ADD COLUMN updated_by BIGINT       NULL,
  ADD CONSTRAINT branch_updated_by_fk FOREIGN KEY (updated_by) REFERENCES users (id) ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE;
