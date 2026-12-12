-- Run as the schema/migration owner with psql -v app_role=depa_app.
-- Provision the runtime login separately. It must never own application objects.
BEGIN;
REVOKE CREATE ON SCHEMA public FROM PUBLIC, :"app_role";
GRANT USAGE ON SCHEMA public TO :"app_role";
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM :"app_role";
REVOKE ALL ON audit_logs FROM PUBLIC;

GRANT SELECT ON
    organizations, users, api_clients, data_assets, consent_artifacts, consent_events,
    audit_logs, consent_templates, consents, vendors, purposes, consent_requests,
    webhooks, webhook_deliveries, healthcare_providers, education_providers,
    healthcare_consents, education_consents, workflows, workflow_steps, workflow_comments,
    bulk_operations, notifications, notification_templates, notification_preferences,
    user_sessions, email_verifications, password_resets, account_mail_jobs
TO :"app_role";

GRANT INSERT ON
    organizations, users, api_clients, data_assets, consent_artifacts, consent_events,
    audit_logs, consent_templates, consents, vendors, purposes, consent_requests,
    webhooks, webhook_deliveries, healthcare_providers, education_providers,
    healthcare_consents, education_consents, workflows, workflow_comments,
    bulk_operations, notifications, notification_templates, notification_preferences,
    user_sessions, email_verifications, password_resets, account_mail_jobs
TO :"app_role";

GRANT UPDATE ON
    consent_templates, consents, vendors, purposes, webhooks, webhook_deliveries, workflows,
    bulk_operations, notifications, notification_preferences,
    email_verifications, password_resets, account_mail_jobs
TO :"app_role";
GRANT UPDATE (status, review_note) ON organizations TO :"app_role";
GRANT UPDATE (status, password_hash, email_verified_at) ON users TO :"app_role";
GRANT UPDATE (status, client_secret_hash, secret_version) ON api_clients TO :"app_role";
GRANT UPDATE (status, state_changed_at, version) ON consent_artifacts TO :"app_role";
GRANT UPDATE (status, response_message, updated_at, approved_at, rejected_at) ON consent_requests TO :"app_role";

GRANT DELETE ON
    consent_templates, vendors, purposes, webhooks, user_sessions,
    email_verifications, password_resets, account_mail_jobs
TO :"app_role";
COMMIT;
