BEGIN;

ALTER TABLE consent_artifacts ADD COLUMN IF NOT EXISTS request_id UUID REFERENCES consent_requests(id);
CREATE INDEX IF NOT EXISTS consent_artifacts_request_idx ON consent_artifacts(request_id);
CREATE INDEX IF NOT EXISTS consent_artifacts_lookup_idx ON consent_artifacts(user_id, scope, purpose);
CREATE INDEX IF NOT EXISTS consent_requests_recipient_idx ON consent_requests(user_id, created_at);
CREATE INDEX IF NOT EXISTS consent_requests_requester_idx ON consent_requests(requester_id, requester_type, created_at);

ALTER TABLE api_clients ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
ALTER TABLE api_clients ADD COLUMN IF NOT EXISTS description TEXT NOT NULL DEFAULT '';
ALTER TABLE api_clients ADD COLUMN IF NOT EXISTS redirect_uri TEXT NOT NULL DEFAULT '';
ALTER TABLE api_clients ADD COLUMN IF NOT EXISTS secret_version INTEGER NOT NULL DEFAULT 1;

ALTER TABLE audit_logs ADD COLUMN IF NOT EXISTS hash_version INTEGER NOT NULL DEFAULT 1;
CREATE INDEX IF NOT EXISTS audit_logs_chain_idx ON audit_logs(created_at, id);

COMMIT;
