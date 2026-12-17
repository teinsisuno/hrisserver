-- 0030 — Identitas cabang (satu baris).
-- BRANCH_ID di api/.env harus sama dengan code di sini; server menolak start
-- bila berbeda.

INSERT INTO branch (code, name, timezone)
SELECT 'KSM', 'PT KEMILAU SURYA MANDIRI', 'Asia/Jakarta'
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM branch);
