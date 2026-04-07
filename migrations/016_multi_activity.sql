-- Add owner_id to link activities to the user who created them
ALTER TABLE spots ADD COLUMN IF NOT EXISTS owner_id UUID REFERENCES persons(id);

-- Backfill: match spots to persons by phone+email
UPDATE spots t SET owner_id = c.id
FROM persons c WHERE t.phone = c.phone AND t.email = c.email
AND t.owner_id IS NULL;

-- Drop the unique constraint that prevents multiple activities per user
DROP INDEX IF EXISTS idx_spots_unique_phone_email;

-- Index for fast lookup of "my activities"
CREATE INDEX IF NOT EXISTS idx_spots_owner_id ON spots(owner_id);
