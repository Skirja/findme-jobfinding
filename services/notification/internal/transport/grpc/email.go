// Package grpctransport is the gRPC transport of Notification: the
// EmailService that Auth and Job call to send transactional emails carrying
// one-time links (API.md §13.2). The links never travel through NATS.
package grpctransport

import (
	"context"
	"errors"
	"log/slog"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	notificationv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/notification/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	appmail "github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// Allowlist maps each RPC of this package to its allowed callers (TDD §4.2).
var Allowlist = grpcx.Allowlist{
	notificationv1.EmailService_SendTransactionalEmail_FullMethodName: {"auth", "job"},
}

// EmailLog records each transactional email in notification.email_logs
// (FR-908).
type EmailLog interface {
	RecordEmail(ctx context.Context, e domain.EmailLog) error
}

// Idempotency remembers the message ID of each idempotency key for a while.
// Reserve stores id under key unless the key exists, and returns the stored
// ID and whether this call reserved it; Release forgets the key after a
// failed delivery so the caller can retry.
type Idempotency interface {
	Reserve(ctx context.Context, key, id string, ttl time.Duration) (string, bool, error)
	Release(ctx context.Context, key string) error
}

// IdempotencyTTL is how long a key deduplicates repeated requests.
const IdempotencyTTL = 24 * time.Hour

// EmailServer implements notificationv1.EmailServiceServer.
type EmailServer struct {
	notificationv1.UnimplementedEmailServiceServer
	sender appmail.Sender
	idem   Idempotency
	log    EmailLog
	from   string
	logger *slog.Logger
}

// NewEmailServer creates the server; from is the sender address.
func NewEmailServer(sender appmail.Sender, idem Idempotency, log EmailLog, from string, logger *slog.Logger) *EmailServer {
	return &EmailServer{sender: sender, idem: idem, log: log, from: from, logger: logger}
}

// SendTransactionalEmail renders the template and sends it once per
// idempotency key.
func (s *EmailServer) SendTransactionalEmail(ctx context.Context, req *notificationv1.SendTransactionalEmailRequest) (*notificationv1.SendTransactionalEmailResponse, error) {
	tpl, ok := appmail.TransactionalTemplate(templateName(req.GetTemplate()))
	if !ok {
		return nil, status.Error(codes.InvalidArgument, "unknown template")
	}
	to, err := address(req.GetEmail())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid recipient")
	}
	link := req.GetVariables()["link"]
	if !validLink(link) {
		return nil, status.Error(codes.InvalidArgument, "variables.link must be an absolute http(s) URL")
	}
	vars, err := tpl.Variables(req.GetVariables())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	key := req.GetIdempotencyKey()
	if key == "" || len(key) > 255 {
		return nil, status.Error(codes.InvalidArgument, "idempotency_key is required")
	}
	caller, _ := grpcx.Caller(ctx)
	// Keys are scoped per caller so two services cannot collide.
	key = caller + ":" + key
	id, reserved, err := s.idem.Reserve(ctx, key, uuid.Must(uuid.NewV7()).String(), IdempotencyTTL)
	if err != nil {
		return nil, status.Error(codes.Unavailable, "idempotency store unavailable")
	}
	res := &notificationv1.SendTransactionalEmailResponse{}
	res.SetMessageId(id)
	if !reserved {
		return res, nil
	}
	m, err := tpl.Render(req.GetLocale(), link, vars)
	if err != nil {
		_ = s.idem.Release(ctx, key)
		return nil, status.Error(codes.Internal, "render failed")
	}
	m.From, m.To = s.from, to
	providerID, err := s.sender.Send(ctx, m)
	s.record(ctx, req.GetTemplate(), to, m.Subject, vars, providerID, err)
	if err != nil {
		_ = s.idem.Release(ctx, key)
		s.logger.ErrorContext(ctx, "send transactional email", "template", req.GetTemplate().String(), "user_id", req.GetUserId(),
			"error", appmail.MaskAddresses(err.Error()))
		return nil, status.Error(codes.Unavailable, "email delivery failed")
	}
	s.logger.InfoContext(ctx, "transactional email sent", "template", req.GetTemplate().String(), "user_id", req.GetUserId(), "message_id", id)
	return res, nil
}

// recordTimeout bounds the email log write.
const recordTimeout = 5 * time.Second

// record logs one delivery (FR-908). vars never holds the link, so the
// one-time token is not stored. The write outlives the caller's deadline,
// which the send may have used up; a failing write does not fail the
// delivery.
func (s *EmailServer) record(ctx context.Context, tpl notificationv1.Template, to, subject string, vars map[string]string, providerID string, sendErr error) {
	now := time.Now().UTC()
	e := domain.EmailLog{
		Recipient: to, Subject: subject, Template: templateName(tpl), Data: vars, Attempts: 1, CreatedAt: now,
	}
	if sendErr != nil {
		msg := sendErr.Error()
		e.Status, e.Error = domain.EmailFailed, &msg
	} else {
		e.Status, e.SentAt = domain.EmailSent, &now
		if providerID != "" {
			e.ProviderMessageID = &providerID
		}
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	if err := s.log.RecordEmail(ctx, e); err != nil {
		s.logger.ErrorContext(ctx, "record email log", "template", e.Template, "error", err.Error())
	}
}

// templateName is the log name of a template: TEMPLATE_VERIFY_EMAIL is
// verify_email.
func templateName(t notificationv1.Template) string {
	return strings.ToLower(strings.TrimPrefix(t.String(), "TEMPLATE_"))
}

// address accepts one plain address, which also rules out header injection.
func address(raw string) (string, error) {
	if strings.ContainsAny(raw, "\r\n") {
		return "", errInvalid
	}
	a, err := mail.ParseAddress(raw)
	if err != nil || a.Name != "" || a.Address != raw {
		return "", errInvalid
	}
	return a.Address, nil
}

var errInvalid = errors.New("invalid address")

func validLink(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}
