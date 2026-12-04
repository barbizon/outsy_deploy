-- City maps: a square around a big city instead of a whole country ('' for country maps and maps
-- added by URL). Builds asked for together wait their turn as 'queued'.
ALTER TABLE map_sources ADD COLUMN IF NOT EXISTS city TEXT NOT NULL DEFAULT '';
