-- Run as the migration owner using psql -v app_role=depa_app.
-- The runtime role must not own the database, schema, or audit table.
REVOKE UPDATE, DELETE, TRUNCATE ON audit_logs FROM PUBLIC;
REVOKE ALL ON audit_logs FROM :"app_role";
GRANT SELECT, INSERT ON audit_logs TO :"app_role";
