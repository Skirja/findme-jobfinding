package notify

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// Request is one notification to deliver to a user, built by an event
// consumer (FR-909).
type Request struct {
	UserID uuid.UUID
	Type   domain.Type
	// Title and Body are stored in Indonesian; Data["kind"] lets the web
	// app render the message in the reader's language.
	Title string
	Body  *string
	Data  map[string]any
	// Email, when set, also queues an email of that template.
	Email *EmailRequest
}

// EmailRequest names an event email template and its variables. The
// variables are stored in the email log, so they never hold a token.
type EmailRequest struct {
	Template string
	Data     map[string]string
}

var errUnknownTemplate = errors.New("notify: unknown email template")

// Dispatch delivers r inside the consumer's transaction (FR-909): a type
// the user opted out of is dropped; otherwise the in-app notification is
// stored and, when the user keeps email on and has a contact, the email is
// queued for the worker. A redelivered event never gets here twice, since
// the consumer marks it processed in the same transaction.
func (s *Service) Dispatch(ctx context.Context, tx Tx, r Request) error {
	if !r.Type.Valid() {
		return errors.New("notify: invalid notification type")
	}
	// An event about an erased account arrives too late: drop it.
	if erased, err := tx.IsErased(ctx, r.UserID); err != nil || erased {
		return err
	}
	prefs, err := tx.Preferences(ctx, r.UserID)
	if err != nil {
		return err
	}
	if !prefs.Allows(r.Type) {
		return nil
	}
	now := s.now()
	channel := domain.ChannelInApp
	if r.Email != nil && prefs.EmailNotifications {
		queued, err := s.queueEmail(ctx, tx, r.UserID, *r.Email)
		if err != nil {
			return err
		}
		if queued {
			channel = domain.ChannelBoth
		}
	}
	return tx.InsertNotification(ctx, domain.Notification{
		ID: uuid.Must(uuid.NewV7()), UserID: r.UserID, Type: r.Type, Title: r.Title, Body: r.Body, Data: r.Data,
		Channel: channel, SentAt: &now, CreatedAt: now,
	})
}

// queueEmail queues an email to the user's contact; it reports false when
// the user has none.
func (s *Service) queueEmail(ctx context.Context, tx Tx, userID uuid.UUID, e EmailRequest) (bool, error) {
	subject, err := mail.Subject(e.Template, e.Data)
	if err != nil {
		return false, errUnknownTemplate
	}
	to, ok, err := tx.ContactEmail(ctx, userID)
	if err != nil || !ok {
		return false, err
	}
	now := s.now()
	return true, tx.InsertEmail(ctx, domain.EmailLog{
		ID: uuid.Must(uuid.NewV7()), Recipient: to, Subject: subject, Template: e.Template, Data: e.Data,
		Status: domain.EmailQueued, NextAttemptAt: now, CreatedAt: now,
	})
}
