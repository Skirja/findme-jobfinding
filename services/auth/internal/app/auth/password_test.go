package auth_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth/authtest"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// TC-AUTH-103: verifying with the emailed token marks the email verified;
// tokens are single use and expire after 24 hours.
func TestTC_AUTH_103_VerifyEmail(t *testing.T) {
	h := newHarness(t)
	s := h.register(t, "budi@example.com", domain.RoleSeeker)
	tok := authtest.TokenFromLink(t, h.mailer.Last(t).Link)
	if err := h.svc.VerifyEmail(t.Context(), tok); err != nil {
		t.Fatal(err)
	}
	u, _ := h.svc.Me(t.Context(), actorOf(t, s))
	if !u.EmailVerified {
		t.Fatal("email must be verified")
	}
	if err := h.svc.VerifyEmail(t.Context(), tok); !errors.Is(err, domain.ErrTokenInvalid) {
		t.Fatalf("reuse: %v", err)
	}
	if err := h.svc.VerifyEmail(t.Context(), "bogus"); !errors.Is(err, domain.ErrTokenInvalid) {
		t.Fatalf("unknown: %v", err)
	}
}

func TestTC_AUTH_103_VerifyEmailExpired(t *testing.T) {
	h := newHarness(t)
	h.register(t, "budi@example.com", domain.RoleSeeker)
	tok := authtest.TokenFromLink(t, h.mailer.Last(t).Link)
	h.advance(24*time.Hour + time.Second)
	if err := h.svc.VerifyEmail(t.Context(), tok); !errors.Is(err, domain.ErrTokenInvalid) {
		t.Fatalf("expired: %v", err)
	}
}

// TC-AUTH-103: resend replaces earlier links and is a no-op once verified.
func TestTC_AUTH_103_ResendVerification(t *testing.T) {
	h := newHarness(t)
	s := h.register(t, "budi@example.com", domain.RoleSeeker)
	first := authtest.TokenFromLink(t, h.mailer.Last(t).Link)
	if err := h.svc.ResendVerification(t.Context(), actorOf(t, s), "en"); err != nil {
		t.Fatal(err)
	}
	m := h.mailer.Last(t)
	if m.Locale != "en" || m.Template != auth.TemplateVerifyEmail {
		t.Fatalf("mail = %+v", m)
	}
	if err := h.svc.VerifyEmail(t.Context(), first); !errors.Is(err, domain.ErrTokenInvalid) {
		t.Fatal("the earlier link must stop working after a resend")
	}
	if err := h.svc.VerifyEmail(t.Context(), authtest.TokenFromLink(t, m.Link)); err != nil {
		t.Fatal(err)
	}
	before := h.mailer.Count()
	if err := h.svc.ResendVerification(t.Context(), actorOf(t, s), "id"); err != nil || h.mailer.Count() != before {
		t.Fatalf("verified account: err=%v, sent=%d", err, h.mailer.Count()-before)
	}
}

// TC-AUTH-111: forgot password sends a 30-minute reset link and answers the
// same way whether or not the email exists.
func TestTC_AUTH_111_ForgotPassword(t *testing.T) {
	h := newHarness(t)
	h.register(t, "budi@example.com", domain.RoleSeeker)
	before := h.mailer.Count()
	if err := h.svc.ForgotPassword(t.Context(), "nobody@example.com", "id"); err != nil {
		t.Fatalf("unknown email must not leak: %v", err)
	}
	if h.mailer.Count() != before {
		t.Fatal("no email for an unknown address")
	}
	if err := h.svc.ForgotPassword(t.Context(), "BUDI@example.com", "en"); err != nil {
		t.Fatal(err)
	}
	m := h.mailer.Last(t)
	if m.Template != auth.TemplateResetPassword || m.To != "budi@example.com" || !strings.HasPrefix(m.Link, "https://findme.test/en/reset-password?token=") {
		t.Fatalf("mail = %+v", m)
	}
	toks := h.store.Snapshot().Tokens[auth.TokenReset]
	if len(toks) != 1 || !toks[0].ExpiresAt.Equal(clockNow.Add(30*time.Minute)) {
		t.Fatalf("reset token = %+v", toks)
	}
}

func TestTC_AUTH_111_ForgotPasswordUnavailableAccount(t *testing.T) {
	h := newHarness(t)
	h.register(t, "budi@example.com", domain.RoleSeeker)
	h.setStatus(t, "budi@example.com", domain.StatusBanned)
	before := h.mailer.Count()
	if err := h.svc.ForgotPassword(t.Context(), "budi@example.com", "id"); err != nil || h.mailer.Count() != before {
		t.Fatalf("a banned account gets no reset link: err=%v", err)
	}
}

// TC-ADMIN-704: a suspended account gets no reset link until its
// suspension ends; then it does and the account is set back to active
// (lazy expiry, ADR-0029 §3).
func TestTC_ADMIN_704_ResetAfterSuspensionEnds(t *testing.T) {
	h := newHarness(t)
	h.register(t, "budi@example.com", domain.RoleSeeker)
	h.suspend(t, "budi@example.com", clockNow.Add(time.Hour))
	before := h.mailer.Count()
	if err := h.svc.ForgotPassword(t.Context(), "budi@example.com", "id"); err != nil || h.mailer.Count() != before {
		t.Fatalf("a suspended account got a reset link: err=%v", err)
	}

	h.advance(time.Hour)
	if err := h.svc.ForgotPassword(t.Context(), "budi@example.com", "id"); err != nil {
		t.Fatal(err)
	}
	if h.mailer.Count() != before+1 || h.mailer.Last(t).Template != auth.TemplateResetPassword {
		t.Fatal("no reset link after the suspension ended")
	}
	if row := h.userByEmail(t, "budi@example.com"); row.Status != domain.StatusActive || row.SuspendedUntil != nil || row.StatusReason != nil {
		t.Fatalf("row after expiry = %+v", row)
	}
}

// TC-AUTH-112: the reset token sets a new password once, invalidates the
// other reset links and signs out every session.
func TestTC_AUTH_112_ResetPassword(t *testing.T) {
	h := newHarness(t)
	s := h.register(t, "budi@example.com", domain.RoleSeeker)
	_ = h.svc.ForgotPassword(t.Context(), "budi@example.com", "id")
	older := authtest.TokenFromLink(t, h.mailer.Last(t).Link)
	_ = h.svc.ForgotPassword(t.Context(), "budi@example.com", "id")
	tok := authtest.TokenFromLink(t, h.mailer.Last(t).Link)

	if err := h.svc.ResetPassword(t.Context(), tok, "weak"); !errors.Is(err, domain.ErrPasswordTooWeak) {
		t.Fatalf("weak: %v", err)
	}
	if err := h.svc.ResetPassword(t.Context(), tok, "NewSecurePass123!"); err != nil {
		t.Fatalf("a weak attempt must not consume the token: %v", err)
	}
	if err := h.svc.ResetPassword(t.Context(), tok, "Another123!"); !errors.Is(err, domain.ErrTokenInvalid) {
		t.Fatalf("reuse: %v", err)
	}
	if err := h.svc.ResetPassword(t.Context(), older, "Another123!"); !errors.Is(err, domain.ErrTokenInvalid) {
		t.Fatalf("other reset links must be invalidated: %v", err)
	}
	if _, err := h.svc.Login(t.Context(), auth.LoginInput{Email: "budi@example.com", Password: "NewSecurePass123!"}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Refresh(t.Context(), refreshIn(s.RefreshToken)); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Fatalf("existing sessions must be revoked: %v", err)
	}
	if !h.revoker.Has(actorOf(t, s).SessionID) {
		t.Fatal("revoked sessions need markers")
	}
}

func TestTC_AUTH_112_ResetPasswordExpired(t *testing.T) {
	h := newHarness(t)
	h.register(t, "budi@example.com", domain.RoleSeeker)
	_ = h.svc.ForgotPassword(t.Context(), "budi@example.com", "id")
	tok := authtest.TokenFromLink(t, h.mailer.Last(t).Link)
	h.advance(31 * time.Minute)
	if err := h.svc.ResetPassword(t.Context(), tok, "NewSecurePass123!"); !errors.Is(err, domain.ErrTokenInvalid) {
		t.Fatalf("expired: %v", err)
	}
}

// TC-AUTH-113: change password needs the current password and signs out the
// other devices but keeps the current session.
func TestTC_AUTH_113_ChangePassword(t *testing.T) {
	h := newHarness(t)
	cur := h.register(t, "budi@example.com", domain.RoleSeeker)
	other, _ := h.svc.Login(t.Context(), auth.LoginInput{Email: "budi@example.com", Password: "SecurePass123!"})
	if err := h.svc.ChangePassword(t.Context(), actorOf(t, cur), "WrongPass123!", "NewSecurePass123!"); !errors.Is(err, domain.ErrCurrentPasswordIncorrect) {
		t.Fatalf("wrong current: %v", err)
	}
	if err := h.svc.ChangePassword(t.Context(), actorOf(t, cur), "SecurePass123!", "short"); !errors.Is(err, domain.ErrPasswordTooWeak) {
		t.Fatalf("weak new: %v", err)
	}
	if err := h.svc.ChangePassword(t.Context(), actorOf(t, cur), "SecurePass123!", "NewSecurePass123!"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Login(t.Context(), auth.LoginInput{Email: "budi@example.com", Password: "SecurePass123!"}); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatal("the old password must stop working")
	}
	if _, err := h.svc.Refresh(t.Context(), refreshIn(other.RefreshToken)); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Fatalf("other sessions must be revoked: %v", err)
	}
	if _, err := h.svc.Refresh(t.Context(), refreshIn(cur.RefreshToken)); err != nil {
		t.Fatalf("current session must stay: %v", err)
	}
}

// TC-AUTH-113: a reset link requested before a password change must not
// undo the change.
func TestTC_AUTH_113_ChangePasswordInvalidatesResetLinks(t *testing.T) {
	h := newHarness(t)
	cur := h.register(t, "budi@example.com", domain.RoleSeeker)
	_ = h.svc.ForgotPassword(t.Context(), "budi@example.com", "id")
	reset := authtest.TokenFromLink(t, h.mailer.Last(t).Link)
	if err := h.svc.ChangePassword(t.Context(), actorOf(t, cur), "SecurePass123!", "NewSecurePass123!"); err != nil {
		t.Fatal(err)
	}
	if err := h.svc.ResetPassword(t.Context(), reset, "Attacker123!"); !errors.Is(err, domain.ErrTokenInvalid) {
		t.Fatalf("old reset link after change: %v", err)
	}
}

// TC-AUTH-111: the reset email goes out in the background, so the answer
// time does not depend on whether the account exists.
func TestTC_AUTH_111_ForgotPasswordMailInBackground(t *testing.T) {
	h := newHarness(t)
	h.register(t, "budi@example.com", domain.RoleSeeker)
	var queued []func()
	svc := auth.New(h.cfg, auth.Deps{
		Store: h.store, Hasher: authtest.PlainHasher{}, Signer: authtest.FakeSigner{}, Mailer: h.mailer, Revoker: h.revoker,
		States: h.states, Clock: func() time.Time { return clockNow }, Background: func(f func()) { queued = append(queued, f) },
	})
	before := h.mailer.Count()
	if err := svc.ForgotPassword(t.Context(), "budi@example.com", "id"); err != nil {
		t.Fatal(err)
	}
	if h.mailer.Count() != before || len(queued) != 1 {
		t.Fatalf("mail must be queued, not sent inline: sent=%d queued=%d", h.mailer.Count()-before, len(queued))
	}
	queued[0]()
	if h.mailer.Count() != before+1 {
		t.Fatal("the queued job sends the email")
	}
}
