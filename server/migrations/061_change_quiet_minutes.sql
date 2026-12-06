-- How long the people going to a spot hear nothing more after a change by the host.
ALTER TABLE notification_limits ADD COLUMN IF NOT EXISTS change_quiet_minutes INT NOT NULL DEFAULT 5;
