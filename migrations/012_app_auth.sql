-- Verification code fields on spots
ALTER TABLE spots ADD COLUMN IF NOT EXISTS verify_code_hash TEXT;
ALTER TABLE spots ADD COLUMN IF NOT EXISTS verify_code_expires TIMESTAMPTZ;

-- Verification code fields on persons
ALTER TABLE persons ADD COLUMN IF NOT EXISTS verify_code_hash TEXT;
ALTER TABLE persons ADD COLUMN IF NOT EXISTS verify_code_expires TIMESTAMPTZ;

-- App API tokens
CREATE TABLE IF NOT EXISTS app_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    token TEXT NOT NULL UNIQUE,
    entity_type TEXT NOT NULL CHECK (entity_type IN ('spot', 'person')),
    entity_id UUID NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_app_tokens_token ON app_tokens(token);
