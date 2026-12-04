-- Prevent duplicate registrations with same phone+email
CREATE UNIQUE INDEX IF NOT EXISTS idx_spots_unique_phone_email ON spots(phone, email);
CREATE UNIQUE INDEX IF NOT EXISTS idx_persons_unique_phone_email ON persons(phone, email);
