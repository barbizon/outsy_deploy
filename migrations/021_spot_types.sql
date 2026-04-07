ALTER TABLE spots ADD COLUMN IF NOT EXISTS activity_type TEXT NOT NULL DEFAULT 'moving';
ALTER TABLE spots ADD COLUMN IF NOT EXISTS event_start TIMESTAMPTZ;
ALTER TABLE spots ADD COLUMN IF NOT EXISTS event_end TIMESTAMPTZ;

-- Keep spots_history in sync for soft-delete compatibility
ALTER TABLE spots_history ADD COLUMN IF NOT EXISTS activity_type TEXT NOT NULL DEFAULT 'moving';
ALTER TABLE spots_history ADD COLUMN IF NOT EXISTS event_start TIMESTAMPTZ;
ALTER TABLE spots_history ADD COLUMN IF NOT EXISTS event_end TIMESTAMPTZ;
