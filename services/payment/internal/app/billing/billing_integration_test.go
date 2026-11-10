//go:build integration

package billing_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing/billingtest"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/config"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/payment/migrations"
	"github.com/Skirja/findme-jobfinding/services/payment/seeds"
)

// clock is a settable time source.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) Add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type env struct {
	svc   *billing.Service
	pool  *pgxpool.Pool
	orgs  *billingtest.Orgs
	clock *clock
	pro   uuid.UUID
	dsn   string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	ctx := context.Background()
	if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e := &env{pool: pool, orgs: billingtest.NewOrgs(), clock: &clock{now: time.Now().UTC()}, dsn: dsn}
	if err := pool.QueryRow(ctx, `INSERT INTO plans (name, slug, price_idr, duration_days, post_limit, is_featured_allowed, is_sponsored_allowed, has_analytics, has_talent_pool)
		VALUES ('Pro', 'pro', 999000, 30, 2, true, true, true, true) RETURNING id`).Scan(&e.pro); err != nil {
		t.Fatal(err)
	}
	e.svc = billing.New(billing.DefaultConfig(), billing.Deps{
		Store: postgres.NewStore(pool), Provider: &billingtest.Provider{}, Organizations: e.orgs,
		Clock: e.clock.Now, Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	return e
}

// paidSubscription gives a new company an active Pro subscription (post
// limit 2) through checkout and a validated capture.
func (e *env) paidSubscription(t *testing.T) (uuid.UUID, billing.Actor) {
	t.Helper()
	owner := uuid.Must(uuid.NewV7())
	org := e.orgs.Org(domain.OrgCompany, owner)
	a := billing.Actor{UserID: owner, Role: domain.RoleEmployer}
	c, err := e.svc.Subscribe(t.Context(), a, e.pro, uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	e.capture(t, c)
	return org, a
}

func (e *env) capture(t *testing.T, c billing.Checkout) {
	t.Helper()
	err := e.svc.HandleWebhook(t.Context(), domain.Webhook{
		ID: uuid.NewString(), Hash: uuid.NewString(), Event: domain.EventCapture, PaymentID: "py-" + uuid.NewString(),
		PaymentRequestID: "pr-" + c.InvoiceNumber, ReferenceID: c.InvoiceNumber, RequestAmount: float64(c.AmountIDR),
		Currency: "IDR", Status: "SUCCEEDED", ChannelCode: "DANA",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func (e *env) credits(t *testing.T, a billing.Actor, n int32) {
	t.Helper()
	c, err := e.svc.PurchaseCredits(t.Context(), a, n, uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	e.capture(t, c)
}

func req(org, job uuid.UUID, gen int32) billing.EntitlementRequest {
	return billing.EntitlementRequest{OrganizationID: org, JobID: job, Generation: gen, Key: uuid.NewString()}
}

func mustErr(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want %v", err, want)
	}
}

func (e *env) subscription(t *testing.T, a billing.Actor) billing.SubscriptionView {
	t.Helper()
	cur, err := e.svc.CurrentSubscription(t.Context(), a)
	if err != nil || cur.Subscription == nil {
		t.Fatalf("subscription = %+v %v", cur, err)
	}
	return *cur.Subscription
}

func (e *env) outbox(t *testing.T, subject string, aggregate uuid.UUID) [][]byte {
	t.Helper()
	rows, err := e.pool.Query(t.Context(), `SELECT payload FROM outbox_events WHERE subject = $1 AND aggregate_id = $2`, subject, aggregate)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out [][]byte
	for rows.Next() {
		var p []byte
		if err := rows.Scan(&p); err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

func TestTC_PAY_Entitlements(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	// TC-PAY-522, TC-PAY-518: subscription quota first, then credits; a
	// retry of the same job holds no second post.
	t.Run("TC-PAY-522 order and idempotency", func(t *testing.T) {
		org, a := e.paidSubscription(t)
		e.credits(t, a, 1)
		jobs := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
		first := req(org, jobs[0], 0)
		r1, err := e.svc.Reserve(ctx, first)
		if err != nil || r1.Source() != domain.SourceSubscription || r1.Generation != 1 || r1.Status != domain.ResReserved {
			t.Fatalf("reserve 1 = %+v %v", r1, err)
		}
		replay, err := e.svc.Reserve(ctx, first)
		if err != nil || replay.ID != r1.ID || replay.Generation != 1 {
			t.Fatalf("replay = %+v %v", replay, err)
		}
		other, err := e.svc.Reserve(ctx, req(org, jobs[0], 0))
		if err != nil || other.ID != r1.ID {
			t.Fatalf("another key for the same job = %+v %v", other, err)
		}
		if v := e.subscription(t, a); v.PostsUsed != 1 || v.PostsRemaining() != 1 {
			t.Fatalf("posts after one hold = %d/%d", v.PostsUsed, v.PostsLimit)
		}
		r2, err := e.svc.Reserve(ctx, req(org, jobs[1], 0))
		if err != nil || r2.Source() != domain.SourceSubscription {
			t.Fatalf("reserve 2 = %+v %v", r2, err)
		}
		r3, err := e.svc.Reserve(ctx, req(org, jobs[2], 0))
		if err != nil || r3.Source() != domain.SourcePostCredit {
			t.Fatalf("quota used up: the credit must be next, got %+v %v", r3, err)
		}
		_, err = e.svc.Reserve(ctx, req(org, uuid.New(), 0))
		mustErr(t, err, domain.ErrNoEntitlement)
		_, err = e.svc.Reserve(ctx, billing.EntitlementRequest{OrganizationID: org, JobID: uuid.New(), Key: first.Key})
		mustErr(t, err, domain.ErrRequestKeyReused)
	})

	// TC-PAY-522: generation-checked commit and release; a stale generation
	// is rejected and a delayed replay never reactivates a reservation.
	t.Run("TC-PAY-522 generations", func(t *testing.T) {
		org, a := e.paidSubscription(t)
		job := uuid.New()
		reserve := req(org, job, 0)
		r, err := e.svc.Reserve(ctx, reserve)
		if err != nil {
			t.Fatal(err)
		}
		release := req(org, job, r.Generation)
		rel, err := e.svc.Release(ctx, release)
		if err != nil || rel.Status != domain.ResReleased {
			t.Fatalf("release = %+v %v", rel, err)
		}
		if v := e.subscription(t, a); v.PostsUsed != 0 {
			t.Fatalf("release must restore quota, used = %d", v.PostsUsed)
		}
		// A delayed replay of the first reserve returns its stored answer and
		// holds nothing.
		old, err := e.svc.Reserve(ctx, reserve)
		if err != nil || old.Generation != 1 || old.Status != domain.ResReserved {
			t.Fatalf("delayed replay = %+v %v", old, err)
		}
		if v := e.subscription(t, a); v.PostsUsed != 0 {
			t.Fatal("a delayed replay must not hold quota again")
		}
		// A new publish attempt starts generation 2.
		r2, err := e.svc.Reserve(ctx, req(org, job, 0))
		if err != nil || r2.Generation != 2 || r2.ID != r.ID {
			t.Fatalf("new generation = %+v %v", r2, err)
		}
		_, err = e.svc.Commit(ctx, req(org, job, 1))
		mustErr(t, err, domain.ErrStaleGeneration)
		commit := req(org, job, 2)
		c, err := e.svc.Commit(ctx, commit)
		if err != nil || c.Status != domain.ResCommitted {
			t.Fatalf("commit = %+v %v", c, err)
		}
		if again, err := e.svc.Commit(ctx, commit); err != nil || again.Status != domain.ResCommitted {
			t.Fatalf("commit replay = %+v %v", again, err)
		}
		if again, err := e.svc.Commit(ctx, req(org, job, 2)); err != nil || again.Status != domain.ResCommitted {
			t.Fatalf("commit with another key = %+v %v", again, err)
		}
		_, err = e.svc.Release(ctx, req(org, job, 2))
		mustErr(t, err, domain.ErrStaleGeneration)
		if v := e.subscription(t, a); v.PostsUsed != 1 {
			t.Fatalf("committed post = %d", v.PostsUsed)
		}
		_, err = e.svc.Commit(ctx, req(org, uuid.New(), 1))
		mustErr(t, err, domain.ErrNotFound)
		_, err = e.svc.Commit(ctx, billing.EntitlementRequest{OrganizationID: org, JobID: job, Key: "k"})
		mustErr(t, err, domain.ErrInvalidArgument)
	})

	// TC-PAY-522: an orphaned reservation expires and gives its post back.
	t.Run("TC-PAY-522 orphan expiry", func(t *testing.T) {
		org, a := e.paidSubscription(t)
		e.credits(t, a, 1)
		job := uuid.New()
		r, err := e.svc.Reserve(ctx, req(org, job, 0))
		if err != nil {
			t.Fatal(err)
		}
		e.clock.Add(domain.ReservationTTL + time.Second)
		defer e.clock.Add(-(domain.ReservationTTL + time.Second))
		if n, err := e.svc.ExpireReservations(ctx); err != nil || n < 1 {
			t.Fatalf("expired = %d %v", n, err)
		}
		if v := e.subscription(t, a); v.PostsUsed != 0 {
			t.Fatalf("expiry must restore quota, used = %d", v.PostsUsed)
		}
		_, err = e.svc.Commit(ctx, req(org, job, r.Generation))
		mustErr(t, err, domain.ErrStaleGeneration)
		if rel, err := e.svc.Release(ctx, req(org, job, r.Generation)); err != nil || rel.Status != domain.ResExpired {
			t.Fatalf("release after expiry = %+v %v", rel, err)
		}
	})

	// TC-PAY-522: concurrent reserves of different jobs never overbook.
	t.Run("TC-PAY-522 concurrent", func(t *testing.T) {
		org, _ := e.paidSubscription(t)
		var wg sync.WaitGroup
		results := make([]error, 6)
		for i := range results {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, results[i] = e.svc.Reserve(ctx, req(org, uuid.New(), 0))
			}()
		}
		wg.Wait()
		ok, none := 0, 0
		for _, err := range results {
			switch {
			case err == nil:
				ok++
			case errors.Is(err, domain.ErrNoEntitlement):
				none++
			default:
				t.Fatal(err)
			}
		}
		if ok != 2 || none != 4 {
			t.Fatalf("held %d, refused %d; the limit is 2", ok, none)
		}
	})

	// TC-PAY-522: concurrent reserves walk through several credit purchases
	// without a spurious "no entitlement".
	t.Run("TC-PAY-522 concurrent credits", func(t *testing.T) {
		owner := uuid.Must(uuid.NewV7())
		org := e.orgs.Org(domain.OrgCompany, owner)
		a := billing.Actor{UserID: owner, Role: domain.RoleEmployer}
		e.credits(t, a, 1)
		e.credits(t, a, 1)
		e.credits(t, a, 2)
		var wg sync.WaitGroup
		results := make([]error, 6)
		for i := range results {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, results[i] = e.svc.Reserve(ctx, req(org, uuid.New(), 0))
			}()
		}
		wg.Wait()
		ok := 0
		for _, err := range results {
			if err == nil {
				ok++
			} else if !errors.Is(err, domain.ErrNoEntitlement) {
				t.Fatal(err)
			}
		}
		if ok != 4 {
			t.Fatalf("held %d of 4 credits", ok)
		}
	})

	// TC-PAY-514: a subscription of an organization deleted in Job still
	// expires, without an event, and never blocks the next passes.
	t.Run("TC-PAY-514 vanished organization expires", func(t *testing.T) {
		org, a := e.paidSubscription(t)
		sub := e.subscription(t, a)
		e.orgs.Remove(org)
		e.clock.Add(31 * 24 * time.Hour)
		defer e.clock.Add(-31 * 24 * time.Hour)
		if err := e.svc.RunDaily(ctx); err != nil {
			t.Fatal(err)
		}
		var st string
		if err := e.pool.QueryRow(ctx, `SELECT status FROM subscriptions WHERE id = $1`, sub.ID).Scan(&st); err != nil || st != "expired" {
			t.Fatalf("status = %q %v", st, err)
		}
		if n := len(e.outbox(t, billing.SubjectSubscriptionExpired, sub.ID)); n != 0 {
			t.Fatalf("expired events = %d", n)
		}
	})

	// TC-PAY-517: a campus organization receives the campus partnership
	// plan on first use; its posts are not limited.
	t.Run("TC-PAY-517 campus plan", func(t *testing.T) {
		org := e.orgs.Org(domain.OrgCampus, uuid.Must(uuid.NewV7()))
		ent, err := e.svc.Entitlements(ctx, org)
		if err != nil || ent.Plan == nil || ent.Plan.Slug != domain.CampusPlanSlug || ent.ValidUntil != nil {
			t.Fatalf("campus entitlements = %+v %v", ent, err)
		}
		for range 5 {
			if r, err := e.svc.Reserve(ctx, req(org, uuid.New(), 0)); err != nil || r.Source() != domain.SourceSubscription {
				t.Fatalf("campus reserve = %+v %v", r, err)
			}
		}
		var n int
		if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM subscriptions WHERE organization_id = $1`, org).Scan(&n); err != nil || n != 1 {
			t.Fatalf("campus subscriptions = %d %v", n, err)
		}
		// A company without a subscription has no plan and no flags.
		company := e.orgs.Org(domain.OrgCompany, uuid.Must(uuid.NewV7()))
		ent, err = e.svc.Entitlements(ctx, company)
		if err != nil || ent.Plan != nil || ent.PostCreditsRemaining != 0 {
			t.Fatalf("company entitlements = %+v %v", ent, err)
		}
		_, err = e.svc.Reserve(ctx, req(company, uuid.New(), 0))
		mustErr(t, err, domain.ErrNoEntitlement)
	})

	// TC-PAY-514, TC-PAY-515: the daily pass reminds 7 days ahead once and
	// expires a subscription past its end date, which disables premium
	// features.
	t.Run("TC-PAY-514 expiry and reminder", func(t *testing.T) {
		org, a := e.paidSubscription(t)
		ent, err := e.svc.Entitlements(ctx, org)
		if err != nil || ent.Plan == nil || !ent.Plan.FeaturedAllowed || ent.ValidUntil == nil {
			t.Fatalf("paid entitlements = %+v %v", ent, err)
		}
		sub := e.subscription(t, a)
		e.clock.Add(23 * 24 * time.Hour)
		if err := e.svc.RunDaily(ctx); err != nil {
			t.Fatal(err)
		}
		if err := e.svc.RunDaily(ctx); err != nil {
			t.Fatal(err)
		}
		reminders := e.outbox(t, billing.SubjectSubscriptionExpiring, sub.ID)
		if len(reminders) != 1 {
			t.Fatalf("reminders = %d, want exactly one", len(reminders))
		}
		eventschema.RequireValidEvent(t, reminders[0])

		e.clock.Add(8 * 24 * time.Hour)
		// Before the scheduler records it, the subscription already reads as
		// expired and grants nothing.
		if v := e.subscription(t, a); v.APIStatus != domain.SubExpired {
			t.Fatalf("status past end = %s", v.APIStatus)
		}
		if ent, err := e.svc.Entitlements(ctx, org); err != nil || ent.Plan != nil {
			t.Fatalf("expired entitlements = %+v %v", ent, err)
		}
		if err := e.svc.RunDaily(ctx); err != nil {
			t.Fatal(err)
		}
		if v := e.subscription(t, a); v.Status != domain.SubExpired {
			t.Fatalf("stored status = %s", v.Status)
		}
		expired := e.outbox(t, billing.SubjectSubscriptionExpired, sub.ID)
		if len(expired) != 1 {
			t.Fatalf("expired events = %d", len(expired))
		}
		eventschema.RequireValidEvent(t, expired[0])
		_, err = e.svc.Reserve(ctx, req(org, uuid.New(), 0))
		mustErr(t, err, domain.ErrNoEntitlement)
		e.clock.Add(-31 * 24 * time.Hour)
	})

	// TC-PAY-512: a paid subscription replaces a running trial.
	t.Run("TC-PAY-512 trial replaced", func(t *testing.T) {
		owner := uuid.Must(uuid.NewV7())
		e.orgs.Org(domain.OrgCompany, owner)
		a := billing.Actor{UserID: owner, Role: domain.RoleEmployer}
		tr, err := e.svc.StartTrial(ctx, a, e.pro)
		if err != nil || tr.Subscription.PostsLimit != domain.TrialPostLimit {
			t.Fatalf("trial = %+v %v", tr, err)
		}
		c, err := e.svc.Subscribe(ctx, a, e.pro, uuid.NewString())
		if err != nil {
			t.Fatal(err)
		}
		e.capture(t, c)
		v := e.subscription(t, a)
		if v.APIStatus != domain.SubActive || v.ID == tr.Subscription.ID || v.PostsLimit != 2 {
			t.Fatalf("after payment = %+v", v)
		}
		var active bool
		if err := e.pool.QueryRow(ctx, `SELECT is_active FROM free_trials WHERE id = $1`, tr.TrialID).Scan(&active); err != nil || active {
			t.Fatalf("trial still active = %v %v", active, err)
		}
	})

	// Housekeeping: an interrupted provider call becomes reconciling.
	t.Run("stale attempt quarantined", func(t *testing.T) {
		if _, err := e.pool.Exec(ctx, `INSERT INTO idempotency_records (organization_id, operation, idempotency_key, request_hash, provider_attempt_status, created_at)
			VALUES ($1, 'subscribe', 'stale', 'h', 'in_flight', now() - interval '1 hour')`, uuid.New()); err != nil {
			t.Fatal(err)
		}
		if err := e.svc.RunDaily(ctx); err != nil {
			t.Fatal(err)
		}
		var st string
		if err := e.pool.QueryRow(ctx, `SELECT provider_attempt_status FROM idempotency_records WHERE idempotency_key = 'stale'`).Scan(&st); err != nil || st != "reconciling" {
			t.Fatalf("stale attempt = %q %v", st, err)
		}
	})

	// The billing migration runs down and up again.
	t.Run("migration down and up", func(t *testing.T) {
		for _, step := range []string{"down", "up"} {
			if err := service.Migrate(ctx, e.dsn, config.Schema, migrations.FS, step, io.Discard); err != nil {
				t.Fatalf("migrate %s: %v", step, err)
			}
		}
		var n int
		if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM plans WHERE slug = 'campus-partnership'`).Scan(&n); err != nil || n != 1 {
			t.Fatalf("campus plan after up = %d %v", n, err)
		}
	})

	// The S5 seed is idempotent.
	t.Run("seed idempotent", func(t *testing.T) {
		for range 2 {
			if err := service.Seed(ctx, e.dsn, seeds.FS, io.Discard); err != nil {
				t.Fatal(err)
			}
		}
		var n int
		if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM plans WHERE slug IN ('starter', 'pro', 'enterprise')`).Scan(&n); err != nil || n != 3 {
			t.Fatalf("seeded plans = %d %v", n, err)
		}
	})
}
