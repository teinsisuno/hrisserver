-- 0090 — Identitas perusahaan/cabang dan penandatangan dokumen.
ALTER TABLE branch
  ADD COLUMN company_name       VARCHAR(255) NULL,
  ADD COLUMN pic_name           VARCHAR(255) NULL,
  ADD COLUMN hr_manager_name    VARCHAR(255) NULL,
  ADD COLUMN pic_signature_path VARCHAR(255) NULL;

UPDATE branch SET company_name = name WHERE company_name IS NULL;

UPDATE branch
   SET name = 'KSM MAJALENGKA'
 WHERE code = 'KSM'
   AND name = 'PT KEMILAU SURYA MANDIRI';
