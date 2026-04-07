-- Composite partial index for active signals lookup by person
CREATE INDEX IF NOT EXISTS idx_signals_person_active_expires
  ON signals(person_id, active, expires_at)
  WHERE active = true;
