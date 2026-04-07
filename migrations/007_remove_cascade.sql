-- Revert CASCADE DELETE to RESTRICT on signals FKs.
-- Signals must be moved to history before parent (person/spot) deletion.
ALTER TABLE signals DROP CONSTRAINT IF EXISTS signals_person_id_fkey;
ALTER TABLE signals ADD CONSTRAINT signals_person_id_fkey FOREIGN KEY (person_id) REFERENCES persons(id);

ALTER TABLE signals DROP CONSTRAINT IF EXISTS signals_spot_id_fkey;
ALTER TABLE signals ADD CONSTRAINT signals_spot_id_fkey FOREIGN KEY (spot_id) REFERENCES spots(id);
