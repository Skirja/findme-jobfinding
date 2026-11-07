package authjwt

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// JWKS fetches and caches the Auth public keys. An unknown kid triggers a
// refetch, rate limited by MinRefresh, so a rotated key is picked up
// without a restart (ADR-0009).
type JWKS struct {
	endpoint   *url.URL
	urlErr     error
	client     *http.Client
	ttl        time.Duration
	minRefresh time.Duration
	now        func() time.Time

	mu        sync.Mutex
	keys      map[string]*rsa.PublicKey
	fetchedAt time.Time
	// inflight is closed when the running fetch finishes; nil when idle.
	inflight chan struct{}
}

// JWKSOption configures a JWKS.
type JWKSOption func(*JWKS)

// WithHTTPClient sets the HTTP client.
func WithHTTPClient(c *http.Client) JWKSOption { return func(j *JWKS) { j.client = c } }

// WithTTL sets how long a fetched key set is trusted (default 10 min).
func WithTTL(d time.Duration) JWKSOption { return func(j *JWKS) { j.ttl = d } }

// WithMinRefresh sets the minimum gap between fetches on an unknown kid
// (default 30 s).
func WithMinRefresh(d time.Duration) JWKSOption { return func(j *JWKS) { j.minRefresh = d } }

// NewJWKS creates a key source for url (FINDME_JWKS_URL).
func NewJWKS(rawURL string, opts ...JWKSOption) *JWKS {
	u, err := url.Parse(rawURL)
	if err == nil && (u.Scheme != "http" && u.Scheme != "https" || u.Host == "") {
		err = errors.New("jwks url must be an absolute http(s) URL")
	}
	j := &JWKS{
		endpoint:   u,
		urlErr:     err,
		client:     &http.Client{Timeout: 5 * time.Second},
		ttl:        10 * time.Minute,
		minRefresh: 30 * time.Second,
		now:        time.Now,
		keys:       map[string]*rsa.PublicKey{},
	}
	for _, o := range opts {
		o(j)
	}
	return j
}

// ErrUnknownKey is returned when kid is not in the key set.
var ErrUnknownKey = errors.New("authjwt: unknown signing key")

// Key implements KeySource. The lock is never held during the network
// fetch: callers with a cached (even stale) key are answered immediately,
// and only callers that need an unknown kid wait for the running fetch.
func (j *JWKS) Key(ctx context.Context, kid string) (any, error) {
	j.mu.Lock()
	k, ok := j.keys[kid]
	now := j.now()
	stale := now.Sub(j.fetchedAt) > j.ttl
	switch {
	case ok && !stale:
		j.mu.Unlock()
		return k, nil
	case j.inflight != nil:
		ch := j.inflight
		j.mu.Unlock()
		if ok {
			return k, nil // refresh already running; keep serving the cached key
		}
		select {
		case <-ch:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		j.mu.Lock()
		k, ok = j.keys[kid]
		j.mu.Unlock()
		if ok {
			return k, nil
		}
		return nil, ErrUnknownKey
	case !stale && now.Sub(j.fetchedAt) < j.minRefresh:
		j.mu.Unlock()
		return nil, ErrUnknownKey
	}
	ch := make(chan struct{})
	j.inflight = ch
	j.fetchedAt = now
	j.mu.Unlock()

	// The fetch must not die with the triggering request; the HTTP client
	// timeout bounds it.
	keys, err := j.fetch(context.WithoutCancel(ctx))

	j.mu.Lock()
	if err == nil {
		j.keys = keys
	}
	j.inflight = nil
	close(ch)
	k, found := j.keys[kid]
	j.mu.Unlock()
	switch {
	case found:
		return k, nil // includes a known key kept while Auth is unreachable
	case err != nil:
		return nil, err
	default:
		return nil, ErrUnknownKey
	}
}

type jwkSet struct {
	Keys []struct {
		Kty string `json:"kty"`
		Kid string `json:"kid"`
		Use string `json:"use"`
		Alg string `json:"alg"`
		N   string `json:"n"`
		E   string `json:"e"`
	} `json:"keys"`
}

func (j *JWKS) fetch(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	if j.urlErr != nil {
		return nil, fmt.Errorf("authjwt: %w", j.urlErr)
	}
	// The endpoint is fixed configuration (FINDME_JWKS_URL), validated once
	// in NewJWKS; no request data reaches it.
	req := (&http.Request{Method: http.MethodGet, URL: j.endpoint, Header: http.Header{}}).WithContext(ctx)
	resp, err := j.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("authjwt: jwks fetch: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("authjwt: jwks fetch: status %d", resp.StatusCode)
	}
	var set jwkSet
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&set); err != nil {
		return nil, fmt.Errorf("authjwt: jwks decode: %w", err)
	}
	keys := make(map[string]*rsa.PublicKey, len(set.Keys))
	for _, k := range set.Keys {
		if k.Kty != "RSA" || k.Kid == "" || (k.Use != "" && k.Use != "sig") || (k.Alg != "" && k.Alg != "RS256") {
			continue
		}
		pub, err := rsaKey(k.N, k.E)
		if err != nil {
			continue
		}
		keys[k.Kid] = pub
	}
	return keys, nil
}

func rsaKey(n, e string) (*rsa.PublicKey, error) {
	nb, err := base64.RawURLEncoding.DecodeString(n)
	if err != nil {
		return nil, err
	}
	eb, err := base64.RawURLEncoding.DecodeString(e)
	if err != nil {
		return nil, err
	}
	exp := new(big.Int).SetBytes(eb)
	if !exp.IsInt64() || exp.Int64() < 3 || exp.Int64() > 1<<31 {
		return nil, errors.New("bad exponent")
	}
	mod := new(big.Int).SetBytes(nb)
	if mod.BitLen() < 2048 {
		return nil, errors.New("key too small")
	}
	return &rsa.PublicKey{N: mod, E: int(exp.Int64())}, nil
}

// PublicJWK renders an RSA public key as one JWK entry (used by Auth to
// serve /.well-known/jwks.json and by tests).
func PublicJWK(kid string, pub *rsa.PublicKey) map[string]string {
	return map[string]string{
		"kty": "RSA",
		"kid": kid,
		"use": "sig",
		"alg": "RS256",
		"n":   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
		"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
	}
}
