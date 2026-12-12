# Final release candidate QA

## Executive summary

**CONDITIONALLY READY**

The native API, restricted PostgreSQL role, provider workflow, migration replay, and backup restore passed. A fresh Chrome run completed the tested account, institution, and consent actions through grant revocation, then failed its viewport overflow assertion. The layout fix passed frontend lint, unit tests, and build. Automatic approval review rejected the post-fix Chrome and benchmark rerun because the execution account reached its usage limit. The command did not run. Confirm the responsive regression before deployment.

The 14 workflow rows below contain 9 PASS, 1 FAIL, and 4 BLOCKED results. The automated case count is 38 named Go tests and subtests and 2 Node unit tests, all passing with zero failures or skips in those suites. The expanded browser run had a failing assertion. The attempted recovery retry in Chrome also missed the database recovery window. Separate live API validation proved the same session recovered after readiness returned. The workflow counts below are distinct from individual test counts.

## Workflow validation matrix

| Workflow and role | Expected behavior | Actual behavior and evidence | Result |
| --- | --- | --- | --- |
| Clean install and migration, operator | Install dependencies from the lockfile; initialize and upgrade without changing historical account ownership | npm clean install succeeded. Original schema upgraded twice; the historical fixture kept its account and unverified email. | PASS |
| Account lifecycle, recipient and guest | Verify email, sign in, recover passwords, revoke sessions, enforce protected routes | Real Chrome exercised registration, invalid and valid verification, uppercase email sign-in, password recovery and change, separate sessions and revocation. Go covered reset expiry and reuse. | PASS |
| Institution and client administration, system administrator | Approve, reject, suspend, and resume institutions; create, rotate, suspend, and revoke clients | Browser reached and completed the workflows before the final layout check. | PASS |
| Independent institutions, administrators A and B | Keep catalog and requests scoped to the owning institution and enforce preview policy | Distinct Chrome contexts exercised independent catalog and request workflows and scoped access. SQL integration tests verified catalog uniqueness under concurrent writes. | PASS |
| Recipient consent and privacy | Persist only selected grants, show accurate decisions, and export only owned data | Chrome checked partial approval, explicit rejection, timeline refresh, receipts, privacy export, suspend, resume and revoke. A separate PostgreSQL assertion verified the selected field, allowed operation, recipient, and 30-day grant span. | PASS |
| External provider, scoped API client | Release the authorized read only, fail closed for absent or invalid authorization | The separate provider passed allowed and denied fields and purposes, expiry, suspension, revocation, renewal, client rotation, and an unreachable API. Unit tests also covered timeout and invalid decision responses. | PASS |
| Audit and restricted runtime, operator | Keep authorization atomic and deny attempts to alter the chain through the runtime role | PostgreSQL race tests covered rollback, concurrent writes, anchored tampering, and restricted commands. Chrome exercised audit verification, filtering, pagination, and CSV export. | PASS |
| PostgreSQL outage and restore, operator | Keep liveness distinct from readiness, preserve valid sessions, and restore verifiable data | A live API returned readiness and session validation 503 during the outage, then accepted the same session once ready. A separate Chrome attempt reached Retry and retained the token but retried before recovery. The restored database matched five entity counts and all 49 anchored audit records. | PASS |
| Production startup and static deployment, operator | Enforce runtime role, origin restrictions, private configuration, and bounded shutdown | Native matrix passed startup guards, HTTPS CORS, both health probes, and SIGTERM. Both Compose profiles passed configuration validation. | PASS |
| Expanded responsive browser sweep | Fit all four authenticated role views at all listed widths | The seven-width sweep failed on horizontal page overflow. CSS containment and wrapping were changed. Browser confirmation after the change is pending. | FAIL |
| Post-fix browser regression | Rerun the expanded workflow and viewport check on a new database | Automatic approval review hit the usage limit before execution. | BLOCKED |
| Release performance regression | Remeasure HTTP and audit inserts after the fixes | The planned run was blocked by the same approval review. The earlier measurements remain available as a comparison baseline. | BLOCKED |
| Docker runtime, CI, and deployment dependencies | Build and run containers, validate remote CI and deployed integrations | Docker daemon absent. GitHub Actions was reviewed locally. Live SMTP, TLS, hosted PostgreSQL, DNS, and webhooks require configured deployment infrastructure. | BLOCKED |
| Exhaustive UI and retained legacy matrix | Exercise every visible control and retained administrative operation | Main role workflows ran. Full per-control, accessibility and every legacy operation sweep remain outstanding under the time and execution limits. | BLOCKED |

## Defect register

| ID | Severity | Finding and correction | Regression evidence |
| --- | --- | --- | --- |
| RC-01 | High | The provider silently rewrote a requested non-read operation. It now rejects explicit non-read inputs and validates the successful response envelope, decision reason, and matching grant UUID before release. | Provider unit tests and real native provider passed. |
| RC-02 | High | A database outage appeared as invalid credentials or a missing consent record. The API now returns 503 for dependency failure, and the browser preserves its token and offers retry. | PostgreSQL outage HTTP test proved the same session worked after recovery; the focused browser interruption test exercised retry. |
| RC-03 | High | Duplicate catalog fields could mask an earlier high-sensitivity classification. Duplicate writes now serialize per institution and field key; existing duplicates use their highest sensitivity. | PostgreSQL concurrency and institution-scoping tests passed. |
| RC-04 | High | A failed audit write could leave a provisional successful decision in the model return value. The failure path now clears it. | PostgreSQL audit-insert failure tests passed for verification and grant revocation. |
| RC-05 | Medium | A slow preview could appear after changes, and submission could recompute dates. The browser now discards stale results and sends the exact previewed request. | Real delayed-response test passed. |
| RC-06 | Medium | A visible request timeline stayed stale after a successful decision. Decision and revocation actions now refresh it. A separate client-secret confirmation label makes the two actions distinct. | Browser validated rejection timeline, approval, and client rotation before the layout assertion. |
| RC-07 | Medium | Compose could probe PostgreSQL before TCP readiness or retain an old API address through container recreation. The probe now uses TCP and the proxy resolves the API name through Docker DNS. Startup now rejects unknown explicit environment values. | Compose configuration passed. Native production startup guards passed for the tested values. Container restart and the new environment typo guard need direct confirmation. |
| RC-08 | Medium | The expanded role sweep found horizontal overflow. Grid tracks can now shrink and mobile action buttons can wrap. | Frontend lint, units, and build passed. Chrome post-fix result is blocked. |

## Security and browser evidence

The Go and npm scanners reported zero known vulnerabilities in the tested dependency sets. The repository scan covered publishable paths and local history. Its matches were example placeholders or variable substitutions. No private values were printed. Database permission coverage used the actual PostgreSQL runtime login. The production guard matrix verified owner rejection and exact HTTPS origin matching. No production systems were used.

Chrome used separate recipient, institution A, institution B, system administrator and unauthenticated contexts. The width sweep targeted 1920, 1440, 1280, 1024, 768, 390 and 360 pixels and stopped at the first overflow failure. The refreshed [sign-in](docs/screenshots/login.png), [mobile review](docs/screenshots/request-review-mobile.png), and [privacy dashboard](docs/screenshots/privacy-mobile.png) captures show the tested workflows before the final layout patch. They are not evidence of the post-fix viewport sweep.

## Reproduction

Use the [README setup](README.md#reference-demo-and-tests) and [deployment runbook](DEPLOYMENT.md) to create a new local disposable database and provision its restricted runtime role. Set the owner and runtime URLs before running these commands.

```sh
DATABASE_URL="$TEST_DATABASE_URL" make db-setup
psql "$TEST_DATABASE_URL" -v ON_ERROR_STOP=1 -v app_role=depa_app -f database/runtime-permissions.sql
npm ci --prefix frontend
(cd frontend && npx playwright-core install chromium)
export DEMO_SETUP_DATABASE_URL="$TEST_DATABASE_URL"
export DEMO_DATABASE_URL="$TEST_RUNTIME_DATABASE_URL"
(cd Backend && go test -race -count=1 ./...)
make lint
make build
make smoke
DEMO_SKIP_BROWSER=1 make smoke
git diff --check
git status --short --branch
```

`make api` and `make frontend` start the native application in separate shells with the environment described in the README. Run the provider-only smoke command above to launch the synthetic integration with its fixture. Use [benchmark reproduction](BENCHMARKS.md#reproduce) with a separate fresh database and [checkpoint instructions](DEPLOYMENT.md#checkpoint-and-recovery) for audit verification and restoration.

The working tree remains on `feature/production-hardening`, with publication and deployment pending.
