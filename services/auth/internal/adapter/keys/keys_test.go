package keys_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/keys"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
)

func writeKey(t *testing.T, k *rsa.PrivateKey) string {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "key.pem")
	if err := os.WriteFile(p, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func newKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// TC-AUTH-121: keys load from PEM, the kid is the RFC 7638 thumbprint, the
// JWKS lists the current and the previous key (rotation overlap) and a
// signed token verifies by kid with RS256 and the FINDME claims.
func TestTC_AUTH_121_KeySet(t *testing.T) {
	cur, prev := newKey(t), newKey(t)
	set, err := keys.Load(writeKey(t, cur), writeKey(t, prev))
	if err != nil {
		t.Fatal(err)
	}
	if set.CurrentKID() != keys.Thumbprint(&cur.PublicKey) || len(set.CurrentKID()) != 43 {
		t.Fatalf("kid = %q", set.CurrentKID())
	}
	jwks := set.JWKS()
	if len(jwks) != 2 || jwks[0]["kid"] != set.CurrentKID() || jwks[1]["kid"] != keys.Thumbprint(&prev.PublicKey) {
		t.Fatalf("jwks = %+v", jwks)
	}
	now := time.Now()
	uid, sid := uuid.New(), uuid.New()
	tok, err := set.Sign(auth.AccessClaims{UserID: uid, SessionID: sid, Role: "employer", ID: "jti-1", IssuedAt: now, ExpiresAt: now.Add(15 * time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	c, err := authjwt.NewVerifier(set).Verify(t.Context(), tok)
	if err != nil {
		t.Fatal(err)
	}
	if c.Subject != uid.String() || c.SessionID != sid.String() || c.Role != "employer" || c.ID != "jti-1" || c.NotBefore == nil {
		t.Fatalf("claims = %+v", c)
	}
	// A token signed by the previous key still verifies during the overlap.
	old, err := keys.NewSet(prev, nil)
	if err != nil {
		t.Fatal(err)
	}
	tok, _ = old.Sign(auth.AccessClaims{UserID: uid, SessionID: sid, Role: "seeker", ID: "j", IssuedAt: now, ExpiresAt: now.Add(time.Minute)})
	if _, err := authjwt.NewVerifier(set).Verify(t.Context(), tok); err != nil {
		t.Fatalf("previous key: %v", err)
	}
}

func TestLoadErrors(t *testing.T) {
	if _, err := keys.Load(filepath.Join(t.TempDir(), "missing.pem"), ""); err == nil {
		t.Fatal("missing file accepted")
	}
	p := filepath.Join(t.TempDir(), "bad.pem")
	_ = os.WriteFile(p, []byte("not pem"), 0o600)
	if _, err := keys.Load(p, ""); err == nil {
		t.Fatal("garbage accepted")
	}
	small, _ := rsa.GenerateKey(rand.Reader, keys.MinBits/2)
	if _, err := keys.Load(writeKey(t, small), ""); err == nil {
		t.Fatal("keys under 2048 bits must be rejected")
	}
}
