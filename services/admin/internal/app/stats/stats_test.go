package stats_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation/moderationtest"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/stats"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// now is 00:30 WIB on 15 Nov, i.e. 17:30 UTC on 14 Nov: today (UTC) is
// 2026-11-14.
var now = time.Date(2026, 11, 15, 0, 30, 0, 0, time.FixedZone("WIB", 7*3600))

type fixture struct {
	svc     *stats.Service
	store   *moderationtest.Stats
	users   *moderationtest.Users
	jobs    *moderationtest.Jobs
	billing *moderationtest.Billing
	admin   domain.Actor
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{
		store:   moderationtest.NewStats(),
		users:   &moderationtest.Users{Err: map[string]error{}},
		jobs:    &moderationtest.Jobs{Err: map[string]error{}},
		billing: &moderationtest.Billing{},
		admin:   domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleAdmin},
	}
	f.svc = stats.New(stats.Deps{
		Store: f.store, Users: f.users, Jobs: f.jobs, Billing: f.billing,
		Now: func() time.Time { return now }, Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	return f
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func ptr[T any](v T) *T { return &v }

func wantField(t *testing.T, err error, field, code string) {
	t.Helper()
	var fe *domain.FieldError
	if !errors.As(err, &fe) || fe.Field != field || fe.Code != code {
		t.Fatalf("err = %v, want field error %s/%s", err, field, code)
	}
}

// TestTC_ADMIN_716_Defaults: metric users, end today (UTC), start 29 days
// before; one point per date, null where no row exists, total the sum of
// the non-null values (ADR-0030 §5).
func TestTC_ADMIN_716_Defaults(t *testing.T) {
	f := newFixture(t)
	f.store.Put(domain.DailyStats{StatDate: day(2026, 10, 16), Counts: domain.DailyCounts{NewUsers: 18}})
	f.store.Put(domain.DailyStats{StatDate: day(2026, 11, 14), Counts: domain.DailyCounts{NewUsers: 25}})
	f.store.Put(domain.DailyStats{StatDate: day(2026, 11, 1), Counts: domain.DailyCounts{NewUsers: 0}})
	// Outside the range.
	f.store.Put(domain.DailyStats{StatDate: day(2026, 10, 15), Counts: domain.DailyCounts{NewUsers: 99}})
	a, err := f.svc.Analytics(context.Background(), f.admin, "", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if a.Metric != domain.MetricUsers || !a.StartDate.Equal(day(2026, 10, 16)) || !a.EndDate.Equal(day(2026, 11, 14)) {
		t.Fatalf("range = %s %s..%s", a.Metric, a.StartDate, a.EndDate)
	}
	if len(a.Series) != 30 || a.Total != 43 {
		t.Fatalf("series %d points, total %d; want 30 and 43", len(a.Series), a.Total)
	}
	for i, p := range a.Series {
		if want := day(2026, 10, 16).AddDate(0, 0, i); !p.Date.Equal(want) {
			t.Fatalf("point %d date %s, want %s", i, p.Date, want)
		}
	}
	if v := a.Series[0].Value; v == nil || *v != 18 {
		t.Fatalf("first = %v, want 18", v)
	}
	if v := a.Series[16].Value; v == nil || *v != 0 {
		t.Fatalf("2026-11-01 = %v, want 0 (a row with 0 is not null)", v)
	}
	if a.Series[1].Value != nil {
		t.Fatalf("a date without a row must be null, got %d", *a.Series[1].Value)
	}
}

// TestTC_ADMIN_716_Metrics: each metric reads its day's figure.
func TestTC_ADMIN_716_Metrics(t *testing.T) {
	f := newFixture(t)
	f.store.Put(domain.DailyStats{StatDate: day(2026, 11, 10), RevenueIDR: 1_500_000, TotalJobs: 900,
		Counts: domain.DailyCounts{NewUsers: 4, JobsPosted: 7, ApplicationsSubmitted: 12}})
	want := map[domain.Metric]int64{domain.MetricUsers: 4, domain.MetricJobs: 7, domain.MetricApplications: 12, domain.MetricRevenue: 1_500_000}
	for m, v := range want {
		a, err := f.svc.Analytics(context.Background(), f.admin, m, ptr(day(2026, 11, 10)), ptr(day(2026, 11, 10)))
		if err != nil {
			t.Fatal(err)
		}
		if len(a.Series) != 1 || a.Series[0].Value == nil || *a.Series[0].Value != v || a.Total != v {
			t.Fatalf("%s = %+v, want %d", m, a, v)
		}
	}
}

// TestTC_ADMIN_716_RangeValidation: start after end, more than 366 days or
// a date after today is 422; 366 days and today are accepted.
func TestTC_ADMIN_716_RangeValidation(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	today := day(2026, 11, 14)
	_, err := f.svc.Analytics(ctx, f.admin, domain.MetricUsers, ptr(day(2026, 11, 10)), ptr(day(2026, 11, 9)))
	wantField(t, err, "start_date", domain.CodeInvalid)
	_, err = f.svc.Analytics(ctx, f.admin, domain.MetricUsers, ptr(today.AddDate(0, 0, -366)), ptr(today))
	wantField(t, err, "start_date", domain.CodeInvalid)
	_, err = f.svc.Analytics(ctx, f.admin, domain.MetricUsers, nil, ptr(today.AddDate(0, 0, 1)))
	wantField(t, err, "end_date", domain.CodeInvalid)
	_, err = f.svc.Analytics(ctx, f.admin, domain.MetricUsers, ptr(today.AddDate(0, 0, 1)), nil)
	wantField(t, err, "start_date", domain.CodeInvalid)
	_, err = f.svc.Analytics(ctx, f.admin, "visits", nil, nil)
	wantField(t, err, "metric", domain.CodeInvalid)

	a, err := f.svc.Analytics(ctx, f.admin, domain.MetricJobs, ptr(today.AddDate(0, 0, -365)), ptr(today))
	if err != nil || len(a.Series) != 366 {
		t.Fatalf("366 days: %d points, %v", len(a.Series), err)
	}
	// Only end_date given: start is 29 days before it.
	a, err = f.svc.Analytics(ctx, f.admin, domain.MetricJobs, nil, ptr(day(2026, 3, 31)))
	if err != nil || !a.StartDate.Equal(day(2026, 3, 2)) {
		t.Fatalf("start = %s, %v; want 2026-03-02", a.StartDate, err)
	}
	if a.Total != 0 {
		t.Fatalf("total of an empty range = %d, want 0", a.Total)
	}
}

// TestTC_ADMIN_716_RoleNotAllowed: only admins read analytics.
func TestTC_ADMIN_716_RoleNotAllowed(t *testing.T) {
	f := newFixture(t)
	for _, role := range []string{"seeker", "employer", "campus", ""} {
		if _, err := f.svc.Analytics(context.Background(), domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: role}, "", nil, nil); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("%q: err = %v", role, err)
		}
	}
}

func liveStats(f *fixture) {
	f.users.Stat = domain.UserStats{
		TotalUsers: 13, ByRole: map[string]int64{"seeker": 8, "employer": 3, "campus": 1, "admin": 1},
		NewByRole: map[string]int64{"seeker": 2, "employer": 1, "admin": 1},
	}
	f.jobs.Stat = domain.JobStats{TotalJobs: 20, ActiveJobs: 15, TotalApplications: 60, TotalOrganizations: 5,
		JobsPosted: 3, ApplicationsSubmitted: 9, OrganizationsCreated: 1}
	f.billing.Stat = domain.BillingStats{RevenueIDR: 499_000, CompletedPayments: 2, NewSubscriptions: 1,
		ActiveSubscriptions: 4, ActiveSubscriptionsByPlan: map[string]int64{"basic": 3, "pro": 1}, PostCreditsSold: 5}
}

// TestTC_ADMIN_722_AggregateTodayAndYesterday: one run writes the rows of
// today and yesterday (UTC) from the three RPCs (ADR-0030 §4).
func TestTC_ADMIN_722_AggregateTodayAndYesterday(t *testing.T) {
	f := newFixture(t)
	liveStats(f)
	if err := f.svc.Aggregate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(f.store.Rows) != 2 {
		t.Fatalf("rows = %d, want today and yesterday", len(f.store.Rows))
	}
	for _, d := range []time.Time{day(2026, 11, 14), day(2026, 11, 13)} {
		r, ok := f.store.Rows[d]
		if !ok {
			t.Fatalf("no row for %s", d.Format(time.DateOnly))
		}
		want := domain.DailyStats{
			StatDate: d, TotalUsers: 12, TotalSeekers: 8, TotalEmployers: 3, TotalOrganizations: 5,
			TotalJobs: 20, TotalActiveJobs: 15, TotalApplications: 60, RevenueIDR: 499_000,
		}
		c := r.Counts
		r.Counts = domain.DailyCounts{}
		if !reflect.DeepEqual(r, want) {
			t.Fatalf("row = %+v, want %+v", r, want)
		}
		// new_users counts seekers, employers and campus users like total_users.
		if c.NewUsers != 3 || c.NewUsersByRole["seeker"] != 2 || c.JobsPosted != 3 || c.ApplicationsSubmitted != 9 ||
			c.OrganizationsCreated != 1 || c.CompletedPayments != 2 || c.NewSubscriptions != 1 || c.ActiveSubscriptions != 4 ||
			c.ActiveSubscriptionsByPlan["basic"] != 3 || c.PostCreditsSold != 5 {
			t.Fatalf("counts = %+v", c)
		}
	}
	for _, calls := range [][]moderationtest.Call{f.users.Calls(), f.jobs.Calls(), f.billing.Calls()} {
		dates := map[string]bool{}
		for _, c := range calls {
			dates[c.Reason] = true
		}
		if len(calls) != 2 || !dates["2026-11-14"] || !dates["2026-11-13"] {
			t.Fatalf("calls = %+v, want one per date", calls)
		}
	}
}

// TestTC_ADMIN_722_Idempotent: running again for the same dates replaces
// the rows instead of adding new ones.
func TestTC_ADMIN_722_Idempotent(t *testing.T) {
	f := newFixture(t)
	liveStats(f)
	ctx := context.Background()
	if err := f.svc.Aggregate(ctx); err != nil {
		t.Fatal(err)
	}
	f.jobs.Stat.JobsPosted = 6
	if err := f.svc.Aggregate(ctx); err != nil {
		t.Fatal(err)
	}
	if len(f.store.Rows) != 2 || f.store.Rows[day(2026, 11, 14)].Counts.JobsPosted != 6 {
		t.Fatalf("rows = %+v, want 2 rows with the latest figures", f.store.Rows)
	}
}

// TestTC_ADMIN_722_YesterdayKeepsTotals: the RPCs report live totals, so a
// run after midnight keeps the total_* columns and the live active
// subscriptions of yesterday's existing row and only updates its revenue and
// the day's counts; today takes everything (ADR-0030 §4).
func TestTC_ADMIN_722_YesterdayKeepsTotals(t *testing.T) {
	f := newFixture(t)
	liveStats(f)
	yesterday, today := day(2026, 11, 13), day(2026, 11, 14)
	old := domain.DailyStats{
		StatDate: yesterday, TotalUsers: 10, TotalSeekers: 7, TotalEmployers: 2, TotalOrganizations: 4,
		TotalJobs: 18, TotalActiveJobs: 14, TotalApplications: 55, RevenueIDR: 100,
		Counts: domain.DailyCounts{NewUsers: 1, JobsPosted: 1, ActiveSubscriptions: 3, ActiveSubscriptionsByPlan: map[string]int64{"basic": 3}},
	}
	f.store.Put(old)
	f.store.Put(domain.DailyStats{StatDate: today, TotalUsers: 11, RevenueIDR: 1})
	if err := f.svc.Aggregate(context.Background()); err != nil {
		t.Fatal(err)
	}
	y := f.store.Rows[yesterday]
	if y.TotalUsers != 10 || y.TotalSeekers != 7 || y.TotalEmployers != 2 || y.TotalOrganizations != 4 ||
		y.TotalJobs != 18 || y.TotalActiveJobs != 14 || y.TotalApplications != 55 {
		t.Fatalf("yesterday totals = %+v, want the stored ones", y)
	}
	if y.RevenueIDR != 499_000 || y.Counts.NewUsers != 3 || y.Counts.JobsPosted != 3 || y.Counts.ApplicationsSubmitted != 9 ||
		y.Counts.CompletedPayments != 2 || y.Counts.PostCreditsSold != 5 {
		t.Fatalf("yesterday counts = %+v, want the RPC figures", y)
	}
	if y.Counts.ActiveSubscriptions != 3 || !reflect.DeepEqual(y.Counts.ActiveSubscriptionsByPlan, map[string]int64{"basic": 3}) {
		t.Fatalf("yesterday active subscriptions = %d %v, want the stored ones", y.Counts.ActiveSubscriptions, y.Counts.ActiveSubscriptionsByPlan)
	}
	d := f.store.Rows[today]
	if d.TotalUsers != 12 || d.TotalJobs != 20 || d.RevenueIDR != 499_000 || d.Counts.ActiveSubscriptions != 4 {
		t.Fatalf("today = %+v, want the full live row", d)
	}
}

// TestTC_ADMIN_722_SkipOnRPCFailure: when one RPC fails for a date nothing
// is written for that date; the other date is still written.
func TestTC_ADMIN_722_SkipOnRPCFailure(t *testing.T) {
	for _, fail := range []string{"auth", "job", "payment"} {
		f := newFixture(t)
		liveStats(f)
		yesterday := day(2026, 11, 13)
		old := domain.DailyStats{StatDate: yesterday, TotalUsers: 1}
		f.store.Put(old)
		switch fail {
		case "auth":
			f.users.Err["Stats"] = domain.ErrUnavailable
		case "job":
			f.jobs.Err["Stats"] = domain.ErrUnavailable
		case "payment":
			f.billing.Err = domain.ErrUnavailable
		}
		if err := f.svc.Aggregate(context.Background()); err == nil {
			t.Fatalf("%s down: want an error", fail)
		}
		if f.store.Upserts != 0 {
			t.Fatalf("%s down: %d rows written, want none", fail, f.store.Upserts)
		}
		if !reflect.DeepEqual(f.store.Rows[yesterday], old) {
			t.Fatalf("%s down: the earlier row was changed", fail)
		}
	}
	// Payment fails for today only: yesterday is written, today is skipped.
	f := newFixture(t)
	liveStats(f)
	f.billing.ByDate = map[string]domain.BillingStats{"2026-11-13": f.billing.Stat}
	f.billing.Stat = domain.BillingStats{}
	f.billing.Err = nil
	failing := &failOn{Billing: f.billing, date: "2026-11-14"}
	svc := stats.New(stats.Deps{Store: f.store, Users: f.users, Jobs: f.jobs, Billing: failing,
		Now: func() time.Time { return now }, Logger: slog.New(slog.NewJSONHandler(io.Discard, nil))})
	if err := svc.Aggregate(context.Background()); err == nil {
		t.Fatal("want an error for the skipped date")
	}
	if _, ok := f.store.Rows[day(2026, 11, 13)]; !ok || len(f.store.Rows) != 1 {
		t.Fatalf("rows = %+v, want yesterday only", f.store.Rows)
	}
}

type failOn struct {
	*moderationtest.Billing
	date string
}

func (f *failOn) DailyStats(ctx context.Context, adminID uuid.UUID, date string) (domain.BillingStats, error) {
	if date == f.date {
		return domain.BillingStats{}, domain.ErrUnavailable
	}
	return f.Billing.DailyStats(ctx, adminID, date)
}

// TestTC_ADMIN_722_RunStartsAtOnce: Run aggregates at start and stops with
// the context.
func TestTC_ADMIN_722_RunStartsAtOnce(t *testing.T) {
	f := newFixture(t)
	liveStats(f)
	svc := stats.New(stats.Deps{Store: f.store, Users: f.users, Jobs: f.jobs, Billing: f.billing,
		Now: func() time.Time { return now }, Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)), Interval: time.Hour})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- svc.Run(ctx) }()
	deadline := time.After(5 * time.Second)
	for {
		if n := len(f.billing.Calls()); n >= 2 {
			break
		}
		select {
		case <-deadline:
			cancel()
			t.Fatal("no aggregation at start")
		case <-time.After(10 * time.Millisecond):
		}
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run = %v, want nil after cancel", err)
	}
}

// failFirst fails the first Payment call and answers the rest.
type failFirst struct {
	*moderationtest.Billing
	mu    sync.Mutex
	calls int
}

func (f *failFirst) DailyStats(ctx context.Context, adminID uuid.UUID, date string) (domain.BillingStats, error) {
	f.mu.Lock()
	f.calls++
	first := f.calls == 1
	f.mu.Unlock()
	if first {
		return domain.BillingStats{}, domain.ErrUnavailable
	}
	return f.Billing.DailyStats(ctx, adminID, date)
}

// TestTC_ADMIN_722_RunRetriesSoonAfterFailure: a run that skipped a date is
// retried after RetryDelay, not after the full Interval (ADR-0030 §4).
func TestTC_ADMIN_722_RunRetriesSoonAfterFailure(t *testing.T) {
	f := newFixture(t)
	liveStats(f)
	bill := &failFirst{Billing: f.billing}
	svc := stats.New(stats.Deps{Store: f.store, Users: f.users, Jobs: f.jobs, Billing: bill,
		Now: func() time.Time { return now }, Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
		Interval: time.Hour, RetryDelay: 20 * time.Millisecond})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- svc.Run(ctx) }()
	deadline := time.After(5 * time.Second)
	for {
		bill.mu.Lock()
		n := bill.calls
		bill.mu.Unlock()
		if n >= 4 {
			break
		}
		select {
		case <-deadline:
			cancel()
			t.Fatalf("Payment called %d times, want a retry before the interval", n)
		case <-time.After(10 * time.Millisecond):
		}
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run = %v, want nil after cancel", err)
	}
}
