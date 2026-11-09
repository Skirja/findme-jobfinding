// Package notification sends the Auth transactional emails through the
// Notification gRPC API (SendTransactionalEmail). One-time links travel
// only here, never through NATS.
package notification

import (
	"context"
	"fmt"

	notificationv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/notification/v1"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
)

// Mailer implements auth.Mailer over a Notification EmailService client.
type Mailer struct {
	Client notificationv1.EmailServiceClient
}

var templates = map[string]notificationv1.Template{
	auth.TemplateVerifyEmail:   notificationv1.Template_TEMPLATE_VERIFY_EMAIL,
	auth.TemplateResetPassword: notificationv1.Template_TEMPLATE_RESET_PASSWORD,
}

// Send calls SendTransactionalEmail.
func (m Mailer) Send(ctx context.Context, e auth.Email) error {
	tpl, ok := templates[e.Template]
	if !ok {
		return fmt.Errorf("notification: unknown template %q", e.Template)
	}
	req := &notificationv1.SendTransactionalEmailRequest{}
	req.SetTemplate(tpl)
	req.SetEmail(e.To)
	req.SetUserId(e.UserID.String())
	req.SetVariables(map[string]string{"link": e.Link})
	req.SetLocale(e.Locale)
	req.SetIdempotencyKey(e.IdempotencyKey)
	_, err := m.Client.SendTransactionalEmail(ctx, req)
	return err
}
