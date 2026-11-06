-- FINDME: one schema and one login role per service (ERD §2).
-- Run once by the postgres image entrypoint (psql, ON_ERROR_STOP=1) on an
-- empty data volume. Role passwords come from the container environment.

\getenv auth_password FINDME_DB_AUTH_PASSWORD
\getenv user_password FINDME_DB_USER_PASSWORD
\getenv job_password FINDME_DB_JOB_PASSWORD
\getenv chat_password FINDME_DB_CHAT_PASSWORD
\getenv payment_password FINDME_DB_PAYMENT_PASSWORD
\getenv ai_password FINDME_DB_AI_PASSWORD
\getenv admin_password FINDME_DB_ADMIN_PASSWORD
\getenv notification_password FINDME_DB_NOTIFICATION_PASSWORD

REVOKE CREATE ON SCHEMA public FROM PUBLIC;

CREATE ROLE findme_auth LOGIN PASSWORD :'auth_password';
CREATE SCHEMA auth AUTHORIZATION findme_auth;
ALTER ROLE findme_auth SET search_path = auth, public;

CREATE ROLE findme_user LOGIN PASSWORD :'user_password';
CREATE SCHEMA user_profile AUTHORIZATION findme_user;
ALTER ROLE findme_user SET search_path = user_profile, public;

CREATE ROLE findme_job LOGIN PASSWORD :'job_password';
CREATE SCHEMA job AUTHORIZATION findme_job;
ALTER ROLE findme_job SET search_path = job, public;

CREATE ROLE findme_chat LOGIN PASSWORD :'chat_password';
CREATE SCHEMA chat AUTHORIZATION findme_chat;
ALTER ROLE findme_chat SET search_path = chat, public;

CREATE ROLE findme_payment LOGIN PASSWORD :'payment_password';
CREATE SCHEMA payment AUTHORIZATION findme_payment;
ALTER ROLE findme_payment SET search_path = payment, public;

CREATE ROLE findme_ai LOGIN PASSWORD :'ai_password';
CREATE SCHEMA ai AUTHORIZATION findme_ai;
ALTER ROLE findme_ai SET search_path = ai, public;

CREATE ROLE findme_admin LOGIN PASSWORD :'admin_password';
CREATE SCHEMA admin AUTHORIZATION findme_admin;
ALTER ROLE findme_admin SET search_path = admin, public;

CREATE ROLE findme_notification LOGIN PASSWORD :'notification_password';
CREATE SCHEMA notification AUTHORIZATION findme_notification;
ALTER ROLE findme_notification SET search_path = notification, public;

-- Shared extensions, created once in public (used by Job search, ADR-0014).
CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;
CREATE EXTENSION IF NOT EXISTS unaccent WITH SCHEMA public;
