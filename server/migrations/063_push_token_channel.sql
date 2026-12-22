-- The notification sound chosen on this phone: the Android channel its notifications go to.
ALTER TABLE push_tokens ADD COLUMN IF NOT EXISTS channel TEXT NOT NULL DEFAULT 'default';
