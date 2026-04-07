CREATE EXTENSION IF NOT EXISTS pgcrypto;

ALTER TABLE persons ADD COLUMN IF NOT EXISTS phone_hash TEXT;
ALTER TABLE persons ADD COLUMN IF NOT EXISTS phone_protected BOOLEAN NOT NULL DEFAULT false;

-- Backfill hash for all existing persons
UPDATE persons SET phone_hash = encode(digest(phone, 'sha256'), 'hex') WHERE phone_hash IS NULL;

ALTER TABLE persons ALTER COLUMN phone_hash SET NOT NULL;

-- Swap unique index to use hash instead of plaintext
DROP INDEX IF EXISTS idx_persons_unique_phone_email;
CREATE UNIQUE INDEX idx_persons_unique_phone_hash_email ON persons(phone_hash, email);
