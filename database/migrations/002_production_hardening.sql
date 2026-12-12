BEGIN;

ALTER TABLE users ADD COLUMN IF NOT EXISTS email_verified_at TIMESTAMPTZ;
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conrelid = 'users'::regclass AND conname = 'users_verified_accounts') THEN
        ALTER TABLE users ADD CONSTRAINT users_verified_accounts CHECK (email_verified_at IS NULL OR email_verified_at >= created_at AT TIME ZONE 'UTC');
    END IF;
END $$;
CREATE UNIQUE INDEX IF NOT EXISTS users_email_casefold_idx ON users (lower(email));

CREATE TABLE IF NOT EXISTS user_sessions (
    token_hash BYTEA PRIMARY KEY CHECK (octet_length(token_hash) = 32),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    CHECK (expires_at > created_at)
);
CREATE INDEX IF NOT EXISTS user_sessions_user_idx ON user_sessions(user_id);
CREATE INDEX IF NOT EXISTS user_sessions_expiry_idx ON user_sessions(expires_at);

CREATE TABLE IF NOT EXISTS email_verifications (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    token_hash BYTEA NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    expires_at TIMESTAMPTZ NOT NULL
);
ALTER TABLE consent_requests ADD COLUMN IF NOT EXISTS validity_days INTEGER CHECK (validity_days BETWEEN 1 AND 365);
ALTER TABLE consent_requests ADD COLUMN IF NOT EXISTS renewal_of UUID REFERENCES consent_requests(id);
CREATE INDEX IF NOT EXISTS consent_requests_renewal_idx ON consent_requests(renewal_of);
ALTER TABLE consent_artifacts ADD COLUMN IF NOT EXISTS state_changed_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS audit_logs_org_idx ON audit_logs ((details->>'organization_id'), created_at DESC);
CREATE INDEX IF NOT EXISTS audit_logs_subject_idx ON audit_logs ((details->>'user_id'), created_at DESC);
CREATE INDEX IF NOT EXISTS audit_logs_actor_idx ON audit_logs (actor, created_at DESC);

ALTER TABLE notifications ADD COLUMN IF NOT EXISTS deduplication_key TEXT;
CREATE UNIQUE INDEX IF NOT EXISTS notifications_dedupe_idx ON notifications(recipient_id, deduplication_key);
CREATE INDEX IF NOT EXISTS notifications_inbox_idx ON notifications(recipient_id, created_at DESC) WHERE type = 'in_app' AND recipient_type = 'user';

CREATE OR REPLACE FUNCTION discard_inactive_sessions() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM user_sessions WHERE user_id = NEW.id;
    RETURN NEW;
END;
$$;
DROP TRIGGER IF EXISTS users_discard_inactive_sessions ON users;
CREATE TRIGGER users_discard_inactive_sessions
AFTER UPDATE OF status ON users
FOR EACH ROW WHEN (OLD.status IS DISTINCT FROM NEW.status AND NEW.status <> 'active')
EXECUTE FUNCTION discard_inactive_sessions();

COMMIT;
