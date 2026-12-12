# Consent Manager API

Start in this directory with `go run .` or `go run main.go`. Initialize or upgrade PostgreSQL using the root Makefile first. The API reads `DATABASE_URL` or the five `DB_*` settings in [.env.example](.env.example). It loads `.env` only for values absent from the environment.

- `JWT_SECRET` must contain at least 32 characters. Reissue client tokens and sign in again after the upgrade.
- `BIND_HOST` defaults to loopback. If a deployment changes the binding, place the API behind TLS. Use a separate PostgreSQL runtime role and apply [runtime permissions](../database/runtime-permissions.sql) with `psql … -v app_role=depa_app -f database/runtime-permissions.sql`.
- `PORT` defaults to 8080. Set `CORS_ORIGINS` to explicit browser origins.
- `APP_ENV=development` and a private `DEV_EMAIL_DIR` enable private file delivery for verification and password recovery. For SMTP, set `SMTP_HOST`, `SMTP_PORT`, and `SMTP_FROM`, and add `SMTP_USERNAME` and `SMTP_PASSWORD` if required. The SMTP mailer requires STARTTLS. Production also requires a separate `MAIL_TOKEN_SECRET`.
- `TEST_DATABASE_URL` enables integration tests against a dedicated database initialized with all migrations.
- `WEBHOOK_ALLOWED_HOSTS` lists permitted HTTPS webhook hosts. `AUDIT_CHECKPOINT_HASH` holds a previously verified head stored independently of PostgreSQL.

The new consent and audit APIs retain the usual JSON envelope with `success` and `data`. User endpoints accept an opaque Bearer session. Client-authenticated verification uses the short-lived token from `POST /auth/token`. A `200` verification can contain `allowed: false`, which is explicitly stored as a denied authorization decision. Legacy healthcare and education record exports remain administrator-only. Recipient authorization uses the canonical consent request and grant routes.

Audit JSON and CSV are scoped to the principal, institution, or system role. Legacy request and response bodies are omitted from normal audit responses. Historical rows keep their original data and hashes. If a pre-hardening deployment captured signup passwords in audit rows, handle those accounts and backups under your credential and retention procedures.

The local API reference and generated Postman collection are served under `/api/docs/`. SMTP, outbound webhook infrastructure, and regulatory assessment are deployment concerns. External push and SMS transports require providers.

For startup readiness, production variables, checkpoints, and disaster recovery, see [deployment and recovery](../DEPLOYMENT.md).
