ALTER TABLE spots ADD COLUMN IF NOT EXISTS archived_at TIMESTAMPTZ;
CREATE INDEX IF NOT EXISTS idx_spots_archived_at ON spots (archived_at) WHERE archived_at IS NOT NULL;
