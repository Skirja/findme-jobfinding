package httptransport

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/transport/http/gen"
)

// Cookie names (ADR-0009, API.md §4.9).
const (
	refreshCookieName = "__Host-findme_rt"
	oauthCookieName   = "__Host-findme_oauth"
)

// refreshCookie is the Set-Cookie value of a refresh token: __Host- prefix,
// Path=/, HttpOnly, Secure, SameSite=Strict (FR-106).
func refreshCookie(token string, expires time.Time, now time.Time) string {
	return (&http.Cookie{
		Name: refreshCookieName, Value: token, Path: "/", HttpOnly: true, Secure: true,
		SameSite: http.SameSiteStrictMode, MaxAge: int(expires.Sub(now).Round(time.Second).Seconds()),
	}).String()
}

// clearRefreshCookie deletes the refresh cookie with the attributes it was
// set with.
func clearRefreshCookie() string {
	return (&http.Cookie{Name: refreshCookieName, Value: "", Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode, MaxAge: -1}).String()
}

// clearBindingCookie deletes the OAuth binding cookie.
func clearBindingCookie() string {
	return (&http.Cookie{Name: oauthCookieName, Value: "", Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: -1}).String()
}

func authUser(u domain.User) gen.AuthUser {
	return gen.AuthUser{Id: u.ID, Email: u.Email, Role: gen.Role(u.Role), EmailVerified: u.EmailVerified, LastLoginAt: u.LastLoginAt}
}

func authResult(s auth.Session, msg string) gen.AuthResultEnvelope {
	return gen.AuthResultEnvelope{Success: true, Message: &msg, Data: gen.AuthResult{User: authUser(s.User), AccessToken: s.AccessToken}}
}

// Register implements POST /auth/register (FR-101–FR-103).
func (s *Server) Register(ctx context.Context, req gen.RegisterRequestObject) (gen.RegisterResponseObject, error) {
	m := metaFrom(ctx)
	b := req.Body
	sess, err := s.svc.Register(ctx, auth.RegisterInput{
		Email: string(b.Email), Password: b.Password, Role: domain.Role(b.Role), FullName: b.FullName,
		AgeConfirmed: bool(b.AgeConfirmed), TermsAccepted: bool(b.TermsAccepted),
		IP: m.ip, UserAgent: m.userAgent, Locale: m.locale,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.Register201JSONResponse{
		Body:    authResult(sess, "Account created successfully"),
		Headers: gen.Register201ResponseHeaders{SetCookie: refreshCookie(sess.RefreshToken, sess.RefreshExpiresAt, time.Now())},
	}, nil
}

// Login implements POST /auth/login (FR-104).
func (s *Server) Login(ctx context.Context, req gen.LoginRequestObject) (gen.LoginResponseObject, error) {
	m := metaFrom(ctx)
	sess, err := s.svc.Login(ctx, auth.LoginInput{Email: string(req.Body.Email), Password: req.Body.Password, IP: m.ip, UserAgent: m.userAgent})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.Login200JSONResponse{
		Body:    authResult(sess, "Login successful"),
		Headers: gen.Login200ResponseHeaders{SetCookie: refreshCookie(sess.RefreshToken, sess.RefreshExpiresAt, time.Now())},
	}, nil
}

// Refresh implements POST /auth/refresh (FR-107). Every failure clears the
// cookie.
func (s *Server) Refresh(ctx context.Context, req gen.RefreshRequestObject) (gen.RefreshResponseObject, error) {
	m := metaFrom(ctx)
	tok := ""
	if req.Params.UnderscoreUnderscoreHostFindmeRt != nil {
		tok = *req.Params.UnderscoreUnderscoreHostFindmeRt
	}
	sess, err := s.svc.Refresh(ctx, auth.RefreshInput{Token: tok, IP: m.ip, UserAgent: m.userAgent})
	switch {
	case err == nil:
		var resp gen.Refresh200JSONResponse
		resp.Body.Success = true
		resp.Body.Data.AccessToken = sess.AccessToken
		resp.Headers.SetCookie = refreshCookie(sess.RefreshToken, sess.RefreshExpiresAt, time.Now())
		return resp, nil
	case errors.Is(err, domain.ErrSessionInvalid):
		return gen.Refresh401JSONResponse{
			Body:    errorEnvelope("UNAUTHORIZED", "session invalid"),
			Headers: gen.Refresh401ResponseHeaders{SetCookie: clearRefreshCookie()},
		}, nil
	case errors.Is(err, domain.ErrRefreshInProgress):
		// The cookie is left alone: the concurrent refresh already set its successor.
		return gen.Refresh409JSONResponse(errorEnvelope(codeRefreshInProgress, "a concurrent refresh is in progress; retry")), nil
	case errors.Is(err, domain.ErrAccountUnavailable):
		return gen.Refresh403JSONResponse{
			Body:    errorEnvelope(codeAccountUnavailable, "account unavailable"),
			Headers: gen.Refresh403ResponseHeaders{SetCookie: clearRefreshCookie()},
		}, nil
	}
	return nil, err
}

// Logout implements POST /auth/logout (FR-108).
func (s *Server) Logout(ctx context.Context, _ gen.LogoutRequestObject) (gen.LogoutResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.svc.Logout(ctx, a); err != nil {
		return nil, mapErr(err)
	}
	return gen.Logout200JSONResponse{
		Body:    gen.MessageEnvelope{Success: true, Message: "Logged out successfully"},
		Headers: gen.Logout200ResponseHeaders{SetCookie: clearRefreshCookie()},
	}, nil
}

// GetMe implements GET /auth/me (FR-116).
func (s *Server) GetMe(ctx context.Context, _ gen.GetMeRequestObject) (gen.GetMeResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	u, err := s.svc.Me(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.GetMe200JSONResponse{Success: true, Data: gen.CurrentUser{
		Id: u.ID, Email: u.Email, Role: gen.Role(u.Role), EmailVerified: u.EmailVerified, LastLoginAt: u.LastLoginAt, CreatedAt: u.CreatedAt,
	}}, nil
}

// GetJwks implements GET /.well-known/jwks.json (FR-121).
func (s *Server) GetJwks(_ context.Context, _ gen.GetJwksRequestObject) (gen.GetJwksResponseObject, error) {
	var resp gen.GetJwks200JSONResponse
	for _, k := range s.keys.JWKS() {
		resp.Body.Keys = append(resp.Body.Keys, struct {
			Alg gen.GetJwks200JSONResponseBodyKeysAlg `json:"alg"`
			E   string                                `json:"e"`
			Kid string                                `json:"kid"`
			Kty gen.GetJwks200JSONResponseBodyKeysKty `json:"kty"`
			N   string                                `json:"n"`
			Use gen.GetJwks200JSONResponseBodyKeysUse `json:"use"`
		}{Alg: "RS256", E: k["e"], Kid: k["kid"], Kty: "RSA", N: k["n"], Use: "sig"})
	}
	cache := "public, max-age=300"
	resp.Headers.CacheControl = &cache
	return resp, nil
}

// OauthStart implements GET /auth/oauth/{provider} (FR-109, FR-110).
func (s *Server) OauthStart(ctx context.Context, req gen.OauthStartRequestObject) (gen.OauthStartResponseObject, error) {
	p := req.Params
	r, err := s.svc.OAuthStart(ctx, auth.OAuthStartInput{
		Provider: req.Provider, Role: deref(p.Role), Next: deref(p.Next), AgeConfirmed: deref(p.AgeConfirmed),
	})
	if code, ok := oauthCode(err); ok {
		return gen.OauthStart302Response{Headers: gen.OauthStart302ResponseHeaders{Location: loginError(localePrefix(deref(p.Next), metaFrom(ctx).locale), code)}}, nil
	}
	if err != nil {
		return nil, err
	}
	binding := (&http.Cookie{
		Name: oauthCookieName, Value: r.Binding, Path: "/", HttpOnly: true, Secure: true,
		SameSite: http.SameSiteLaxMode, MaxAge: 300,
	}).String()
	return gen.OauthStart302Response{Headers: gen.OauthStart302ResponseHeaders{Location: r.URL, SetCookie: &binding}}, nil
}

// OauthCallback implements GET /auth/oauth/{provider}/callback. It sets two
// cookies (clear the binding, set the refresh token), so it answers with
// its own response type.
func (s *Server) OauthCallback(ctx context.Context, req gen.OauthCallbackRequestObject) (gen.OauthCallbackResponseObject, error) {
	m := metaFrom(ctx)
	p := req.Params
	res, err := s.svc.OAuthCallback(ctx, auth.OAuthCallbackInput{
		Provider: req.Provider, Code: deref(p.Code), State: deref(p.State), ProviderError: deref(p.Error),
		Binding: deref(p.UnderscoreUnderscoreHostFindmeOauth), IP: m.ip, UserAgent: m.userAgent, Locale: m.locale,
	})
	unbind := clearBindingCookie()
	var oe *auth.OAuthError
	if errors.As(err, &oe) {
		if oe.Err != nil {
			s.logger.WarnContext(ctx, "oauth sign-in failed", "provider", req.Provider, "code", oe.Code, "error", oe.Err.Error())
		}
		return redirect{location: loginError(localePrefix(oe.Next, m.locale), oe.Code), cookies: []string{unbind}}, nil
	}
	if err != nil {
		s.logger.ErrorContext(ctx, "oauth callback", "provider", req.Provider, "error", err.Error())
		return redirect{location: loginError(localePrefix("", m.locale), auth.OAuthProviderError), cookies: []string{unbind}}, nil
	}
	return redirect{
		location: localePrefix(res.Next, m.locale) + "/oauth/callback?next=" + url.QueryEscape(res.Next),
		cookies:  []string{unbind, refreshCookie(res.Session.RefreshToken, res.Session.RefreshExpiresAt, time.Now())},
	}, nil
}

// redirect is a 302 with several Set-Cookie headers.
type redirect struct {
	location string
	cookies  []string
}

func (r redirect) VisitOauthCallbackResponse(w http.ResponseWriter) error {
	for _, c := range r.cookies {
		w.Header().Add("Set-Cookie", c)
	}
	w.Header().Set("Location", r.location)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusFound)
	return nil
}

func loginError(prefix, code string) string {
	return prefix + "/login?error=" + url.QueryEscape(code)
}

// localePrefix is the URL prefix of the web locale for the redirects of the
// OAuth flow: `/en` when the return path is English, else the
// Accept-Language choice when no path is known, else none (Indonesian).
func localePrefix(next, fallback string) string {
	switch {
	case next == "/en" || strings.HasPrefix(next, "/en/") || strings.HasPrefix(next, "/en?"):
		return "/en"
	case next == "" && fallback == "en":
		return "/en"
	}
	return ""
}

func oauthCode(err error) (string, bool) {
	var oe *auth.OAuthError
	if errors.As(err, &oe) {
		return oe.Code, true
	}
	return "", false
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
