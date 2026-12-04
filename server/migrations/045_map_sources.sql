-- The map files we host (one per country or region). The app gets the active ones in
-- /service-metadata and uses OpenStreetMap only where none of them covers the view.
CREATE TABLE IF NOT EXISTS map_sources (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL,
    url        TEXT NOT NULL UNIQUE,
    -- Raise after uploading a new file to the same URL: phones drop their stored copy.
    version    INTEGER NOT NULL DEFAULT 1,
    active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ISO country code of an uncovered area from the phone's geocoder ('' when unknown, e.g. at sea).
ALTER TABLE map_missing_areas ADD COLUMN IF NOT EXISTS country TEXT NOT NULL DEFAULT '';
