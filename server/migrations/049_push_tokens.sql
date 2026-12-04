-- Phones that can receive push notifications (Firebase tokens), one row per phone.
-- A phone that logs in as someone else moves to that person. lang is the app's language on that phone.
CREATE TABLE IF NOT EXISTS push_tokens (
    token      TEXT PRIMARY KEY,
    person_id  UUID NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    lang       TEXT NOT NULL DEFAULT 'en',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_push_tokens_person ON push_tokens(person_id);

-- Notification kinds the person turned off in Settings ('pulse', 'spot_change', 'circle_spot', 'reminder').
ALTER TABLE persons ADD COLUMN IF NOT EXISTS push_off TEXT[] NOT NULL DEFAULT '{}';
