-- S11 demo conversation. DEV ONLY. The S1 demo employer
-- (employer@findme.local, FINDME Demo Tech) talks to the S1 demo seeker
-- (seeker@findme.local) about the S7 job "Data Analyst Intern" the seeker
-- applied to (S8), so the inbox shows data on a fresh stack. The messages
-- are read and already notified, so the unread email (FR-413) does not fire
-- for them. Idempotent: an existing conversation is left as it is.
INSERT INTO conversations (id, seeker_id, employer_id, organization_id, job_id, status, last_message_at, created_at, updated_at)
VALUES ('01990000-0000-7000-8000-000000001101', '01990000-0000-7000-8000-000000000001',
        '01990000-0000-7000-8000-000000000002', '01990000-0000-7000-8000-000000000301',
        '01990000-0000-7000-8000-000000000711', 'active', now() - interval '1 hour',
        now() - interval '2 hours', now() - interval '1 hour')
ON CONFLICT DO NOTHING;

INSERT INTO messages (id, conversation_id, sender_id, content, type, read_at, sent_at, created_at, unread_notified_at)
VALUES
    ('01990000-0000-7000-8000-000000001111', '01990000-0000-7000-8000-000000001101',
     '01990000-0000-7000-8000-000000000002',
     'Halo, terima kasih sudah melamar Data Analyst Intern. Apakah kamu bisa wawancara minggu ini?', 'text',
     now() - interval '90 minutes', now() - interval '2 hours', now() - interval '2 hours', now() - interval '1 hour'),
    ('01990000-0000-7000-8000-000000001112', '01990000-0000-7000-8000-000000001101',
     '01990000-0000-7000-8000-000000000001',
     'Halo, bisa. Saya tersedia Kamis atau Jumat siang.', 'text',
     now() - interval '30 minutes', now() - interval '1 hour', now() - interval '1 hour', now())
ON CONFLICT DO NOTHING;
