INSERT INTO organizations (name, contact_email, contact_phone, status)
VALUES ('Demo Institution', 'contact@demoinstitution.edu', '+1-555-0100', 'approved');

INSERT INTO users (email, phone, full_name, user_type, status, password_hash, organization_id)
SELECT 'admin@demoinstitution.edu', '+1-555-9876', 'Demo Admin', 'admin', 'active',
       '$2a$10$w7sMMEZe2qVD/3GQ/ffNkueDJ7tY8DbDeihdj5Z8SGvtQvECOE14.', id
FROM organizations LIMIT 1;

INSERT INTO data_assets (org_id, asset_key, description, sensitivity_level)
SELECT id, 'profile.name', 'User profile name', 1 FROM organizations LIMIT 1;

INSERT INTO data_assets (org_id, asset_key, description, sensitivity_level)
SELECT id, 'grades.math', 'Mathematics grade', 3 FROM organizations LIMIT 1;

INSERT INTO api_clients (client_id, client_secret_hash, organization_id, scopes)
SELECT 
    'client-demo',
    '$2a$12$123456789012345678901uFfakehash0000000000000000000000000', 
    id,
    ARRAY['verify_consent', 'request_consent']
FROM organizations LIMIT 1;

INSERT INTO consent_templates (name, description, default_scope, attributes)
VALUES (
    'Basic Education Consent Template',
    'Allows sharing of selected academic attributes for verification purposes.',
    'attribute',
    '["profile.name", "grades.math"]'
);
