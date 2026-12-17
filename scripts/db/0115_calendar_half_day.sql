-- 0115 — Hari setengah kerja pada kalender.
--
-- Sebelumnya kalender hanya tahu "akhir pekan" vs "hari kerja". Sabtu yang
-- hanya setengah hari tidak bisa dibedakan dari libur penuh. Kolom baru
-- `half_day_days` menyimpan hari yang bekerja setengah hari.
--
-- Sekaligus koreksi default lama: `weekend_days` NULL pada aplikasi lama
-- berarti Minggu saja (0 = Minggu), bukan Sabtu+Minggu. Dua kalender hasil
-- impor 0113 masih memakai [6,7]; diubah menjadi [7].

ALTER TABLE work_calendars
  ADD COLUMN half_day_days JSON NULL AFTER weekend_days;

UPDATE work_calendars SET half_day_days = JSON_ARRAY() WHERE half_day_days IS NULL;

ALTER TABLE work_calendars
  MODIFY COLUMN half_day_days JSON NOT NULL;

UPDATE work_calendars
SET weekend_days = JSON_ARRAY(7)
WHERE code IN ('CAL-2025', 'CAL-2026')
  AND weekend_days = JSON_ARRAY(6, 7);
