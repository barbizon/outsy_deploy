-- Areas people looked at that our own map file doesn't cover (1° × 1° cells, ≈ 100 km).
-- Tells us where to extend the map next; the app falls back to OpenStreetMap there.
CREATE TABLE IF NOT EXISTS map_missing_areas (
    cell_lat   INTEGER NOT NULL,
    cell_lng   INTEGER NOT NULL,
    hits       INTEGER NOT NULL DEFAULT 1,
    first_seen TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (cell_lat, cell_lng)
);
