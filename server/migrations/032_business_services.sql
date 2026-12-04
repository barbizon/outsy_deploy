CREATE TABLE IF NOT EXISTS business_services (
    id SERIAL PRIMARY KEY,
    key TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT,
    name_translated JSONB DEFAULT '{}'::jsonb,
    description_translated JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS user_type_services (
    user_type_id INTEGER NOT NULL REFERENCES user_types(id) ON DELETE CASCADE,
    service_id INTEGER NOT NULL REFERENCES business_services(id) ON DELETE CASCADE,
    PRIMARY KEY (user_type_id, service_id)
);
