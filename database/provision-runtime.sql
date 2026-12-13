-- Run only in the local Compose/CI stack as its bootstrap administrator.
-- The password is passed through the environment and quoted by psql.
\getenv app_password RUNTIME_DB_PASSWORD
SELECT 'CREATE ROLE depa_app LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS'
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname='depa_app')
\gexec
ALTER ROLE depa_app PASSWORD :'app_password';
\ir runtime-permissions.sql
