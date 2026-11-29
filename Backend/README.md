# Consent Manager API

Start from this directory with `go run .`. The API expects PostgreSQL and a signing secret of at least 32 characters. It reads `DATABASE_URL` first and can also read `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, and `DB_NAME`. It loads `.env` as a fallback for variables absent from the process environment.

| Setting | Purpose |
| --- | --- |
| `JWT_SECRET` | Secret used to sign user and client tokens |
| `BIND_HOST` | Defaults to loopback. For a container use `0.0.0.0` behind a TLS reverse proxy |
| `PORT` | Defaults to 8080 |
| `CORS_ORIGINS` | Comma-separated browser origins. Defaults to local Vite origins |
| `TEST_DATABASE_URL` | Enables integration tests against a separate disposable database |

Bearer tokens for users and API clients have separate scopes. User roles are resolved from the database. An institution can submit requests for fields in its own catalog, and only the recipient can decide or revoke grants. The verification endpoint authorizes only matching, active, unexpired grants connected to that organization or client.

The audit API hides legacy request and response bodies. Existing audit rows retain their original data and integrity hashes. If earlier deployments stored signup passwords in those rows, treat the database records and backups as sensitive, rotate the affected credentials, and handle cleanup under your retention policy.

Healthcare and education records, webhook delivery, and reporting APIs are separate from the browser workflow. Independent compliance assessments are required. SMS and push delivery need providers. A consent-string encoder must be registered to emit an IAB consent string. Set `WEBHOOK_ALLOWED_HOSTS` to a comma-separated list of approved HTTPS destination hostnames to enable outbound webhooks. Set `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, and `SMTP_FROM` to configure email. Outbound integrations require deployment configuration and independent verification.
