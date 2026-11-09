-- Accounts, refresh sessions, OAuth links and one-time email tokens
-- (ERD §4, slice S1). The consent columns record the age confirmation and
-- terms acceptance of LEG-04 (timestamp, IP, terms version).

-- +goose Up
CREATE TABLE users (
    id                uuid         PRIMARY KEY DEFAULT uuidv7(),
    email             varchar(255) NOT NULL,
    password_hash     varchar(255),
    role              varchar(20)  NOT NULL CHECK (role IN ('seeker', 'employer', 'campus', 'admin')),
    status            varchar(20)  NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'banned')),
    email_verified    boolean      NOT NULL DEFAULT false,
    email_verified_at timestamptz,
    age_confirmed_at  timestamptz  NOT NULL,
    terms_version     varchar(20)  NOT NULL,
    terms_accepted_at timestamptz  NOT NULL,
    consent_ip        varchar(45),
    last_login_at     timestamptz,
    created_at        timestamptz  NOT NULL DEFAULT now(),
    updated_at        timestamptz  NOT NULL DEFAULT now(),
    deleted_at        timestamptz,
    CONSTRAINT users_email_lower CHECK (email = lower(email))
);

CREATE UNIQUE INDEX idx_users_email ON users (email);

CREATE TABLE sessions (
    id                 uuid         PRIMARY KEY DEFAULT uuidv7(),
    user_id            uuid         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    refresh_token_hash varchar(255) NOT NULL,
    token_family_id    uuid         NOT NULL,
    rotated_at         timestamptz,
    ip_address         varchar(45),
    user_agent         text,
    expires_at         timestamptz  NOT NULL,
    created_at         timestamptz  NOT NULL DEFAULT now(),
    revoked_at         timestamptz
);

CREATE UNIQUE INDEX idx_sessions_refresh_token_hash ON sessions (refresh_token_hash);
CREATE INDEX idx_sessions_user_expires ON sessions (user_id, expires_at);
CREATE INDEX idx_sessions_token_family ON sessions (token_family_id);

CREATE TABLE oauth_accounts (
    id                uuid         PRIMARY KEY DEFAULT uuidv7(),
    user_id           uuid         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    provider          varchar(20)  NOT NULL CHECK (provider IN ('google', 'linkedin')),
    provider_user_id  varchar(255) NOT NULL,
    provider_email    varchar(255),
    provider_metadata jsonb,
    created_at        timestamptz  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_oauth_accounts_provider_user ON oauth_accounts (provider, provider_user_id);
CREATE INDEX idx_oauth_accounts_user ON oauth_accounts (user_id);

CREATE TABLE email_verification_tokens (
    id          uuid         PRIMARY KEY DEFAULT uuidv7(),
    user_id     uuid         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash  varchar(255) NOT NULL,
    expires_at  timestamptz  NOT NULL,
    consumed_at timestamptz,
    created_at  timestamptz  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_email_verification_tokens_token_hash ON email_verification_tokens (token_hash);
CREATE INDEX idx_email_verification_tokens_user ON email_verification_tokens (user_id);

CREATE TABLE password_reset_tokens (
    id          uuid         PRIMARY KEY DEFAULT uuidv7(),
    user_id     uuid         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash  varchar(255) NOT NULL,
    expires_at  timestamptz  NOT NULL,
    consumed_at timestamptz,
    created_at  timestamptz  NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_password_reset_tokens_token_hash ON password_reset_tokens (token_hash);
CREATE INDEX idx_password_reset_tokens_user ON password_reset_tokens (user_id);

-- +goose Down
DROP TABLE password_reset_tokens;
DROP TABLE email_verification_tokens;
DROP TABLE oauth_accounts;
DROP TABLE sessions;
DROP TABLE users;
