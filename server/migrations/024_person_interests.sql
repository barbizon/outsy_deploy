-- Add interests column to persons table
ALTER TABLE persons ADD COLUMN IF NOT EXISTS interests JSONB;
