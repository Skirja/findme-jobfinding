//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth/authtest"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/config"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/auth/migrations"
)

type pgEnv struct {
	pool   *pgxpool.Pool
	svc    *auth.Service
	mailer *authtest.FakeMailer
}

func newPGEnv(t *testing.T, tweak ...func(*auth.Config)) *pgEnv {
	t.Helper()
	pg := testkit.StartPostgres(t)
	ctx := context.Background()
	dsn := pg.ServiceURL(config.Name)
	if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e := &pgEnv{pool: pool, mailer: &authtest.FakeMailer{}}
	cfg := auth.DefaultConfig("https://findme.test", "2026-11-01")
	cfg.MailRetryDelay = 0
	for _, f := range tweak {
		f(&cfg)
	}
	e.svc = auth.New(cfg, auth.Deps{
		Store: postgres.NewStore(pool), Hasher: authtest.PlainHasher{}, Signer: authtest.FakeSigner{}, Mailer: e.mailer,
		Revoker: &authtest.FakeRevoker{}, States: authtest.NewMemStates(time.Now), Clock: time.Now,
		Background: func(f func()) { f() },
	})
	return e
}

func register(t *testing.T, e *pgEnv, email string) auth.Session {
	t.Helper()
	s, err := e.svc.Register(t.Context(), auth.RegisterInput{
		Email: email, Password: "SecurePass123!", Role: domain.RoleSeeker, FullName: "Budi",
		AgeConfirmed: true, TermsAccepted: true, IP: "203.0.113.7", UserAgent: "ua",
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TC-AUTH-107: concurrent refreshes of the same token: exactly one wins
// (row lock); the losers get ErrRefreshInProgress and the winner's session
// stays valid (no family revocation for a same-browser race).
func TestTC_AUTH_107_ConcurrentRefresh(t *testing.T) {
	e := newPGEnv(t)
	s := register(t, e, "budi@example.com")
	const n = 8
	var wg sync.WaitGroup
	type result struct {
		s   auth.Session
		err error
	}
	results := make(chan result, n)
	for range n {
		wg.Go(func() {
			sess, err := e.svc.Refresh(context.Background(), auth.RefreshInput{Token: s.RefreshToken})
			results <- result{sess, err}
		})
	}
	wg.Wait()
	close(results)
	var winners []auth.Session
	for r := range results {
		switch {
		case r.err == nil:
			winners = append(winners, r.s)
		case !errors.Is(r.err, domain.ErrRefreshInProgress):
			t.Fatalf("unexpected error: %v", r.err)
		}
	}
	if len(winners) != 1 {
		t.Fatalf("%d refreshes succeeded, want exactly 1", len(winners))
	}
	if _, err := e.svc.Refresh(t.Context(), auth.RefreshInput{Token: winners[0].RefreshToken}); err != nil {
		t.Fatalf("the winner's session must survive the race: %v", err)
	}
}

// TC-AUTH-101, TC-AUTH-107: the store enforces unique emails, persists the
// session family and writes schema-valid events to the outbox.
func TestStoreRoundTrip(t *testing.T) {
	// No grace: the immediate replay below is reuse.
	e := newPGEnv(t, func(c *auth.Config) { c.RefreshReuseGrace = 0 })
	s := register(t, e, "Budi@Example.com")
	if _, err := e.svc.Register(t.Context(), auth.RegisterInput{
		Email: "budi@example.com", Password: "SecurePass123!", Role: domain.RoleSeeker, FullName: "x", AgeConfirmed: true, TermsAccepted: true,
	}); !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("duplicate: %v", err)
	}
	s1, err := e.svc.Refresh(t.Context(), auth.RefreshInput{Token: s.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Refresh(t.Context(), auth.RefreshInput{Token: s.RefreshToken}); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Fatalf("reuse: %v", err)
	}
	if _, err := e.svc.Refresh(t.Context(), auth.RefreshInput{Token: s1.RefreshToken}); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Fatalf("family must be revoked: %v", err)
	}

	tok := authtest.TokenFromLink(t, e.mailer.Last(t).Link)
	if err := e.svc.VerifyEmail(t.Context(), tok); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.VerifyEmail(t.Context(), tok); !errors.Is(err, domain.ErrTokenInvalid) {
		t.Fatalf("verify reuse: %v", err)
	}

	l, err := e.svc.Login(t.Context(), auth.LoginInput{Email: "budi@example.com", Password: "SecurePass123!"})
	if err != nil {
		t.Fatal(err)
	}
	actor := auth.Actor{UserID: l.User.ID}
	_, sid, _ := authtest.ParseFakeJWT(t, l.AccessToken)
	if err := actor.SessionID.UnmarshalText([]byte(sid)); err != nil {
		t.Fatal(err)
	}
	list, err := e.svc.ListSessions(t.Context(), actor)
	if err != nil || len(list) != 1 || !list[0].Current {
		t.Fatalf("sessions = %+v, %v", list, err)
	}
	if err := e.svc.Logout(t.Context(), actor); err != nil {
		t.Fatal(err)
	}

	rows, err := e.pool.Query(t.Context(), "SELECT payload FROM auth.outbox_events ORDER BY created_at")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			t.Fatal(err)
		}
		eventschema.RequireValidEvent(t, raw)
		n++
	}
	if n != 3 { // registered, session_revoked (reuse), session_revoked (logout)
		t.Fatalf("outbox has %d events", n)
	}
}
