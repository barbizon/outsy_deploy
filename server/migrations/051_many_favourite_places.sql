-- A person can keep several favourite places; home and work stay one each.
ALTER TABLE my_places ADD COLUMN IF NOT EXISTS id UUID NOT NULL DEFAULT gen_random_uuid();
ALTER TABLE my_places DROP CONSTRAINT IF EXISTS my_places_pkey;
ALTER TABLE my_places ADD PRIMARY KEY (id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_my_places_one_home_work ON my_places (person_id, kind) WHERE kind IN ('home', 'work');
CREATE INDEX IF NOT EXISTS idx_my_places_person ON my_places (person_id);
