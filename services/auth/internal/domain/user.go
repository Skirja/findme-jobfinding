// Package domain holds the Auth entities and rules: accounts, roles, the
// password policy, refresh sessions and one-time tokens (SRS FR-101–FR-121,
// ERD §4). It has no I/O.
package domain

import (
	"errors"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
)

// Errors of the Auth domain. The transport maps them to HTTP (API.md §15).
var (
	ErrNotFound                 = errors.New("not found")
	ErrEmailTaken               = errors.New("email already registered")
	ErrPasswordTooWeak          = errors.New("password does not meet the policy")
	ErrPasswordTooLong          = errors.New("password longer than 72 bytes")
	ErrRefreshInProgress        = errors.New("refresh token rotated by a concurrent refresh")
	ErrRoleNotAllowed           = errors.New("role not allowed")
	ErrAgeNotConfirmed          = errors.New("age confirmation required")
	ErrTermsNotAccepted         = errors.New("terms not accepted")
	ErrInvalidCredentials       = errors.New("invalid email or password")
	ErrAccountUnavailable       = errors.New("account unavailable")
	ErrSessionInvalid           = errors.New("session invalid")
	ErrTokenInvalid             = errors.New("token invalid, expired or already used")
	ErrCurrentPasswordIncorrect = errors.New("current password incorrect")
)

// Role is a platform role (API.md §2.3).
type Role string

// Roles.
const (
	RoleSeeker   Role = "seeker"
	RoleEmployer Role = "employer"
	RoleCampus   Role = "campus"
	RoleAdmin    Role = "admin"
)

// SelfService reports whether users may pick r when registering (FR-101):
// admin accounts come only from the protected bootstrap command.
func (r Role) SelfService() bool {
	return r == RoleSeeker || r == RoleEmployer || r == RoleCampus
}

// Status is the account status.
type Status string

// Statuses.
const (
	StatusActive    Status = "active"
	StatusSuspended Status = "suspended"
	StatusBanned    Status = "banned"
)

// User is an account (auth.users).
type User struct {
	ID              uuid.UUID
	Email           string
	PasswordHash    *string
	Role            Role
	Status          Status
	EmailVerified   bool
	EmailVerifiedAt *time.Time
	AgeConfirmedAt  time.Time
	TermsVersion    string
	TermsAcceptedAt time.Time
	ConsentIP       *string
	LastLoginAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       *time.Time
	// SuspendedUntil is the end of the current suspension (FR-704).
	SuspendedUntil *time.Time
	// StatusReason is the reason of the current suspension or ban.
	StatusReason *string
}

// Available reports whether the account may sign in: active and not deleted.
func (u User) Available() bool {
	return u.Status == StatusActive && u.DeletedAt == nil
}

// SuspensionLapsed reports whether u is suspended and its suspension has
// ended at now: it is then treated as active and set back to active at
// login or refresh (lazy expiry, ADR-0029 §3).
func (u User) SuspensionLapsed(now time.Time) bool {
	return u.Status == StatusSuspended && u.SuspendedUntil != nil && !u.SuspendedUntil.After(now)
}

// EffectiveStatus is the status at now, with a lapsed suspension reported
// as active.
func (u User) EffectiveStatus(now time.Time) Status {
	if u.SuspensionLapsed(now) {
		return StatusActive
	}
	return u.Status
}

// Reactivated returns u with a lapsed suspension lifted.
func (u User) Reactivated() User {
	u.Status, u.SuspendedUntil, u.StatusReason = StatusActive, nil, nil
	return u
}

// NormalizeEmail trims and lower-cases an email; emails are stored
// lower-cased (ERD §4.1).
func NormalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// MinPasswordLength is the shortest accepted password (FR-102).
const MinPasswordLength = 8

// MaxPasswordBytes is the bcrypt input limit; longer passwords are rejected
// rather than silently truncated.
const MaxPasswordBytes = 72

// ValidatePassword enforces FR-102: at least 8 characters with an uppercase
// letter, a digit and a symbol. Any character that is not a letter or a
// digit counts as a symbol. A password over 72 bytes (UTF-8) is
// ErrPasswordTooLong, because bcrypt reads no more.
func ValidatePassword(pw string) error {
	if len(pw) > MaxPasswordBytes {
		return ErrPasswordTooLong
	}
	var upper, digit, symbol bool
	n := 0
	for _, r := range pw {
		n++
		switch {
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsDigit(r):
			digit = true
		case !unicode.IsLetter(r):
			symbol = true
		}
	}
	if n < MinPasswordLength || !upper || !digit || !symbol {
		return ErrPasswordTooWeak
	}
	return nil
}
