# DEPA Consent Manager

A DEPA-aligned reference implementation for recording and verifying narrowly scoped data access. Institutions request fields for a stated purpose. Recipients choose exactly which fields to approve, inspect who can access them, and suspend or withdraw access. Providers verify the current permission before releasing protected data.

![Institution overview with live consent request counts and decisions](docs/screenshots/institution-overview.png)

## Architecture and roles

The React/Vite workspace calls a modular Go/Gin API. PostgreSQL holds users, institutions, requests, grants, sessions, audit records, and notifications. The optional Go education provider is a separate process that holds synthetic data.

```mermaid
flowchart LR
    Workspace["React workspace"] --> API["Go consent API"]
    API --> DB[("PostgreSQL")]
    API --> Mail["Queued account email and scheduled reminders"]
    Client["Synthetic education provider"] --> API
    Client --> Records["Synthetic education record"]
```

- **Recipient** reviews their own requests, approves individual fields, and suspends, resumes, or revokes their own grants. They can view receipts, inspect authorization history, and export their own consent records.
- **Institution administrator** manages their organization’s data catalog, sends requests, and sees its own decisions and verification activity. A preview shows the fields, operations, duration, and policy before the request is sent. Renewal creates a new pending decision.
- **System administrator** reviews institution applications, manages registered clients, and verifies platform audit integrity. Consent decisions belong to the recipient.
- **API client** exchanges its credentials for a short-lived token with a consent-verification scope. Client token issuance alone grants access to zero fields.

```mermaid
sequenceDiagram
    participant I as Institution
    participant C as Consent API
    participant R as Recipient
    participant P as Education provider
    I->>C: Request fields, purpose, operations, deadline, and duration
    C-->>R: Persist notification and pending request
    R->>C: Approve selected fields
    Note over C: Commit decision, grants, and audit atomically
    P->>C: Authenticate and verify requested field
    C-->>P: Allow or deny with reason code
    R->>C: Suspend or revoke
    P->>C: Verify on the next access
    C-->>P: Deny if no active matching grant
```

A review deadline controls when a request can be decided. A grant validity period begins on approval. Approval, rejection, and revocation preserve their history. The API checks expiry on every verification and derives effective grant state from PostgreSQL. Revocation controls future authorization checks. Data a provider already received remains under that provider’s control.

## Native setup

Use Go 1.26 or newer with supported security patches, Node.js 22.13 or newer on the 22 LTS line, npm, PostgreSQL with `uuid-ossp`, `psql`, `make`, and `openssl`.

Run the setup commands from the repository root.

1. Create a PostgreSQL database and login role that can initialize the schema. Pass the connection URL to the setup command.

   ```sh
   DATABASE_URL='postgres://depa@127.0.0.1:5432/depa?sslmode=disable' make db-setup
   ```

   Replace the role, host, port, and database with your configuration. For an existing initialized database, take a backup and use `make db-upgrade`. A unique case-insensitive email index is added during upgrade. If existing accounts collide, resolve them as part of the migration after checking account ownership. Request fresh consent for older grants that lack an originating request before using them for client verification.

2. Copy [Backend/.env.example](Backend/.env.example) to `Backend/.env` if you need local settings. Set your database credentials and generate a signing key using `openssl rand -hex 32`. In a deployment, set SMTP configuration for email verification. For local testing, configure a private mail spool.

   ```sh
   mkdir -p .local/mail
   chmod 700 .local/mail
   export APP_ENV=development
   export DEV_EMAIL_DIR="$PWD/.local/mail"
   export JWT_SECRET="$(openssl rand -hex 32)"
   make api
   ```

   Fill the database settings in `Backend/.env` before `make api`, or supply a private `DATABASE_URL` with the URL-encoded password. Verification codes are delivered to the private spool only when both development settings are enabled. Read the code for your test address and enter it with the registration password. Spool files and local configuration are ignored by Git.

3. In another terminal, install and run the frontend. The native API defaults to port 8080. If you need a different API origin, copy [the frontend template](frontend/.env.example) to `frontend/.env` and update `VITE_API_URL` there.

   ```sh
   npm ci --prefix frontend
   make frontend
   ```

   Open [the workspace](http://localhost:5173).

Keep credentials in the backend environment. Vite settings can appear in the browser build. Use separate browser sessions for the institution administrator and recipient when testing the consent workflow.

### First system administrator

Register and verify a dedicated account, then have the database operator assign the system role. Replace the example email with the address used at registration, then sign in again.

```sql
UPDATE users
SET user_type = 'system_admin'
WHERE email = 'operator@example.org' AND email_verified_at IS NOT NULL;
```

### Docker Compose

```sh
export DB_PASSWORD="$(openssl rand -hex 24)"
export RUNTIME_DB_PASSWORD="$(openssl rand -hex 24)"
export JWT_SECRET="$(openssl rand -hex 32)"
docker compose up --build
```

Compose keeps a database volume, migrates using a bootstrap login, provisions a restricted runtime login, and exposes the frontend and API on loopback. To retrieve development mail, run `docker compose exec api ls /var/depa/mail`, then `docker compose exec api cat /var/depa/mail/<message-file>`. Keep the same database password for an existing Compose volume. Use the separate `provider` profile only after configuring its registered client, provider key, and synthetic principal.

## Reference demo and tests

Create a **disposable** local test database ending in `_test` or `_demo`. The smoke runner starts the API, frontend, development mail spool and education provider. It uses synthetic accounts to check authorization decisions, grant transitions, audit, notifications, receipts and sign-out.

```sh
# Use a local PostgreSQL bootstrap account that can provision the test role.
export TEST_DATABASE_URL='postgres://depa@127.0.0.1:5432/depa_test?sslmode=disable'
DATABASE_URL="$TEST_DATABASE_URL" make db-setup
export RUNTIME_DB_PASSWORD="$(openssl rand -hex 24)"
psql "$TEST_DATABASE_URL" -v ON_ERROR_STOP=1 -v app_role=depa_app -f database/provision-runtime.sql
export TEST_RUNTIME_DATABASE_URL="postgres://depa_app:${RUNTIME_DB_PASSWORD}@127.0.0.1:5432/depa_test?sslmode=disable"
export DEMO_DATABASE_URL="$TEST_RUNTIME_DATABASE_URL"
export DEMO_SETUP_DATABASE_URL="$TEST_DATABASE_URL"
npm ci --prefix frontend
(cd frontend && npx playwright-core install chromium)
make smoke
make test
make lint
make build
```

If a local test cluster already has a `depa_app` login, reuse its password or use a separate cluster before provisioning it. Replace the host, port, database, and bootstrap credentials in the example as needed. Add any database password to the connection URL in URL-encoded form. To use an installed Chrome, set `CHROME_BINARY` to its executable. The smoke workflow uses ports 5173, 18080, 18081, and 18082. Browser screenshots are saved under `frontend/test-results/`. To run the smoke test without launching a browser, run `DEMO_SKIP_BROWSER=1 make smoke`. The optional `APP_ENV=development DATABASE_URL=… make db-demo` creates synthetic scenario rows without usable sign-in credentials.

## API and operations

The API serves a local HTML reference at `/api/docs/`, the [OpenAPI specification](Backend/docs/openapi.yaml) at `/api/docs/openapi.json`, and a Postman collection with example requests at `/api/docs/postman-collection.json`. Client integrations use `POST /auth/token` followed by `POST /verify`. Treat verification failures or unavailable responses as a denial. Store client credentials in the provider, outside browser builds.

User sessions use opaque, server-revocable tokens with hashed storage. Client JWTs expire after ten minutes and use a distinct issuer/audience and credential generation. Credential rotation and client status changes invalidate previous tokens. Role and account status are checked by the API.

Consent mutations, grant transitions, and authorization decisions write **tamper-evident** SHA-256 audit records within the same database transaction. Use a migration owner and a separate runtime role for deployed PostgreSQL. The [runtime role grants](database/runtime-permissions.sql) restricts the runtime role to inserting and reading audit rows. To verify against an independent anchor, store a verified head hash outside the database and set `AUDIT_CHECKPOINT_HASH` to that value. Use the checkpoint command and rollout procedure in the [deployment runbook](DEPLOYMENT.md). Authorization history records decisions, while data transfers remain the provider’s responsibility.

## Workspace preview

See the [recipient privacy dashboard](docs/screenshots/privacy-mobile.png), [mobile review](docs/screenshots/request-review-mobile.png), [account security](docs/screenshots/account-security.png), [integration examples](docs/screenshots/developer-integration.png), and [audit verification](docs/screenshots/audit.png).

## Scope and limitations

- The reference provider holds synthetic records. It does not connect to a real EHR, hospital, university, or LMS.
- In-app notifications use polling. The database-backed worker schedules reminders for offline users. Production account email requires SMTP with STARTTLS. External webhook delivery requires configured destinations.
- Historical consent timestamps retain their UTC interpretation. Existing users backfilled by the earlier verification migration can confirm ownership with their registered email. The [migration procedure](DEPLOYMENT.md#initialize-and-migrate) describes the rollout.
- A hash chain without an independent recent checkpoint cannot prove that its latest records were retained. This project does not provision immutable external storage.
- Deployment requires owner review. See the [engineering changes](docs/IMPROVEMENT_REPORT.md), [release QA report](docs/FINAL_QA_REPORT.md), [measured performance](BENCHMARKS.md), [security reporting](SECURITY.md), and [backend configuration](Backend/README.md). A license requires repository-owner approval.

`PROJECT_DOCUMENTATION.md` and `COMPLETE_WEBSITE_WORKFLOW.md` are historical prototype notes. Use this README and the API specification for current behavior.
