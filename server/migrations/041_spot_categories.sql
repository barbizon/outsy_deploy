-- Store spot categories in their own column instead of an "Interests: a, b" prefix in message.
ALTER TABLE spots ADD COLUMN IF NOT EXISTS categories TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE spots_history ADD COLUMN IF NOT EXISTS categories TEXT[] NOT NULL DEFAULT '{}';

-- Backfill categories from the message prefix (ids up to the first blank line or end of string)
-- and strip the prefix together with the following blank line from message.
UPDATE spots SET
    categories = ARRAY(
        SELECT btrim(c)
        FROM unnest(string_to_array((regexp_match(message, '^Interests: (.*?)(?:\n\n|$)'))[1], ',')) AS c
        WHERE btrim(c) <> ''
    ),
    message = regexp_replace(message, '^Interests: .*?(?:\n\n|$)', '')
WHERE message LIKE 'Interests: %';

UPDATE spots_history SET
    categories = ARRAY(
        SELECT btrim(c)
        FROM unnest(string_to_array((regexp_match(message, '^Interests: (.*?)(?:\n\n|$)'))[1], ',')) AS c
        WHERE btrim(c) <> ''
    ),
    message = regexp_replace(message, '^Interests: .*?(?:\n\n|$)', '')
WHERE message LIKE 'Interests: %';
