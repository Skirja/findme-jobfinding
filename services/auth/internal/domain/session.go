package domain

import (
	"time"

	"github.com/google/uuid"
)

// SessionToken is one refresh token (a row of auth.sessions). Every token of
// a session shares FamilyID, which is the session ID in the JWT `sid` claim;
// a refresh marks the token rotated and inserts its successor.
type SessionToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	FamilyID  uuid.UUID
	RotatedAt *time.Time
	IPAddress *string
	UserAgent *string
	ExpiresAt time.Time
	CreatedAt time.Time
	RevokedAt *time.Time
}

// SessionView is one signed-in device (FR-119).
type SessionView struct {
	ID         uuid.UUID
	Current    bool
	IPAddress  *string
	UserAgent  *string
	CreatedAt  time.Time
	LastUsedAt time.Time
	ExpiresAt  time.Time
}

// OneTimeToken is an email verification or password reset token
// (ERD §4.4, §4.5); only its hash is stored.
type OneTimeToken struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	TokenHash  string
	ExpiresAt  time.Time
	ConsumedAt *time.Time
	CreatedAt  time.Time
}

// OAuthAccount links a provider identity to a user (ERD §4.3).
type OAuthAccount struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	Provider       string
	ProviderUserID string
	ProviderEmail  *string
	CreatedAt      time.Time
}
