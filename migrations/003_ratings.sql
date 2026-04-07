CREATE TABLE IF NOT EXISTS ratings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    person_id UUID NOT NULL REFERENCES persons(id),
    spot_id UUID NOT NULL REFERENCES spots(id),
    score INTEGER NOT NULL CHECK (score >= 1 AND score <= 5),
    comment TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ratings_person_id ON ratings(person_id);
CREATE INDEX IF NOT EXISTS idx_ratings_spot_id ON ratings(spot_id);
CREATE INDEX IF NOT EXISTS idx_ratings_created_at ON ratings(created_at);
