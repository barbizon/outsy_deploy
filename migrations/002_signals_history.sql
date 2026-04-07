CREATE TABLE IF NOT EXISTS signals_history (
    id UUID PRIMARY KEY,
    person_id UUID NOT NULL REFERENCES persons(id),
    spot_id UUID NOT NULL REFERENCES spots(id),
    location GEOGRAPHY(POINT, 4326) NOT NULL,
    message TEXT NOT NULL DEFAULT '',
    duration_minutes INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    reason TEXT NOT NULL,  -- 'expired' or 'cancelled'
    moved_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_signals_history_person_id ON signals_history(person_id);
CREATE INDEX IF NOT EXISTS idx_signals_history_spot_id ON signals_history(spot_id);
CREATE INDEX IF NOT EXISTS idx_signals_history_moved_at ON signals_history(moved_at);
