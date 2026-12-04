-- How often people are notified; one row, edited in the console (System → Notifications).
CREATE TABLE IF NOT EXISTS notification_limits (
    only_row             BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (only_row),
    invite_quiet_minutes INT NOT NULL DEFAULT 10,
    new_spot_daily       INT NOT NULL DEFAULT 10,
    near_place_daily     INT NOT NULL DEFAULT 5,
    pulse_quiet_minutes  INT NOT NULL DEFAULT 10
);
INSERT INTO notification_limits DEFAULT VALUES ON CONFLICT DO NOTHING;
