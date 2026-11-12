package auth_test

import (
	"errors"
	"net/url"
	"testing"
	"time"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth/authtest"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

func oauthErrCode(t *testing.T, err error) string {
	t.Helper()
	var oe *auth.OAuthError
	if !errors.As(err, &oe) {
		t.Fatalf("want *auth.OAuthError, got %v", err)
	}
	return oe.Code
}

// startOAuth begins a Google sign-in and returns the state and binding.
func startOAuth(t *testing.T, h *harness, role, next, age string) (state, binding string) {
	t.Helper()
	r, err := h.svc.OAuthStart(t.Context(), auth.OAuthStartInput{Provider: "google", Role: role, Next: next, AgeConfirmed: age})
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(r.URL)
	if err != nil || u.Host != "provider.test" {
		t.Fatalf("redirect = %q", r.URL)
	}
	state = u.Query().Get("state")
	if len(state) < 43 || len(r.Binding) < 43 {
		t.Fatalf("state and binding must be 256-bit random values: %q %q", state, r.Binding)
	}
	return state, r.Binding
}

func callback(h *harness, t *testing.T, state, binding, code string) (auth.OAuthResult, error) {
	t.Helper()
	return h.svc.OAuthCallback(t.Context(), auth.OAuthCallbackInput{
		Provider: "google", Code: code, State: state, Binding: binding, IP: "203.0.113.7", UserAgent: "browser", Locale: "id",
	})
}

// TC-AUTH-109: a first Google sign-in creates the account with the role of
// the state, links the identity, publishes user.registered and opens a
// session.
func TestTC_AUTH_109_OAuthSignUp(t *testing.T) {
	h := newHarness(t)
	h.google.Identities["c1"] = auth.Identity{Subject: "g-1", Email: "Rina@Gmail.com", EmailVerified: true, Name: "Rina"}
	state, binding := startOAuth(t, h, "employer", "/employer/jobs", "true")
	res, err := callback(h, t, state, binding, "c1")
	if err != nil {
		t.Fatal(err)
	}
	if res.Next != "/employer/jobs" || res.Session.RefreshToken == "" {
		t.Fatalf("result = %+v", res)
	}
	u := res.Session.User
	if u.Role != domain.RoleEmployer || u.Email != "rina@gmail.com" || !u.EmailVerified || u.PasswordHash != nil || !u.AgeConfirmedAt.Equal(clockNow) {
		t.Fatalf("user = %+v", u)
	}
	if len(h.store.EventsOf("findme.user.registered.v1")) != 1 || len(h.store.Snapshot().Oauth) != 1 {
		t.Fatal("sign-up must link the identity and publish user.registered")
	}
	// A second sign-in finds the same account by provider identity and
	// ignores the requested role.
	h.google.Identities["c2"] = auth.Identity{Subject: "g-1", Email: "changed@gmail.com", EmailVerified: true}
	state, binding = startOAuth(t, h, "campus", "", "")
	res2, err := callback(h, t, state, binding, "c2")
	if err != nil || res2.Session.User.ID != u.ID || res2.Session.User.Role != domain.RoleEmployer || res2.Next != "/" {
		t.Fatalf("second sign-in = %+v, %v", res2, err)
	}
	if len(h.store.EventsOf("findme.user.registered.v1")) != 1 {
		t.Fatal("an existing account must not be registered again")
	}
}

// TC-AUTH-110: LinkedIn uses the same flow; an existing email account with
// a verified provider email is linked, not duplicated.
func TestTC_AUTH_110_OAuthLinksVerifiedEmail(t *testing.T) {
	h := newHarness(t)
	linkedin := &authtest.FakeProvider{Identities: map[string]auth.Identity{"c": {Subject: "li-9", Email: "budi@example.com", EmailVerified: true}}}
	h.svc = auth.New(h.cfg, auth.Deps{
		Store: h.store, Hasher: authtest.PlainHasher{}, Signer: authtest.FakeSigner{}, Mailer: h.mailer, Revoker: h.revoker, States: h.states,
		Providers: map[string]auth.OAuthProvider{"linkedin": linkedin}, Clock: func() time.Time { return clockNow },
	})
	reg := h.register(t, "budi@example.com", domain.RoleSeeker)
	r, err := h.svc.OAuthStart(t.Context(), auth.OAuthStartInput{Provider: "linkedin"})
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(r.URL)
	res, err := h.svc.OAuthCallback(t.Context(), auth.OAuthCallbackInput{Provider: "linkedin", Code: "c", State: u.Query().Get("state"), Binding: r.Binding})
	if err != nil || res.Session.User.ID != reg.User.ID {
		t.Fatalf("linked = %+v, %v", res, err)
	}
	if !res.Session.User.EmailVerified {
		t.Fatal("a provider-verified email verifies the account")
	}
	if _, err := h.svc.OAuthStart(t.Context(), auth.OAuthStartInput{Provider: "google"}); oauthErrCode(t, err) != "oauth_invalid_request" {
		t.Fatal("a provider that is not configured is an invalid request")
	}
}

// TC-AUTH-103, TC-AUTH-109: an OAuth sign-up whose provider email is not
// verified gets the verification email like a registration.
func TestTC_AUTH_103_OAuthUnverifiedSignUpGetsVerificationEmail(t *testing.T) {
	h := newHarness(t)
	h.google.Identities["c"] = auth.Identity{Subject: "g-9", Email: "new@gmail.com", EmailVerified: false}
	state, binding := startOAuth(t, h, "", "", "true")
	res, err := callback(h, t, state, binding, "c")
	if err != nil || res.Session.User.EmailVerified {
		t.Fatalf("res = %+v, %v", res, err)
	}
	m := h.mailer.Last(t)
	if m.Template != auth.TemplateVerifyEmail || m.To != "new@gmail.com" {
		t.Fatalf("mail = %+v", m)
	}
	if err := h.svc.VerifyEmail(t.Context(), authtest.TokenFromLink(t, m.Link)); err != nil {
		t.Fatal(err)
	}
}

// Errors after the state was read carry the return path, so the login page
// keeps the user's locale.
func TestTC_AUTH_109_OAuthErrorKeepsNext(t *testing.T) {
	h := newHarness(t)
	state, binding := startOAuth(t, h, "", "/en/seeker", "")
	_, err := h.svc.OAuthCallback(t.Context(), auth.OAuthCallbackInput{Provider: "google", State: state, Binding: binding, ProviderError: "access_denied"})
	var oe *auth.OAuthError
	if !errors.As(err, &oe) || oe.Code != "oauth_denied" || oe.Next != "/en/seeker" {
		t.Fatalf("err = %+v", err)
	}
}

func TestTC_AUTH_109_OAuthUnverifiedEmailNotLinked(t *testing.T) {
	h := newHarness(t)
	h.register(t, "budi@example.com", domain.RoleSeeker)
	h.google.Identities["c"] = auth.Identity{Subject: "g-2", Email: "budi@example.com", EmailVerified: false}
	state, binding := startOAuth(t, h, "", "", "true")
	if _, err := callback(h, t, state, binding, "c"); oauthErrCode(t, err) != "oauth_provider_error" {
		t.Fatal("an unverified provider email must never take over an existing account")
	}
}

// TC-AUTH-109: the start rejects admin and unknown roles; next is limited to
// same-origin paths.
func TestTC_AUTH_109_OAuthStartValidation(t *testing.T) {
	h := newHarness(t)
	for _, role := range []string{"admin", "root"} {
		if _, err := h.svc.OAuthStart(t.Context(), auth.OAuthStartInput{Provider: "google", Role: role}); oauthErrCode(t, err) != "oauth_invalid_request" {
			t.Fatalf("role %q accepted", role)
		}
	}
	h.google.Identities["c"] = auth.Identity{Subject: "g-3", Email: "x@gmail.com", EmailVerified: true}
	for next, want := range map[string]string{
		"/seeker/profile?tab=1": "/seeker/profile?tab=1",
		"//evil.example/":       "/",
		"/\\evil.example":       "/",
		"https://evil.example":  "/",
		"javascript:alert(1)":   "/",
		"seeker":                "/",
		"":                      "/",
	} {
		h.google.Identities["c"] = auth.Identity{Subject: "g-" + next, Email: "x" + url.QueryEscape(next) + "@gmail.com", EmailVerified: true}
		state, binding := startOAuth(t, h, "", next, "true")
		res, err := callback(h, t, state, binding, "c")
		if err != nil || res.Next != want {
			t.Fatalf("next %q -> %q (%v), want %q", next, res.Next, err, want)
		}
	}
}

// TC-AUTH-109: state replay, expiry and a binding mismatch are rejected
// before the code exchange.
func TestTC_AUTH_109_OAuthStateChecks(t *testing.T) {
	h := newHarness(t)
	h.google.Identities["c"] = auth.Identity{Subject: "g-4", Email: "y@gmail.com", EmailVerified: true}

	state, binding := startOAuth(t, h, "", "", "true")
	if _, err := callback(h, t, state, "other-browser", "c"); oauthErrCode(t, err) != "oauth_state_invalid" {
		t.Fatal("binding mismatch accepted")
	}
	if _, err := callback(h, t, state, binding, "c"); oauthErrCode(t, err) != "oauth_state_invalid" {
		t.Fatal("a state is consumed even when the binding was wrong")
	}

	state, binding = startOAuth(t, h, "", "", "true")
	if _, err := callback(h, t, state, binding, "c"); err != nil {
		t.Fatal(err)
	}
	if _, err := callback(h, t, state, binding, "c"); oauthErrCode(t, err) != "oauth_state_invalid" {
		t.Fatal("replayed state accepted")
	}

	state, binding = startOAuth(t, h, "", "", "true")
	h.advance(301 * time.Second)
	if _, err := callback(h, t, state, binding, "c"); oauthErrCode(t, err) != "oauth_state_invalid" {
		t.Fatal("expired state accepted")
	}
	if _, err := callback(h, t, "", "", "c"); oauthErrCode(t, err) != "oauth_state_invalid" {
		t.Fatal("missing state accepted")
	}
}

func TestTC_AUTH_109_OAuthProviderOutcomes(t *testing.T) {
	h := newHarness(t)
	state, binding := startOAuth(t, h, "", "", "true")
	_, err := h.svc.OAuthCallback(t.Context(), auth.OAuthCallbackInput{Provider: "google", State: state, Binding: binding, ProviderError: "access_denied"})
	if oauthErrCode(t, err) != "oauth_denied" {
		t.Fatal("cancelled consent")
	}
	state, binding = startOAuth(t, h, "", "", "true")
	h.google.Err = errors.New("exchange failed")
	if _, err := callback(h, t, state, binding, "c"); oauthErrCode(t, err) != "oauth_provider_error" {
		t.Fatal("exchange failure")
	}
}

// TC-AUTH-101 (SRS C18): a first OAuth sign-up without age confirmation is
// rejected and creates nothing; an existing account does not need it.
func TestTC_AUTH_101_OAuthAgeConfirmation(t *testing.T) {
	h := newHarness(t)
	h.google.Identities["c"] = auth.Identity{Subject: "g-5", Email: "z@gmail.com", EmailVerified: true}
	state, binding := startOAuth(t, h, "", "", "")
	if _, err := callback(h, t, state, binding, "c"); oauthErrCode(t, err) != "age_confirmation_required" {
		t.Fatal("sign-up without age confirmation accepted")
	}
	if len(h.store.Snapshot().Users) != 0 {
		t.Fatal("nothing may be created")
	}
	state, binding = startOAuth(t, h, "", "", "true")
	if _, err := callback(h, t, state, binding, "c"); err != nil {
		t.Fatal(err)
	}
	state, binding = startOAuth(t, h, "", "", "")
	if _, err := callback(h, t, state, binding, "c"); err != nil {
		t.Fatalf("existing account: %v", err)
	}
}

func TestTC_AUTH_109_OAuthAccountUnavailable(t *testing.T) {
	h := newHarness(t)
	h.google.Identities["c"] = auth.Identity{Subject: "g-6", Email: "w@gmail.com", EmailVerified: true}
	state, binding := startOAuth(t, h, "", "", "true")
	if _, err := callback(h, t, state, binding, "c"); err != nil {
		t.Fatal(err)
	}
	h.setStatus(t, "w@gmail.com", domain.StatusSuspended)
	state, binding = startOAuth(t, h, "", "", "")
	if _, err := callback(h, t, state, binding, "c"); oauthErrCode(t, err) != "account_unavailable" {
		t.Fatal("suspended account signed in")
	}
}

// TC-ADMIN-704: a suspension blocks an OAuth sign-in until it ends; after
// the end the sign-in works and the account is set back to active (lazy
// expiry, ADR-0029 §3), like a password login.
func TestTC_ADMIN_704_OAuthAfterSuspensionEnds(t *testing.T) {
	h := newHarness(t)
	h.google.Identities["c"] = auth.Identity{Subject: "g-7", Email: "s@gmail.com", EmailVerified: true}
	state, binding := startOAuth(t, h, "", "", "true")
	if _, err := callback(h, t, state, binding, "c"); err != nil {
		t.Fatal(err)
	}
	h.suspend(t, "s@gmail.com", clockNow.Add(24*time.Hour))
	state, binding = startOAuth(t, h, "", "", "")
	if _, err := callback(h, t, state, binding, "c"); oauthErrCode(t, err) != "account_unavailable" {
		t.Fatal("an account signed in during its suspension")
	}

	h.advance(24 * time.Hour)
	state, binding = startOAuth(t, h, "", "", "")
	res, err := callback(h, t, state, binding, "c")
	if err != nil {
		t.Fatalf("sign-in after the suspension ended: %v", err)
	}
	if u := res.Session.User; u.Status != domain.StatusActive || u.SuspendedUntil != nil || u.StatusReason != nil {
		t.Fatalf("session user = %+v", u)
	}
	if row := h.userByEmail(t, "s@gmail.com"); row.Status != domain.StatusActive || row.SuspendedUntil != nil || row.StatusReason != nil {
		t.Fatalf("row after expiry = %+v", row)
	}
}
