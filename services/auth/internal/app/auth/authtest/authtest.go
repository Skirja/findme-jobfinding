// Package authtest holds in-memory fakes of the Auth app ports for unit
// and transport tests.
package authtest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// MemStore is an in-memory auth.Store. InTx runs fn under one lock on a copy
// of the state and keeps the copy only when fn succeeds, so a failing use
// case leaves nothing behind (like a rolled-back transaction).
type MemStore struct {
	Mu    sync.Mutex
	State State
}

// State is the content of a MemStore.
type State struct {
	Users    []domain.User
	Sessions []domain.SessionToken
	Tokens   map[auth.TokenKind][]domain.OneTimeToken
	Oauth    []domain.OAuthAccount
	Events   []outbox.Event
}

// NewMemStore creates an empty MemStore.
func NewMemStore() *MemStore {
	return &MemStore{State: State{Tokens: map[auth.TokenKind][]domain.OneTimeToken{}}}
}

func (s State) clone() State {
	c := State{
		Users:    slices.Clone(s.Users),
		Sessions: slices.Clone(s.Sessions),
		Tokens:   map[auth.TokenKind][]domain.OneTimeToken{},
		Oauth:    slices.Clone(s.Oauth),
		Events:   slices.Clone(s.Events),
	}
	for k, v := range s.Tokens {
		c.Tokens[k] = slices.Clone(v)
	}
	return c
}

// InTx implements auth.Store.
func (m *MemStore) InTx(ctx context.Context, fn func(ctx context.Context, tx auth.Tx) error) error {
	m.Mu.Lock()
	defer m.Mu.Unlock()
	tx := &memTx{s: m.State.clone()}
	if err := fn(ctx, tx); err != nil {
		return err
	}
	m.State = tx.s
	return nil
}

// InTxState is InTx that also hands fn the transaction's working state, so
// fakes of wider transaction ports can build on MemStore.
func (m *MemStore) InTxState(ctx context.Context, fn func(ctx context.Context, tx auth.Tx, s *State) error) error {
	m.Mu.Lock()
	defer m.Mu.Unlock()
	tx := &memTx{s: m.State.clone()}
	if err := fn(ctx, tx, &tx.s); err != nil {
		return err
	}
	m.State = tx.s
	return nil
}

// Snapshot copies the current state.
func (m *MemStore) Snapshot() State {
	m.Mu.Lock()
	defer m.Mu.Unlock()
	return m.State.clone()
}

// EventsOf returns the queued events of subject.
func (m *MemStore) EventsOf(subject string) []outbox.Event {
	var out []outbox.Event
	for _, e := range m.Snapshot().Events {
		if e.Subject == subject {
			out = append(out, e)
		}
	}
	return out
}

type memTx struct{ s State }

func (t *memTx) userIndex(id uuid.UUID) int {
	return slices.IndexFunc(t.s.Users, func(u domain.User) bool { return u.ID == id })
}

func (t *memTx) CreateUser(_ context.Context, u domain.User) error {
	if slices.ContainsFunc(t.s.Users, func(x domain.User) bool { return x.Email == u.Email }) {
		return domain.ErrEmailTaken
	}
	t.s.Users = append(t.s.Users, u)
	return nil
}

func (t *memTx) UserByEmail(_ context.Context, email string) (domain.User, error) {
	i := slices.IndexFunc(t.s.Users, func(u domain.User) bool { return u.Email == email })
	if i < 0 {
		return domain.User{}, domain.ErrNotFound
	}
	return t.s.Users[i], nil
}

func (t *memTx) UserByID(_ context.Context, id uuid.UUID) (domain.User, error) {
	i := t.userIndex(id)
	if i < 0 {
		return domain.User{}, domain.ErrNotFound
	}
	return t.s.Users[i], nil
}

func (t *memTx) SetPassword(_ context.Context, id uuid.UUID, hash string, at time.Time) error {
	i := t.userIndex(id)
	if i < 0 {
		return domain.ErrNotFound
	}
	t.s.Users[i].PasswordHash = &hash
	t.s.Users[i].UpdatedAt = at
	return nil
}

func (t *memTx) MarkEmailVerified(_ context.Context, id uuid.UUID, at time.Time) error {
	i := t.userIndex(id)
	if i < 0 {
		return domain.ErrNotFound
	}
	t.s.Users[i].EmailVerified = true
	t.s.Users[i].EmailVerifiedAt = &at
	return nil
}

func (t *memTx) SetLastLogin(_ context.Context, id uuid.UUID, at time.Time) error {
	i := t.userIndex(id)
	if i < 0 {
		return domain.ErrNotFound
	}
	t.s.Users[i].LastLoginAt = &at
	return nil
}

func (t *memTx) ReactivateUser(_ context.Context, id uuid.UUID, now time.Time) error {
	i := t.userIndex(id)
	if i >= 0 && t.s.Users[i].SuspensionLapsed(now) {
		t.s.Users[i] = t.s.Users[i].Reactivated()
		t.s.Users[i].UpdatedAt = now
	}
	return nil
}

func (t *memTx) InsertSessionToken(_ context.Context, st domain.SessionToken) error {
	t.s.Sessions = append(t.s.Sessions, st)
	return nil
}

func (t *memTx) SessionTokenByHash(_ context.Context, hash string) (domain.SessionToken, error) {
	i := slices.IndexFunc(t.s.Sessions, func(s domain.SessionToken) bool { return s.TokenHash == hash })
	if i < 0 {
		return domain.SessionToken{}, domain.ErrNotFound
	}
	return t.s.Sessions[i], nil
}

func (t *memTx) MarkTokenRotated(_ context.Context, id uuid.UUID, at time.Time) error {
	for i := range t.s.Sessions {
		if t.s.Sessions[i].ID == id {
			t.s.Sessions[i].RotatedAt = &at
			return nil
		}
	}
	return domain.ErrNotFound
}

func (t *memTx) RevokeFamily(_ context.Context, family uuid.UUID, at time.Time) error {
	for i := range t.s.Sessions {
		if t.s.Sessions[i].FamilyID == family && t.s.Sessions[i].RevokedAt == nil {
			t.s.Sessions[i].RevokedAt = &at
		}
	}
	return nil
}

// active returns the live token of each family of userID.
func (t *memTx) active(userID uuid.UUID, now time.Time) map[uuid.UUID]domain.SessionToken {
	out := map[uuid.UUID]domain.SessionToken{}
	for _, s := range t.s.Sessions {
		if s.UserID == userID && s.RevokedAt == nil && s.RotatedAt == nil && s.ExpiresAt.After(now) {
			out[s.FamilyID] = s
		}
	}
	return out
}

func (t *memTx) ListSessions(_ context.Context, userID uuid.UUID, now time.Time) ([]domain.SessionView, error) {
	var out []domain.SessionView
	for fam, live := range t.active(userID, now) {
		v := domain.SessionView{ID: fam, IPAddress: live.IPAddress, UserAgent: live.UserAgent, LastUsedAt: live.CreatedAt, ExpiresAt: live.ExpiresAt, CreatedAt: live.CreatedAt}
		for _, s := range t.s.Sessions {
			if s.FamilyID == fam && s.CreatedAt.Before(v.CreatedAt) {
				v.CreatedAt = s.CreatedAt
			}
		}
		out = append(out, v)
	}
	slices.SortFunc(out, func(a, b domain.SessionView) int { return b.CreatedAt.Compare(a.CreatedAt) })
	return out, nil
}

func (t *memTx) RevokeUserSessions(ctx context.Context, userID, except uuid.UUID, now time.Time) ([]uuid.UUID, error) {
	var out []uuid.UUID
	for fam := range t.active(userID, now) {
		if fam == except {
			continue
		}
		_ = t.RevokeFamily(ctx, fam, now)
		out = append(out, fam)
	}
	return out, nil
}

func (t *memTx) RevokeSession(ctx context.Context, userID, family uuid.UUID, now time.Time) (bool, error) {
	if _, ok := t.active(userID, now)[family]; !ok {
		return false, nil
	}
	return true, t.RevokeFamily(ctx, family, now)
}

func (t *memTx) InsertOneTimeToken(_ context.Context, kind auth.TokenKind, tok domain.OneTimeToken) error {
	t.s.Tokens[kind] = append(t.s.Tokens[kind], tok)
	return nil
}

func (t *memTx) ConsumeOneTimeToken(_ context.Context, kind auth.TokenKind, hash string, now time.Time) (uuid.UUID, error) {
	for i, tok := range t.s.Tokens[kind] {
		if tok.TokenHash == hash {
			if tok.ConsumedAt != nil || !tok.ExpiresAt.After(now) {
				return uuid.Nil, domain.ErrTokenInvalid
			}
			t.s.Tokens[kind][i].ConsumedAt = &now
			return tok.UserID, nil
		}
	}
	return uuid.Nil, domain.ErrTokenInvalid
}

func (t *memTx) InvalidateOneTimeTokens(_ context.Context, kind auth.TokenKind, userID uuid.UUID, at time.Time) error {
	for i, tok := range t.s.Tokens[kind] {
		if tok.UserID == userID && tok.ConsumedAt == nil {
			t.s.Tokens[kind][i].ConsumedAt = &at
		}
	}
	return nil
}

func (t *memTx) OAuthUser(_ context.Context, provider, subject string) (uuid.UUID, error) {
	i := slices.IndexFunc(t.s.Oauth, func(a domain.OAuthAccount) bool { return a.Provider == provider && a.ProviderUserID == subject })
	if i < 0 {
		return uuid.Nil, domain.ErrNotFound
	}
	return t.s.Oauth[i].UserID, nil
}

func (t *memTx) LinkOAuth(_ context.Context, a domain.OAuthAccount) error {
	t.s.Oauth = append(t.s.Oauth, a)
	return nil
}

func (t *memTx) AddEvent(_ context.Context, e outbox.Event) error {
	t.s.Events = append(t.s.Events, e)
	return nil
}

// PlainHasher stands in for bcrypt so the unit tests stay fast; bcrypt
// itself is covered by the adapter tests (TC-AUTH-118).
type PlainHasher struct{}

// Hash implements auth.Hasher.
func (PlainHasher) Hash(pw string) (string, error) { return "h:" + pw, nil }

// Verify implements auth.Hasher.
func (PlainHasher) Verify(hash, pw string) bool { return hash == "h:"+pw }

// FakeSigner encodes the claims readably instead of signing.
type FakeSigner struct{}

// Sign implements auth.Signer.
func (FakeSigner) Sign(c auth.AccessClaims) (string, error) {
	return fmt.Sprintf("jwt|%s|%s|%s|%s", c.UserID, c.SessionID, c.Role, c.ID), nil
}

// ParseFakeJWT splits a FakeSigner token into user ID, sid and role.
func ParseFakeJWT(t *testing.T, tok string) (userID, sid, role string) {
	t.Helper()
	p := strings.Split(tok, "|")
	if len(p) != 5 || p[0] != "jwt" || p[4] == "" {
		t.Fatalf("bad access token %q", tok)
	}
	return p[1], p[2], p[3]
}

// FakeMailer records the emails sent.
type FakeMailer struct {
	mu   sync.Mutex
	sent []auth.Email
	Err  error
	// FailTimes makes the next n sends fail.
	FailTimes int
	attempts  int
}

// Send implements auth.Mailer.
func (m *FakeMailer) Send(_ context.Context, e auth.Email) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.attempts++
	if m.Err != nil {
		return m.Err
	}
	if m.FailTimes > 0 {
		m.FailTimes--
		return errors.New("transient mail failure")
	}
	m.sent = append(m.sent, e)
	return nil
}

// Attempts is the number of Send calls, failed or not.
func (m *FakeMailer) Attempts() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.attempts
}

// Last returns the latest email.
func (m *FakeMailer) Last(t *testing.T) auth.Email {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.sent) == 0 {
		t.Fatal("no email sent")
	}
	return m.sent[len(m.sent)-1]
}

// Count is the number of emails sent.
func (m *FakeMailer) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.sent)
}

// TokenFromLink extracts the token query value of an emailed link.
func TokenFromLink(t *testing.T, link string) string {
	t.Helper()
	_, tok, ok := strings.Cut(link, "token=")
	if !ok || tok == "" {
		t.Fatalf("link without token: %q", link)
	}
	return tok
}

// FakeRevoker records the revoked sids. Like the Valkey adapter, it sets
// nothing for a cancelled context.
type FakeRevoker struct {
	mu   sync.Mutex
	sids []string
}

// Revoke implements auth.Revoker.
func (r *FakeRevoker) Revoke(ctx context.Context, sids ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sids = append(r.sids, sids...)
	return nil
}

// IsRevoked implements authjwt.RevocationChecker over the recorded sids.
func (r *FakeRevoker) IsRevoked(_ context.Context, sid string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Contains(r.sids, sid), nil
}

// Has reports whether sid was revoked.
func (r *FakeRevoker) Has(sid uuid.UUID) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Contains(r.sids, sid.String())
}

// MemStates is an in-memory auth.StateStore on the Now clock.
type MemStates struct {
	Now func() time.Time
	mu  sync.Mutex
	m   map[string]stateEntry
}

type stateEntry struct {
	s   auth.OAuthState
	exp time.Time
}

// NewMemStates creates a MemStates.
func NewMemStates(now func() time.Time) *MemStates {
	return &MemStates{Now: now, m: map[string]stateEntry{}}
}

// Put implements auth.StateStore.
func (s *MemStates) Put(_ context.Context, state string, v auth.OAuthState, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[state] = stateEntry{s: v, exp: s.Now().Add(ttl)}
	return nil
}

// Take implements auth.StateStore.
func (s *MemStates) Take(_ context.Context, state string) (auth.OAuthState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[state]
	delete(s.m, state)
	if !ok || !v.exp.After(s.Now()) {
		return auth.OAuthState{}, domain.ErrNotFound
	}
	return v.s, nil
}

// FakeProvider is an OAuth provider whose codes map to identities.
type FakeProvider struct {
	Identities map[string]auth.Identity
	Err        error
	lastVerif  string
}

// AuthCodeURL implements auth.OAuthProvider.
func (p *FakeProvider) AuthCodeURL(state, verifier string) string {
	p.lastVerif = verifier
	return "https://provider.test/authorize?state=" + state
}

// Exchange implements auth.OAuthProvider; the verifier must be the one of
// the last AuthCodeURL.
func (p *FakeProvider) Exchange(_ context.Context, code, verifier string) (auth.Identity, error) {
	if p.Err != nil {
		return auth.Identity{}, p.Err
	}
	if verifier != p.lastVerif {
		return auth.Identity{}, errors.New("pkce verifier mismatch")
	}
	id, ok := p.Identities[code]
	if !ok {
		return auth.Identity{}, errors.New("bad code")
	}
	return id, nil
}
