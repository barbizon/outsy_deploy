-- The host's note to everyone coming ("We moved to the north gate"). A new note replaces the old one.
ALTER TABLE spots ADD COLUMN IF NOT EXISTS host_note TEXT NOT NULL DEFAULT '';
