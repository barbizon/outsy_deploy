ALTER TABLE signals ADD COLUMN IF NOT EXISTS schedule_end_date DATE;
ALTER TABLE signals_history ADD COLUMN IF NOT EXISTS schedule_end_date DATE;
