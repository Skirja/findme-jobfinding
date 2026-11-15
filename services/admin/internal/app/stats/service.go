package stats

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// DefaultInterval is the aggregator interval when none is configured
// (FINDME_ADMIN_STATS_INTERVAL, ADR-0030 §4).
const DefaultInterval = time.Hour

// DefaultRetryDelay is the wait after a run that skipped a date, for
// example the first run while the gRPC connections are still warming up.
const DefaultRetryDelay = time.Minute

// systemActor is the admin_user_id of the aggregator's RPCs: the run is
// started by Admin itself, not by an admin account. Auth, Job and Payment
// accept the nil UUID for GetDailyStats as Admin's scheduled run
// (ADR-0030 §4).
var systemActor = uuid.Nil

// Deps wires the Service.
type Deps struct {
	Store   Store
	Users   Users
	Jobs    Jobs
	Billing Billing
	Now     func() time.Time
	Logger  *slog.Logger
	// Interval is the time between two aggregator runs.
	Interval time.Duration
	// RetryDelay is the wait after a run that skipped a date, when shorter
	// than Interval (ADR-0030 §4).
	RetryDelay time.Duration
}

// Service runs the analytics and the aggregator.
type Service struct{ d Deps }

// New builds a Service.
func New(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	if d.Interval <= 0 {
		d.Interval = DefaultInterval
	}
	if d.RetryDelay <= 0 {
		d.RetryDelay = DefaultRetryDelay
	}
	return &Service{d: d}
}

// Analytics implements FR-716 (ADR-0030 §5). An empty metric is users, a
// nil end is today (UTC) and a nil start is 29 days before the end. The
// series has one point per date; a date without a row is nil and the
// total sums the other points.
func (s *Service) Analytics(ctx context.Context, a domain.Actor, metric domain.Metric, start, end *time.Time) (domain.Analytics, error) {
	if a.Role != domain.RoleAdmin {
		return domain.Analytics{}, domain.ErrRoleNotAllowed
	}
	if metric == "" {
		metric = domain.MetricUsers
	}
	if !metric.Valid() {
		return domain.Analytics{}, &domain.FieldError{Field: "metric", Code: domain.CodeInvalid}
	}
	today := domain.UTCDay(s.d.Now())
	to := today
	if end != nil {
		to = domain.UTCDay(*end)
	}
	if to.After(today) {
		return domain.Analytics{}, &domain.FieldError{Field: "end_date", Code: domain.CodeInvalid}
	}
	from := to.AddDate(0, 0, -(domain.DefaultAnalyticsDays - 1))
	if start != nil {
		from = domain.UTCDay(*start)
	}
	if from.After(to) || from.AddDate(0, 0, domain.MaxAnalyticsDays).Before(to.AddDate(0, 0, 1)) {
		return domain.Analytics{}, &domain.FieldError{Field: "start_date", Code: domain.CodeInvalid}
	}
	rows, err := s.d.Store.Range(ctx, from, to)
	if err != nil {
		return domain.Analytics{}, err
	}
	byDate := make(map[time.Time]domain.DailyStats, len(rows))
	for _, r := range rows {
		byDate[domain.UTCDay(r.StatDate)] = r
	}
	out := domain.Analytics{Metric: metric, StartDate: from, EndDate: to}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		p := domain.Point{Date: d}
		if r, ok := byDate[d]; ok {
			v := metric.Value(r)
			p.Value = &v
			out.Total += v
		}
		out.Series = append(out.Series, p)
	}
	return out, nil
}

// Aggregate implements FR-722 for today and yesterday (UTC): each date is
// written from the three GetDailyStats RPCs (see AggregateDate), or skipped
// when one of them fails. The error joins the dates that were skipped.
func (s *Service) Aggregate(ctx context.Context) error {
	today := domain.UTCDay(s.d.Now())
	var errs []error
	for _, d := range []time.Time{today.AddDate(0, 0, -1), today} {
		if err := s.AggregateDate(ctx, d); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", d.Format(time.DateOnly), err))
		}
	}
	return errors.Join(errs...)
}

// AggregateDate upserts the platform_stats row of one UTC day. Nothing is
// written when one of the RPCs fails (ADR-0030 §4). The RPCs report live
// totals, so for a day before today an existing row keeps its totals (and
// live active subscriptions) and takes only the revenue and the day's
// counts, which are exact; today's row takes everything.
func (s *Service) AggregateDate(ctx context.Context, day time.Time) error {
	day = domain.UTCDay(day)
	date := day.Format(time.DateOnly)
	var (
		wg                       sync.WaitGroup
		users                    domain.UserStats
		jobs                     domain.JobStats
		bill                     domain.BillingStats
		usersErr, jobErr, payErr error
	)
	wg.Go(func() { users, usersErr = s.d.Users.Stats(ctx, systemActor, date) })
	wg.Go(func() { jobs, jobErr = s.d.Jobs.Stats(ctx, systemActor, date) })
	wg.Go(func() { bill, payErr = s.d.Billing.DailyStats(ctx, systemActor, date) })
	wg.Wait()
	if err := errors.Join(usersErr, jobErr, payErr); err != nil {
		return err
	}
	row := Row(day, users, jobs, bill)
	if day.Before(domain.UTCDay(s.d.Now())) {
		return s.d.Store.UpsertDayCounts(ctx, row)
	}
	return s.d.Store.Upsert(ctx, row)
}

// platformRoles are the roles total_users and new_users count (S17 rule,
// ADR-0030 §4): admin accounts are not platform users.
var platformRoles = []string{"seeker", "employer", "campus"}

// Row builds the platform_stats row of day from the RPC answers.
func Row(day time.Time, users domain.UserStats, jobs domain.JobStats, bill domain.BillingStats) domain.DailyStats {
	var total, newUsers int64
	for _, r := range platformRoles {
		total += users.ByRole[r]
		newUsers += users.NewByRole[r]
	}
	return domain.DailyStats{
		StatDate:           day,
		TotalUsers:         total,
		TotalSeekers:       users.ByRole["seeker"],
		TotalEmployers:     users.ByRole["employer"],
		TotalOrganizations: jobs.TotalOrganizations,
		TotalJobs:          jobs.TotalJobs,
		TotalActiveJobs:    jobs.ActiveJobs,
		TotalApplications:  jobs.TotalApplications,
		RevenueIDR:         bill.RevenueIDR,
		Counts: domain.DailyCounts{
			NewUsers:                  newUsers,
			NewUsersByRole:            copyCounts(users.NewByRole),
			JobsPosted:                jobs.JobsPosted,
			ApplicationsSubmitted:     jobs.ApplicationsSubmitted,
			OrganizationsCreated:      jobs.OrganizationsCreated,
			CompletedPayments:         bill.CompletedPayments,
			NewSubscriptions:          bill.NewSubscriptions,
			ActiveSubscriptions:       bill.ActiveSubscriptions,
			ActiveSubscriptionsByPlan: copyCounts(bill.ActiveSubscriptionsByPlan),
			PostCreditsSold:           bill.PostCreditsSold,
		},
	}
}

func copyCounts(m map[string]int64) map[string]int64 {
	out := make(map[string]int64, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// Run aggregates at once and then every Interval until ctx ends. A failed
// run is logged and retried after RetryDelay; days the service was down
// are not backfilled.
func (s *Service) Run(ctx context.Context) error {
	t := time.NewTimer(0)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
		next := s.d.Interval
		if err := s.Aggregate(ctx); err != nil && ctx.Err() == nil {
			s.d.Logger.ErrorContext(ctx, "platform stats aggregation skipped a date", "error", err.Error())
			next = min(s.d.Interval, s.d.RetryDelay)
		}
		t.Reset(next)
	}
}
