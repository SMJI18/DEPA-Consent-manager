# Security

Use GitHub’s **Report a vulnerability** action if private reporting is enabled for this repository. Otherwise contact the repository owner privately through an existing trusted channel. Keep credentials, personal records, and database copies out of public issues. Include the affected version or commit, the impact, and a minimal redacted description.

## Security model

- The API independently scopes requests, receipts, grants, audit events, account sessions, and exports. Institutions request permissions. Recipients select the fields to approve. API client authentication and consent authorization are separate decisions.
- The browser uses an opaque Bearer session scoped to its tab. PostgreSQL stores a digest, and the account can revoke sessions. JavaScript running within the workspace origin could read a token from session storage. Production should use the same-origin proxy, restrictive Content Security Policy, HTTPS, and the bundled frontend without third-party scripts. Authorization headers are added explicitly, so the browser does not automatically attach the session to cross-origin requests.
- Recovery requires an expiring, single-use email code. The database stores a nonreversible digest and a random delivery nonce. Regenerating a queued code also requires the separate server-held mail secret. Password changes and resets invalidate every existing session and invalidate unused account verification and reset codes.
- Clients use ten-minute scoped tokens. Scope, generation, institution status, subject, field, purpose, action, grant validity, and origin request are checked for access. The provider caches credentials only. A service failure yields no release.
- Audit entries for core authorization and consent changes commit with the decision. The application runtime can read and append audit entries. An independent checkpoint is necessary to detect that anchored records have disappeared. Loss of a suffix written after the last checkpoint can remain undetected.

See [deployment and recovery](DEPLOYMENT.md) for credential handling, checkpoints, role setup and backups.
