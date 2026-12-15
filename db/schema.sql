-- Postgres schema for consentd. Your task: implement store.Store against this.
CREATE TABLE IF NOT EXISTS policies (
    id            TEXT PRIMARY KEY,
    region        TEXT NOT NULL DEFAULT '*',
    data_category TEXT NOT NULL DEFAULT '*',
    purpose       TEXT NOT NULL DEFAULT '*',
    effect        TEXT NOT NULL CHECK (effect IN ('allow','deny','require_consent')),
    priority      INT  NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS consents (
    user_id    TEXT NOT NULL,
    purpose    TEXT NOT NULL,
    granted    BOOLEAN NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, purpose)
);

-- Every decision, so you can answer "why did the system do that?" later.
CREATE TABLE IF NOT EXISTS decisions (
    id         BIGSERIAL PRIMARY KEY,
    user_id    TEXT NOT NULL,
    request    JSONB NOT NULL,
    allowed    BOOLEAN NOT NULL,
    reason     TEXT NOT NULL,
    trace      JSONB NOT NULL,
    decided_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS decisions_user_idx ON decisions (user_id, decided_at DESC);
