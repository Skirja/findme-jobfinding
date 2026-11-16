package httptransport_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/keys"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth/authtest"
	httptransport "github.com/Skirja/findme-jobfinding/services/auth/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/transport/http/gen"
)

// memLimiter counts requests per rule and key, ignoring time.
type memLimiter struct {
	mu sync.Mutex
	n  map[string]int
}

func (l *memLimiter) Allow(_ context.Context, rule ratelimit.Rule, key string) (ratelimit.Decision, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.n[rule.Name+key]++
	if l.n[rule.Name+key] > rule.Limit {
		return ratelimit.Decision{Allowed: false, RetryAfter: 42 * time.Second}, nil
	}
	return ratelimit.Decision{Allowed: true}, nil
}

type env struct {
	h       http.Handler
	store   *authtest.MemStore
	mailer  *authtest.FakeMailer
	revoker *authtest.FakeRevoker
	google  *authtest.FakeProvider
	keys    *keys.Set
}

func newEnv(t *testing.T, tweak ...func(*auth.Config)) *env {
	t.Helper()
	ks, err := keys.NewSet(testkit.RSAKey(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	e := &env{
		store:   authtest.NewMemStore(),
		mailer:  &authtest.FakeMailer{},
		revoker: &authtest.FakeRevoker{},
		google:  &authtest.FakeProvider{Identities: map[string]auth.Identity{}},
		keys:    ks,
	}
	cfg := auth.DefaultConfig("https://findme.test", "2026-11-01")
	cfg.MailRetryDelay = 0
	for _, f := range tweak {
		f(&cfg)
	}
	svc := auth.New(cfg, auth.Deps{
		Store: e.store, Hasher: authtest.PlainHasher{}, Signer: ks, Mailer: e.mailer, Revoker: e.revoker,
		States: authtest.NewMemStates(time.Now), Providers: map[string]auth.OAuthProvider{"google": e.google}, Clock: time.Now,
		Background: func(f func()) { f() },
	})
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	opts := httptransport.Options{
		Service:  svc,
		Verifier: authjwt.NewVerifier(ks, authjwt.WithRevocation(e.revoker)),
		Limiter:  &memLimiter{n: map[string]int{}},
		Keys:     ks,
		Logger:   logger,
	}
	h, err := service.NewHTTPHandler(logger, gen.GetSpec, nil, func(api chi.Router) {
		if err := httptransport.Mount(api, opts); err != nil {
			t.Fatal(err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	// Contract conformance (ADR-0033): every response is validated against the spec.
	h = testkit.ConformResponses(t, gen.GetSpec, h)
	e.h = h
	return e
}

type reqOpt func(*http.Request)

func bearer(tok string) reqOpt {
	return func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+tok) }
}

func cookie(name, val string) reqOpt {
	return func(r *http.Request) {
		r.AddCookie(&http.Cookie{Name: name, Value: val, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	}
}

func fromIP(ip string) reqOpt { return func(r *http.Request) { r.RemoteAddr = ip + ":5555" } }

func (e *env) do(t *testing.T, method, path string, body any, opts ...reqOpt) *httptest.ResponseRecorder {
	t.Helper()
	var rd io.Reader
	if body != nil {
		if s, ok := body.(string); ok {
			rd = strings.NewReader(s)
		} else {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
	}
	req := httptest.NewRequestWithContext(t.Context(), method, path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.RemoteAddr = "203.0.113.7:5555"
	for _, o := range opts {
		o(req)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func registerBody(email string) map[string]any {
	return map[string]any{
		"email": email, "password": "SecurePass123!", "role": "seeker", "full_name": "Budi Santoso",
		"age_confirmed": true, "terms_accepted": true,
	}
}

type authResp struct {
	Success bool `json:"success"`
	Data    struct {
		AccessToken string `json:"access_token"`
		User        struct {
			ID    string `json:"id"`
			Email string `json:"email"`
			Role  string `json:"role"`
		} `json:"user"`
	} `json:"data"`
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %d %s: %v", rec.Code, rec.Body.String(), err)
	}
	return v
}

func errCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	return decode[httpx.ErrorEnvelope](t, rec).Error.Code
}

func refreshCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == "__Host-findme_rt" {
			return c
		}
	}
	t.Fatalf("no refresh cookie in %v", rec.Header().Values("Set-Cookie"))
	return nil
}

func (e *env) register(t *testing.T, email string) (access string, rt *http.Cookie) {
	t.Helper()
	rec := e.do(t, http.MethodPost, "/api/v1/auth/register", registerBody(email))
	if rec.Code != http.StatusCreated {
		t.Fatalf("register = %d %s", rec.Code, rec.Body.String())
	}
	return decode[authResp](t, rec).Data.AccessToken, refreshCookie(t, rec)
}

// TC-AUTH-106: the refresh cookie is __Host-findme_rt, HttpOnly, Secure,
// SameSite=Strict, Path=/ and lives 7 days; the token never appears in the
// body.
func TestTC_AUTH_106_RefreshCookieFlags(t *testing.T) {
	e := newEnv(t)
	rec := e.do(t, http.MethodPost, "/api/v1/auth/register", registerBody("budi@example.com"))
	if rec.Code != http.StatusCreated {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	c := refreshCookie(t, rec)
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.MaxAge != 604800 || c.Domain != "" || len(c.Value) < 43 {
		t.Fatalf("cookie = %+v", c)
	}
	if strings.Contains(rec.Body.String(), c.Value) {
		t.Fatal("the refresh token must never be in the body")
	}
	r := decode[authResp](t, rec)
	if !r.Success || r.Data.AccessToken == "" || r.Data.User.Email != "budi@example.com" {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

// TC-AUTH-101: HTTP status mapping of registration.
func TestTC_AUTH_101_RegisterHTTP(t *testing.T) {
	e := newEnv(t)
	e.register(t, "budi@example.com")
	dup := e.do(t, http.MethodPost, "/api/v1/auth/register", registerBody("Budi@Example.com"))
	if dup.Code != http.StatusConflict || errCode(t, dup) != "EMAIL_ALREADY_EXISTS" {
		t.Fatalf("duplicate = %d %s", dup.Code, dup.Body.String())
	}
	tests := []struct {
		name  string
		patch map[string]any
		code  int
		ecode string
	}{
		{"admin role", map[string]any{"role": "admin"}, 422, "VALIDATION_FAILED"},
		{"no age confirmation", map[string]any{"age_confirmed": false}, 422, "VALIDATION_FAILED"},
		{"terms refused", map[string]any{"terms_accepted": false}, 422, "VALIDATION_FAILED"},
		{"weak password", map[string]any{"password": "password1"}, 422, "PASSWORD_TOO_WEAK"},
		{"bad email", map[string]any{"email": "not-an-email"}, 422, "VALIDATION_FAILED"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := registerBody("new-" + strings.ReplaceAll(tt.name, " ", "") + "@example.com")
			for k, v := range tt.patch {
				b[k] = v
			}
			rec := e.do(t, http.MethodPost, "/api/v1/auth/register", b, fromIP("198.51.100."+strconv.Itoa(len(tt.name))))
			if rec.Code != tt.code || errCode(t, rec) != tt.ecode {
				t.Fatalf("got %d %s", rec.Code, rec.Body.String())
			}
		})
	}
	missing := registerBody("x@example.com")
	delete(missing, "age_confirmed")
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/register", missing, fromIP("198.51.100.200")); rec.Code != 422 {
		t.Fatalf("missing age_confirmed = %d", rec.Code)
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/register", "{bad json", fromIP("198.51.100.201")); rec.Code != 400 || errCode(t, rec) != "INVALID_REQUEST" {
		t.Fatalf("malformed = %d %s", rec.Code, rec.Body.String())
	}
}

// TC-AUTH-104: login answers 200 with a session, 401 INVALID_CREDENTIALS for
// a wrong password or unknown email.
func TestTC_AUTH_104_LoginHTTP(t *testing.T) {
	e := newEnv(t)
	e.register(t, "budi@example.com")
	ok := e.do(t, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "budi@example.com", "password": "SecurePass123!"})
	if ok.Code != http.StatusOK || decode[authResp](t, ok).Data.AccessToken == "" {
		t.Fatalf("login = %d %s", ok.Code, ok.Body.String())
	}
	refreshCookie(t, ok)
	for _, b := range []map[string]any{
		{"email": "budi@example.com", "password": "WrongPass123!"},
		{"email": "nobody@example.com", "password": "SecurePass123!"},
	} {
		rec := e.do(t, http.MethodPost, "/api/v1/auth/login", b)
		if rec.Code != http.StatusUnauthorized || errCode(t, rec) != "INVALID_CREDENTIALS" {
			t.Fatalf("%v = %d %s", b, rec.Code, rec.Body.String())
		}
	}
}

// TC-AUTH-117: login and register are limited to 10 requests per minute per
// source IP, with 429 RATE_LIMITED and Retry-After.
func TestTC_AUTH_117_RateLimit(t *testing.T) {
	e := newEnv(t)
	body := map[string]any{"email": "nobody@example.com", "password": "WrongPass123!"}
	for i := range 10 {
		if rec := e.do(t, http.MethodPost, "/api/v1/auth/login", body); rec.Code != http.StatusUnauthorized {
			t.Fatalf("request %d = %d", i+1, rec.Code)
		}
	}
	rec := e.do(t, http.MethodPost, "/api/v1/auth/login", body)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "42" || errCode(t, rec) != "RATE_LIMITED" {
		t.Fatalf("11th = %d %q %s", rec.Code, rec.Header().Get("Retry-After"), rec.Body.String())
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/login", body, fromIP("198.51.100.1")); rec.Code != http.StatusUnauthorized {
		t.Fatalf("another IP is not limited: %d", rec.Code)
	}
	for i := range 10 {
		e.do(t, http.MethodPost, "/api/v1/auth/register", registerBody("r"+strconv.Itoa(i)+"@example.com"), fromIP("198.51.100.2"))
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/register", registerBody("r11@example.com"), fromIP("198.51.100.2")); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("register 11th = %d", rec.Code)
	}
}

// TC-AUTH-107: refresh rotates the cookie; replaying the old one is 401,
// clears the cookie and kills the session.
func TestTC_AUTH_107_RefreshHTTP(t *testing.T) {
	// No grace, so the immediate replay below counts as reuse.
	e := newEnv(t, func(c *auth.Config) { c.RefreshReuseGrace = 0 })
	_, rt0 := e.register(t, "budi@example.com")
	rec := e.do(t, http.MethodPost, "/api/v1/auth/refresh", nil, cookie(rt0.Name, rt0.Value))
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh = %d %s", rec.Code, rec.Body.String())
	}
	rt1 := refreshCookie(t, rec)
	if rt1.Value == rt0.Value || !rt1.HttpOnly || !rt1.Secure || rt1.SameSite != http.SameSiteStrictMode {
		t.Fatalf("rotated cookie = %+v", rt1)
	}
	replay := e.do(t, http.MethodPost, "/api/v1/auth/refresh", nil, cookie(rt0.Name, rt0.Value))
	if replay.Code != http.StatusUnauthorized || errCode(t, replay) != "UNAUTHORIZED" {
		t.Fatalf("replay = %d %s", replay.Code, replay.Body.String())
	}
	if c := refreshCookie(t, replay); c.MaxAge >= 0 || c.Value != "" || c.Path != "/" || !c.Secure {
		t.Fatalf("replay must clear the cookie: %+v", c)
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/refresh", nil, cookie(rt1.Name, rt1.Value)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("family must be revoked: %d", rec.Code)
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/refresh", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no cookie = %d", rec.Code)
	}
}

// TC-AUTH-108: logout clears the cookie, and the access token of that
// session stops working at once (revoked-sid marker).
func TestTC_AUTH_108_LogoutHTTP(t *testing.T) {
	e := newEnv(t)
	access, rt := e.register(t, "budi@example.com")
	rec := e.do(t, http.MethodPost, "/api/v1/auth/logout", nil, bearer(access))
	if rec.Code != http.StatusOK {
		t.Fatalf("logout = %d %s", rec.Code, rec.Body.String())
	}
	if c := refreshCookie(t, rec); c.MaxAge >= 0 || c.Path != "/" {
		t.Fatalf("cookie = %+v", c)
	}
	if rec := e.do(t, http.MethodGet, "/api/v1/auth/me", nil, bearer(access)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("token after logout = %d", rec.Code)
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/refresh", nil, cookie(rt.Name, rt.Value)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after logout = %d", rec.Code)
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/logout", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous logout = %d", rec.Code)
	}
}

// TC-AUTH-115: every protected endpoint verifies the JWT: wrong iss, aud,
// a future nbf or a foreign key are 401 UNAUTHORIZED; expiry is 401
// TOKEN_EXPIRED.
func TestTC_AUTH_115_JWTValidation(t *testing.T) {
	e := newEnv(t)
	k := testkit.RSAKey(t)
	kid := e.keys.CurrentKID()
	past := time.Now().Add(-time.Hour)
	tests := []struct {
		name string
		opts testkit.TokenOptions
		code string
	}{
		{"wrong issuer", testkit.TokenOptions{KID: kid, Issuer: "evil"}, "UNAUTHORIZED"},
		{"wrong audience", testkit.TokenOptions{KID: kid, Audience: "other"}, "UNAUTHORIZED"},
		{"not before in the future", testkit.TokenOptions{KID: kid, NotBefore: time.Now().Add(10 * time.Minute)}, "UNAUTHORIZED"},
		{"unknown kid", testkit.TokenOptions{KID: "other"}, "UNAUTHORIZED"},
		{"expired", testkit.TokenOptions{KID: kid, IssuedAt: past, TTL: 15 * time.Minute}, "TOKEN_EXPIRED"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := e.do(t, http.MethodGet, "/api/v1/auth/me", nil, bearer(testkit.MintJWT(t, k, tt.opts)))
			if rec.Code != http.StatusUnauthorized || errCode(t, rec) != tt.code {
				t.Fatalf("got %d %s", rec.Code, rec.Body.String())
			}
		})
	}
	if rec := e.do(t, http.MethodGet, "/api/v1/auth/me", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no token = %d", rec.Code)
	}
}

// TC-AUTH-114 + TC-AUTH-116: the token carries the account role and
// /auth/me returns the account.
func TestTC_AUTH_114_RoleClaim(t *testing.T) {
	e := newEnv(t)
	for _, role := range []string{"seeker", "employer", "campus"} {
		b := registerBody(role + "@example.com")
		b["role"] = role
		rec := e.do(t, http.MethodPost, "/api/v1/auth/register", b, fromIP("198.51.100."+strconv.Itoa(len(role))))
		access := decode[authResp](t, rec).Data.AccessToken
		claims, err := authjwt.NewVerifier(e.keys).Verify(t.Context(), access)
		if err != nil || claims.Role != role || claims.ID == "" || claims.SessionID == "" {
			t.Fatalf("%s claims = %+v, %v", role, claims, err)
		}
		if exp := claims.ExpiresAt.Sub(claims.IssuedAt.Time); exp != 15*time.Minute {
			t.Fatalf("access TTL = %v", exp)
		}
		me := e.do(t, http.MethodGet, "/api/v1/auth/me", nil, bearer(access))
		var body struct {
			Data struct {
				Role, Email string
			} `json:"data"`
		}
		_ = json.Unmarshal(me.Body.Bytes(), &body)
		if me.Code != http.StatusOK || body.Data.Role != role || body.Data.Email != role+"@example.com" {
			t.Fatalf("me = %d %s", me.Code, me.Body.String())
		}
	}
}

// TC-AUTH-121: the JWKS lists the signing key by kid and verifies tokens.
func TestTC_AUTH_121_JWKS(t *testing.T) {
	e := newEnv(t)
	rec := e.do(t, http.MethodGet, "/.well-known/jwks.json", nil)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Cache-Control"), "public") {
		t.Fatalf("jwks = %d %v", rec.Code, rec.Header())
	}
	var set struct {
		Keys []map[string]string `json:"keys"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &set)
	if len(set.Keys) != 1 || set.Keys[0]["kid"] != e.keys.CurrentKID() || set.Keys[0]["alg"] != "RS256" || set.Keys[0]["d"] != "" {
		t.Fatalf("keys = %+v", set.Keys)
	}
	srv := httptest.NewServer(e.h)
	t.Cleanup(srv.Close)
	access, _ := e.register(t, "budi@example.com")
	if _, err := authjwt.NewVerifier(authjwt.NewJWKS(srv.URL+"/.well-known/jwks.json")).Verify(t.Context(), access); err != nil {
		t.Fatalf("another service must verify with the JWKS alone: %v", err)
	}
}

// TC-AUTH-103, 111, 112, 113: token endpoints map their errors.
func TestTC_AUTH_103_TokenEndpointsHTTP(t *testing.T) {
	e := newEnv(t)
	access, _ := e.register(t, "budi@example.com")
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/verify-email", map[string]any{"token": "bogus"}); rec.Code != 422 || errCode(t, rec) != "TOKEN_INVALID" {
		t.Fatalf("verify bogus = %d %s", rec.Code, rec.Body.String())
	}
	tok := authtest.TokenFromLink(t, e.mailer.Last(t).Link)
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/verify-email", map[string]any{"token": tok}); rec.Code != 200 {
		t.Fatalf("verify = %d %s", rec.Code, rec.Body.String())
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/resend-verification", nil); rec.Code != 401 {
		t.Fatalf("resend anonymous = %d", rec.Code)
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/resend-verification", nil, bearer(access)); rec.Code != 200 {
		t.Fatalf("resend = %d", rec.Code)
	}
	for _, email := range []string{"budi@example.com", "nobody@example.com"} {
		rec := e.do(t, http.MethodPost, "/api/v1/auth/forgot-password", map[string]any{"email": email})
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), "If the email exists") {
			t.Fatalf("forgot %s = %d %s", email, rec.Code, rec.Body.String())
		}
	}
	reset := authtest.TokenFromLink(t, e.mailer.Last(t).Link)
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/reset-password", map[string]any{"token": reset, "password": "weakpass"}); rec.Code != 422 || errCode(t, rec) != "PASSWORD_TOO_WEAK" {
		t.Fatalf("reset weak = %d %s", rec.Code, rec.Body.String())
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/reset-password", map[string]any{"token": reset, "password": "NewSecurePass123!"}); rec.Code != 200 {
		t.Fatalf("reset = %d %s", rec.Code, rec.Body.String())
	}
	login := e.do(t, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "budi@example.com", "password": "NewSecurePass123!"})
	access = decode[authResp](t, login).Data.AccessToken
	wrong := e.do(t, http.MethodPost, "/api/v1/auth/change-password", map[string]any{"current_password": "Nope123!x", "new_password": "Another123!"}, bearer(access))
	env := decode[httpx.ErrorEnvelope](t, wrong)
	if wrong.Code != 422 || env.Error.Code != "VALIDATION_FAILED" || len(env.Errors) != 1 || env.Errors[0].Field != "current_password" || env.Errors[0].Code != "incorrect" {
		t.Fatalf("wrong current = %d %s", wrong.Code, wrong.Body.String())
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/change-password", map[string]any{"current_password": "NewSecurePass123!", "new_password": "Another123!"}, bearer(access)); rec.Code != 200 {
		t.Fatalf("change = %d %s", rec.Code, rec.Body.String())
	}
}

// TC-AUTH-119, TC-AUTH-120: session list, revoke one (404 for another
// user's session) and revoke-all.
func TestTC_AUTH_119_SessionsHTTP(t *testing.T) {
	e := newEnv(t)
	access, _ := e.register(t, "budi@example.com")
	e.do(t, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "budi@example.com", "password": "SecurePass123!"})
	e.do(t, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "budi@example.com", "password": "SecurePass123!"})
	list := e.do(t, http.MethodGet, "/api/v1/auth/sessions", nil, bearer(access))
	var body struct {
		Data []struct {
			ID      string `json:"id"`
			Current bool   `json:"current"`
		} `json:"data"`
	}
	_ = json.Unmarshal(list.Body.Bytes(), &body)
	if list.Code != 200 || len(body.Data) != 3 {
		t.Fatalf("list = %d %s", list.Code, list.Body.String())
	}
	var other string
	for _, s := range body.Data {
		if !s.Current {
			other = s.ID
		}
	}
	strangerAccess, _ := e.register(t, "siti@example.com")
	if rec := e.do(t, http.MethodDelete, "/api/v1/auth/sessions/"+other, nil, bearer(strangerAccess)); rec.Code != 404 {
		t.Fatalf("IDOR revoke = %d", rec.Code)
	}
	if rec := e.do(t, http.MethodDelete, "/api/v1/auth/sessions/"+other, nil, bearer(access)); rec.Code != 200 {
		t.Fatalf("revoke = %d %s", rec.Code, rec.Body.String())
	}
	if rec := e.do(t, http.MethodDelete, "/api/v1/auth/sessions/not-a-uuid", nil, bearer(access)); rec.Code != 422 {
		t.Fatalf("bad id = %d", rec.Code)
	}
	all := e.do(t, http.MethodPost, "/api/v1/auth/sessions/revoke-all", nil, bearer(access))
	if all.Code != 200 || !strings.Contains(all.Body.String(), `"revoked":1`) {
		t.Fatalf("revoke-all = %d %s", all.Code, all.Body.String())
	}
	if rec := e.do(t, http.MethodGet, "/api/v1/auth/me", nil, bearer(access)); rec.Code != 200 {
		t.Fatalf("current session must survive revoke-all: %d", rec.Code)
	}
}

// TC-AUTH-109: OAuth start sets the Lax binding cookie and redirects; the
// callback checks state and binding, always clears the binding cookie, and
// redirects to the SPA or to /login?error=.
func TestTC_AUTH_109_OAuthHTTP(t *testing.T) {
	e := newEnv(t)
	e.google.Identities["code-1"] = auth.Identity{Subject: "g-1", Email: "rina@gmail.com", EmailVerified: true}

	bad := e.do(t, http.MethodGet, "/api/v1/auth/oauth/google?role=admin", nil)
	if bad.Code != http.StatusFound || bad.Header().Get("Location") != "/login?error=oauth_invalid_request" {
		t.Fatalf("admin role = %d %q", bad.Code, bad.Header().Get("Location"))
	}
	if rec := e.do(t, http.MethodGet, "/api/v1/auth/oauth/github", nil); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/login?error=oauth_invalid_request" {
		t.Fatalf("unknown provider = %d %q", rec.Code, rec.Header().Get("Location"))
	}

	start := e.do(t, http.MethodGet, "/api/v1/auth/oauth/google?role=employer&next=%2Femployer&age_confirmed=true", nil)
	if start.Code != http.StatusFound {
		t.Fatalf("start = %d %s", start.Code, start.Body.String())
	}
	loc, _ := url.Parse(start.Header().Get("Location"))
	state := loc.Query().Get("state")
	var binding *http.Cookie
	for _, c := range start.Result().Cookies() {
		if c.Name == "__Host-findme_oauth" {
			binding = c
		}
	}
	if binding == nil || !binding.HttpOnly || !binding.Secure || binding.SameSite != http.SameSiteLaxMode || binding.Path != "/" || binding.MaxAge != 300 {
		t.Fatalf("binding cookie = %+v", binding)
	}

	mismatch := e.do(t, http.MethodGet, "/api/v1/auth/oauth/google/callback?code=code-1&state="+state, nil, cookie(binding.Name, "forged"))
	if mismatch.Code != http.StatusFound || mismatch.Header().Get("Location") != "/login?error=oauth_state_invalid" {
		t.Fatalf("mismatch = %d %q", mismatch.Code, mismatch.Header().Get("Location"))
	}
	assertClearsBinding(t, mismatch)

	start = e.do(t, http.MethodGet, "/api/v1/auth/oauth/google?role=employer&next=%2Femployer&age_confirmed=true", nil)
	loc, _ = url.Parse(start.Header().Get("Location"))
	for _, c := range start.Result().Cookies() {
		if c.Name == "__Host-findme_oauth" {
			binding = c
		}
	}
	ok := e.do(t, http.MethodGet, "/api/v1/auth/oauth/google/callback?code=code-1&state="+loc.Query().Get("state"), nil, cookie(binding.Name, binding.Value))
	if ok.Code != http.StatusFound || ok.Header().Get("Location") != "/oauth/callback?next=%2Femployer" {
		t.Fatalf("callback = %d %q %s", ok.Code, ok.Header().Get("Location"), ok.Body.String())
	}
	assertClearsBinding(t, ok)
	if rt := refreshCookie(t, ok); rt.Value == "" || rt.SameSite != http.SameSiteStrictMode {
		t.Fatalf("refresh cookie = %+v", rt)
	}
	if ok.Body.Len() != 0 && strings.Contains(ok.Body.String(), "access_token") {
		t.Fatal("the callback never returns an access token")
	}
}

func assertClearsBinding(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == "__Host-findme_oauth" && c.MaxAge < 0 && c.Path == "/" && c.Secure {
			return
		}
	}
	t.Fatalf("binding cookie not cleared: %v", rec.Header().Values("Set-Cookie"))
}

// TC-AUTH-107: a refresh racing another tab gets 409 REFRESH_IN_PROGRESS and
// leaves the cookie alone, so the browser keeps the successor cookie.
func TestTC_AUTH_107_RefreshRaceHTTP(t *testing.T) {
	e := newEnv(t)
	access, rt0 := e.register(t, "budi@example.com")
	first := e.do(t, http.MethodPost, "/api/v1/auth/refresh", nil, cookie(rt0.Name, rt0.Value))
	rt1 := refreshCookie(t, first)
	late := e.do(t, http.MethodPost, "/api/v1/auth/refresh", nil, cookie(rt0.Name, rt0.Value))
	if late.Code != http.StatusConflict || errCode(t, late) != "REFRESH_IN_PROGRESS" || len(late.Header().Values("Set-Cookie")) != 0 {
		t.Fatalf("late = %d %v %s", late.Code, late.Header().Values("Set-Cookie"), late.Body.String())
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/refresh", nil, cookie(rt1.Name, rt1.Value)); rec.Code != http.StatusOK {
		t.Fatalf("successor = %d", rec.Code)
	}
	if rec := e.do(t, http.MethodGet, "/api/v1/auth/me", nil, bearer(access)); rec.Code != http.StatusOK {
		t.Fatalf("the session must survive the race: %d", rec.Code)
	}
}

// TC-AUTH-117: each limited operation has its own bucket.
func TestTC_AUTH_117_SeparateBuckets(t *testing.T) {
	e := newEnv(t)
	body := map[string]any{"email": "nobody@example.com", "password": "WrongPass123!"}
	for range 10 {
		e.do(t, http.MethodPost, "/api/v1/auth/login", body)
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/login", body); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("11th login = %d", rec.Code)
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/register", registerBody("fresh@example.com")); rec.Code != http.StatusCreated {
		t.Fatalf("register must not share the login bucket: %d %s", rec.Code, rec.Body.String())
	}
	if rec := e.do(t, http.MethodPost, "/api/v1/auth/forgot-password", map[string]any{"email": "a@b.co"}); rec.Code != http.StatusOK {
		t.Fatalf("forgot must not share the login bucket: %d", rec.Code)
	}
}

// TC-AUTH-118: a password under 72 characters but over 72 bytes is a 422
// field error, never a 500.
func TestTC_AUTH_118_PasswordBytesHTTP(t *testing.T) {
	e := newEnv(t)
	b := registerBody("multi@example.com")
	b["password"] = "Aa1!" + strings.Repeat("é", 35)
	rec := e.do(t, http.MethodPost, "/api/v1/auth/register", b)
	env := decode[httpx.ErrorEnvelope](t, rec)
	if rec.Code != 422 || env.Error.Code != "VALIDATION_FAILED" || len(env.Errors) != 1 || env.Errors[0].Field != "password" || env.Errors[0].Code != "too_long" {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	access, _ := e.register(t, "budi@example.com")
	weak := e.do(t, http.MethodPost, "/api/v1/auth/change-password", map[string]any{"current_password": "SecurePass123!", "new_password": "weakpass"}, bearer(access))
	env = decode[httpx.ErrorEnvelope](t, weak)
	if weak.Code != 422 || env.Error.Code != "PASSWORD_TOO_WEAK" || len(env.Errors) != 1 || env.Errors[0].Field != "new_password" {
		t.Fatalf("weak new password = %d %s", weak.Code, weak.Body.String())
	}
}

// A user agent with invalid UTF-8, or one cut mid-rune, must not break sign-in.
func TestUserAgentSanitized(t *testing.T) {
	e := newEnv(t)
	ua := "Mozilla\xff\xfe" + strings.Repeat("é", 300)
	rec := e.do(t, http.MethodPost, "/api/v1/auth/register", registerBody("ua@example.com"), func(r *http.Request) { r.Header.Set("User-Agent", ua) })
	if rec.Code != http.StatusCreated {
		t.Fatalf("register = %d %s", rec.Code, rec.Body.String())
	}
	got := e.store.Snapshot().Sessions[0].UserAgent
	if got == nil || !utf8.ValidString(*got) || len(*got) > 512 || !strings.HasPrefix(*got, "Mozilla") {
		t.Fatalf("stored user agent = %v", got)
	}
}

// TC-AUTH-109: the OAuth redirects keep an English user in /en.
func TestTC_AUTH_109_OAuthLocaleHTTP(t *testing.T) {
	e := newEnv(t)
	e.google.Identities["code-en"] = auth.Identity{Subject: "g-en", Email: "en@gmail.com", EmailVerified: true}
	startAt := func(query string) (state string, binding *http.Cookie) {
		rec := e.do(t, http.MethodGet, "/api/v1/auth/oauth/google?"+query, nil)
		loc, _ := url.Parse(rec.Header().Get("Location"))
		for _, c := range rec.Result().Cookies() {
			if c.Name == "__Host-findme_oauth" {
				binding = c
			}
		}
		return loc.Query().Get("state"), binding
	}
	state, binding := startAt("next=%2Fen%2Fseeker&age_confirmed=true")
	ok := e.do(t, http.MethodGet, "/api/v1/auth/oauth/google/callback?code=code-en&state="+state, nil, cookie(binding.Name, binding.Value))
	if got := ok.Header().Get("Location"); got != "/en/oauth/callback?next=%2Fen%2Fseeker" {
		t.Fatalf("success redirect = %q", got)
	}
	state, binding = startAt("next=%2Fen%2Fseeker")
	denied := e.do(t, http.MethodGet, "/api/v1/auth/oauth/google/callback?error=access_denied&state="+state, nil, cookie(binding.Name, binding.Value))
	if got := denied.Header().Get("Location"); got != "/en/login?error=oauth_denied" {
		t.Fatalf("error redirect = %q", got)
	}
	bad := e.do(t, http.MethodGet, "/api/v1/auth/oauth/google?role=admin&next=%2Fen%2Fx", nil)
	if got := bad.Header().Get("Location"); got != "/en/login?error=oauth_invalid_request" {
		t.Fatalf("start error redirect = %q", got)
	}
	unknown := e.do(t, http.MethodGet, "/api/v1/auth/oauth/google/callback?state=nope", nil, func(r *http.Request) { r.Header.Set("Accept-Language", "en-US,en") })
	if got := unknown.Header().Get("Location"); got != "/en/login?error=oauth_state_invalid" {
		t.Fatalf("state error with an English browser = %q", got)
	}
}
