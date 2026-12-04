-- Scheduled pulses removed: drop the schedule columns added in 014 and 015.
ALTER TABLE signals DROP COLUMN IF EXISTS schedule_date, DROP COLUMN IF EXISTS schedule_end_date, DROP COLUMN IF EXISTS schedule_start, DROP COLUMN IF EXISTS schedule_end;
ALTER TABLE signals_history DROP COLUMN IF EXISTS schedule_date, DROP COLUMN IF EXISTS schedule_end_date, DROP COLUMN IF EXISTS schedule_start, DROP COLUMN IF EXISTS schedule_end;
