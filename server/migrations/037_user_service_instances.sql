CREATE TABLE IF NOT EXISTS user_service_instances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
    service_key TEXT NOT NULL,
    user_config JSONB NOT NULL DEFAULT '{}',
    from_date DATE NOT NULL,
    to_date DATE NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_service_instances_user_id ON user_service_instances(user_id);
CREATE INDEX IF NOT EXISTS idx_user_service_instances_service_key ON user_service_instances(service_key);
