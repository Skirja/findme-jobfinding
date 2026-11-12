-- S2 seeds. Idempotent.
--
-- 1. The skills master (FR-206): IT, design, business, soft skills, languages and tools.
-- 2. DEV ONLY: profiles for the S1 demo accounts (the auth seed bypasses the outbox, so
--    no findme.user.registered.v1 creates them), and a sample seeker profile.

-- Stable ids for the skills the demo jobs list (Job seed S13.sql, ADR-0025): Job
-- stores skills as logical ids and cannot read this schema, so these ids are
-- known in advance. They go in before the master below, which then skips
-- these names. A database seeded before this keeps its random ids (reset it
-- to get these).
INSERT INTO skills (id, name, category) VALUES
    ('01990000-0000-7000-8000-000000001301', 'JavaScript', 'technical'),
    ('01990000-0000-7000-8000-000000001302', 'TypeScript', 'technical'),
    ('01990000-0000-7000-8000-000000001303', 'Go', 'technical'),
    ('01990000-0000-7000-8000-000000001304', 'SQL', 'technical'),
    ('01990000-0000-7000-8000-000000001305', 'PostgreSQL', 'technical'),
    ('01990000-0000-7000-8000-000000001306', 'Docker', 'tool'),
    ('01990000-0000-7000-8000-000000001307', 'Git', 'tool'),
    ('01990000-0000-7000-8000-000000001308', 'HTML', 'technical'),
    ('01990000-0000-7000-8000-000000001309', 'CSS', 'technical'),
    ('01990000-0000-7000-8000-000000001310', 'Svelte', 'technical'),
    ('01990000-0000-7000-8000-000000001311', 'Python', 'technical'),
    ('01990000-0000-7000-8000-000000001312', 'Flutter', 'technical'),
    ('01990000-0000-7000-8000-000000001313', 'Dart', 'technical'),
    ('01990000-0000-7000-8000-000000001314', 'Linux', 'technical'),
    ('01990000-0000-7000-8000-000000001315', 'Copywriting', 'technical'),
    ('01990000-0000-7000-8000-000000001316', 'SEO', 'technical'),
    ('01990000-0000-7000-8000-000000001317', 'Microsoft Excel', 'tool')
ON CONFLICT DO NOTHING;

INSERT INTO skills (name, category) VALUES
    -- Programming and web
    ('JavaScript', 'technical'), ('TypeScript', 'technical'), ('Python', 'technical'),
    ('Java', 'technical'), ('Go', 'technical'), ('PHP', 'technical'), ('C', 'technical'),
    ('C++', 'technical'), ('C#', 'technical'), ('Kotlin', 'technical'), ('Swift', 'technical'),
    ('Dart', 'technical'), ('Ruby', 'technical'), ('Rust', 'technical'), ('SQL', 'technical'),
    ('HTML', 'technical'), ('CSS', 'technical'), ('Svelte', 'technical'), ('SvelteKit', 'technical'),
    ('React', 'technical'), ('Next.js', 'technical'), ('Vue.js', 'technical'), ('Angular', 'technical'),
    ('Node.js', 'technical'), ('Express.js', 'technical'), ('Laravel', 'technical'),
    ('Django', 'technical'), ('Flask', 'technical'), ('FastAPI', 'technical'),
    ('Spring Boot', 'technical'), ('Flutter', 'technical'), ('React Native', 'technical'),
    ('Android Development', 'technical'), ('iOS Development', 'technical'),
    ('REST API', 'technical'), ('GraphQL', 'technical'), ('gRPC', 'technical'),
    -- Data and infrastructure
    ('PostgreSQL', 'technical'), ('MySQL', 'technical'), ('MongoDB', 'technical'),
    ('Redis', 'technical'), ('Data Analysis', 'technical'), ('Data Visualization', 'technical'),
    ('Machine Learning', 'technical'), ('Deep Learning', 'technical'),
    ('Natural Language Processing', 'technical'), ('Computer Vision', 'technical'),
    ('Statistics', 'technical'), ('Pandas', 'technical'), ('NumPy', 'technical'),
    ('TensorFlow', 'technical'), ('PyTorch', 'technical'), ('Linux', 'technical'),
    ('Networking', 'technical'), ('Cyber Security', 'technical'), ('Cloud Computing', 'technical'),
    ('DevOps', 'technical'), ('CI/CD', 'technical'), ('Software Testing', 'technical'),
    ('Unit Testing', 'technical'), ('System Design', 'technical'),
    -- Design
    ('UI Design', 'technical'), ('UX Design', 'technical'), ('UX Research', 'technical'),
    ('Graphic Design', 'technical'), ('Illustration', 'technical'), ('Motion Graphics', 'technical'),
    ('Video Editing', 'technical'), ('Photography', 'technical'), ('Copywriting', 'technical'),
    -- Business
    ('Digital Marketing', 'technical'), ('Social Media Marketing', 'technical'), ('SEO', 'technical'),
    ('Content Writing', 'technical'), ('Market Research', 'technical'), ('Sales', 'technical'),
    ('Business Analysis', 'technical'), ('Product Management', 'technical'),
    ('Project Management', 'technical'), ('Accounting', 'technical'), ('Financial Analysis', 'technical'),
    ('Taxation', 'technical'), ('Human Resources', 'technical'), ('Recruitment', 'technical'),
    ('Customer Service', 'technical'), ('Administration', 'technical'), ('Supply Chain', 'technical'),
    -- Soft skills
    ('Communication', 'soft'), ('Teamwork', 'soft'), ('Leadership', 'soft'),
    ('Problem Solving', 'soft'), ('Critical Thinking', 'soft'), ('Time Management', 'soft'),
    ('Adaptability', 'soft'), ('Creativity', 'soft'), ('Public Speaking', 'soft'),
    ('Negotiation', 'soft'), ('Attention to Detail', 'soft'), ('Presentation', 'soft'),
    ('Komunikasi', 'soft'), ('Kerja Sama Tim', 'soft'), ('Kepemimpinan', 'soft'),
    -- Languages
    ('Bahasa Indonesia', 'language'), ('English', 'language'), ('Japanese', 'language'),
    ('Mandarin', 'language'), ('Korean', 'language'), ('Arabic', 'language'), ('German', 'language'),
    ('French', 'language'),
    -- Tools
    ('Git', 'tool'), ('GitHub', 'tool'), ('Docker', 'tool'), ('Kubernetes', 'tool'), ('Figma', 'tool'),
    ('Adobe Photoshop', 'tool'), ('Adobe Illustrator', 'tool'), ('Adobe Premiere Pro', 'tool'),
    ('Canva', 'tool'), ('Microsoft Excel', 'tool'), ('Microsoft Word', 'tool'),
    ('Microsoft PowerPoint', 'tool'), ('Google Sheets', 'tool'), ('Power BI', 'tool'),
    ('Tableau', 'tool'), ('Jira', 'tool'), ('Notion', 'tool'), ('Postman', 'tool'),
    ('AutoCAD', 'tool'), ('SAP', 'tool')
ON CONFLICT (name) DO NOTHING;

-- Profiles of the S1 demo accounts (the admin account gets none).
INSERT INTO profiles (user_id, role, full_name, headline, bio, location_city, location_province, language,
                      preferences)
VALUES
    ('01990000-0000-7000-8000-000000000001', 'seeker', 'Budi Santoso', 'Mahasiswa Informatika',
     'Suka membangun aplikasi web dan belajar hal baru.', 'Bandung', 'Jawa Barat', 'id',
     '{"employment_type":["internship"],"experience_level":["internship","entry_level"],"remote":true,"industries":["technology"]}'),
    ('01990000-0000-7000-8000-000000000002', 'employer', 'Demo Employer', NULL, NULL, NULL, NULL, 'id', NULL),
    ('01990000-0000-7000-8000-000000000003', 'campus', 'Demo Campus', NULL, NULL, NULL, NULL, 'id', NULL),
    ('01990000-0000-7000-8000-000000000005', 'seeker', 'Unverified Seeker', NULL, NULL, NULL, NULL, 'id', NULL)
ON CONFLICT (user_id) DO NOTHING;

-- The demo seeker's lists, only when the profile has none yet.
INSERT INTO educations (profile_id, institution, degree, field_of_study, gpa, start_date, is_current)
SELECT p.id, 'Universitas Indonesia', 'S1', 'Ilmu Komputer', '3.65', DATE '2023-08-01', true
FROM profiles p
WHERE p.user_id = '01990000-0000-7000-8000-000000000001'
  AND NOT EXISTS (SELECT 1 FROM educations e WHERE e.profile_id = p.id);

INSERT INTO experiences (profile_id, company_name, position, employment_type, start_date, end_date,
                         description, achievements)
SELECT p.id, 'Startup Kampus', 'Frontend Intern', 'internship', DATE '2025-06-01', DATE '2025-08-31',
       'Membangun komponen antarmuka dengan Svelte.', '["Merilis 5 fitur"]'
FROM profiles p
WHERE p.user_id = '01990000-0000-7000-8000-000000000001'
  AND NOT EXISTS (SELECT 1 FROM experiences x WHERE x.profile_id = p.id);

INSERT INTO user_skills (profile_id, skill_id, level)
SELECT p.id, s.id, v.level
FROM profiles p
JOIN (VALUES ('JavaScript', 'intermediate'), ('Svelte', 'intermediate'), ('Go', 'beginner'),
             ('Communication', 'advanced')) AS v(name, level) ON true
JOIN skills s ON s.name = v.name
WHERE p.user_id = '01990000-0000-7000-8000-000000000001'
ON CONFLICT (profile_id, skill_id) DO NOTHING;

INSERT INTO portfolios (profile_id, title, url, type)
SELECT p.id, 'GitHub', 'https://github.com/findme-demo', 'github'
FROM profiles p
WHERE p.user_id = '01990000-0000-7000-8000-000000000001'
  AND NOT EXISTS (SELECT 1 FROM portfolios x WHERE x.profile_id = p.id);

-- Completeness of the demo seeker (domain.Completeness): name 10 + headline 10 + bio 10 +
-- location 5 + education 15 + experience 10 + 3+ skills 15 = 75.
UPDATE profiles SET profile_completeness = 75
WHERE user_id = '01990000-0000-7000-8000-000000000001' AND profile_completeness = 0;
