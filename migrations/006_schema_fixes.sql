-- Add working_hours column to spots
ALTER TABLE spots ADD COLUMN IF NOT EXISTS working_hours JSONB;

-- Add missing indexes for lookup queries
CREATE INDEX IF NOT EXISTS idx_signals_person_id ON signals(person_id);
CREATE INDEX IF NOT EXISTS idx_spots_phone_email ON spots(phone, email);
CREATE INDEX IF NOT EXISTS idx_persons_phone_email ON persons(phone, email);

-- Replace separate indexes with composite for location_history queries
DROP INDEX IF EXISTS idx_location_history_spot_id;
DROP INDEX IF EXISTS idx_location_history_recorded_at;
CREATE INDEX IF NOT EXISTS idx_location_history_spot_recorded ON location_history(spot_id, recorded_at DESC);

-- Add ON DELETE CASCADE to signals foreign keys (records go to history before deletion)
ALTER TABLE signals DROP CONSTRAINT IF EXISTS signals_person_id_fkey;
ALTER TABLE signals ADD CONSTRAINT signals_person_id_fkey FOREIGN KEY (person_id) REFERENCES persons(id) ON DELETE CASCADE;

ALTER TABLE signals DROP CONSTRAINT IF EXISTS signals_spot_id_fkey;
ALTER TABLE signals ADD CONSTRAINT signals_spot_id_fkey FOREIGN KEY (spot_id) REFERENCES spots(id) ON DELETE CASCADE;
