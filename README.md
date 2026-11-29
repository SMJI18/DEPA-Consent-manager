# DEPA Consent Manager

DEPA Consent Manager records requests for scoped data access. Institutions configure their data fields and send requests to registered recipients. Recipients can approve selected fields, reject requests, and revoke individual grants. An institution’s API client can verify whether an active grant permits a specific field, purpose, and action.

## Start locally

You’ll need Go 1.23 or newer, Node.js with npm, `make`, `openssl`, and PostgreSQL with the `psql` client and `uuid-ossp` extension available. Start PostgreSQL and create an empty database and a login role that can initialize its schema. The examples below use `depa` for both the role and the database.

Run these steps from the repository root.

1. If you don’t already have local configuration files, copy [the backend template](Backend/.env.example) to `Backend/.env` and [the frontend template](frontend/.env.example) to `frontend/.env`.
2. Set `DB_USER`, `DB_PASSWORD`, and `DB_NAME` in `Backend/.env`. Update `DB_HOST` and `DB_PORT` if needed. Run `openssl rand -hex 32` and use its output as `JWT_SECRET`. Git ignores the local `.env` files. Keep credentials in `Backend/.env` because Vite configuration can be exposed in browser builds.
3. Load the schema into the empty database. Replace the first `depa` in the URL with your PostgreSQL username and the second with your database name. Adjust the host and port to match your configuration. Enter the database password if `psql` prompts for it.

   ```sh
   DATABASE_URL='postgres://depa@127.0.0.1:5432/depa?sslmode=disable' make db-setup
   make api
   ```

4. In a second terminal, from the repository root, install the frontend dependencies and start Vite.

   ```sh
   npm ci --prefix frontend
   make frontend
   ```

   Open [the local workspace](http://localhost:5173).

### Upgrade an existing database

Back up the database, then run `make db-upgrade` with `DATABASE_URL` set to that database.

```sh
DATABASE_URL='postgres://depa@127.0.0.1:5432/depa?sslmode=disable' make db-upgrade
```

The migration adds the link that connects newly approved grants to their originating request. Request fresh consent for older grants without a request link before using them for API verification.

## Repository layout

- `Backend/` contains the Go API, OpenAPI specification, and backend tests.
- `frontend/` contains the React workspace and npm lockfile.
- `database/` contains the PostgreSQL schema, upgrade script, and optional demo seed.
- `PROJECT_DOCUMENTATION.md` and `COMPLETE_WEBSITE_WORKFLOW.md` describe the earlier prototype.

## First system administrator

Create a personal account through the UI and sign out. Have the database operator run the following SQL against the application database, replacing `operator@example.org` with the email you registered.

```sql
UPDATE users
SET user_type = 'system_admin'
WHERE email = 'operator@example.org';
```

Sign back in to open **Administration**. Institutions apply from the sign-in screen and can sign in after approval. Use separate browser sessions for the institution and recipient when testing the consent workflow.

## Verification and testing

Register an API client for an approved institution under **Administration → API clients**. Copy the client secret when it appears. Exchange the client credentials at `POST /auth/token`, then send the returned access token as a Bearer token to `POST /verify`. Rotating the client secret invalidates the previous secret and its tokens.

- Run `make test` for the Go test suite.
- To include integration tests, set `TEST_DATABASE_URL` to a **disposable** PostgreSQL database initialized with `database/schema.sql` before running `make test`.
- Run `npm run build --prefix frontend` to build the frontend.

See [backend configuration and integration limits](Backend/README.md).
