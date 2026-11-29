# DEPA Consent Manager

DEPA Consent Manager records requests for scoped data access. Institutions configure their data fields and send requests to registered recipients. Recipients choose which fields to approve, can reject requests, and can revoke individual grants. An institution’s API client can verify whether a grant permits the requested field, purpose, and action.

## Start locally

Use Go 1.23 or newer, Node.js with npm, and PostgreSQL with the `uuid-ossp` extension available.

1. If you don't already have local configuration files, copy [the backend template](Backend/.env.example) to `Backend/.env` and [the frontend template](frontend/.env.example) to `frontend/.env`.
2. Fill in `DB_USER`, `DB_PASSWORD`, and `DB_NAME` in `Backend/.env`. Run `openssl rand -hex 32` and put the output in `JWT_SECRET`. Git ignores the local files. Vite settings are public in browser builds.
3. Initialize the empty database. Use the database URL for your setup and enter its password at the PostgreSQL prompt.

   ```sh
   DATABASE_URL='postgres://depa@127.0.0.1:5432/depa?sslmode=disable' make db-setup
   make api
   ```

4. In another terminal, run `npm ci --prefix frontend` and `make frontend`. Open [the local workspace](http://localhost:5173).

For an existing database, back it up and use `make db-upgrade` in place of `make db-setup`. The upgrade links newly approved grants to their originating request. An older grant with no request link cannot authorize an API client. Request fresh consent for those grants.

## Repository layout

- `Backend/` contains the Go API, OpenAPI specification, and backend tests.
- `frontend/` contains the React workspace and npm lockfile.
- `database/` contains the PostgreSQL schema, upgrade, and optional demo seed.
- `PROJECT_DOCUMENTATION.md` and `COMPLETE_WEBSITE_WORKFLOW.md` describe the earlier prototype.

## First system administrator

Create a personal account through the UI, sign out, and have the database operator grant that account the system role:

```sql
UPDATE users SET user_type = 'system_admin' WHERE email = 'operator@example.org';
```

Sign back in to open **Administration**. Institutions apply from the sign-in screen and cannot sign in until approved. The institution and recipient should use separate browser sessions when testing the workflow.

## Verification and testing

Register an API client for an approved institution in **Administration → API clients**. Copy the client secret when it is shown. Exchange the credentials at `POST /auth/token` and pass that client token as a Bearer token to `POST /verify`. Rotation invalidates the previous secret and tokens.

Run `make test` for the Go suite. Set `TEST_DATABASE_URL` to a **disposable** database initialized with `database/schema.sql` to include integration tests. Run `npm run build --prefix frontend` to build the frontend for deployment.

See [backend setup and integration limits](Backend/README.md) for configuration details. The older project and workflow documents describe the original prototype.
