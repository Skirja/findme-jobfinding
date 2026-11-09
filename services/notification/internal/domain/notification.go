// Package domain holds the Notification types and rules (SRS FR-901–FR-909,
// ERD §11): notification types and channels, the preference rules and the
// email log states.
package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrNotFound is a notification that does not exist or belongs to another
// user.
var ErrNotFound = errors.New("not found")

// Type is the kind of an in-app notification (FR-901).
type Type string

// Notification types.
const (
	TypeApplicationStatus    Type = "application_status"
	TypeJobAlert             Type = "job_alert"
	TypeMessage              Type = "message"
	TypeSystem               Type = "system"
	TypePayment              Type = "payment"
	TypeOrganizationVerified Type = "organization_verified"
)

// Valid reports whether t is one of the six types.
func (t Type) Valid() bool {
	switch t {
	case TypeApplicationStatus, TypeJobAlert, TypeMessage, TypeSystem, TypePayment, TypeOrganizationVerified:
		return true
	}
	return false
}

// Channel records how a notification was delivered.
type Channel string

// Channels.
const (
	ChannelInApp Channel = "in_app"
	ChannelEmail Channel = "email"
	ChannelBoth  Channel = "both"
)

// Notification is one in-app notification of a user.
type Notification struct {
	ID     uuid.UUID
	UserID uuid.UUID
	Type   Type
	Title  string
	Body   *string
	// Data holds the context of the notification; "kind" names the message
	// so the web app can render it in the reader's language.
	Data      map[string]any
	Channel   Channel
	IsRead    bool
	ReadAt    *time.Time
	SentAt    *time.Time
	CreatedAt time.Time
}

// Preferences are a user's notification toggles (FR-907).
type Preferences struct {
	// EmailNotifications is the master switch of event emails.
	EmailNotifications bool
	ApplicationStatus  bool
	JobAlerts          bool
	Messages           bool
	System             bool
}

// DefaultPreferences applies when the user never changed them: all on.
func DefaultPreferences() Preferences {
	return Preferences{EmailNotifications: true, ApplicationStatus: true, JobAlerts: true, Messages: true, System: true}
}

// Allows reports whether the type toggle lets a notification of type t
// through. payment and organization_verified concern the account itself
// and have no toggle.
func (p Preferences) Allows(t Type) bool {
	switch t {
	case TypeApplicationStatus:
		return p.ApplicationStatus
	case TypeJobAlert:
		return p.JobAlerts
	case TypeMessage:
		return p.Messages
	case TypeSystem:
		return p.System
	}
	return true
}

// PreferencesPatch is a partial update; nil fields keep their value.
type PreferencesPatch struct {
	EmailNotifications *bool
	ApplicationStatus  *bool
	JobAlerts          *bool
	Messages           *bool
	System             *bool
}

// Apply returns p with the fields of patch set.
func (p Preferences) Apply(patch PreferencesPatch) Preferences {
	set := func(dst *bool, v *bool) {
		if v != nil {
			*dst = *v
		}
	}
	set(&p.EmailNotifications, patch.EmailNotifications)
	set(&p.ApplicationStatus, patch.ApplicationStatus)
	set(&p.JobAlerts, patch.JobAlerts)
	set(&p.Messages, patch.Messages)
	set(&p.System, patch.System)
	return p
}

// EmailStatus is the state of an email log row (FR-908).
type EmailStatus string

// Email states. bounced is reserved for provider webhooks.
const (
	EmailQueued  EmailStatus = "queued"
	EmailSent    EmailStatus = "sent"
	EmailFailed  EmailStatus = "failed"
	EmailBounced EmailStatus = "bounced"
)

// EmailLog is one row of notification.email_logs (FR-908). Data holds the
// template variables; it never holds a token or link.
type EmailLog struct {
	ID                uuid.UUID
	Recipient         string
	Subject           string
	Template          string
	Data              map[string]string
	Status            EmailStatus
	ProviderMessageID *string
	Error             *string
	Attempts          int
	NextAttemptAt     time.Time
	SentAt            *time.Time
	CreatedAt         time.Time
}
