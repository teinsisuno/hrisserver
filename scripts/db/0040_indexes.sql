-- 0040 — Index untuk query yang paling sering dipakai dashboard.
CREATE INDEX IF NOT EXISTS audit_logs_created_at_index ON audit_logs (created_at);
