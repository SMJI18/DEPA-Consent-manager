# Consent, privacy and operational changes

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

The workspace includes password visibility controls, account activity, persisted theme selection, timelines, organization and client administration, and data-driven operational metrics. Receipts and audit records include copyable identifiers.

Requests, grants, notifications, institutions, and API clients use bounded server-side navigation in the updated workspace. Activity uses a stable two-column cursor. Legacy array response shapes remain available for compatibility. The institution developer page produces cURL, JavaScript, Python and Go examples using institution-scoped catalog data. Executable synthetic checks run through the local provider workflow and browser bundles contain no client credentials.

The route consistency test checked 121 registered operations against OpenAPI in both directions. Postman is generated from the same spec. The API reference is served locally without third-party browser scripts. Prototype compliance and testing routes are deprecated. Some retained auxiliary routes still use broad schemas.

## Operational limits

Rate limits apply per process. Personal exports and full audit verification read all matching records. Browser sessions use tab-scoped storage and rely on a restrictive content security policy and protection against cross-site scripting. The education provider uses synthetic data. Its tests do not establish compliance or interoperability with a live institution.

See the [release QA report](FINAL_QA_REPORT.md) for test coverage and outstanding checks, the [benchmarks](../BENCHMARKS.md) for local measurements, and the [deployment runbook](../DEPLOYMENT.md) for production prerequisites and recovery procedures.
