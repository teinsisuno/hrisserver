-- 0040 — Index untuk query yang paling sering dipakai dashboard.
-- audit_logs (282 ribu baris) selalu dibaca dengan ORDER BY created_at DESC;
-- tanpa index ini setiap muat dashboard melakukan filesort seluruh tabel.

CREATE INDEX audit_logs_created_at_index ON audit_logs (created_at);
