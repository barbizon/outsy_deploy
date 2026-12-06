-- The phone's time zone ("Asia/Jerusalem"), so times in notifications read right; empty until the app tells us.
ALTER TABLE push_tokens ADD COLUMN IF NOT EXISTS tz TEXT NOT NULL DEFAULT '';
