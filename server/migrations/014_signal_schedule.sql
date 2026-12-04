ALTER TABLE signals ADD COLUMN IF NOT EXISTS schedule_date DATE;
ALTER TABLE signals ADD COLUMN IF NOT EXISTS schedule_start TIME;
ALTER TABLE signals ADD COLUMN IF NOT EXISTS schedule_end TIME;

ALTER TABLE signals_history ADD COLUMN IF NOT EXISTS schedule_date DATE;
ALTER TABLE signals_history ADD COLUMN IF NOT EXISTS schedule_start TIME;
ALTER TABLE signals_history ADD COLUMN IF NOT EXISTS schedule_end TIME;
