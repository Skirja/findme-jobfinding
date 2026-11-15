-- Removes the Q3 performance dataset (perf-seed.sql) and whatever the k6 runs created
-- for the perf accounts (ADR-0035). Every perf row has an id or owner starting with
-- 0199ffff-. Run as the Postgres superuser: `node tests/perf/scripts/seed.mjs --cleanup`.
\set ON_ERROR_STOP on

BEGIN;

-- Rows the k6 scripts created through the API for perf users (uuidv7 ids).
DELETE FROM chat.messages
WHERE conversation_id IN (SELECT id FROM chat.conversations WHERE seeker_id::text LIKE '0199ffff-%');
DELETE FROM chat.conversations WHERE seeker_id::text LIKE '0199ffff-%';
DELETE FROM job.saved_jobs WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM job.applications WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM job.jobs WHERE organization_id::text LIKE '0199ffff-%';
DELETE FROM job.organization_members WHERE organization_id::text LIKE '0199ffff-%';
DELETE FROM job.organizations WHERE id::text LIKE '0199ffff-%';
DELETE FROM user_profile.resumes
WHERE profile_id IN (SELECT id FROM user_profile.profiles WHERE user_id::text LIKE '0199ffff-%');
DELETE FROM user_profile.profiles WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM ai.resume_analyses WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM auth.users WHERE id::text LIKE '0199ffff-%';

COMMIT;
