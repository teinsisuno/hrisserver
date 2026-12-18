-- 0115 — Hari setengah kerja pada kalender.
ALTER TABLE work_calendars
  ADD COLUMN half_day_days JSONB NULL;

UPDATE work_calendars SET half_day_days = '[]'::jsonb WHERE half_day_days IS NULL;

ALTER TABLE work_calendars
  ALTER COLUMN half_day_days SET NOT NULL;

UPDATE work_calendars
SET weekend_days = '[7]'::jsonb
WHERE code IN ('CAL-2025', 'CAL-2026')
  AND weekend_days = '[6,7]'::jsonb;
