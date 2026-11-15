package admin_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// fakeTx is an in-memory admin.Tx over plans and subscriptions.
type fakeTx struct {
	plans map[uuid.UUID]domain.Plan
	subs  []domain.Subscription
	txs   []admin.TransactionRow
	stats admin.Stats
	// last* record the arguments of the list calls.
	lastSubFilter admin.SubscriptionFilter
	lastTxFilter  admin.TransactionFilter
	lastPage      admin.Page
	lastFrom      time.Time
	lastTo        time.Time
}

func (f *fakeTx) InTx(ctx context.Context, fn func(ctx context.Context, tx admin.Tx) error) error {
	return fn(ctx, f)
}

func (f *fakeTx) ListSubscriptions(_ context.Context, flt admin.SubscriptionFilter, p admin.Page) ([]domain.Subscription, int64, error) {
	f.lastSubFilter, f.lastPage = flt, p
	end := min(p.Offset+p.Limit, len(f.subs))
	if p.Offset >= len(f.subs) {
		return nil, int64(len(f.subs)), nil
	}
	return f.subs[p.Offset:end], int64(len(f.subs)), nil
}

func (f *fakeTx) ListTransactions(_ context.Context, flt admin.TransactionFilter, p admin.Page) ([]admin.TransactionRow, int64, error) {
	f.lastTxFilter, f.lastPage = flt, p
	return f.txs, int64(len(f.txs)), nil
}

func (f *fakeTx) ListPlans(context.Context) ([]admin.PlanRow, error) {
	out := []admin.PlanRow{}
	for _, p := range f.plans {
		out = append(out, admin.PlanRow{Plan: p, ActiveSubscriptions: f.active(p.ID)})
	}
	return out, nil
}

func (f *fakeTx) active(id uuid.UUID) int64 {
	var n int64
	for _, s := range f.subs {
		if s.Plan.ID == id && s.Status == domain.SubActive {
			n++
		}
	}
	return n
}

func (f *fakeTx) ActiveSubscriptions(_ context.Context, id uuid.UUID) (int64, error) {
	return f.active(id), nil
}

func (f *fakeTx) LockPlan(_ context.Context, id uuid.UUID) (domain.Plan, error) {
	p, ok := f.plans[id]
	if !ok {
		return domain.Plan{}, domain.ErrNotFound
	}
	return p, nil
}

func (f *fakeTx) slugTaken(slug string, except uuid.UUID) bool {
	for id, p := range f.plans {
		if p.Slug == slug && id != except {
			return true
		}
	}
	return false
}

func (f *fakeTx) InsertPlan(_ context.Context, p domain.Plan, at time.Time) (domain.Plan, error) {
	if f.slugTaken(p.Slug, uuid.Nil) {
		return domain.Plan{}, domain.ErrSlugTaken
	}
	p.ID = uuid.Must(uuid.NewV7())
	p.CreatedAt, p.UpdatedAt = at, at
	f.plans[p.ID] = p
	return p, nil
}

func (f *fakeTx) UpdatePlan(_ context.Context, p domain.Plan, at time.Time) (domain.Plan, error) {
	if f.slugTaken(p.Slug, p.ID) {
		return domain.Plan{}, domain.ErrSlugTaken
	}
	p.UpdatedAt = at
	f.plans[p.ID] = p
	return p, nil
}

func (f *fakeTx) PlanUsage(_ context.Context, id uuid.UUID) (admin.Usage, error) {
	var u admin.Usage
	for _, s := range f.subs {
		if s.Plan.ID != id {
			continue
		}
		u.Total++
		switch s.Status {
		case domain.SubPending, domain.SubActive, domain.SubSuspended:
			u.Open++
		}
	}
	return u, nil
}

func (f *fakeTx) DeletePlan(_ context.Context, id uuid.UUID) error {
	delete(f.plans, id)
	return nil
}

func (f *fakeTx) DailyStats(_ context.Context, from, to, _ time.Time) (admin.Stats, error) {
	f.lastFrom, f.lastTo = from, to
	return f.stats, nil
}

// fakeOrgs counts BillingInfo calls per organization; it is safe for
// concurrent calls and records the most calls in flight at once.
type fakeOrgs struct {
	mu    sync.Mutex
	names map[uuid.UUID]string
	fail  error
	// failIDs fail only these organizations.
	failIDs map[uuid.UUID]error
	calls   map[uuid.UUID]int
	// delay holds each call, so concurrent calls overlap.
	delay       time.Duration
	inFlight    int
	maxInFlight int
}

func (o *fakeOrgs) BillingInfo(_ context.Context, id uuid.UUID) (domain.BillingInfo, error) {
	o.mu.Lock()
	o.calls[id]++
	o.inFlight++
	o.maxInFlight = max(o.maxInFlight, o.inFlight)
	fail, failID := o.fail, o.failIDs[id]
	n, ok := o.names[id]
	o.mu.Unlock()
	defer func() {
		o.mu.Lock()
		o.inFlight--
		o.mu.Unlock()
	}()
	time.Sleep(o.delay)
	if fail != nil {
		return domain.BillingInfo{}, fail
	}
	if failID != nil {
		return domain.BillingInfo{}, failID
	}
	if !ok {
		return domain.BillingInfo{}, domain.ErrNotFound
	}
	return domain.BillingInfo{OrganizationID: id, Name: n}, nil
}

var now = time.Date(2026, 11, 15, 10, 30, 0, 0, time.UTC)

func newService(t *testing.T) (*admin.Service, *fakeTx, *fakeOrgs) {
	t.Helper()
	tx := &fakeTx{plans: map[uuid.UUID]domain.Plan{}}
	orgs := &fakeOrgs{names: map[uuid.UUID]string{}, calls: map[uuid.UUID]int{}}
	svc := admin.New(admin.Deps{
		Store: tx, Organizations: orgs, Clock: func() time.Time { return now },
		Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	return svc, tx, orgs
}

func (f *fakeTx) addPlan(slug string) domain.Plan {
	p := domain.Plan{
		ID: uuid.Must(uuid.NewV7()), Name: strings.ToUpper(slug), Slug: slug, PriceIDR: 100000,
		DurationDays: 30, PostLimit: 5, Features: []string{"a"}, Active: true,
	}
	f.plans[p.ID] = p
	return p
}

func (f *fakeTx) addSub(p domain.Plan, org uuid.UUID, st domain.SubscriptionStatus) {
	f.subs = append(f.subs, domain.Subscription{ID: uuid.Must(uuid.NewV7()), OrganizationID: org, Plan: p, Status: st})
}

// fields returns the field names of a validation error, or nil.
func fields(err error) []string {
	var v *domain.ValidationError
	if !errors.As(err, &v) {
		return nil
	}
	out := make([]string, len(v.Fields))
	for i, f := range v.Fields {
		out[i] = f.Field
	}
	return out
}

func validInput() admin.PlanInput {
	return admin.PlanInput{
		Name: "Starter", Slug: "starter", PriceIDR: 49000, DurationDays: 30, PostLimit: 3,
		FeaturedAllowed: true, Features: []string{"3 job posts"}, Active: true,
	}
}

func TestTC_ADMIN_717_ParsePage(t *testing.T) {
	cases := []struct {
		token string
		size  int32
		want  admin.Page
		bad   string
	}{
		{"", 0, admin.Page{Offset: 0, Limit: 20}, ""},
		{"0", 100, admin.Page{Offset: 0, Limit: 100}, ""},
		{"40", 500, admin.Page{Offset: 40, Limit: 100}, ""},
		{"", -1, admin.Page{}, "page_size"},
		{"-5", 10, admin.Page{}, "page_token"},
		{"abc", 10, admin.Page{}, "page_token"},
	}
	for _, c := range cases {
		got, err := admin.ParsePage(c.token, c.size)
		if c.bad != "" {
			if f := fields(err); !slices.Equal(f, []string{c.bad}) {
				t.Errorf("ParsePage(%q, %d) err = %v, want field %s", c.token, c.size, err, c.bad)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("ParsePage(%q, %d) = %v %v, want %v", c.token, c.size, got, err, c.want)
		}
	}
	if next := (admin.Page{Offset: 20, Limit: 20}).Next(20, 41); next != "40" {
		t.Errorf("next = %q", next)
	}
	if next := (admin.Page{Offset: 20, Limit: 20}).Next(20, 40); next != "" {
		t.Errorf("last page next = %q", next)
	}
}

// FR-717: the subscription list filters, pages and names each distinct
// organization once, best effort.
func TestTC_ADMIN_717_ListSubscriptions(t *testing.T) {
	svc, tx, orgs := newService(t)
	pro := tx.addPlan("pro")
	a, b, gone := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	orgs.names[a], orgs.names[b] = "Alpha", "Beta"
	tx.addSub(pro, a, domain.SubActive)
	tx.addSub(pro, a, domain.SubExpired)
	tx.addSub(pro, b, domain.SubActive)
	tx.addSub(pro, gone, domain.SubCancelled)

	res, err := svc.ListSubscriptions(t.Context(), admin.SubscriptionQuery{
		Status: "active", PlanID: pro.ID.String(), OrganizationID: a.String(), PageToken: "0", PageSize: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if f := tx.lastSubFilter; f.Status == nil || *f.Status != domain.SubActive || f.PlanID == nil || *f.PlanID != pro.ID ||
		f.OrganizationID == nil || *f.OrganizationID != a {
		t.Fatalf("filter = %+v", f)
	}
	if res.Total != 4 || len(res.Items) != 3 || res.Next != "3" {
		t.Fatalf("page = total %d len %d next %q", res.Total, len(res.Items), res.Next)
	}
	if res.Items[0].OrganizationName != "Alpha" || res.Items[1].OrganizationName != "Alpha" || res.Items[2].OrganizationName != "Beta" {
		t.Fatalf("names = %+v", res.Items)
	}
	if orgs.calls[a] != 1 || orgs.calls[b] != 1 {
		t.Fatalf("calls = %v, want one per organization", orgs.calls)
	}
	res, err = svc.ListSubscriptions(t.Context(), admin.SubscriptionQuery{PageToken: "3"})
	if err != nil || len(res.Items) != 1 || res.Items[0].OrganizationName != "" || res.Next != "" {
		t.Fatalf("unknown organization = %+v %v", res, err)
	}
	if f := tx.lastSubFilter; f.Status != nil || f.PlanID != nil || f.OrganizationID != nil {
		t.Fatalf("empty filters = %+v", f)
	}

	// Job down: rows still come back, unnamed, and Job is not asked again
	// for every other organization of the page.
	orgs.fail = errors.New("unavailable")
	orgs.calls = map[uuid.UUID]int{}
	res, err = svc.ListSubscriptions(t.Context(), admin.SubscriptionQuery{})
	if err != nil || len(res.Items) != 4 {
		t.Fatalf("job down = %+v %v", res, err)
	}
	total := 0
	for _, it := range res.Items {
		if it.OrganizationName != "" {
			t.Fatalf("name while job is down = %q", it.OrganizationName)
		}
	}
	for _, n := range orgs.calls {
		total += n
	}
	if total != 1 {
		t.Fatalf("calls while job is down = %d, want 1", total)
	}

	for _, q := range []admin.SubscriptionQuery{
		{Status: "trial"}, {Status: "paid"}, {PlanID: "x"}, {OrganizationID: "x"}, {PageSize: -1},
	} {
		if _, err := svc.ListSubscriptions(t.Context(), q); fields(err) == nil {
			t.Errorf("%+v err = %v, want validation error", q, err)
		}
	}
}

// FR-717: a full page resolves its names concurrently, at most eight Job
// calls at a time and each distinct organization once; a lookup that fails
// is logged once and only leaves names empty.
func TestTC_ADMIN_717_NamesConcurrent(t *testing.T) {
	tx := &fakeTx{plans: map[uuid.UUID]domain.Plan{}}
	orgs := &fakeOrgs{names: map[uuid.UUID]string{}, calls: map[uuid.UUID]int{}, failIDs: map[uuid.UUID]error{}, delay: 5 * time.Millisecond}
	// slog handlers serialize their writes.
	var logs strings.Builder
	svc := admin.New(admin.Deps{
		Store: tx, Organizations: orgs, Clock: func() time.Time { return now },
		Logger: slog.New(slog.NewTextHandler(&logs, nil)),
	})
	pro := tx.addPlan("pro")
	ids := make([]uuid.UUID, 50)
	for i := range ids {
		ids[i] = uuid.Must(uuid.NewV7())
		orgs.names[ids[i]] = "Org " + strconv.Itoa(i)
		tx.addSub(pro, ids[i], domain.SubActive)
		tx.addSub(pro, ids[i], domain.SubExpired)
	}
	res, err := svc.ListSubscriptions(t.Context(), admin.SubscriptionQuery{PageSize: 100})
	if err != nil || len(res.Items) != 100 {
		t.Fatalf("page = %d items, %v", len(res.Items), err)
	}
	for _, it := range res.Items {
		if want := orgs.names[it.Subscription.OrganizationID]; it.OrganizationName != want {
			t.Fatalf("name = %q, want %q", it.OrganizationName, want)
		}
	}
	for _, id := range ids {
		if orgs.calls[id] != 1 {
			t.Fatalf("calls of %s = %d, want 1", id, orgs.calls[id])
		}
	}
	if orgs.maxInFlight < 2 || orgs.maxInFlight > 8 {
		t.Fatalf("max calls in flight = %d, want 2..8", orgs.maxInFlight)
	}

	// Job fails for some organizations after the first lookup succeeded:
	// the page still comes back and the failure is logged once.
	for _, id := range ids[10:20] {
		orgs.failIDs[id] = errors.New("unavailable")
	}
	orgs.calls = map[uuid.UUID]int{}
	res, err = svc.ListSubscriptions(t.Context(), admin.SubscriptionQuery{PageSize: 100})
	if err != nil || len(res.Items) != 100 {
		t.Fatalf("partial failure page = %d items, %v", len(res.Items), err)
	}
	if res.Items[0].OrganizationName != orgs.names[ids[0]] {
		t.Fatalf("first name = %q", res.Items[0].OrganizationName)
	}
	for _, it := range res.Items {
		if _, failed := orgs.failIDs[it.Subscription.OrganizationID]; failed && it.OrganizationName != "" {
			t.Fatalf("name of a failed lookup = %q", it.OrganizationName)
		}
	}
	if n := strings.Count(logs.String(), "organization names unavailable"); n != 1 {
		t.Fatalf("failure logged %d times, want 1", n)
	}
}

// FR-718: transaction filters, inclusive UTC days and name enrichment.
func TestTC_ADMIN_718_ListTransactions(t *testing.T) {
	svc, tx, orgs := newService(t)
	org := uuid.Must(uuid.NewV7())
	orgs.names[org] = "Gamma"
	tx.txs = []admin.TransactionRow{{ID: uuid.Must(uuid.NewV7()), OrganizationID: org}, {ID: uuid.Must(uuid.NewV7()), OrganizationID: org}}
	res, err := svc.ListTransactions(t.Context(), admin.TransactionQuery{
		Status: "success", PaymentMethod: "qris", OrganizationID: org.String(), From: "2026-11-01", To: "2026-11-01",
	})
	if err != nil || res.Total != 2 || res.Items[0].OrganizationName != "Gamma" || res.Items[1].OrganizationName != "Gamma" || orgs.calls[org] != 1 {
		t.Fatalf("list = %+v %v calls %v", res, err, orgs.calls)
	}
	f := tx.lastTxFilter
	if f.Status == nil || *f.Status != "success" || f.PaymentMethod == nil || *f.PaymentMethod != "qris" ||
		f.OrganizationID == nil || *f.OrganizationID != org {
		t.Fatalf("filter = %+v", f)
	}
	if f.From == nil || !f.From.Equal(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)) ||
		f.Before == nil || !f.Before.Equal(time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("range = %v %v, want [1 Nov, 2 Nov)", f.From, f.Before)
	}
	if _, err := svc.ListTransactions(t.Context(), admin.TransactionQuery{}); err != nil {
		t.Fatal(err)
	}
	if f := tx.lastTxFilter; f.Status != nil || f.PaymentMethod != nil || f.OrganizationID != nil || f.From != nil || f.Before != nil {
		t.Fatalf("open filter = %+v", f)
	}
	for _, q := range []admin.TransactionQuery{
		{Status: "paid"}, {PaymentMethod: "cash"}, {OrganizationID: "x"}, {From: "2026-13-01"}, {To: "yesterday"},
		{From: "2026-11-02", To: "2026-11-01"},
	} {
		if _, err := svc.ListTransactions(t.Context(), q); fields(err) == nil {
			t.Errorf("%+v err = %v, want validation error", q, err)
		}
	}
}

// FR-719: every plan comes back, active or not.
func TestTC_ADMIN_719_ListPlans(t *testing.T) {
	svc, tx, _ := newService(t)
	pro := tx.addPlan("pro")
	old := tx.addPlan("old")
	old.Active = false
	tx.plans[old.ID] = old
	tx.addSub(pro, uuid.Must(uuid.NewV7()), domain.SubActive)
	plans, err := svc.Plans(t.Context())
	if err != nil || len(plans) != 2 {
		t.Fatalf("plans = %+v %v", plans, err)
	}
	for _, p := range plans {
		if p.Plan.ID == pro.ID && p.ActiveSubscriptions != 1 {
			t.Fatalf("pro active = %d", p.ActiveSubscriptions)
		}
	}
}

func TestTC_ADMIN_719_CreatePlan(t *testing.T) {
	svc, tx, _ := newService(t)
	p, err := svc.CreatePlan(t.Context(), validInput())
	if err != nil || p.Plan.Slug != "starter" || !p.Plan.Active || p.ActiveSubscriptions != 0 || !p.Plan.FeaturedAllowed {
		t.Fatalf("create = %+v %v", p, err)
	}
	if _, ok := tx.plans[p.Plan.ID]; !ok {
		t.Fatal("plan not stored")
	}
	if _, err := svc.CreatePlan(t.Context(), validInput()); !errors.Is(err, domain.ErrSlugTaken) {
		t.Fatalf("slug conflict = %v", err)
	}
	in := validInput()
	in.Slug, in.Features = "empty-features", nil
	if p, err := svc.CreatePlan(t.Context(), in); err != nil || p.Plan.Features == nil || len(p.Plan.Features) != 0 {
		t.Fatalf("no features = %+v %v", p, err)
	}
}

// Validation boundaries of ADR-0030 §7.
func TestTC_ADMIN_719_PlanValidationBoundaries(t *testing.T) {
	svc, _, _ := newService(t)
	features := func(n, size int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = strings.Repeat("f", size)
		}
		return out
	}
	ok := []func(*admin.PlanInput){
		func(p *admin.PlanInput) { p.Name = strings.Repeat("n", 50) },
		func(p *admin.PlanInput) { p.Name = strings.Repeat("é", 50) },
		func(p *admin.PlanInput) { p.Slug = strings.Repeat("a", 50) },
		func(p *admin.PlanInput) { p.Slug = "a-1-b" },
		func(p *admin.PlanInput) { p.PriceIDR = 0 },
		func(p *admin.PlanInput) { p.PriceIDR = 1_000_000_000 },
		func(p *admin.PlanInput) { p.DurationDays = 1 },
		func(p *admin.PlanInput) { p.DurationDays = 3650 },
		func(p *admin.PlanInput) { p.PostLimit = 1 },
		func(p *admin.PlanInput) { p.PostLimit = 100_000 },
		func(p *admin.PlanInput) { p.Features = features(20, 100) },
		func(p *admin.PlanInput) { p.Features = features(1, 1) },
	}
	for i, mut := range ok {
		in := validInput()
		in.Slug = "ok-" + string(rune('a'+i))
		mut(&in)
		if _, err := svc.CreatePlan(t.Context(), in); err != nil {
			t.Errorf("valid case %d: %v", i, err)
		}
	}
	bad := []struct {
		field string
		mut   func(*admin.PlanInput)
	}{
		{"name", func(p *admin.PlanInput) { p.Name = "" }},
		{"name", func(p *admin.PlanInput) { p.Name = "   " }},
		{"name", func(p *admin.PlanInput) { p.Name = strings.Repeat("n", 51) }},
		{"slug", func(p *admin.PlanInput) { p.Slug = "" }},
		{"slug", func(p *admin.PlanInput) { p.Slug = strings.Repeat("a", 51) }},
		{"slug", func(p *admin.PlanInput) { p.Slug = "Pro" }},
		{"slug", func(p *admin.PlanInput) { p.Slug = "-pro" }},
		{"slug", func(p *admin.PlanInput) { p.Slug = "pro-" }},
		{"slug", func(p *admin.PlanInput) { p.Slug = "pro--plus" }},
		{"slug", func(p *admin.PlanInput) { p.Slug = "pro plus" }},
		{"price_idr", func(p *admin.PlanInput) { p.PriceIDR = -1 }},
		{"price_idr", func(p *admin.PlanInput) { p.PriceIDR = 1_000_000_001 }},
		{"duration_days", func(p *admin.PlanInput) { p.DurationDays = 0 }},
		{"duration_days", func(p *admin.PlanInput) { p.DurationDays = 3651 }},
		{"post_limit", func(p *admin.PlanInput) { p.PostLimit = 0 }},
		{"post_limit", func(p *admin.PlanInput) { p.PostLimit = 100_001 }},
		{"features", func(p *admin.PlanInput) { p.Features = features(21, 10) }},
		{"features", func(p *admin.PlanInput) { p.Features = features(2, 101) }},
		{"features", func(p *admin.PlanInput) { p.Features = []string{"ok", ""} }},
		{"features", func(p *admin.PlanInput) { p.Features = []string{"  "} }},
	}
	for _, c := range bad {
		in := validInput()
		c.mut(&in)
		if f := fields(func() error { _, err := svc.CreatePlan(t.Context(), in); return err }()); !slices.Contains(f, c.field) {
			t.Errorf("%s: fields = %v", c.field, f)
		}
	}
	// Every invalid field is reported at once.
	in := admin.PlanInput{}
	_, err := svc.CreatePlan(t.Context(), in)
	if f := fields(err); !slices.Equal(f, []string{"name", "slug", "duration_days", "post_limit"}) {
		t.Fatalf("all fields = %v", f)
	}
}

func ptr[T any](v T) *T { return &v }

func TestTC_ADMIN_719_UpdatePlan(t *testing.T) {
	svc, tx, _ := newService(t)
	pro := tx.addPlan("pro")
	tx.addPlan("basic")
	tx.addSub(pro, uuid.Must(uuid.NewV7()), domain.SubActive)
	p, err := svc.UpdatePlan(t.Context(), pro.ID.String(), admin.PlanPatch{
		PriceIDR: ptr[int64](0), PostLimit: ptr[int32](10), Active: ptr(false), Features: ptr([]string{}),
		HasTalentPool: ptr(true),
	})
	if err != nil {
		t.Fatal(err)
	}
	if p.Plan.PriceIDR != 0 || p.Plan.PostLimit != 10 || p.Plan.Active || len(p.Plan.Features) != 0 || !p.Plan.HasTalentPool ||
		p.Plan.Name != pro.Name || p.Plan.Slug != "pro" || p.Plan.DurationDays != 30 || p.ActiveSubscriptions != 1 {
		t.Fatalf("update = %+v", p)
	}
	if !tx.plans[pro.ID].UpdatedAt.Equal(now) {
		t.Fatalf("updated_at = %v", tx.plans[pro.ID].UpdatedAt)
	}
	// An empty patch changes nothing.
	if q, err := svc.UpdatePlan(t.Context(), pro.ID.String(), admin.PlanPatch{}); err != nil || q.Plan.PostLimit != 10 {
		t.Fatalf("empty patch = %+v %v", q, err)
	}
	if _, err := svc.UpdatePlan(t.Context(), pro.ID.String(), admin.PlanPatch{Slug: ptr("basic")}); !errors.Is(err, domain.ErrSlugTaken) {
		t.Fatalf("slug conflict = %v", err)
	}
	if _, err := svc.UpdatePlan(t.Context(), pro.ID.String(), admin.PlanPatch{Slug: ptr("pro")}); err != nil {
		t.Fatalf("own slug = %v", err)
	}
	if _, err := svc.UpdatePlan(t.Context(), uuid.NewString(), admin.PlanPatch{Name: ptr("x")}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown = %v", err)
	}
	if _, err := svc.UpdatePlan(t.Context(), "nope", admin.PlanPatch{}); !slices.Equal(fields(err), []string{"plan_id"}) {
		t.Fatalf("bad id = %v", err)
	}
	if _, err := svc.UpdatePlan(t.Context(), pro.ID.String(), admin.PlanPatch{
		Name: ptr(""), PostLimit: ptr[int32](0), Features: ptr([]string{strings.Repeat("x", 101)}),
	}); !slices.Equal(fields(err), []string{"name", "post_limit", "features"}) {
		t.Fatalf("invalid patch = %v", err)
	}
}

// The campus partnership plan is fixed (ADR-0030 §7).
func TestTC_ADMIN_719_CampusPlanImmutable(t *testing.T) {
	svc, tx, _ := newService(t)
	campus := tx.addPlan(domain.CampusPlanSlug)
	before := tx.plans[campus.ID]
	if _, err := svc.UpdatePlan(t.Context(), campus.ID.String(), admin.PlanPatch{Name: ptr("Campus")}); !errors.Is(err, domain.ErrPlanProtected) {
		t.Fatalf("update campus = %v", err)
	}
	if _, err := svc.UpdatePlan(t.Context(), campus.ID.String(), admin.PlanPatch{}); !errors.Is(err, domain.ErrPlanProtected) {
		t.Fatalf("empty update campus = %v", err)
	}
	if _, err := svc.DeletePlan(t.Context(), campus.ID.String()); !errors.Is(err, domain.ErrPlanProtected) {
		t.Fatalf("delete campus = %v", err)
	}
	if got := tx.plans[campus.ID]; got.Name != before.Name || !got.Active {
		t.Fatalf("campus changed = %+v", got)
	}
}

// Plan deletion is blocked while active subscriptions use the plan; a plan
// no subscription references is deleted, one with only ended subscriptions
// is deactivated.
func TestTC_ADMIN_719_DeletePlan(t *testing.T) {
	svc, tx, _ := newService(t)
	for _, st := range []domain.SubscriptionStatus{domain.SubPending, domain.SubActive, domain.SubSuspended} {
		p := tx.addPlan("in-use-" + string(st))
		tx.addSub(p, uuid.Must(uuid.NewV7()), domain.SubExpired)
		tx.addSub(p, uuid.Must(uuid.NewV7()), st)
		if _, err := svc.DeletePlan(t.Context(), p.ID.String()); !errors.Is(err, domain.ErrPlanInUse) {
			t.Fatalf("%s: delete = %v", st, err)
		}
		if got, ok := tx.plans[p.ID]; !ok || !got.Active {
			t.Fatalf("%s: plan changed = %+v %v", st, got, ok)
		}
	}

	ended := tx.addPlan("ended")
	tx.addSub(ended, uuid.Must(uuid.NewV7()), domain.SubExpired)
	tx.addSub(ended, uuid.Must(uuid.NewV7()), domain.SubCancelled)
	res, err := svc.DeletePlan(t.Context(), ended.ID.String())
	if err != nil || res.Deleted || res.Active || res.ID != ended.ID {
		t.Fatalf("deactivate = %+v %v", res, err)
	}
	if got, ok := tx.plans[ended.ID]; !ok || got.Active || !got.UpdatedAt.Equal(now) {
		t.Fatalf("deactivated plan = %+v %v", got, ok)
	}

	unused := tx.addPlan("unused")
	res, err = svc.DeletePlan(t.Context(), unused.ID.String())
	if err != nil || !res.Deleted || res.Active || res.ID != unused.ID {
		t.Fatalf("delete = %+v %v", res, err)
	}
	if _, ok := tx.plans[unused.ID]; ok {
		t.Fatal("unused plan still stored")
	}
	if _, err := svc.DeletePlan(t.Context(), unused.ID.String()); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted again = %v", err)
	}
	if _, err := svc.DeletePlan(t.Context(), "x"); !slices.Equal(fields(err), []string{"plan_id"}) {
		t.Fatalf("bad id = %v", err)
	}
}

// FR-722: the counters of one UTC day.
func TestTC_ADMIN_722_DailyStats(t *testing.T) {
	svc, tx, _ := newService(t)
	tx.stats = admin.Stats{RevenueIDR: 1_998_000, CompletedPayments: 2, NewSubscriptions: 1, ActiveSubscriptions: 3,
		ActiveByPlan: []admin.PlanCount{{Slug: "pro", Count: 3}}, PostCreditsSold: 5}
	got, err := svc.DailyStats(t.Context(), "2026-11-14")
	if err != nil || got.RevenueIDR != 1_998_000 || got.PostCreditsSold != 5 || len(got.ActiveByPlan) != 1 {
		t.Fatalf("stats = %+v %v", got, err)
	}
	if !tx.lastFrom.Equal(time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC)) || !tx.lastTo.Equal(time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("window = %v %v", tx.lastFrom, tx.lastTo)
	}
	for _, d := range []string{"", "14-11-2026", "2026-02-30", "2026-11-14T00:00:00Z"} {
		if _, err := svc.DailyStats(t.Context(), d); !slices.Equal(fields(err), []string{"date"}) {
			t.Errorf("%q err = %v", d, err)
		}
	}
}
