CREATE TABLE IF NOT EXISTS user_types (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

INSERT INTO user_types (id, name) VALUES 
(0, 'Free'), 
(1, 'Business Basic'), 
(2, 'Silver'), 
(3, 'Gold')
ON CONFLICT (id) DO NOTHING;

ALTER TABLE persons ADD CONSTRAINT fk_user_type FOREIGN KEY (user_type) REFERENCES user_types(id);
