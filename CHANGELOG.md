# Changelog

## Unreleased

- Require explicit fields for approval. Recheck mutable authorization records and expiry before committing the audited verification decision. Preserve the expired state during attempted grant changes.
- Add password recovery, session management, account activity, and a durable PostgreSQL queue for account email. Require ownership confirmation for accounts originally backfilled by migration 002.
- Schedule offline expiry notifications. Add persisted inbox filters and mark-all read.
- Add the Personal Privacy dashboard, JSON export, lifecycle timeline, sensitive-field policy, and recipient preview.
- Add scoped list pagination and audit cursors, an administrator overview, an institution developer workspace, and light, dark, and system themes.
- Run Compose with a restricted PostgreSQL login and unprivileged application containers. Add health endpoints, structured request logs, checkpoint tooling, and a backup and restore runbook.
- Withdraw the duplicate verification service. Mark prototype compliance and testing operations deprecated.
