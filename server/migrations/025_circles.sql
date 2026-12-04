CREATE TABLE IF NOT EXISTS circles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS circle_members (
    circle_id UUID NOT NULL REFERENCES circles(id) ON DELETE CASCADE,
    person_id UUID NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (circle_id, person_id)
);

CREATE INDEX IF NOT EXISTS idx_circle_members_person_id ON circle_members(person_id);

CREATE TABLE IF NOT EXISTS spot_circles (
    spot_id UUID NOT NULL REFERENCES spots(id) ON DELETE CASCADE,
    circle_id UUID NOT NULL REFERENCES circles(id) ON DELETE CASCADE,
    PRIMARY KEY (spot_id, circle_id)
);

ALTER TABLE spots ADD COLUMN IF NOT EXISTS owner_id UUID REFERENCES persons(id) ON DELETE SET NULL;
ALTER TABLE spots ADD COLUMN IF NOT EXISTS is_private BOOLEAN NOT NULL DEFAULT false;

-- Migrate existing spots to have owner_id if possible (not possible for old anonymous spots)
-- Add index for owner_id and is_private
CREATE INDEX IF NOT EXISTS idx_spots_owner_id ON spots(owner_id);
CREATE INDEX IF NOT EXISTS idx_spots_is_private ON spots(is_private) WHERE is_private = true;
