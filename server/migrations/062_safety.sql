-- 18+ and Terms acceptance. The birth date itself is not kept.
ALTER TABLE persons ADD COLUMN IF NOT EXISTS adult_at TIMESTAMPTZ;
ALTER TABLE persons ADD COLUMN IF NOT EXISTS terms_version INTEGER NOT NULL DEFAULT 0;
ALTER TABLE persons ADD COLUMN IF NOT EXISTS terms_at TIMESTAMPTZ;

-- A new photo waits here until the team approves it.
ALTER TABLE persons ADD COLUMN IF NOT EXISTS pending_photo_url TEXT NOT NULL DEFAULT '';
ALTER TABLE spots ADD COLUMN IF NOT EXISTS pending_photo_url TEXT NOT NULL DEFAULT '';

-- held: only the host sees the spot until the team reviews it.
-- unannounced: held since it was dropped, so invites and "new spot nearby" go out on approval.
ALTER TABLE spots ADD COLUMN IF NOT EXISTS held BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE spots ADD COLUMN IF NOT EXISTS unannounced BOOLEAN NOT NULL DEFAULT false;

-- What the team has to look at. kind: 'user' a person reported it, 'check' our word check found it,
-- 'photo' a new photo to approve. The copy of the content stays when the spot or the account is deleted.
CREATE TABLE IF NOT EXISTS reports (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kind          TEXT NOT NULL,
    reason        TEXT NOT NULL,
    urgent        BOOLEAN NOT NULL DEFAULT false,
    reporter_id   UUID REFERENCES persons(id) ON DELETE SET NULL,
    spot_id       UUID REFERENCES spots(id) ON DELETE SET NULL,
    person_id     UUID REFERENCES persons(id) ON DELETE SET NULL,
    spot_title    TEXT NOT NULL DEFAULT '',
    person_name   TEXT NOT NULL DEFAULT '',
    content       TEXT NOT NULL DEFAULT '',
    photo_url     TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    outcome       TEXT NOT NULL DEFAULT '',
    handled_by    TEXT NOT NULL DEFAULT '',
    handled_at    TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS reports_open_idx ON reports (urgent DESC, created_at) WHERE handled_at IS NULL;
CREATE INDEX IF NOT EXISTS reports_spot_idx ON reports (spot_id);
CREATE INDEX IF NOT EXISTS reports_person_idx ON reports (person_id);

-- One row, edited in the console (System, Safety). Words: one per line, * at the end matches any ending.
CREATE TABLE IF NOT EXISTS safety_settings (
    only_row      BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (only_row),
    refuse_words  TEXT NOT NULL,
    review_words  TEXT NOT NULL,
    hide_after    INTEGER NOT NULL DEFAULT 3,
    alert_email   TEXT NOT NULL DEFAULT '',
    require_terms BOOLEAN NOT NULL DEFAULT false
);
INSERT INTO safety_settings (refuse_words, review_words) VALUES (
'child porn
escort service
sex for money
paid sex
buy cocaine
sell cocaine
cocaine for sale
selling weed
weed for sale
buy guns
guns for sale
סקס בתשלום
שירותי מין
שירותי ליווי
נשק למכירה
פורנו ילדים
секс за деньги
интим услуги
эскорт
продам кокаин
купить кокаин
детское порно
продам оружие
sesso a pagamento
servizi sessuali
vendo cocaina
pedopornografia
vendo armi',
'cocaine
mdma
ecstasy
heroin
meth
weed
cannabis
drugs
gun
guns
weapon*
escort
sex
nude*
naked
porn*
underage
teens only
kids only
casino
gambling
send money
pay in advance
prepay*
crypto
bitcoin
investment
paypal
revenge
fight club
קוקאין
סמים
גראס
קנאביס
נשק
אקדח
סקס
עירום
פורנו
קטינים
ליווי
קזינו
הימורים
ביט
פייבוקס
תשלום מראש
קריפטו
ביטקוין
השקעה
кокаин*
наркот*
марихуан*
оружие
пистолет
секс
порно
голые
несовершеннолетн*
казино
предоплата
переведи деньги
крипта
биткоин
инвестиц*
cocaina
droga
droghe
marijuana
erba da fumare
arma
armi
pistola
sesso
porno
nudi
minorenni
gioco d''azzardo
pagamento anticipato
bonifico
criptovalut*
investimento'
) ON CONFLICT DO NOTHING;
