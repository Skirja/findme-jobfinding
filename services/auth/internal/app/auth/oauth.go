package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"strings"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// OAuth error codes, sent to /login?error=<code> (API.md §4.9–4.10).
const (
	OAuthInvalidRequest   = "oauth_invalid_request"
	OAuthStateInvalid     = "oauth_state_invalid"
	OAuthDenied           = "oauth_denied"
	OAuthProviderError    = "oauth_provider_error"
	OAuthAccountUnavail   = "account_unavailable"
	OAuthAgeConfirmNeeded = "age_confirmation_required"
)

// OAuthError is an OAuth failure; Code goes to the login page. Next is the
// requested return path when the state was read, so the login page keeps
// the user's locale.
type OAuthError struct {
	Code string
	Next string
	Err  error
}

func (e *OAuthError) Error() string {
	if e.Err != nil {
		return "oauth " + e.Code + ": " + e.Err.Error()
	}
	return "oauth " + e.Code
}

func (e *OAuthError) Unwrap() error { return e.Err }

func oauthErr(code string, err error) error { return &OAuthError{Code: code, Err: err} }

// OAuthStartInput is the query of GET /auth/oauth/{provider}. The values
// are checked here, never by schema, so every failure is a redirect.
type OAuthStartInput struct {
	Provider     string
	Role         string
	Next         string
	AgeConfirmed string
}

// OAuthRedirect is where to send the browser and the binding-cookie value.
type OAuthRedirect struct {
	URL     string
	Binding string
}

// OAuthStart stores a single-use state with the role, next path, age
// confirmation, the hash of a browser-binding value and the PKCE verifier,
// and returns the provider URL (TDD §5.1).
func (s *Service) OAuthStart(ctx context.Context, in OAuthStartInput) (OAuthRedirect, error) {
	p, ok := s.d.Providers[in.Provider]
	if !ok {
		return OAuthRedirect{}, oauthErr(OAuthInvalidRequest, nil)
	}
	role := domain.Role(in.Role)
	if role == "" {
		role = domain.RoleSeeker
	}
	if !role.SelfService() {
		return OAuthRedirect{}, oauthErr(OAuthInvalidRequest, nil)
	}
	state, binding, verifier := randomToken(), randomToken(), randomToken()
	if err := s.d.States.Put(ctx, state, OAuthState{
		Provider: in.Provider, Role: string(role), Next: SafeNext(in.Next), AgeConfirmed: in.AgeConfirmed == "true",
		BindingHash: HashToken(binding), Verifier: verifier,
	}, s.cfg.OAuthStateTTL); err != nil {
		return OAuthRedirect{}, err
	}
	return OAuthRedirect{URL: p.AuthCodeURL(state, verifier), Binding: binding}, nil
}

// SafeNext keeps next only when it is a same-origin path: it must start
// with a single "/" and hold no backslash or control character. Anything
// else becomes "/" (API.md §4.9), so it can never redirect off-site.
func SafeNext(next string) string {
	if len(next) == 0 || len(next) > 2048 || next[0] != '/' || strings.HasPrefix(next, "//") {
		return "/"
	}
	for _, r := range next {
		if r == '\\' || r < 0x20 || r == 0x7f {
			return "/"
		}
	}
	return next
}

// OAuthCallbackInput is the provider's return to the callback.
type OAuthCallbackInput struct {
	Provider      string
	Code          string
	State         string
	ProviderError string
	// Binding is the __Host-findme_oauth cookie value.
	Binding   string
	IP        string
	UserAgent string
	Locale    string
}

// OAuthResult is a finished OAuth sign-in.
type OAuthResult struct {
	Next    string
	Session Session
}

// OAuthCallback validates and consumes the state against the binding before
// the code exchange, then finds the user by provider identity or verified
// email, or creates one, and opens a session (API.md §4.10).
func (s *Service) OAuthCallback(ctx context.Context, in OAuthCallbackInput) (OAuthResult, error) {
	st, err := s.takeState(ctx, in)
	if err != nil {
		return OAuthResult{}, err
	}
	res, err := s.finishOAuth(ctx, in, st)
	var oe *OAuthError
	if errors.As(err, &oe) {
		oe.Next = st.Next
	}
	return res, err
}

func (s *Service) finishOAuth(ctx context.Context, in OAuthCallbackInput, st OAuthState) (OAuthResult, error) {
	if in.ProviderError != "" {
		if in.ProviderError == "access_denied" {
			return OAuthResult{}, oauthErr(OAuthDenied, nil)
		}
		return OAuthResult{}, oauthErr(OAuthProviderError, errors.New("provider error "+in.ProviderError))
	}
	if in.Code == "" {
		return OAuthResult{}, oauthErr(OAuthProviderError, errors.New("missing code"))
	}
	id, err := s.d.Providers[in.Provider].Exchange(ctx, in.Code, st.Verifier)
	if err != nil {
		return OAuthResult{}, oauthErr(OAuthProviderError, err)
	}
	id.Email = domain.NormalizeEmail(id.Email)
	if id.Subject == "" || id.Email == "" {
		return OAuthResult{}, oauthErr(OAuthProviderError, errors.New("identity without subject or email"))
	}
	now := s.now()
	var (
		sess        Session
		verifyToken string
	)
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		u, err := s.oauthUser(ctx, tx, in.Provider, st, id, in.IP, &verifyToken)
		if err != nil {
			return err
		}
		if u, err = endLapsedSuspension(ctx, tx, u, now); err != nil {
			return err
		}
		if !u.Available() {
			return oauthErr(OAuthAccountUnavail, nil)
		}
		if err := tx.SetLastLogin(ctx, u.ID, now); err != nil {
			return err
		}
		u.LastLoginAt = &now
		sess, err = s.openSession(ctx, tx, u, in.IP, in.UserAgent, now)
		return err
	})
	if err != nil {
		return OAuthResult{}, err
	}
	if verifyToken != "" {
		s.sendVerification(ctx, sess.User, verifyToken, in.Locale)
	}
	return OAuthResult{Next: st.Next, Session: sess}, nil
}

// takeState consumes the state (in every outcome) and checks that it
// belongs to this provider and browser.
func (s *Service) takeState(ctx context.Context, in OAuthCallbackInput) (OAuthState, error) {
	if in.State == "" {
		return OAuthState{}, oauthErr(OAuthStateInvalid, nil)
	}
	st, err := s.d.States.Take(ctx, in.State)
	if errors.Is(err, domain.ErrNotFound) {
		return OAuthState{}, oauthErr(OAuthStateInvalid, nil)
	}
	if err != nil {
		return OAuthState{}, err
	}
	if _, ok := s.d.Providers[in.Provider]; !ok || st.Provider != in.Provider ||
		subtle.ConstantTimeCompare([]byte(st.BindingHash), []byte(HashToken(in.Binding))) != 1 || in.Binding == "" {
		return OAuthState{}, oauthErr(OAuthStateInvalid, nil)
	}
	return st, nil
}

// oauthUser resolves the account of a provider identity: by the linked
// identity, else by a provider-verified email (linking it), else a new
// account. An unverified provider email never takes over an account.
// A new account whose provider email is not verified gets a verification
// token in verifyToken, mailed after the commit like at registration.
func (s *Service) oauthUser(ctx context.Context, tx Tx, provider string, st OAuthState, id Identity, ip string, verifyToken *string) (domain.User, error) {
	now := s.now()
	userID, err := tx.OAuthUser(ctx, provider, id.Subject)
	if err == nil {
		return tx.UserByID(ctx, userID)
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, err
	}
	link := domain.OAuthAccount{ID: newID(), Provider: provider, ProviderUserID: id.Subject, ProviderEmail: strPtr(id.Email), CreatedAt: now}
	u, err := tx.UserByEmail(ctx, id.Email)
	switch {
	case err == nil:
		if !id.EmailVerified {
			return domain.User{}, oauthErr(OAuthProviderError, errors.New("unverified provider email matches an account"))
		}
		if !u.EmailVerified {
			if err := tx.MarkEmailVerified(ctx, u.ID, now); err != nil {
				return domain.User{}, err
			}
			u.EmailVerified, u.EmailVerifiedAt = true, &now
		}
	case errors.Is(err, domain.ErrNotFound):
		if !st.AgeConfirmed {
			return domain.User{}, oauthErr(OAuthAgeConfirmNeeded, nil)
		}
		u = s.newUser(id.Email, domain.Role(st.Role), nil, id.EmailVerified, ip, now)
		if err := tx.CreateUser(ctx, u); err != nil {
			return domain.User{}, err
		}
		if err := userRegistered(ctx, tx, u, id.Name); err != nil {
			return domain.User{}, err
		}
		if !u.EmailVerified {
			if *verifyToken, err = s.newOneTimeToken(ctx, tx, TokenVerification, u.ID, now); err != nil {
				return domain.User{}, err
			}
		}
	default:
		return domain.User{}, err
	}
	link.UserID = u.ID
	return u, tx.LinkOAuth(ctx, link)
}
