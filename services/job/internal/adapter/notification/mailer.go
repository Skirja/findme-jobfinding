// Package notification sends the Job transactional emails (member
// invitations) through the Notification gRPC API (SendTransactionalEmail).
// One-time links travel only here, never through NATS.
package notification

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	notificationv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/notification/v1"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
)

// Mailer implements organization.Mailer over a Notification EmailService
// client.
type Mailer struct {
	Client notificationv1.EmailServiceClient
}

// SendInvite calls SendTransactionalEmail with TEMPLATE_MEMBER_INVITE.
func (m Mailer) SendInvite(ctx context.Context, i organization.Invite) error {
	req := &notificationv1.SendTransactionalEmailRequest{}
	req.SetTemplate(notificationv1.Template_TEMPLATE_MEMBER_INVITE)
	req.SetEmail(i.To)
	req.SetVariables(map[string]string{"link": i.Link, "organization_name": i.OrganizationName})
	req.SetLocale(i.Locale)
	req.SetIdempotencyKey(i.IdempotencyKey)
	_, err := m.Client.SendTransactionalEmail(ctx, req)
	switch status.Code(err) {
	case codes.InvalidArgument, codes.PermissionDenied, codes.Unauthenticated:
		// The request or the caller is refused; retrying cannot help.
		return fmt.Errorf("%w: %w", organization.ErrPermanent, err)
	}
	return err
}
