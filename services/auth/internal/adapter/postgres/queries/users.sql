-- Accounts (ERD §4.1).

-- name: CreateUser :exec
INSERT INTO users (id, email, password_hash, role, status, email_verified, email_verified_at,
                   age_confirmed_at, terms_version, terms_accepted_at, consent_ip, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $12);

-- name: UserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: UserByID :one
SELECT * FROM users WHERE id = $1;

-- name: SetPassword :execrows
UPDATE users SET password_hash = $2, updated_at = $3 WHERE id = $1;

-- name: MarkEmailVerified :execrows
UPDATE users SET email_verified = true, email_verified_at = $2, updated_at = $2
WHERE id = $1 AND NOT email_verified;

-- name: SetLastLogin :execrows
UPDATE users SET last_login_at = $2 WHERE id = $1;
