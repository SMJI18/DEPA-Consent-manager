-- Run only through make db-demo against a disposable development database.
-- The fixture creates records and no sign-in credentials.
BEGIN;
DO $$
BEGIN
    IF current_database() !~ '_(test|demo)$' THEN
        RAISE EXCEPTION 'Demo fixtures require a database ending in _test or _demo';
    END IF;
END $$;
INSERT INTO organizations (id,name,contact_email,status)
VALUES ('70000000-0000-4000-8000-000000000001','Synthetic North College','north@example.test','approved'),
       ('70000000-0000-4000-8000-000000000002','Synthetic Health Institute','health@example.test','approved')
ON CONFLICT (id) DO NOTHING;

INSERT INTO users (id,email,full_name,user_type,status,password_hash)
VALUES ('70000000-0000-4000-8000-000000000003','fixture-only@example.test','Synthetic demo recipient','end_user','disabled','fixture disabled')
ON CONFLICT (id) DO NOTHING;

INSERT INTO data_assets(id,org_id,asset_key,description,sensitivity_level)
VALUES ('70000000-0000-4000-8000-000000000004','70000000-0000-4000-8000-000000000001','student.programme','Synthetic programme of study',1),
       ('70000000-0000-4000-8000-000000000005','70000000-0000-4000-8000-000000000002','profile.contact','Synthetic contact data',2)
ON CONFLICT (id) DO NOTHING;

INSERT INTO consent_requests(id,requester_id,requester_type,user_id,asset_keys,purposes,actions,status,expires_at,validity_days,approved_at)
SELECT ('71000000-0000-4000-8000-' || lpad(number::text,12,'0'))::uuid,
       CASE WHEN number % 2 = 1 THEN '70000000-0000-4000-8000-000000000001' ELSE '70000000-0000-4000-8000-000000000002' END::uuid,
       'organization','70000000-0000-4000-8000-000000000003',
       CASE WHEN number % 2 = 1 THEN '["student.programme"]' ELSE '["profile.contact"]' END::jsonb,
       CASE WHEN number % 2 = 1 THEN '["enrolment-verification"]' ELSE '["appointment-administration"]' END::jsonb,
       '["read"]',CASE number WHEN 1 THEN 'pending' WHEN 2 THEN 'rejected' ELSE 'approved' END,
       (now() AT TIME ZONE 'UTC') + interval '7 days',30,CASE WHEN number > 2 THEN now() AT TIME ZONE 'UTC' END
FROM generate_series(1,7) AS input(number)
ON CONFLICT (id) DO NOTHING;

INSERT INTO consent_artifacts(id,user_id,scope,attributes,purpose,allowed_actions,valid_from,valid_to,status,request_id)
SELECT ('72000000-0000-4000-8000-' || lpad(number::text,12,'0'))::uuid,
       '70000000-0000-4000-8000-000000000003', r.asset_keys->>0,'{}',r.purposes->>0,'{"read":true}',
       (now() AT TIME ZONE 'UTC') - interval '2 days',
       (now() AT TIME ZONE 'UTC') + CASE number WHEN 7 THEN interval '-1 day' WHEN 6 THEN interval '2 days' ELSE interval '30 days' END,
       CASE number WHEN 4 THEN 'suspended' WHEN 5 THEN 'revoked' ELSE 'active' END,r.id
FROM generate_series(3,7) AS input(number)
JOIN consent_requests r ON r.id = ('71000000-0000-4000-8000-' || lpad(number::text,12,'0'))::uuid
ON CONFLICT (id) DO NOTHING;

INSERT INTO notifications(type,recipient_id,recipient_type,title,message,status,deduplication_key)
VALUES ('in_app','70000000-0000-4000-8000-000000000003','user','Synthetic fixture','Demonstration record','delivered','fixture:status-overview')
ON CONFLICT (recipient_id,deduplication_key) DO NOTHING;
COMMIT;
