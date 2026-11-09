package grpctransport_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	notificationv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/notification/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
	grpctransport "github.com/Skirja/findme-jobfinding/services/notification/internal/transport/grpc"
)

type fakeSender struct {
	mu   sync.Mutex
	sent []mail.Message
	err  error
}

func (s *fakeSender) Send(_ context.Context, m mail.Message) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return "", s.err
	}
	s.sent = append(s.sent, m)
	return "<provider-1@relay>", nil
}

// memLog records the email log rows.
type memLog struct {
	mu   sync.Mutex
	rows []domain.EmailLog
}

func (l *memLog) RecordEmail(_ context.Context, e domain.EmailLog) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.rows = append(l.rows, e)
	return nil
}

type memIdem struct {
	mu sync.Mutex
	m  map[string]string
}

func (i *memIdem) Reserve(_ context.Context, key, id string, _ time.Duration) (string, bool, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if v, ok := i.m[key]; ok {
		return v, false, nil
	}
	i.m[key] = id
	return id, true, nil
}

func (i *memIdem) Release(_ context.Context, key string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.m, key)
	return nil
}

// dial serves the EmailService through the real grpcx chain (service token
// and allowlist) and returns clients authenticated as each caller.
func dial(t *testing.T, sender *fakeSender) map[string]notificationv1.EmailServiceClient {
	t.Helper()
	return dialWithLog(t, sender, &memLog{})
}

func dialWithLog(t *testing.T, sender *fakeSender, log *memLog) map[string]notificationv1.EmailServiceClient {
	t.Helper()
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	srv := grpcx.NewServer(grpcx.ServerConfig{
		CallerTokens: map[string]string{"auth-token": "auth", "job-token": "job", "chat-token": "chat"},
		Allowlist:    grpctransport.Allowlist,
		Logger:       logger,
	})
	notificationv1.RegisterEmailServiceServer(srv, grpctransport.NewEmailServer(sender, &memIdem{m: map[string]string{}}, log, "FINDME <no-reply@findme.test>", logger))
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	out := map[string]notificationv1.EmailServiceClient{}
	for caller, tok := range map[string]string{"auth": "auth-token", "job": "job-token", "chat": "chat-token"} {
		conn, err := grpcx.Dial("passthrough:///bufnet", tok,
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
			grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		out[caller] = notificationv1.NewEmailServiceClient(conn)
	}
	return out
}

func request(tpl notificationv1.Template, email, link, locale, key string) *notificationv1.SendTransactionalEmailRequest {
	r := &notificationv1.SendTransactionalEmailRequest{}
	r.SetTemplate(tpl)
	r.SetEmail(email)
	r.SetUserId("019a3b4c-5d6e-7f80-9123-456789abcdef")
	if link != "" {
		r.SetVariables(map[string]string{"link": link})
	}
	r.SetLocale(locale)
	r.SetIdempotencyKey(key)
	return r
}

// TC-AUTH-103, TC-AUTH-111: Auth sends the verification and reset links
// through SendTransactionalEmail; the email carries the link in the chosen
// locale.
func TestTC_AUTH_103_SendTransactionalEmail(t *testing.T) {
	sender := &fakeSender{}
	c := dial(t, sender)
	ctx := t.Context()
	res, err := c["auth"].SendTransactionalEmail(ctx, request(notificationv1.Template_TEMPLATE_VERIFY_EMAIL, "budi@example.com", "https://findme.test/verify-email?token=abc", "id", "verify:1"))
	if err != nil || res.GetMessageId() == "" {
		t.Fatalf("send = %v, %v", res, err)
	}
	if _, err := c["auth"].SendTransactionalEmail(ctx, request(notificationv1.Template_TEMPLATE_RESET_PASSWORD, "budi@example.com", "https://findme.test/reset-password?token=xyz", "en", "reset:1")); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 2 {
		t.Fatalf("sent = %d", len(sender.sent))
	}
	v, r := sender.sent[0], sender.sent[1]
	if v.To != "budi@example.com" || v.From != "FINDME <no-reply@findme.test>" || !strings.Contains(v.Text, "https://findme.test/verify-email?token=abc") ||
		!strings.Contains(v.HTML, "https://findme.test/verify-email?token=abc") || !strings.Contains(v.Subject, "Verifikasi") {
		t.Fatalf("verify mail = %+v", v)
	}
	if !strings.Contains(r.Subject, "Reset") || !strings.Contains(r.Text, "30 minutes") {
		t.Fatalf("reset mail (en) = %+v", r)
	}
}

// A repeated idempotency key returns the first message ID and sends nothing.
func TestTC_AUTH_103_Idempotent(t *testing.T) {
	sender := &fakeSender{}
	c := dial(t, sender)
	req := request(notificationv1.Template_TEMPLATE_VERIFY_EMAIL, "budi@example.com", "https://findme.test/verify-email?token=abc", "id", "verify:same")
	first, err := c["auth"].SendTransactionalEmail(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	again, err := c["auth"].SendTransactionalEmail(t.Context(), req)
	if err != nil || again.GetMessageId() != first.GetMessageId() || len(sender.sent) != 1 {
		t.Fatalf("again = %v, %v, sent %d", again, err, len(sender.sent))
	}
}

// A failed delivery releases the key so the caller may retry.
func TestSendFailureReleasesKey(t *testing.T) {
	sender := &fakeSender{err: errors.New("smtp down")}
	c := dial(t, sender)
	req := request(notificationv1.Template_TEMPLATE_VERIFY_EMAIL, "budi@example.com", "https://findme.test/verify-email?token=abc", "id", "verify:retry")
	if _, err := c["auth"].SendTransactionalEmail(t.Context(), req); status.Code(err) != codes.Unavailable {
		t.Fatalf("err = %v, want Unavailable", err)
	}
	sender.err = nil
	if _, err := c["auth"].SendTransactionalEmail(t.Context(), req); err != nil || len(sender.sent) != 1 {
		t.Fatalf("retry = %v, sent %d", err, len(sender.sent))
	}
}

// The allowlist admits Auth and Job only (API.md §13.2).
func TestAllowlist(t *testing.T) {
	c := dial(t, &fakeSender{})
	req := request(notificationv1.Template_TEMPLATE_VERIFY_EMAIL, "budi@example.com", "https://findme.test/v?token=1", "id", "k")
	if _, err := c["chat"].SendTransactionalEmail(t.Context(), req); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("chat = %v", err)
	}
	req.SetIdempotencyKey("k2")
	if _, err := c["job"].SendTransactionalEmail(t.Context(), req); err != nil {
		t.Fatalf("job = %v", err)
	}
}

func TestInvalidRequests(t *testing.T) {
	c := dial(t, &fakeSender{})
	for name, req := range map[string]*notificationv1.SendTransactionalEmailRequest{
		"no template":        request(notificationv1.Template_TEMPLATE_UNSPECIFIED, "a@b.co", "https://x/y", "id", "a"),
		"no email":           request(notificationv1.Template_TEMPLATE_VERIFY_EMAIL, "", "https://x/y", "id", "b"),
		"bad email":          request(notificationv1.Template_TEMPLATE_VERIFY_EMAIL, "not-an-email", "https://x/y", "id", "c"),
		"header injection":   request(notificationv1.Template_TEMPLATE_VERIFY_EMAIL, "a@b.co\r\nBcc: x@y.z", "https://x/y", "id", "d"),
		"no link":            request(notificationv1.Template_TEMPLATE_VERIFY_EMAIL, "a@b.co", "", "id", "e"),
		"non-http link":      request(notificationv1.Template_TEMPLATE_VERIFY_EMAIL, "a@b.co", "javascript:alert(1)", "id", "f"),
		"no idempotency key": request(notificationv1.Template_TEMPLATE_VERIFY_EMAIL, "a@b.co", "https://x/y", "id", ""),
	} {
		if _, err := c["auth"].SendTransactionalEmail(t.Context(), req); status.Code(err) != codes.InvalidArgument {
			t.Errorf("%s: err = %v, want InvalidArgument", name, err)
		}
	}
	invite := request(notificationv1.Template_TEMPLATE_MEMBER_INVITE, "a@b.co", "https://x/y", "id", "g")
	invite.SetVariables(map[string]string{"link": "https://x/y"})
	if _, err := c["job"].SendTransactionalEmail(t.Context(), invite); status.Code(err) != codes.InvalidArgument {
		t.Errorf("member invite without organization_name: %v", err)
	}
}

// TC-ORG-226: Job sends the member invitation through
// SendTransactionalEmail; the organization name is escaped in the HTML
// body and the link is carried in both bodies.
func TestTC_ORG_226_MemberInviteEmail(t *testing.T) {
	sender := &fakeSender{}
	c := dial(t, sender)
	link := "https://findme.test/invitations/accept?token=abc"
	for _, loc := range []string{"id", "en"} {
		req := request(notificationv1.Template_TEMPLATE_MEMBER_INVITE, "hr@tech.id", link, loc, "org-invite:"+loc)
		req.SetVariables(map[string]string{"link": link, "organization_name": "Tech <Startup>"})
		if _, err := c["job"].SendTransactionalEmail(t.Context(), req); err != nil {
			t.Fatalf("%s: %v", loc, err)
		}
	}
	if len(sender.sent) != 2 {
		t.Fatalf("sent = %d", len(sender.sent))
	}
	id, en := sender.sent[0], sender.sent[1]
	if !strings.Contains(id.Subject, "Tech <Startup>") || !strings.Contains(id.Text, link) || !strings.Contains(id.Text, "7 hari") ||
		!strings.Contains(id.HTML, "Tech &lt;Startup&gt;") || strings.Contains(id.HTML, "<Startup>") {
		t.Fatalf("id invite = %+v", id)
	}
	if !strings.Contains(en.Subject, "Tech <Startup>") || !strings.Contains(en.Text, "7 days") || !strings.Contains(en.HTML, link) {
		t.Fatalf("en invite = %+v", en)
	}
	// Callers outside the allowlist cannot send it.
	req := request(notificationv1.Template_TEMPLATE_MEMBER_INVITE, "hr@tech.id", link, "id", "org-invite:chat")
	req.SetVariables(map[string]string{"link": link, "organization_name": "X"})
	if _, err := c["chat"].SendTransactionalEmail(t.Context(), req); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("chat = %v", err)
	}
}

// TC-NOTIF-908: every transactional email is logged with its recipient,
// subject, template, status and provider message ID; the log never holds
// the one-time link.
func TestTC_NOTIF_908_TransactionalEmailIsLogged(t *testing.T) {
	sender, log := &fakeSender{}, &memLog{}
	c := dialWithLog(t, sender, log)
	link := "https://findme.test/invitations/accept?token=secret-token"
	req := request(notificationv1.Template_TEMPLATE_MEMBER_INVITE, "hr@tech.id", link, "id", "org-invite:log")
	req.SetVariables(map[string]string{"link": link, "organization_name": "Tech Startup"})
	if _, err := c["job"].SendTransactionalEmail(t.Context(), req); err != nil {
		t.Fatal(err)
	}
	sender.err = errors.New("smtp down")
	failing := request(notificationv1.Template_TEMPLATE_RESET_PASSWORD, "budi@example.com", "https://findme.test/reset-password?token=xyz", "id", "reset:log")
	if _, err := c["auth"].SendTransactionalEmail(t.Context(), failing); status.Code(err) != codes.Unavailable {
		t.Fatalf("err = %v", err)
	}
	if len(log.rows) != 2 {
		t.Fatalf("rows = %+v", log.rows)
	}
	ok, bad := log.rows[0], log.rows[1]
	if ok.Recipient != "hr@tech.id" || ok.Template != "member_invite" || ok.Status != domain.EmailSent ||
		ok.ProviderMessageID == nil || *ok.ProviderMessageID != "<provider-1@relay>" || ok.SentAt == nil ||
		ok.Data["organization_name"] != "Tech Startup" || !strings.Contains(ok.Subject, "Tech Startup") || ok.Attempts != 1 {
		t.Fatalf("sent row = %+v", ok)
	}
	if bad.Template != "reset_password" || bad.Status != domain.EmailFailed || bad.Error == nil || bad.SentAt != nil {
		t.Fatalf("failed row = %+v", bad)
	}
	for _, r := range log.rows {
		for k, v := range r.Data {
			if k == "link" || strings.Contains(v, "token=") {
				t.Fatalf("the log holds the link: %+v", r.Data)
			}
		}
	}
}
