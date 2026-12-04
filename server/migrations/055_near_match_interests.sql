-- "New spot near your place" notifications: only for spots that fit the person's interests, or for all.
ALTER TABLE notification_limits ADD COLUMN IF NOT EXISTS near_match_interests BOOLEAN NOT NULL DEFAULT FALSE;
