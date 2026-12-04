-- A person's own places (home, work, one more). Only the person sees them; the server uses them to
-- notify about new spots nearby. One place per kind.
CREATE TABLE IF NOT EXISTS my_places (
    person_id  UUID NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    kind       TEXT NOT NULL CHECK (kind IN ('home', 'work', 'star')),
    location   geography(Point, 4326) NOT NULL,
    name       TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (person_id, kind)
);
CREATE INDEX IF NOT EXISTS idx_my_places_location ON my_places USING gist (location);
