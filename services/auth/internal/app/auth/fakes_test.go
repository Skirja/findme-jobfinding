package auth_test

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth/authtest"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// clockNow is the fake clock shared by the service and authtest.MemStates.
var clockNow = time.Date(2026, 11, 9, 8, 0, 0, 0, time.UTC)

type harness struct {
	svc     *auth.Service
	store   *authtest.MemStore
	mailer  *authtest.FakeMailer
	revoker *authtest.FakeRevoker
	states  *authtest.MemStates
	google  *authtest.FakeProvider
	cfg     auth.Config
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{
		store:   authtest.NewMemStore(),
		mailer:  &authtest.FakeMailer{},
		revoker: &authtest.FakeRevoker{},
		states:  authtest.NewMemStates(func() time.Time { return clockNow }),
		google:  &authtest.FakeProvider{Identities: map[string]auth.Identity{}},
	}
	t.Cleanup(func() { clockNow = time.Date(2026, 11, 9, 8, 0, 0, 0, time.UTC) })
	h.cfg = auth.DefaultConfig("https://findme.test", "2026-11-01")
	h.cfg.MailRetryDelay = 0
	h.svc = auth.New(h.cfg, auth.Deps{
		Store:     h.store,
		Hasher:    authtest.PlainHasher{},
		Signer:    authtest.FakeSigner{},
		Mailer:    h.mailer,
		Revoker:   h.revoker,
		States:    h.states,
		Providers: map[string]auth.OAuthProvider{"google": h.google},
		Clock:     func() time.Time { return clockNow },
		// Run background mail synchronously so tests can read it at once.
		Background: func(f func()) { f() },
	})
	return h
}

func (h *harness) advance(d time.Duration) { clockNow = clockNow.Add(d) }

func (h *harness) register(t *testing.T, email string, role domain.Role) auth.Session {
	t.Helper()
	s, err := h.svc.Register(t.Context(), validRegister(email, role))
	if err != nil {
		t.Fatalf("register %s: %v", email, err)
	}
	return s
}

func validRegister(email string, role domain.Role) auth.RegisterInput {
	return auth.RegisterInput{
		Email: email, Password: "SecurePass123!", Role: role, FullName: "Budi Santoso",
		AgeConfirmed: true, TermsAccepted: true, IP: "203.0.113.7", UserAgent: "test-agent", Locale: "id",
	}
}

func actorOf(t *testing.T, s auth.Session) auth.Actor {
	t.Helper()
	uid, sid, _ := authtest.ParseFakeJWT(t, s.AccessToken)
	return auth.Actor{UserID: uuid.MustParse(uid), SessionID: uuid.MustParse(sid)}
}
