package authjwt_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
)

func verifier(t *testing.T, opts ...authjwt.Option) *authjwt.Verifier {
	t.Helper()
	return authjwt.NewVerifier(authjwt.NewJWKS(testkit.JWKSServer(t, testkit.RSAKey(t))), opts...)
}

func TestVerify(t *testing.T) {
	k := testkit.RSAKey(t)
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	v := verifier(t)
	past := time.Now().Add(-time.Hour)
	tests := []struct {
		name    string
		token   string
		wantErr error
	}{
		{"valid", testkit.MintJWT(t, k, testkit.TokenOptions{Role: authjwt.RoleEmployer}), nil},
		{"empty", "", authjwt.ErrMissingToken},
		{"garbage", "not.a.jwt", authjwt.ErrInvalidToken},
		{"wrong issuer", testkit.MintJWT(t, k, testkit.TokenOptions{Issuer: "evil"}), authjwt.ErrInvalidToken},
		{"wrong audience", testkit.MintJWT(t, k, testkit.TokenOptions{Audience: "other-api"}), authjwt.ErrInvalidToken},
		{"expired", testkit.MintJWT(t, k, testkit.TokenOptions{IssuedAt: past, TTL: 15 * time.Minute}), authjwt.ErrExpiredToken},
		{"not yet valid", testkit.MintJWT(t, k, testkit.TokenOptions{NotBefore: time.Now().Add(10 * time.Minute)}), authjwt.ErrInvalidToken},
		{"unknown kid", testkit.MintJWT(t, k, testkit.TokenOptions{KID: "rotated-away"}), authjwt.ErrInvalidToken},
		{"wrong signing key", testkit.MintJWT(t, other, testkit.TokenOptions{}), authjwt.ErrInvalidToken},
		{"HS256 rejected", testkit.MintJWT(t, k, testkit.TokenOptions{Method: jwt.SigningMethodHS256}), authjwt.ErrInvalidToken},
		{"unknown role", testkit.MintJWT(t, k, testkit.TokenOptions{Role: "superuser"}), authjwt.ErrInvalidToken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := v.Verify(t.Context(), tt.token)
			if tt.wantErr == nil {
				if err != nil || c.Role != authjwt.RoleEmployer || c.UserID() == "" || c.SessionID == "" {
					t.Fatalf("got %+v, %v", c, err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestVerify_LeewayAcceptsSmallSkew(t *testing.T) {
	k := testkit.RSAKey(t)
	tok := testkit.MintJWT(t, k, testkit.TokenOptions{IssuedAt: time.Now().Add(-15*time.Minute - 10*time.Second)})
	if _, err := verifier(t).Verify(t.Context(), tok); err != nil {
		t.Fatalf("10s past exp must be inside leeway: %v", err)
	}
}

type revoker map[string]bool

func (r revoker) IsRevoked(_ context.Context, sid string) (bool, error) { return r[sid], nil }

func TestVerify_Revocation(t *testing.T) {
	k := testkit.RSAKey(t)
	v := verifier(t, authjwt.WithRevocation(revoker{"sid-revoked": true}))
	if _, err := v.Verify(t.Context(), testkit.MintJWT(t, k, testkit.TokenOptions{SessionID: "sid-revoked"})); !errors.Is(err, authjwt.ErrRevoked) {
		t.Fatalf("revoked sid must fail, got %v", err)
	}
	if _, err := v.Verify(t.Context(), testkit.MintJWT(t, k, testkit.TokenOptions{SessionID: "sid-ok"})); err != nil {
		t.Fatalf("live sid must pass: %v", err)
	}
}

func TestJWKS_RefetchOnUnknownKidIsRateLimited(t *testing.T) {
	k := testkit.RSAKey(t)
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{authjwt.PublicJWK(testkit.TestKID, &k.PublicKey)}})
	}))
	t.Cleanup(srv.Close)
	j := authjwt.NewJWKS(srv.URL, authjwt.WithMinRefresh(time.Hour))

	if _, err := j.Key(t.Context(), testkit.TestKID); err != nil {
		t.Fatal(err)
	}
	if _, err := j.Key(t.Context(), testkit.TestKID); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if _, err := j.Key(t.Context(), "unknown"); !errors.Is(err, authjwt.ErrUnknownKey) {
			t.Fatalf("unknown kid: %v", err)
		}
	}
	if n := hits.Load(); n != 1 {
		t.Fatalf("jwks fetched %d times, want 1 (cache + min refresh)", n)
	}
}

func TestMiddlewareAndRequireRole(t *testing.T) {
	k := testkit.RSAKey(t)
	v := verifier(t)
	h := v.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := authjwt.RequireRole(r.Context(), authjwt.RoleAdmin); err != nil {
			httpx.WriteErr(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	tests := []struct {
		name, auth string
		status     int
		code       string
	}{
		{"no header", "", 401, httpx.CodeUnauthorized},
		{"basic scheme", "Basic abc", 401, httpx.CodeUnauthorized},
		{"expired", "Bearer " + testkit.MintJWT(t, k, testkit.TokenOptions{IssuedAt: time.Now().Add(-time.Hour)}), 401, httpx.CodeTokenExpired},
		{"wrong role", "Bearer " + testkit.MintJWT(t, k, testkit.TokenOptions{Role: authjwt.RoleSeeker}), 403, httpx.CodeRoleNotAllowed},
		{"admin", "bearer " + testkit.MintJWT(t, k, testkit.TokenOptions{Role: authjwt.RoleAdmin}), 204, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			if tt.auth != "" {
				req.Header.Set("Authorization", tt.auth)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.status {
				t.Fatalf("status %d, want %d: %s", rec.Code, tt.status, rec.Body.String())
			}
			if tt.code != "" {
				var e httpx.ErrorEnvelope
				_ = json.Unmarshal(rec.Body.Bytes(), &e)
				if e.Error.Code != tt.code {
					t.Fatalf("code %q, want %q", e.Error.Code, tt.code)
				}
			}
		})
	}
}

func TestRequireRole_NoClaims(t *testing.T) {
	var he *httpx.Error
	if err := authjwt.RequireRole(t.Context(), authjwt.RoleAdmin); !errors.As(err, &he) || he.Status != 401 {
		t.Fatalf("got %v", err)
	}
	if authjwt.HasRole(t.Context(), authjwt.RoleAdmin) {
		t.Fatal("HasRole without claims must be false")
	}
}

func TestJWKS_RejectsInvalidURL(t *testing.T) {
	for _, u := range []string{"", "not a url", "file:///etc/passwd", "/relative/jwks.json"} {
		if _, err := authjwt.NewJWKS(u).Key(t.Context(), testkit.TestKID); err == nil || errors.Is(err, authjwt.ErrUnknownKey) {
			t.Fatalf("NewJWKS(%q) must fail with a URL error, got %v", u, err)
		}
	}
}

func TestJWKS_StaleKeyServedWhileRefreshIsSlow(t *testing.T) {
	k := testkit.RSAKey(t)
	body, _ := json.Marshal(map[string]any{"keys": []any{authjwt.PublicJWK(testkit.TestKID, &k.PublicKey)}})
	release := make(chan struct{})
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if hits.Add(1) > 1 {
			<-release // the second fetch hangs
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })
	j := authjwt.NewJWKS(srv.URL, authjwt.WithTTL(time.Nanosecond))
	if _, err := j.Key(t.Context(), testkit.TestKID); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Millisecond) // key set is now stale

	go func() { _, _ = j.Key(context.Background(), testkit.TestKID) }() // starts the hanging refresh
	for hits.Load() < 2 {
		time.Sleep(time.Millisecond)
	}
	done := make(chan error, 1)
	go func() { _, err := j.Key(context.Background(), testkit.TestKID); done <- err }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("cached key must be served during a refresh: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Key blocked behind a slow JWKS fetch")
	}
}
