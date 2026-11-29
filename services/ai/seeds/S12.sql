-- S12 demo career path. DEV ONLY. The S1 demo seeker (seeker@findme.local)
-- gets one earlier career guide, so the career guide history shows data on a
-- fresh stack. Its current_skills snapshot is the seeker's S2 profile skills
-- (services/user/seeds/S2.sql). Resume analyses are not seeded: they need a real resume file
-- in object storage; run the analyzer on an uploaded resume instead.
-- Idempotent: an existing row is left as it is.
INSERT INTO career_paths (id, user_id, target_role, current_skills, gap_skills, suggested_path, resources,
                          language, ai_raw_response, generated_at, created_at)
VALUES ('01990000-0000-7000-8000-000000001201', '01990000-0000-7000-8000-000000000001', 'Data Analyst',
        '[{"name": "JavaScript", "level": "intermediate"}, {"name": "Svelte", "level": "intermediate"},
          {"name": "Go", "level": "beginner"}, {"name": "Communication", "level": "advanced"}]',
        '[{"name": "SQL", "priority": "high", "estimated_time": "4 minggu"},
          {"name": "Python", "priority": "high", "estimated_time": "4 minggu"},
          {"name": "Statistics", "priority": "medium", "estimated_time": "2 minggu"}]',
        '[{"step": 1, "title": "Pelajari SQL", "description": "Pelajari dasar-dasar SQL lalu terapkan dalam proyek kecil.",
           "resources": [{"type": "doc", "title": "SQL", "url": "https://www.postgresql.org/docs/current/tutorial.html"}],
           "estimated_time": "4 minggu"},
          {"step": 2, "title": "Pelajari Python", "description": "Pelajari dasar-dasar Python lalu terapkan dalam proyek kecil.",
           "resources": [{"type": "doc", "title": "Python", "url": "https://docs.python.org/3/tutorial/"}],
           "estimated_time": "4 minggu"},
          {"step": 3, "title": "Bangun proyek portofolio", "description": "Gabungkan skill baru dalam satu proyek yang bisa kamu tunjukkan saat melamar.",
           "resources": [], "estimated_time": "3 minggu"}]',
        '[{"type": "doc", "title": "roadmap.sh", "url": "https://roadmap.sh/"},
          {"type": "course", "title": "Dicoding Academy", "url": "https://www.dicoding.com/academies"}]',
        'id', NULL, now() - interval '3 days', now() - interval '3 days')
ON CONFLICT DO NOTHING;
