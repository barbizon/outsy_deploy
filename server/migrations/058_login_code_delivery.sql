-- How login codes reach people; one row, edited in the console (System → Login codes).
-- method: '' follows the server's LOGIN_CODE_DELIVERY setting, 'app' hands the code to the app,
-- 'script' sends an email through a Google Apps Script web app, 'smtp' sends through the mail server.
CREATE TABLE IF NOT EXISTS login_code_delivery (
    only_row   BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (only_row),
    method     TEXT NOT NULL DEFAULT '',
    script_url TEXT NOT NULL DEFAULT '',
    script_key TEXT NOT NULL DEFAULT ''
);
INSERT INTO login_code_delivery DEFAULT VALUES ON CONFLICT DO NOTHING;
