-- Removes the Q3 performance dataset (perf-seed.sql) and the rows the k6 runs created
-- for the perf accounts, directly or as event side effects (ADR-0035). Every perf user,
-- organization and job id starts with 0199ffff-, every perf email ends in
-- @perf.findme.test. Run as the Postgres superuser: `node tests/perf/scripts/seed.mjs --cleanup`.
--
-- Not removed here: the outbox_events and processed_events rows of the run (they carry no
-- user column; each service's retention purge removes them) and the resume objects ai.js
-- and apply.js uploaded to Garage (about 220 small PDFs; neither this file nor
-- `pnpm db:reset` touches Garage). End a perf window with `pnpm db:reset` (ADR-0035).
\set ON_ERROR_STOP on

BEGIN;

-- Rows the k6 scripts created through the API, or the consumers created from their
-- events, for perf users (uuidv7 ids).
DELETE FROM chat.messages
WHERE conversation_id IN (SELECT id FROM chat.conversations WHERE seeker_id::text LIKE '0199ffff-%');
DELETE FROM chat.conversations WHERE seeker_id::text LIKE '0199ffff-%';
DELETE FROM chat.presence WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM notification.notifications WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM notification.notification_preferences WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM notification.recipient_contacts WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM notification.email_logs WHERE recipient_email LIKE '%@perf.findme.test';
DELETE FROM ai.resume_analyses WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM ai.job_recommendations WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM ai.recommendation_runs WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM ai.career_paths WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM ai.skill_badges WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM ai.skill_assessments WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM job.applicant_search_projection WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM job.saved_jobs WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM job.applications WHERE user_id::text LIKE '0199ffff-%';
DELETE FROM job.jobs WHERE organization_id::text LIKE '0199ffff-%';
DELETE FROM job.organization_members WHERE organization_id::text LIKE '0199ffff-%';
DELETE FROM job.organizations WHERE id::text LIKE '0199ffff-%';
-- Resumes, skills, education and the rest of a profile cascade from user_profile.profiles.
DELETE FROM user_profile.profiles WHERE user_id::text LIKE '0199ffff-%';
-- Sessions cascade from auth.users.
DELETE FROM auth.users WHERE id::text LIKE '0199ffff-%';

COMMIT;
