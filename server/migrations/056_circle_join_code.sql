-- A short code the host shares; whoever types it joins the circle.
ALTER TABLE circles ADD COLUMN IF NOT EXISTS join_code TEXT NOT NULL DEFAULT upper(substr(md5(random()::text), 1, 6));
CREATE UNIQUE INDEX IF NOT EXISTS circles_join_code_idx ON circles (join_code);
