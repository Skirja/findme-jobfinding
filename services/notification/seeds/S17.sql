-- S17 demo data. DEV ONLY. The Auth seed S17.sql accounts are seeded without
-- an event, so no findme.user.registered.v1 creates their delivery contacts;
-- they are seeded here (as S4.sql does for the S1 accounts). Without them a
-- job moderation or organization review for the owners of the pending demo
-- organizations is stored in-app only and no email is sent. Idempotent
-- (fixed IDs).
INSERT INTO recipient_contacts (user_id, email, source_event_id, updated_at)
VALUES
    ('01990000-0000-7000-8000-000000001701', 'suspended@findme.local', '01990000-0000-7000-8000-000000001751', now()),
    ('01990000-0000-7000-8000-000000001702', 'banned@findme.local', '01990000-0000-7000-8000-000000001752', now()),
    ('01990000-0000-7000-8000-000000001711', 'pending.company@findme.local', '01990000-0000-7000-8000-000000001753', now()),
    ('01990000-0000-7000-8000-000000001712', 'pending.campus@findme.local', '01990000-0000-7000-8000-000000001754', now())
ON CONFLICT (user_id) DO NOTHING;
