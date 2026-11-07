-- FINDME dev-only reset (`pnpm db:reset`, ERD §16): drops and recreates the
-- 8 service schemas, keeping the roles from init/00-roles-schemas.sql.
-- Never run against production.
SET client_min_messages = warning;
DROP SCHEMA IF EXISTS auth CASCADE;
CREATE SCHEMA auth AUTHORIZATION findme_auth;
DROP SCHEMA IF EXISTS user_profile CASCADE;
CREATE SCHEMA user_profile AUTHORIZATION findme_user;
DROP SCHEMA IF EXISTS job CASCADE;
CREATE SCHEMA job AUTHORIZATION findme_job;
DROP SCHEMA IF EXISTS chat CASCADE;
CREATE SCHEMA chat AUTHORIZATION findme_chat;
DROP SCHEMA IF EXISTS payment CASCADE;
CREATE SCHEMA payment AUTHORIZATION findme_payment;
DROP SCHEMA IF EXISTS ai CASCADE;
CREATE SCHEMA ai AUTHORIZATION findme_ai;
DROP SCHEMA IF EXISTS admin CASCADE;
CREATE SCHEMA admin AUTHORIZATION findme_admin;
DROP SCHEMA IF EXISTS notification CASCADE;
CREATE SCHEMA notification AUTHORIZATION findme_notification;
