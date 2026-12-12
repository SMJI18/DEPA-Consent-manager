# Deployment runbook

## Prepare the environment

Host the React build and the Go API behind HTTPS. The recommended layout serves both from the same origin and proxies `/api/` to the API, removing the prefix. Build the frontend with `VITE_API_URL=/api`. The browser bundle should contain only public configuration.

- Use a supported PostgreSQL release with `uuid-ossp`. Keep the database on a restricted network, use encrypted connections with certificate verification for a remote database, and set its timezone to UTC.
- Provision a migration login that owns the application objects and a runtime login without schema ownership, superuser, role creation, database creation, replication, or bypass-RLS privileges. An optional checkpoint operator can use a separate login with schema usage and `SELECT` on `audit_logs`.
- Set `APP_ENV=production`, the runtime `DATABASE_URL`, explicit HTTPS `CORS_ORIGINS`, `BIND_HOST`, and `PORT`. Generate `JWT_SECRET` and `MAIL_TOKEN_SECRET` independently with `openssl rand -hex 32`. Supply `SMTP_HOST`, `SMTP_PORT`, `SMTP_FROM`, and the SMTP username and password together when needed. Use STARTTLS. Leave the development spool and demo provider disabled.
- Set `TRUSTED_PROXY_CIDRS` to your proxy addresses. The nearest trusted proxy must overwrite `X-Forwarded-For` with the verified client address. Restrict direct API access. If TLS terminates before Nginx, configure its real-IP module only for that trusted ingress. Native runs trust no forwarding headers by default.
- Set `CONSENT_REMINDER_DAYS` between 1 and 90. The default is seven. The worker generates up to 500 notices per sweep. Expired permissions stop authorizing during worker downtime.

Account and client rate counters are per API process. At higher scale, apply shared ingress limits and evaluate whether shared account-level state is required.

## Initialize and migrate

Run setup or upgrade through a migration connection, then apply the runtime grants. Local Compose uses its bootstrap account for migrations and the separate `depa_app` login for the API. Managed environments should provision each login independently.

```sh
DATABASE_URL="$MIGRATION_DATABASE_URL" make db-setup
# For an existing database, back it up and use make db-upgrade instead.
psql "$MIGRATION_DATABASE_URL" -v ON_ERROR_STOP=1 -v app_role=depa_app -f database/runtime-permissions.sql
```

Migration 003 clears verification timestamps matching the legacy account creation timestamp. Those accounts keep their organization, records, password, and role. Users can confirm with a new email code and their existing password or recover through the registered address. Verification and recovery do not approve a pending institution. Configure SMTP before rollout.

Register and verify a dedicated operator account. Assign the system role through the database migration owner using the [README’s SQL](README.md#first-system-administrator). The runtime cannot update user roles.

## Monitor and operate

`GET /health/live` checks the process. `GET /health/ready` checks database connectivity and migration prerequisites. Monitor readiness, API latency and 5xx responses, and recent email failures in Administration. Preserve request correlation IDs. Allow a container grace period longer than the 20-second HTTP drain.

Account email uses PostgreSQL jobs with row locks and bounded retries. A recipient can request a new code after the resend interval. Rotating the separate mail secret invalidates delivery of outstanding codes that have not been sent. SMTP may deliver a duplicate if it accepted mail immediately before a process crash. Codes remain expiring and single use.

Verification obtains row locks over the grant, user, institution, and relevant client state, and rechecks expiry after waiting for the audit lock. The decision applies at that instant. The external provider must check each protected release. Revocation cannot undo an earlier release.

## Checkpoint and recovery

Export a verified checkpoint to private external storage. Run the operator command with an audit-reader connection.

```sh
umask 077
(cd Backend && DATABASE_URL="$AUDIT_DATABASE_URL" go run ./cmd/audit-checkpoint) > checkpoint.json
export AUDIT_CHECKPOINT_HASH="$(jq -r .head_hash checkpoint.json)"
(cd Backend && DATABASE_URL="$AUDIT_DATABASE_URL" go run ./cmd/audit-checkpoint)
```

Store the record count, checked time, and head hash in a separate system with access controls or immutability. The checker requires the trusted head to remain in the chain. Keep previous checkpoints and investigate before replacing a missing one. The chain can still lose records added after its latest checkpoint.

Take periodic encrypted backups and rehearse recovery into a separate database. Pick the expected checkpoint from before the backup or at its transaction point. Backups contain user and authorization data.

```sh
umask 077
pg_dump --format=custom --no-owner --no-acl --file=depa.dump "$BACKUP_DATABASE_URL"
# RECOVERY_DATABASE_URL must point to a new database.
pg_restore --exit-on-error --single-transaction --no-owner --no-acl \
  --dbname="$RECOVERY_DATABASE_URL" depa.dump
psql "$RECOVERY_DATABASE_URL" -v ON_ERROR_STOP=1 -v app_role=depa_app -f database/runtime-permissions.sql
(cd Backend && DATABASE_URL="$RECOVERY_DATABASE_URL" go run ./cmd/audit-checkpoint)
```

Check user, request, grant, and audit row counts, verify the independent checkpoint, and exercise sign-in and consent on the restored environment. Preserve the original database during a failed migration. Roll back the application with its matching schema or restore a compatible snapshot into a replacement database. Account for writes newer than the snapshot before switching traffic.

## Verify before traffic

For local Docker validation, set `DB_PASSWORD`, `RUNTIME_DB_PASSWORD`, and `JWT_SECRET`. Run `docker compose config -q`, `docker compose up --build -d`, and `docker compose ps -a`. Confirm that the migration exited successfully. Check `curl -fsS http://127.0.0.1:8080/health/ready` and `curl -fsS http://127.0.0.1:5173/api/health/ready`. The Compose Nginx configuration resolves the API through Docker’s embedded DNS. If you adapt it for another environment, use the DNS resolver and upstream name for that environment. Register a synthetic account, use the private development spool, and sign in. Restart the services and check persistence. Use the native [smoke workflow](README.md#reference-demo-and-tests) for the full provider and browser suite.

Before routing production traffic, check TLS and proxy forwarding, SMTP delivery, role boundaries, approval and revocation, and the independent audit checkpoint. Use synthetic principals for deployment checks.
