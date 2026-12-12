# Final engineering sprint

Work is on `feature/production-hardening`. The changes are available in the working tree. The existing database, local environment files, report, and Git history were preserved.

## Baseline audit

The existing Go suite, frontend lint and build, and native provider and Chrome smoke workflow passed on a disposable database. The baseline walkthrough and source review exposed several gaps despite those passing checks. Missing approval fields selected every requested field. Expired grants could be overwritten with a revoked status. Verification read mutable authorization state before committing its audit record. Compose ran the API as the migration owner. Browser accounts had no recovery or session view, and offline recipients depended on an inbox read to receive expiry notices. The React workspace already provided the main consent flow and was retained.

## Consent and privacy

- Approval now requires a nonempty explicit field list. The recipient controls the decision. Duplicate fields are deduplicated, unrequested and foreign catalog fields are rejected, and request locking and atomic grant creation prevent repeated approvals from issuing duplicates.
- Grant transitions preserve expiry and revoke finality. Requests and counts use effective state. Institution suspension closes existing institution sessions and disables client authorization. Publication of a renewal creates a new request and preserves the original decision.
- Verification takes shared locks on the decision records and checks expiry again after the audit lock. The response applies to the authorization decision at that time. The provider owns data release and rechecks on every protected operation. The separate education service caches short-lived authentication tokens and fails closed when authentication or verification is unavailable.
- The dashboard groups permissions by actual institution identity, shows expiration and the last successful verification, and links to receipts. Authorization history describes checks and includes scoped grant-state details for the principal. The JSON export includes the principal’s requests, grants, receipts and authorization history.
- Institutions preview the recipient-facing scope before submission. High-sensitivity fields require a justification, read-only access, and at most 30 days. Existing institution catalogs supply labels and sensitivity. The server validates the same constraints at preview and creation.

## Account security, operations, and data

- Email ownership, recovery, password changes and session revocation have browser workflows. Recovery uses a short-lived, single-use digest and a generic request response. A durable mail job stores a nonce, with regenerating a code requiring the separate server-held mail key. Password changes and resets invalidate sessions. Accounts marked verified solely by the old migration can verify using their existing password or recover through their registered address.
- Mail jobs retry with bounded attempts and show terminal failures. The reminder worker persists grant expiry, pending deadlines, expired requests and renewal reminders without waiting for users to sign in. Its deduplication key is enforced by PostgreSQL. Inbox state, read filters, mark-all and links use real records.
- PostgreSQL runtime grants exclude audit updates, deletes, truncation, schema changes, account role updates, and scope updates on existing grants. The Compose API uses the restricted role. Native production startup checks privilege restrictions. Migrations retain existing rows and add the job, credential, session and reminder indexes.
- Operator checkpoint tooling verifies the existing chain and exports the verified head. Recording the checkpoint outside PostgreSQL detects deletion of anchored records. The restored synthetic database verified against the separately saved head. Deletion of newer unanchored records remains a limitation.
- Health now separates liveness from readiness. The API uses structured request logging with correlation IDs and bounded graceful shutdown. The Nginx proxy overwrites forwarding headers and Gin trusts configured hops only. Existing operational rate limits remain per process.

## Workspace and API

The workspace keeps the neutral layout and restrained spacing. It adds a proportioned login page, password visibility controls, account activity, persisted theme selection, timelines, organization and client administration, and data-driven operational metrics. Important field labels precede identifiers and receipts and audit records include copyable technical details.

Requests, grants, notifications, institutions, and API clients use bounded server-side navigation in the updated workspace. Activity uses a stable two-column cursor. Legacy array response shapes remain available for compatibility. The institution developer page produces cURL, JavaScript, Python and Go examples using institution-scoped catalog data. Executable synthetic checks run through the local provider workflow and browser bundles contain no client credentials.

The route consistency test checked 121 registered operations against OpenAPI in both directions. Postman is generated from the same spec. The API reference is served locally without third-party browser scripts. Prototype compliance and testing routes are deprecated. Some retained auxiliary routes still use broad schemas.

## Verification performed

- **Backend and database.** Go unit tests, PostgreSQL integration tests, race detection, vet, and build passed. The tests cover explicit selection and duplicate submissions, audit atomicity and concurrency, anchored audit-tail deletion, single-use and expired recovery codes, delivery retry, session invalidation, proxy headers, offline notification deduplication, concurrent and expired grant transitions, and the restricted role. Fresh initialization and two migration passes on the original schema copy passed. Production mode rejected owner credentials, served both health probes with the runtime role, and shut down on SIGTERM.
- **Browser and frontend.** Lint, Node tests and the production build passed. Chrome exercised registration, email verification, password recovery and change, unrelated-session revocation, theme persistence, integration examples, consent preview, explicit approval, notifications, receipt download, privacy export, audit and sign-out. The suite checked page widths at 1440, 1280, 1024, 768, 390 and 360 pixels. Representative screens were reviewed visually.
- **Provider.** The separate local processes exercised allowed scope, unapproved fields and purposes, organization suspension, grant suspension, valid resumption, revocation, expiry, renewal, suspended clients, credential rotation, and an unreachable API. Unavailable authorization returned no protected value. The development fixture is synthetic.
- **Backup.** Ran `pg_dump` and `pg_restore` into a new database, verified 124 restored audit records against the saved checkpoint, checked consent and grant counts, and reapplied the runtime privileges with PostgreSQL client tools.
- **Dependencies and publishable files.** Go vulnerability scanning and npm audit reported zero known findings on the checked dependency set. The local Git history and publishable path checks found no private environment files. A high-confidence signature scan of publishable files found no private-key or token signatures. A local log check confirmed the synthetic email addresses, raw passwords, verification codes, and reset codes were absent from the final request logs.
- **Compose and CI.** The standalone Compose client accepted the default and optional provider configurations. YAML and scripts parsed locally. The Docker daemon was unavailable for image builds, container networking, persistence or end-to-end Compose execution. GitHub Actions is configured for migrations, restricted-role smoke, race tests, browser tests and builds, and has not run against these local changes.
- **Performance.** The local synthetic benchmark measured 1,280 HTTP requests and 400 direct audit insertions with no observed failures. The audit-enabled verification path processed about 4,255 requests/s at 50 concurrent clients with a 12.21 ms P95. Results, dataset size, and reproduction commands are in [BENCHMARKS.md](BENCHMARKS.md).

## Deployment prerequisites and remaining limits

Production requires a migration owner, restricted runtime login, HTTPS and trustworthy proxy forwarding, separate signing and mail keys, STARTTLS mail delivery, external checkpoint storage, backups and post-deployment smoke checks. Real SMTP delivery, external webhooks, remote CI, Docker runtime behavior and a managed production database were not exercised here. The UI layout tests do not constitute a full accessibility assessment. A longer, larger benchmark is needed for production capacity planning. Large personal exports and full audit verification still read all matching records. Browser authentication retains tab-scoped session storage and depends on restrictive CSP and XSS mitigation. Some older administrative APIs retain their existing formats and are outside the main workspace. No real institutional provider or compliance certification is represented.

## Files and screenshots

- **Backend.** Updated controllers, consent and account models, structured request logging, configuration, OpenAPI, and the provider. Added `Backend/cmd/audit-checkpoint/` and focused integration tests. Removed the duplicate verification service and replaced the old generic audit middleware with request logging.
- **Storage and infrastructure.** Added migration 003, runtime grants, a local role provisioner, and CI adjustments. Updated Compose, Docker, the reverse proxy, environment examples, Makefile and smoke scripts.
- **Frontend.** Updated role workspaces, sign-in, consent review, receipts and pagination. Added account security, privacy, developer integration and appearance settings. Preserved the Go/Gin, PostgreSQL, React and Vite stack.
- **Documentation.** Updated the root and backend README, this report, the API spec and generated collection. Added [deployment and recovery](DEPLOYMENT.md), [security](SECURITY.md), [changelog](CHANGELOG.md) and [benchmarks](BENCHMARKS.md). The earlier prototype materials remain available.
- **Rendered previews.** [Sign-in](docs/screenshots/login.png), [administrator](docs/screenshots/system-overview.png), [phone consent review](docs/screenshots/request-review-mobile.png), [privacy](docs/screenshots/privacy-mobile.png), [dark account settings](docs/screenshots/account-security-dark.png), [developer workspace](docs/screenshots/developer-integration.png), and [audit](docs/screenshots/audit.png).

## Reproduction and Git review

Initialize a disposable local database ending in `_test` or `_demo`. Set the owner and runtime URLs according to [the deployment runbook](DEPLOYMENT.md). Install browser dependencies or direct the suite to a locally installed Chrome.

```sh
DATABASE_URL="$TEST_DATABASE_URL" make db-setup
npm ci --prefix frontend
(cd frontend && npx playwright-core install chromium)
export DEMO_SETUP_DATABASE_URL="$TEST_DATABASE_URL"
export DEMO_DATABASE_URL="$TEST_RUNTIME_DATABASE_URL"
(cd Backend && go test -race -count=1 ./...)
make lint
make build
make smoke
git diff --check
git status --short --branch
```

Suggested review commits

1. `Require explicit consent and serialize authorization with state changes`
2. `Add account recovery, expiry workers, and database runtime permissions`
3. `Add privacy, lifecycle, and developer workspaces`
4. `Document and verify deployment, backup, and performance`

The branch remains uncommitted, unpushed and unmerged. No deployment was started.
