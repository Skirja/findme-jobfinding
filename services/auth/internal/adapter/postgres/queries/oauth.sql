-- OAuth identities (ERD §4.3).

-- name: OAuthUser :one
SELECT user_id FROM oauth_accounts WHERE provider = $1 AND provider_user_id = $2;

-- name: LinkOAuth :exec
INSERT INTO oauth_accounts (id, user_id, provider, provider_user_id, provider_email, provider_metadata, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);
