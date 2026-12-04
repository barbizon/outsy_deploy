-- Maps the server builds itself (a country cut out of the Protomaps world build), approved twice in the
-- console: Build (status building -> ready / failed), then Enable (active). Maps added by URL are 'ready'.
ALTER TABLE map_sources ADD COLUMN IF NOT EXISTS country    TEXT   NOT NULL DEFAULT '';
ALTER TABLE map_sources ADD COLUMN IF NOT EXISTS status     TEXT   NOT NULL DEFAULT 'ready';
-- File name in MAPS_DIR for built maps ('' for maps hosted elsewhere); removed with the map.
ALTER TABLE map_sources ADD COLUMN IF NOT EXISTS file       TEXT   NOT NULL DEFAULT '';
ALTER TABLE map_sources ADD COLUMN IF NOT EXISTS size_bytes BIGINT NOT NULL DEFAULT 0;
ALTER TABLE map_sources ADD COLUMN IF NOT EXISTS error      TEXT   NOT NULL DEFAULT '';
-- Simplified country outline sent to the app ([[[[lng,lat]...]]]); NULL: the file's bounding box is used.
ALTER TABLE map_sources ADD COLUMN IF NOT EXISTS area       JSONB;
