-- The name a person gives a favourite place ("Gym"); empty: no name.
ALTER TABLE my_places ADD COLUMN IF NOT EXISTS label TEXT NOT NULL DEFAULT '';
