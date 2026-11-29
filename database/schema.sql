CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE organizations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    contact_email TEXT,
    contact_phone TEXT,
    status TEXT DEFAULT 'pending',
    review_note TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email TEXT UNIQUE NOT NULL,
    phone TEXT,
    full_name TEXT,
    user_type TEXT NOT NULL,
    status TEXT DEFAULT 'pending',
    password_hash TEXT NOT NULL,
    organization_id UUID REFERENCES organizations(id),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE data_assets (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    org_id UUID REFERENCES organizations(id),
    asset_key TEXT NOT NULL,
    description TEXT,
    sensitivity_level INT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE api_clients (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    client_id TEXT UNIQUE NOT NULL,
    client_secret_hash TEXT NOT NULL,
    organization_id UUID REFERENCES organizations(id),
    scopes TEXT[],
    rate_limit_per_hour INT DEFAULT 1000,
    status TEXT DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE consent_artifacts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id),
    scope TEXT NOT NULL,
    attributes JSONB NOT NULL,
    purpose TEXT NOT NULL,
    allowed_actions JSONB NOT NULL,
    valid_from TIMESTAMP DEFAULT NOW(),
    valid_to TIMESTAMP,
    status TEXT NOT NULL,
    version INT DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE consent_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    consent_id UUID REFERENCES consent_artifacts(id),
    user_id UUID REFERENCES users(id),
    event_type TEXT NOT NULL,
    actor_type TEXT NOT NULL,
    actor_id UUID,
    payload JSONB,
    occurred_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    actor TEXT NOT NULL,
    action TEXT NOT NULL,
    target_id UUID,
    target_type TEXT,
    details JSONB,
    previous_hash TEXT,
    integrity_hash TEXT,
    hash_version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE consent_templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    description TEXT,
    default_scope TEXT,
    attributes JSONB,
    created_by UUID,
    created_at TIMESTAMP DEFAULT NOW()
);

-- CMP-specific tables
CREATE TABLE consents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id),
    region TEXT,
    purposes JSONB,
    vendors JSONB,
    policy_version TEXT,
    tc_string TEXT,
    status TEXT DEFAULT 'granted',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    withdrawn_at TIMESTAMP
);

CREATE TABLE vendors (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    domains JSONB,
    purposes JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE purposes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    description TEXT,
    tcf_id INT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Consent request workflow table
CREATE TABLE consent_requests (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    requester_id UUID NOT NULL,
    requester_type TEXT NOT NULL, -- 'client' or 'organization'
    user_id UUID REFERENCES users(id),
    asset_keys JSONB NOT NULL,
    purposes JSONB NOT NULL,
    actions JSONB NOT NULL,
    attributes JSONB,
    status TEXT DEFAULT 'pending', -- 'pending', 'approved', 'rejected', 'expired'
    request_message TEXT,
    response_message TEXT,
    expires_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    approved_at TIMESTAMP,
    rejected_at TIMESTAMP
);

-- Webhook management tables
CREATE TABLE webhooks (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID REFERENCES organizations(id),
    url TEXT NOT NULL,
    event_types JSONB NOT NULL,
    secret TEXT NOT NULL,
    status TEXT DEFAULT 'active', -- 'active', 'inactive', 'failed'
    retry_count INT DEFAULT 0,
    last_triggered TIMESTAMP,
    last_success TIMESTAMP,
    last_error TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE webhook_deliveries (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    webhook_id UUID REFERENCES webhooks(id),
    event_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    payload JSONB NOT NULL,
    status TEXT DEFAULT 'pending', -- 'pending', 'success', 'failed', 'retrying'
    status_code INT,
    response TEXT,
    error TEXT,
    attempt_count INT DEFAULT 0,
    next_retry TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Healthcare and Education tables
CREATE TABLE healthcare_providers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID REFERENCES organizations(id),
    provider_type TEXT NOT NULL, -- 'hospital', 'clinic', 'lab', 'pharmacy'
    npi TEXT, -- National Provider Identifier
    taxonomy_code TEXT,
    hipaa_compliant BOOLEAN DEFAULT false,
    fhir_endpoint TEXT,
    hl7_capabilities JSONB,
    accreditation_id TEXT,
    license_number TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE education_providers (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID REFERENCES organizations(id),
    institution_type TEXT NOT NULL, -- 'university', 'school', 'training_center'
    ipeds TEXT, -- Integrated Postsecondary Education Data System ID
    nces TEXT, -- National Center for Education Statistics ID
    ferpa_compliant BOOLEAN DEFAULT false,
    lti_endpoint TEXT,
    xapi_endpoint TEXT,
    accreditation_id TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE healthcare_consents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id),
    provider_id UUID REFERENCES healthcare_providers(id),
    patient_id TEXT,
    consent_type TEXT NOT NULL, -- 'treatment', 'research', 'sharing', 'marketing'
    medical_purposes JSONB,
    data_categories JSONB,
    share_with_providers JSONB,
    hipaa_authorization BOOLEAN DEFAULT false,
    research_consent BOOLEAN DEFAULT false,
    marketing_consent BOOLEAN DEFAULT false,
    emergency_access BOOLEAN DEFAULT false,
    valid_from TIMESTAMP DEFAULT NOW(),
    valid_to TIMESTAMP,
    status TEXT DEFAULT 'active',
    fhir_consent_id TEXT,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE education_consents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id),
    institution_id UUID REFERENCES education_providers(id),
    student_id TEXT,
    consent_type TEXT NOT NULL, -- 'directory', 'research', 'analytics', 'marketing'
    education_purposes JSONB,
    data_categories JSONB,
    share_with_parties JSONB,
    ferpa_waiver BOOLEAN DEFAULT false,
    research_consent BOOLEAN DEFAULT false,
    analytics_consent BOOLEAN DEFAULT false,
    marketing_consent BOOLEAN DEFAULT false,
    valid_from TIMESTAMP DEFAULT NOW(),
    valid_to TIMESTAMP,
    status TEXT DEFAULT 'active',
    lti_consent_id TEXT,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Workflow management tables
CREATE TABLE workflows (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    type TEXT NOT NULL, -- 'organization_approval', 'consent_request', etc.
    title TEXT NOT NULL,
    description TEXT,
    initiator_id UUID NOT NULL,
    initiator_type TEXT NOT NULL, -- 'user', 'system', 'client'
    assignee_id UUID,
    state TEXT DEFAULT 'pending', -- 'pending', 'in_progress', 'approved', 'rejected', 'escalated', 'expired'
    priority TEXT DEFAULT 'medium', -- 'low', 'medium', 'high', 'critical'
    due_date TIMESTAMP,
    escalation_date TIMESTAMP,
    data JSONB,
    tags JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP
);

CREATE TABLE workflow_steps (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    workflow_id UUID REFERENCES workflows(id),
    step_number INT NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    assignee_id UUID,
    state TEXT DEFAULT 'pending',
    action TEXT NOT NULL, -- 'approve', 'reject', 'review', 'escalate'
    data JSONB,
    due_date TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP
);

CREATE TABLE workflow_comments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    workflow_id UUID REFERENCES workflows(id),
    author_id UUID NOT NULL,
    author_type TEXT NOT NULL, -- 'user', 'system'
    content TEXT NOT NULL,
    is_internal BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE bulk_operations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    type TEXT NOT NULL, -- 'approve', 'reject', 'delete', 'update'
    entity_type TEXT NOT NULL, -- 'consent_request', 'organization', 'user'
    entity_ids JSONB NOT NULL,
    parameters JSONB,
    initiator_id UUID NOT NULL,
    status TEXT DEFAULT 'pending', -- 'pending', 'in_progress', 'completed', 'failed'
    progress INT DEFAULT 0, -- 0-100
    results JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    completed_at TIMESTAMP
);

-- Notification system tables
CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    type TEXT NOT NULL, -- 'email', 'sms', 'push', 'in_app', 'webhook'
    recipient_id UUID NOT NULL,
    recipient_type TEXT NOT NULL, -- 'user', 'organization', 'admin'
    title TEXT NOT NULL,
    message TEXT NOT NULL,
    data JSONB,
    priority TEXT DEFAULT 'medium', -- 'low', 'medium', 'high', 'critical'
    status TEXT DEFAULT 'pending', -- 'pending', 'sent', 'delivered', 'failed', 'read'
    channel TEXT, -- email address, phone number, etc.
    template_id UUID,
    scheduled_at TIMESTAMP,
    sent_at TIMESTAMP,
    delivered_at TIMESTAMP,
    read_at TIMESTAMP,
    error TEXT,
    retry_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE notification_templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    type TEXT NOT NULL, -- 'email', 'sms', 'push', 'in_app'
    subject TEXT,
    body TEXT NOT NULL,
    variables JSONB,
    settings JSONB,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE notification_preferences (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id),
    notification_type TEXT NOT NULL, -- 'email', 'sms', 'push', 'in_app'
    event_types JSONB, -- array of event types to receive
    enabled BOOLEAN DEFAULT true,
    settings JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(user_id, notification_type)
);

CREATE INDEX audit_logs_chain_idx ON audit_logs(created_at, id);

-- Request-scoped grants and client profiles.
ALTER TABLE consent_artifacts ADD COLUMN request_id UUID REFERENCES consent_requests(id);
CREATE INDEX consent_artifacts_request_idx ON consent_artifacts(request_id);
CREATE INDEX consent_artifacts_lookup_idx ON consent_artifacts(user_id, scope, purpose);
CREATE INDEX consent_requests_recipient_idx ON consent_requests(user_id, created_at);
CREATE INDEX consent_requests_requester_idx ON consent_requests(requester_id, requester_type, created_at);

ALTER TABLE api_clients ADD COLUMN name TEXT NOT NULL DEFAULT '';
ALTER TABLE api_clients ADD COLUMN description TEXT NOT NULL DEFAULT '';
ALTER TABLE api_clients ADD COLUMN redirect_uri TEXT NOT NULL DEFAULT '';
ALTER TABLE api_clients ADD COLUMN secret_version INTEGER NOT NULL DEFAULT 1;
