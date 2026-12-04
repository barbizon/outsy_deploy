-- Where a service instance (a campaign) applies: a country (ISO code) and optionally one of its cities.
-- Empty country: everywhere. Empty city: the whole country.
ALTER TABLE user_service_instances ADD COLUMN IF NOT EXISTS country TEXT NOT NULL DEFAULT '';
ALTER TABLE user_service_instances ADD COLUMN IF NOT EXISTS city TEXT NOT NULL DEFAULT '';
