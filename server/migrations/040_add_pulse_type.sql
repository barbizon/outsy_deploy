-- Add pulse_type column to signals and signals_history
-- 1 = Interested, 2 = Committed, 3 = I'm here

ALTER TABLE signals ADD COLUMN IF NOT EXISTS pulse_type INTEGER NOT NULL DEFAULT 1;
ALTER TABLE signals_history ADD COLUMN IF NOT EXISTS pulse_type INTEGER NOT NULL DEFAULT 1;
