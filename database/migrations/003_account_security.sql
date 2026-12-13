BEGIN;

-- Migration 002 previously wrote the exact creation timestamp for historical
-- accounts. Require email confirmation for those accounts using their existing login.
DO $$
BEGIN
    IF to_regclass('public.password_resets') IS NULL THEN
        UPDATE users SET email_verified_at = NULL
        WHERE email_verified_at = created_at AT TIME ZONE 'UTC';
        DELETE FROM user_sessions s USING users u WHERE s.user_id = u.id AND u.email_verified_at IS NULL;
    END IF;
END $$;

ALTER TABLE user_sessions ADD COLUMN IF NOT EXISTS id UUID NOT NULL DEFAULT uuid_generate_v4();
CREATE UNIQUE INDEX IF NOT EXISTS user_sessions_public_id_idx ON user_sessions(id);
ALTER TABLE email_verifications ADD COLUMN IF NOT EXISTS issued_at TIMESTAMPTZ NOT NULL DEFAULT now();

CREATE TABLE IF NOT EXISTS password_resets (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    token_hash BYTEA NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    issued_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS account_mail_jobs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('verify_email', 'reset_password')),
    nonce BYTEA CHECK (nonce IS NULL OR octet_length(nonce) = 32),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed', 'superseded')),
    attempts INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS account_mail_pending_idx ON account_mail_jobs(next_attempt_at, id) WHERE status = 'pending';
CREATE INDEX IF NOT EXISTS consent_grants_reminder_idx ON consent_artifacts(valid_to) WHERE status IN ('active','suspended') AND valid_to IS NOT NULL;
CREATE INDEX IF NOT EXISTS consent_requests_reminder_idx ON consent_requests(expires_at) WHERE status IN ('pending','expired') AND expires_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS data_assets_catalog_idx ON data_assets(org_id, asset_key);
CREATE INDEX IF NOT EXISTS audit_verified_target_idx ON audit_logs(target_id, created_at DESC) WHERE action='consent_verified';
CREATE INDEX IF NOT EXISTS audit_verified_subject_idx ON audit_logs((details->>'user_id'), created_at DESC, id DESC) WHERE action='consent_verified';
CREATE INDEX IF NOT EXISTS audit_request_timeline_idx ON audit_logs((details->>'request_id'), created_at DESC);
CREATE INDEX IF NOT EXISTS consent_grants_user_page_idx ON consent_artifacts(user_id,created_at DESC,id DESC);
CREATE INDEX IF NOT EXISTS organizations_status_page_idx ON organizations(status,created_at,id);
CREATE INDEX IF NOT EXISTS clients_status_page_idx ON api_clients(status,created_at DESC,id DESC);

COMMIT;
