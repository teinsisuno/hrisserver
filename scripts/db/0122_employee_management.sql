-- 0122 — Pengelolaan Karyawan: status kepegawaian sebelum pengakhiran.
--
-- Dipakai untuk memulihkan status periode saat pengakhiran dibatalkan. Bila
-- kolom ini kosong pada data lama, pembatalan memakai status periode sebelumnya.
ALTER TABLE employee_terminations
  ADD COLUMN IF NOT EXISTS previous_employment_status VARCHAR(30) NULL;

-- Rekrut ulang membuka periode baru sementara pengakhiran lama tetap menjadi
-- riwayat karyawan. Karena itu keunikan pengakhiran approved dijaga per
-- periode kerja (satu periode tidak bisa punya dua pengakhiran), bukan per
-- karyawan — index lama per karyawan akan menghalangi pengakhiran siklus kerja
-- berikutnya.
DROP INDEX IF EXISTS employee_terminations_approved_unique;
CREATE UNIQUE INDEX IF NOT EXISTS employee_terminations_work_history_approved_unique
  ON employee_terminations (work_history_id)
  WHERE approval_status = 'approved' AND deleted_at IS NULL AND work_history_id IS NOT NULL;
