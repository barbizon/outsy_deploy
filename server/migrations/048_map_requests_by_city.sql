-- Map requests are counted per city (the nearest city of 100,000+ in the country) instead of per 1° cell,
-- and an admin can delete one. Cells can't be turned into cities here, so the old counts start over.
DROP TABLE IF EXISTS map_missing_areas;
CREATE TABLE map_missing_areas (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    -- ISO country code from the phone's geocoder ('' when unknown, e.g. at sea).
    country    TEXT NOT NULL DEFAULT '',
    -- '' when the country is unknown or has no city that big.
    city       TEXT NOT NULL DEFAULT '',
    hits       INTEGER NOT NULL DEFAULT 1,
    first_seen TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (country, city)
);
