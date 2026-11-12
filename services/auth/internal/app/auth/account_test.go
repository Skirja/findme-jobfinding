package auth_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth/authtest"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// TC-AUTH-101: self-service registration for seeker, employer and campus,
// with age confirmation and terms acceptance recorded (SRS C18, LEG-04).
func TestTC_AUTH_101_Register(t *testing.T) {
	h := newHarness(t)
	for _, role := range []domain.Role{domain.RoleSeeker, domain.RoleEmployer, domain.RoleCampus} {
		s := h.register(t, string(role)+"@Example.com", role)
		if s.User.Role != role || s.User.Email != string(role)+"@example.com" || s.User.EmailVerified {
			t.Fatalf("user = %+v", s.User)
		}
		if s.AccessToken == "" || s.RefreshToken == "" || !s.RefreshExpiresAt.Equal(clockNow.Add(7*24*time.Hour)) {
			t.Fatalf("session = %+v", s)
		}
	}
	u := h.store.Snapshot().Users[0]
	if !u.AgeConfirmedAt.Equal(clockNow) || !u.TermsAcceptedAt.Equal(clockNow) || u.TermsVersion != "2026-11-01" ||
		u.ConsentIP == nil || *u.ConsentIP != "203.0.113.7" {
		t.Fatalf("consent not recorded: %+v", u)
	}
	if u.PasswordHash == nil || *u.PasswordHash != "h:SecurePass123!" {
		t.Fatal("only the password hash may be stored")
	}
}

func TestTC_AUTH_101_RegisterRejections(t *testing.T) {
	h := newHarness(t)
	tests := []struct {
		name   string
		mutate func(*auth.RegisterInput)
		want   error
	}{
		{"admin role", func(in *auth.RegisterInput) { in.Role = domain.RoleAdmin }, domain.ErrRoleNotAllowed},
		{"unknown role", func(in *auth.RegisterInput) { in.Role = "root" }, domain.ErrRoleNotAllowed},
		{"no age confirmation", func(in *auth.RegisterInput) { in.AgeConfirmed = false }, domain.ErrAgeNotConfirmed},
		{"terms not accepted", func(in *auth.RegisterInput) { in.TermsAccepted = false }, domain.ErrTermsNotAccepted},
		{"weak password", func(in *auth.RegisterInput) { in.Password = "password" }, domain.ErrPasswordTooWeak},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := validRegister("x@example.com", domain.RoleSeeker)
			tt.mutate(&in)
			if _, err := h.svc.Register(t.Context(), in); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if st := h.store.Snapshot(); len(st.Users) != 0 || len(st.Events) != 0 || h.mailer.Count() != 0 {
				t.Fatal("a rejected registration must not write anything")
			}
		})
	}
}

func TestTC_AUTH_101_DuplicateEmail(t *testing.T) {
	h := newHarness(t)
	h.register(t, "budi@example.com", domain.RoleSeeker)
	if _, err := h.svc.Register(t.Context(), validRegister("BUDI@example.com", domain.RoleEmployer)); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("err = %v, want ErrEmailTaken", err)
	}
}

// TC-AUTH-101 + API §14: registration publishes findme.user.registered.v1
// through the outbox with user_id, email, full_name and role.
func TestTC_AUTH_101_RegisteredEvent(t *testing.T) {
	h := newHarness(t)
	s := h.register(t, "budi@example.com", domain.RoleSeeker)
	evs := h.store.EventsOf("findme.user.registered.v1")
	if len(evs) != 1 || evs[0].AggregateID != s.User.ID || evs[0].AggregateType != "user" {
		t.Fatalf("events = %+v", evs)
	}
	raw, _ := json.Marshal(evs[0].Data)
	var data map[string]string
	_ = json.Unmarshal(raw, &data)
	if data["user_id"] != s.User.ID.String() || data["email"] != "budi@example.com" || data["full_name"] != "Budi Santoso" || data["role"] != "seeker" {
		t.Fatalf("data = %s", raw)
	}
}

// TC-AUTH-103: a verification email with a one-time link is sent after
// registration, through the Mailer (Notification gRPC), never the outbox.
func TestTC_AUTH_103_VerificationEmailSent(t *testing.T) {
	h := newHarness(t)
	s := h.register(t, "budi@example.com", domain.RoleSeeker)
	m := h.mailer.Last(t)
	if m.Template != auth.TemplateVerifyEmail || m.To != "budi@example.com" || m.UserID != s.User.ID || m.Locale != "id" ||
		!strings.HasPrefix(m.Link, "https://findme.test/verify-email?token=") || m.IdempotencyKey == "" {
		t.Fatalf("mail = %+v", m)
	}
	tok := authtest.TokenFromLink(t, m.Link)
	st := h.store.Snapshot()
	stored := st.Tokens[auth.TokenVerification]
	if len(stored) != 1 || stored[0].TokenHash == tok || !stored[0].ExpiresAt.Equal(clockNow.Add(24*time.Hour)) {
		t.Fatalf("token must be stored hashed with a 24 h TTL: %+v", stored)
	}
	for _, e := range st.Events {
		raw, _ := json.Marshal(e.Data)
		if strings.Contains(string(raw), tok) {
			t.Fatal("a one-time token must never go through events")
		}
	}
}

func TestTC_AUTH_103_MailFailureKeepsAccount(t *testing.T) {
	h := newHarness(t)
	h.mailer.Err = errors.New("notification down")
	if _, err := h.svc.Register(t.Context(), validRegister("budi@example.com", domain.RoleSeeker)); err != nil {
		t.Fatalf("register must succeed when the email cannot be sent (resend is available): %v", err)
	}
}

// TC-AUTH-104: login with email and password; unverified users may log in.
func TestTC_AUTH_104_Login(t *testing.T) {
	h := newHarness(t)
	reg := h.register(t, "budi@example.com", domain.RoleEmployer)
	h.advance(time.Minute)
	s, err := h.svc.Login(t.Context(), auth.LoginInput{Email: " Budi@Example.com", Password: "SecurePass123!", IP: "198.51.100.1", UserAgent: "phone"})
	if err != nil {
		t.Fatal(err)
	}
	if s.User.ID != reg.User.ID || s.User.LastLoginAt == nil || !s.User.LastLoginAt.Equal(clockNow) {
		t.Fatalf("user = %+v", s.User)
	}
	_, sid, role := authtest.ParseFakeJWT(t, s.AccessToken)
	_, regSID, _ := authtest.ParseFakeJWT(t, reg.AccessToken)
	if role != "employer" || sid == regSID {
		t.Fatal("login must create a new session with the user's role")
	}
}

func TestTC_AUTH_104_LoginFailures(t *testing.T) {
	h := newHarness(t)
	h.register(t, "budi@example.com", domain.RoleSeeker)
	for _, in := range []auth.LoginInput{
		{Email: "budi@example.com", Password: "WrongPass123!"},
		{Email: "nobody@example.com", Password: "SecurePass123!"},
	} {
		if _, err := h.svc.Login(t.Context(), in); !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Fatalf("%s: err = %v, want ErrInvalidCredentials", in.Email, err)
		}
	}
	h.setStatus(t, "budi@example.com", domain.StatusSuspended)
	if _, err := h.svc.Login(t.Context(), auth.LoginInput{Email: "budi@example.com", Password: "SecurePass123!"}); !errors.Is(err, domain.ErrAccountUnavailable) {
		t.Fatalf("suspended: err = %v", err)
	}
}

// TC-AUTH-105: the access token carries sub, sid, role and jti and lives 15
// minutes; the refresh token lives 7 days.
func TestTC_AUTH_105_TokenLifetimes(t *testing.T) {
	h := newHarness(t)
	if h.cfg.AccessTTL != 15*time.Minute || h.cfg.RefreshTTL != 7*24*time.Hour {
		t.Fatalf("cfg = %+v", h.cfg)
	}
	s := h.register(t, "budi@example.com", domain.RoleSeeker)
	uid, sid, role := authtest.ParseFakeJWT(t, s.AccessToken)
	if uid != s.User.ID.String() || sid == "" || role != "seeker" {
		t.Fatalf("claims = %s %s %s", uid, sid, role)
	}
}

// TC-AUTH-106: only the SHA-256 hash of the refresh token is stored.
func TestTC_AUTH_106_RefreshTokenHashed(t *testing.T) {
	h := newHarness(t)
	s := h.register(t, "budi@example.com", domain.RoleSeeker)
	st := h.store.Snapshot().Sessions
	if len(st) != 1 || st[0].TokenHash == s.RefreshToken || st[0].TokenHash != auth.HashToken(s.RefreshToken) || len(st[0].TokenHash) != 64 {
		t.Fatalf("stored = %+v", st)
	}
	if len(s.RefreshToken) < 43 {
		t.Fatalf("refresh token must carry 256 bits: %q", s.RefreshToken)
	}
}

// TC-AUTH-116: /auth/me returns the account of the token; a suspended
// account is unavailable.
func TestTC_AUTH_116_Me(t *testing.T) {
	h := newHarness(t)
	s := h.register(t, "budi@example.com", domain.RoleCampus)
	u, err := h.svc.Me(t.Context(), actorOf(t, s))
	if err != nil || u.ID != s.User.ID || u.Role != domain.RoleCampus || !u.CreatedAt.Equal(clockNow) {
		t.Fatalf("me = %+v, %v", u, err)
	}
	h.setStatus(t, "budi@example.com", domain.StatusBanned)
	if _, err := h.svc.Me(t.Context(), actorOf(t, s)); !errors.Is(err, domain.ErrAccountUnavailable) {
		t.Fatalf("banned: err = %v", err)
	}
}

// TC-AUTH-101: the admin bootstrap command creates an admin account; it is
// the only way to get one.
func TestTC_AUTH_101_CreateAdmin(t *testing.T) {
	h := newHarness(t)
	u, err := h.svc.CreateAdmin(t.Context(), "Root@FindMe.test", "AdminPass123!")
	if err != nil || u.Role != domain.RoleAdmin || !u.EmailVerified || u.Email != "root@findme.test" {
		t.Fatalf("admin = %+v, %v", u, err)
	}
	if _, err := h.svc.CreateAdmin(t.Context(), "x@findme.test", "weak"); !errors.Is(err, domain.ErrPasswordTooWeak) {
		t.Fatalf("weak admin password: %v", err)
	}
	if _, err := h.svc.CreateAdmin(t.Context(), "root@findme.test", "AdminPass123!"); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("duplicate admin: %v", err)
	}
}

func (h *harness) setStatus(t *testing.T, email string, st domain.Status) {
	t.Helper()
	h.store.Mu.Lock()
	defer h.store.Mu.Unlock()
	for i := range h.store.State.Users {
		if h.store.State.Users[i].Email == email {
			h.store.State.Users[i].Status = st
			return
		}
	}
	t.Fatalf("no user %s", email)
}

// suspend suspends the account of email until until, as an admin
// suspension stores it (ADR-0029 §3).
func (h *harness) suspend(t *testing.T, email string, until time.Time) {
	t.Helper()
	h.store.Mu.Lock()
	defer h.store.Mu.Unlock()
	reason := "Spam"
	for i := range h.store.State.Users {
		if h.store.State.Users[i].Email == email {
			u := &h.store.State.Users[i]
			u.Status, u.SuspendedUntil, u.StatusReason = domain.StatusSuspended, &until, &reason
			return
		}
	}
	t.Fatalf("no user %s", email)
}

// userByEmail returns the stored account of email.
func (h *harness) userByEmail(t *testing.T, email string) domain.User {
	t.Helper()
	for _, u := range h.store.Snapshot().Users {
		if u.Email == email {
			return u
		}
	}
	t.Fatalf("no user %s", email)
	return domain.User{}
}

// TC-AUTH-103: a failed send is retried, so a transient Notification or SMTP
// error does not lose the verification email; after the last try it is
// logged and the account stays (resend is available).
func TestTC_AUTH_103_VerificationEmailRetried(t *testing.T) {
	h := newHarness(t)
	h.mailer.FailTimes = 2
	h.register(t, "retry@example.com", domain.RoleSeeker)
	if h.mailer.Count() != 1 || h.mailer.Attempts() != 3 {
		t.Fatalf("sent=%d attempts=%d, want the third try to deliver", h.mailer.Count(), h.mailer.Attempts())
	}
}

// TC-AUTH-103, TC-AUTH-111: email links open the web in the email's locale.
func TestTC_AUTH_103_EmailLinksFollowLocale(t *testing.T) {
	h := newHarness(t)
	in := validRegister("en@example.com", domain.RoleSeeker)
	in.Locale = "en"
	if _, err := h.svc.Register(t.Context(), in); err != nil {
		t.Fatal(err)
	}
	if l := h.mailer.Last(t).Link; !strings.HasPrefix(l, "https://findme.test/en/verify-email?token=") {
		t.Fatalf("en verify link = %q", l)
	}
	_ = h.svc.ForgotPassword(t.Context(), "en@example.com", "en")
	if l := h.mailer.Last(t).Link; !strings.HasPrefix(l, "https://findme.test/en/reset-password?token=") {
		t.Fatalf("en reset link = %q", l)
	}
	_ = h.svc.ForgotPassword(t.Context(), "en@example.com", "id")
	if l := h.mailer.Last(t).Link; !strings.HasPrefix(l, "https://findme.test/reset-password?token=") {
		t.Fatalf("id reset link = %q", l)
	}
}
