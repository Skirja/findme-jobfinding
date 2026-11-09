// Package keys loads the RS256 signing keys of the access tokens, signs the
// tokens and publishes the public keys as a JWK Set (FR-121, ADR-0009).
//
// Rotation keeps two keys: the current key signs, and the previous key stays
// in the JWKS until every token it signed has expired (15 minutes plus the
// verifiers' JWKS cache of 10 minutes). The procedure is in the service
// README.
package keys

import (
	"context"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
)

// MinBits is the smallest accepted RSA key size.
const MinBits = 2048

// Set is the current signing key and the public keys that verify tokens.
type Set struct {
	current *rsa.PrivateKey
	kid     string
	public  []*rsa.PublicKey
	kids    []string
}

// Load reads the current private key and, when previousPath is set, the
// previous one (PKCS#8 or PKCS#1 PEM).
func Load(currentPath, previousPath string) (*Set, error) {
	cur, err := readKey(currentPath)
	if err != nil {
		return nil, err
	}
	var prev []*rsa.PublicKey
	if previousPath != "" {
		p, err := readKey(previousPath)
		if err != nil {
			return nil, err
		}
		prev = append(prev, &p.PublicKey)
	}
	return NewSet(cur, prev)
}

// NewSet builds a Set from keys in memory.
func NewSet(current *rsa.PrivateKey, previous []*rsa.PublicKey) (*Set, error) {
	if current == nil || current.N.BitLen() < MinBits {
		return nil, fmt.Errorf("keys: signing key must be RSA with at least %d bits", MinBits)
	}
	s := &Set{current: current, kid: Thumbprint(&current.PublicKey)}
	s.public = append(s.public, &current.PublicKey)
	s.kids = append(s.kids, s.kid)
	for _, p := range previous {
		if p.N.BitLen() < MinBits {
			return nil, fmt.Errorf("keys: previous key must have at least %d bits", MinBits)
		}
		s.public = append(s.public, p)
		s.kids = append(s.kids, Thumbprint(p))
	}
	return s, nil
}

func readKey(path string) (*rsa.PrivateKey, error) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("keys: read %s: %w", path, err)
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("keys: no PEM block in " + path)
	}
	if k, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return k, checkBits(k)
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("keys: parse %s: %w", path, err)
	}
	rk, ok := k.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("keys: " + path + " is not an RSA key")
	}
	return rk, checkBits(rk)
}

func checkBits(k *rsa.PrivateKey) error {
	if k.N.BitLen() < MinBits {
		return fmt.Errorf("keys: RSA key has %d bits, need at least %d", k.N.BitLen(), MinBits)
	}
	return nil
}

// Thumbprint is the RFC 7638 JWK thumbprint of k, base64url: the kid.
func Thumbprint(k *rsa.PublicKey) string {
	// Members in lexicographic order, no whitespace (RFC 7638 §3).
	b, _ := json.Marshal(struct {
		E   string `json:"e"`
		Kty string `json:"kty"`
		N   string `json:"n"`
	}{E: b64(big.NewInt(int64(k.E)).Bytes()), Kty: "RSA", N: b64(k.N.Bytes())})
	sum := sha256.Sum256(b)
	return b64(sum[:])
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// CurrentKID is the kid of the signing key.
func (s *Set) CurrentKID() string { return s.kid }

// JWKS returns the public keys, current first.
func (s *Set) JWKS() []map[string]string {
	out := make([]map[string]string, len(s.public))
	for i, p := range s.public {
		out[i] = authjwt.PublicJWK(s.kids[i], p)
	}
	return out
}

// Key implements authjwt.KeySource, so Auth verifies its own tokens without
// fetching its JWKS.
func (s *Set) Key(_ context.Context, kid string) (any, error) {
	for i, k := range s.kids {
		if k == kid {
			return s.public[i], nil
		}
	}
	return nil, authjwt.ErrUnknownKey
}

// Sign implements auth.Signer: RS256 with the current kid and the claims of
// ADR-0009 (iss, aud, sub, sid, role, jti, iat, nbf, exp).
func (s *Set) Sign(c auth.AccessClaims) (string, error) {
	claims := authjwt.Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    authjwt.Issuer,
			Audience:  jwt.ClaimStrings{authjwt.Audience},
			Subject:   c.UserID.String(),
			ID:        c.ID,
			IssuedAt:  jwt.NewNumericDate(c.IssuedAt),
			NotBefore: jwt.NewNumericDate(c.IssuedAt),
			ExpiresAt: jwt.NewNumericDate(c.ExpiresAt),
		},
		SessionID: c.SessionID.String(),
		Role:      string(c.Role),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	t.Header["kid"] = s.kid
	return t.SignedString(s.current)
}
