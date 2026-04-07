CREATE TABLE IF NOT EXISTS favorites (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    person_id UUID NOT NULL REFERENCES persons(id),
    spot_id UUID NOT NULL REFERENCES spots(id),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(person_id, spot_id)
);
CREATE INDEX IF NOT EXISTS idx_favorites_person_id ON favorites(person_id);
CREATE INDEX IF NOT EXISTS idx_favorites_spot_id ON favorites(spot_id);
