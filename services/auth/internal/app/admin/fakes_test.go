package admin_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth/authtest"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// clockNow is the fake clock shared by the Auth and admin services.
var clockNow = time.Date(2026, 11, 13, 8, 0, 0, 0, time.UTC)

// memAdminStore extends authtest.MemStore with the admin port. ListUsers
// and UserCounts record their query and return canned results: the real
// filtering is SQL, covered by the integration tests.
type memAdminStore struct {
	*authtest.MemStore
	lastQuery admin.ListQuery
	listRows  []domain.User
	listTotal int64
	counts    admin.UserCounts
	countsAt  [3]time.Time
	// afterCommit, when set, runs after a transaction committed, for
	// example to cancel the caller's context.
	afterCommit func()
}

func (m *memAdminStore) InAdminTx(ctx context.Context, fn func(ctx context.Context, tx admin.Tx) error) error {
	err := m.InTxState(ctx, func(ctx context.Context, tx auth.Tx, s *authtest.State) error {
		return fn(ctx, &memAdminTx{Tx: tx, s: s, m: m})
	})
	if err == nil && m.afterCommit != nil {
		m.afterCommit()
	}
	return err
}

type memAdminTx struct {
	auth.Tx
	s *authtest.State
	m *memAdminStore
}

func (t *memAdminTx) index(id uuid.UUID) int {
	return slices.IndexFunc(t.s.Users, func(u domain.User) bool { return u.ID == id })
}

func (t *memAdminTx) LockUser(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return t.UserByID(ctx, id)
}

func (t *memAdminTx) SetUserStatus(_ context.Context, c admin.StatusChange) error {
	i := t.index(c.UserID)
	if i < 0 || t.s.Users[i].DeletedAt != nil {
		return domain.ErrNotFound
	}
	u := &t.s.Users[i]
	u.Status, u.SuspendedUntil, u.StatusReason, u.UpdatedAt = c.Status, c.SuspendedUntil, c.Reason, c.At
	return nil
}

func (t *memAdminTx) SoftDeleteUser(_ context.Context, id uuid.UUID, at time.Time) error {
	i := t.index(id)
	if i < 0 || t.s.Users[i].DeletedAt != nil {
		return domain.ErrNotFound
	}
	t.s.Users[i].DeletedAt = &at
	t.s.Users[i].UpdatedAt = at
	return nil
}

func (t *memAdminTx) ListUsers(_ context.Context, q admin.ListQuery) ([]domain.User, int64, error) {
	t.m.lastQuery = q
	return t.m.listRows, t.m.listTotal, nil
}

func (t *memAdminTx) UserCounts(_ context.Context, dayStart, dayEnd, now time.Time) (admin.UserCounts, error) {
	t.m.countsAt = [3]time.Time{dayStart, dayEnd, now}
	return t.m.counts, nil
}

type harness struct {
	store   *memAdminStore
	revoker *authtest.FakeRevoker
	auth    *auth.Service
	svc     *admin.Service
	admin   domain.User
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	t.Cleanup(func() { clockNow = time.Date(2026, 11, 13, 8, 0, 0, 0, time.UTC) })
	h := &harness{store: &memAdminStore{MemStore: authtest.NewMemStore()}, revoker: &authtest.FakeRevoker{}}
	clock := func() time.Time { return clockNow }
	cfg := auth.DefaultConfig("https://findme.test", "2026-11-01")
	cfg.MailRetryDelay = 0
	h.auth = auth.New(cfg, auth.Deps{
		Store: h.store, Hasher: authtest.PlainHasher{}, Signer: authtest.FakeSigner{}, Mailer: &authtest.FakeMailer{},
		Revoker: h.revoker, States: authtest.NewMemStates(clock), Clock: clock, Background: func(f func()) { f() },
	})
	h.svc = admin.New(admin.Deps{Store: h.store, Sessions: h.auth, Clock: clock})
	a, err := h.auth.CreateAdmin(t.Context(), "admin@findme.test", "SecurePass123!")
	if err != nil {
		t.Fatal(err)
	}
	h.admin = a
	return h
}

func (h *harness) advance(d time.Duration) { clockNow = clockNow.Add(d) }

// register creates a self-service account and returns it with its first
// session.
func (h *harness) register(t *testing.T, email string, role domain.Role) (domain.User, auth.Session) {
	t.Helper()
	s, err := h.auth.Register(t.Context(), auth.RegisterInput{
		Email: email, Password: "SecurePass123!", Role: role, FullName: "Budi Santoso",
		AgeConfirmed: true, TermsAccepted: true, IP: "203.0.113.7", UserAgent: "test-agent", Locale: "id",
	})
	if err != nil {
		t.Fatalf("register %s: %v", email, err)
	}
	return s.User, s
}

func (h *harness) login(t *testing.T, email string) (auth.Session, error) {
	t.Helper()
	return h.auth.Login(t.Context(), auth.LoginInput{Email: email, Password: "SecurePass123!", IP: "203.0.113.7", UserAgent: "test-agent"})
}

func (h *harness) user(t *testing.T, id uuid.UUID) domain.User {
	t.Helper()
	for _, u := range h.store.Snapshot().Users {
		if u.ID == id {
			return u
		}
	}
	t.Fatalf("user %s not found", id)
	return domain.User{}
}

func sidOf(t *testing.T, s auth.Session) uuid.UUID {
	t.Helper()
	_, sid, _ := authtest.ParseFakeJWT(t, s.AccessToken)
	return uuid.MustParse(sid)
}

func refreshOf(s auth.Session) auth.RefreshInput {
	return auth.RefreshInput{Token: s.RefreshToken, IP: "203.0.113.7", UserAgent: "test-agent"}
}
