// Package testkit holds test helpers shared by every service: an RSA test
// key, a JWT minting helper, a JWKS test server and (behind the integration
// build tag) testcontainers for Postgres 18, NATS, Valkey and Garage.
package testkit

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
)

// TestKID is the kid of the key returned by RSAKey.
const TestKID = "test-key-1"

var (
	keyOnce sync.Once
	key     *rsa.PrivateKey
	keyErr  error
)

// RSAKey returns a process-wide 2048-bit RSA key for signing test tokens.
func RSAKey(t testing.TB) *rsa.PrivateKey {
	t.Helper()
	keyOnce.Do(func() { key, keyErr = rsa.GenerateKey(rand.Reader, 2048) })
	if keyErr != nil {
		t.Fatalf("testkit: generate rsa key: %v", keyErr)
	}
	return key
}

// TokenOptions describes a token to mint. Zero values get valid defaults.
type TokenOptions struct {
	Subject   string
	SessionID string
	Role      string
	Issuer    string
	Audience  string
	KID       string
	IssuedAt  time.Time
	TTL       time.Duration
	NotBefore time.Time
	Method    jwt.SigningMethod
}

// MintJWT signs an access token with k. Defaults: a fresh sub and sid, role
// seeker, the real issuer and audience, kid TestKID and a 15 minute TTL.
func MintJWT(t testing.TB, k *rsa.PrivateKey, o TokenOptions) string {
	t.Helper()
	if o.Subject == "" {
		o.Subject = uuid.Must(uuid.NewV7()).String()
	}
	if o.SessionID == "" {
		o.SessionID = uuid.Must(uuid.NewV7()).String()
	}
	if o.Role == "" {
		o.Role = authjwt.RoleSeeker
	}
	if o.Issuer == "" {
		o.Issuer = authjwt.Issuer
	}
	if o.Audience == "" {
		o.Audience = authjwt.Audience
	}
	if o.KID == "" {
		o.KID = TestKID
	}
	if o.IssuedAt.IsZero() {
		o.IssuedAt = time.Now()
	}
	if o.TTL == 0 {
		o.TTL = 15 * time.Minute
	}
	if o.NotBefore.IsZero() {
		o.NotBefore = o.IssuedAt
	}
	if o.Method == nil {
		o.Method = jwt.SigningMethodRS256
	}
	claims := authjwt.Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    o.Issuer,
			Subject:   o.Subject,
			Audience:  jwt.ClaimStrings{o.Audience},
			IssuedAt:  jwt.NewNumericDate(o.IssuedAt),
			NotBefore: jwt.NewNumericDate(o.NotBefore),
			ExpiresAt: jwt.NewNumericDate(o.IssuedAt.Add(o.TTL)),
			ID:        uuid.Must(uuid.NewV7()).String(),
		},
		SessionID: o.SessionID,
		Role:      o.Role,
	}
	tok := jwt.NewWithClaims(o.Method, claims)
	tok.Header["kid"] = o.KID
	var signKey any = k
	if _, ok := o.Method.(*jwt.SigningMethodHMAC); ok {
		signKey = []byte("not-a-real-secret")
	}
	s, err := tok.SignedString(signKey)
	if err != nil {
		t.Fatalf("testkit: sign token: %v", err)
	}
	return s
}

// JWKSServer serves the public half of k under TestKID and returns its URL.
// The server is closed when the test ends.
func JWKSServer(t testing.TB, k *rsa.PrivateKey) string {
	t.Helper()
	body, err := json.Marshal(map[string]any{"keys": []any{authjwt.PublicJWK(TestKID, &k.PublicKey)}})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}
