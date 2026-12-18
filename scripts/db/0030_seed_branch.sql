-- 0030 — Identitas cabang (satu baris).
INSERT INTO branch (code, name, timezone)
SELECT 'KSM', 'PT KEMILAU SURYA MANDIRI', 'Asia/Jakarta'
WHERE NOT EXISTS (SELECT 1 FROM branch);
