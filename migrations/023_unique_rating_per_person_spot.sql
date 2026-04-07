-- Keep only the latest rating per person+spot pair, then add unique constraint
DELETE FROM ratings r1
USING ratings r2
WHERE r1.person_id = r2.person_id
  AND r1.spot_id = r2.spot_id
  AND r1.created_at < r2.created_at;

CREATE UNIQUE INDEX IF NOT EXISTS idx_ratings_person_spot ON ratings(person_id, spot_id);
