ALTER TABLE business_services ADD COLUMN IF NOT EXISTS service_config JSONB;

CREATE TABLE IF NOT EXISTS user_services (
    user_id UUID NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    service_id INTEGER NOT NULL REFERENCES business_services(id) ON DELETE CASCADE,
    config JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (user_id, service_id)
);
