package admin

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// Page sizes of the admin lists (API.md §13, ADR-0030 §7).
const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// Deps are the adapters of the service.
type Deps struct {
	Store         Store
	Organizations Organizations
	Clock         func() time.Time
	Logger        *slog.Logger
}

// Service implements the billing administration use cases.
type Service struct {
	d Deps
}

// New builds a Service.
func New(d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	return &Service{d: d}
}

func (s *Service) now() time.Time { return s.d.Clock().UTC() }

// Page is an offset window of a list.
type Page struct {
	Offset int
	Limit  int
}

// ParsePage reads a decimal-offset page token and a page size; the size is
// capped at MaxPageSize and 0 means DefaultPageSize.
func ParsePage(token string, size int32) (Page, error) {
	p := Page{Limit: DefaultPageSize}
	switch {
	case size < 0:
		return Page{}, domain.Invalid("page_size", domain.CodeOutOfRange)
	case size > 0:
		p.Limit = min(int(size), MaxPageSize)
	}
	if token == "" {
		return p, nil
	}
	if strings.TrimLeft(token, "0123456789") != "" {
		return Page{}, domain.Invalid("page_token", domain.CodeInvalidValue)
	}
	n, err := strconv.Atoi(token)
	if err != nil {
		return Page{}, domain.Invalid("page_token", domain.CodeInvalidValue)
	}
	p.Offset = n
	return p, nil
}

// Next is the token of the page after one that returned n of total rows;
// empty on the last page.
func (p Page) Next(n int, total int64) string {
	end := p.Offset + n
	if n == 0 || int64(end) >= total {
		return ""
	}
	return strconv.Itoa(end)
}

// optionalID parses an optional UUID filter.
func optionalID(c *domain.Checker, field, s string) *uuid.UUID {
	if s == "" {
		return nil
	}
	id, err := uuid.Parse(s)
	if err != nil {
		c.Add(field, domain.CodeInvalidValue)
		return nil
	}
	return &id
}

// optionalOneOf returns s when it is one of allowed, nil when empty.
func optionalOneOf(c *domain.Checker, field, s string, allowed ...string) *string {
	if s == "" {
		return nil
	}
	for _, a := range allowed {
		if s == a {
			return &s
		}
	}
	c.Add(field, domain.CodeInvalidValue)
	return nil
}

// optionalDay parses an optional YYYY-MM-DD UTC day.
func optionalDay(c *domain.Checker, field, s string) *time.Time {
	if s == "" {
		return nil
	}
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		c.Add(field, domain.CodeInvalidValue)
		return nil
	}
	return &d
}

// maxNameLookups bounds the Job calls of one page that run at the same
// time, so a page of 100 organizations stays inside Admin's deadline.
const maxNameLookups = 8

// names resolves the organization names of a page through Job, once per
// distinct organization and best effort: an unknown organization has no
// name, and after a failure of Job (logged once) the remaining ones are not
// asked for and stay unnamed. The first lookup runs alone, so a Job that is
// down is asked once; the others run concurrently, at most maxNameLookups
// at a time.
func (s *Service) names(ctx context.Context, ids []uuid.UUID) map[uuid.UUID]string {
	distinct := make([]uuid.UUID, 0, len(ids))
	seen := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			distinct = append(distinct, id)
		}
	}
	out := make(map[uuid.UUID]string, len(distinct))
	if len(distinct) == 0 {
		return out
	}
	var (
		mu     sync.Mutex
		failed atomic.Bool
		once   sync.Once
	)
	lookup := func(id uuid.UUID) {
		if failed.Load() {
			return
		}
		bi, err := s.d.Organizations.BillingInfo(ctx, id)
		switch {
		case err == nil:
			mu.Lock()
			out[id] = bi.Name
			mu.Unlock()
		case errors.Is(err, domain.ErrNotFound):
		default:
			failed.Store(true)
			once.Do(func() { s.d.Logger.WarnContext(ctx, "organization names unavailable", "error", err.Error()) })
		}
	}
	lookup(distinct[0])
	var wg sync.WaitGroup
	slots := make(chan struct{}, maxNameLookups)
	for _, id := range distinct[1:] {
		if failed.Load() {
			break
		}
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			lookup(id)
		})
	}
	wg.Wait()
	return out
}

// SubscriptionQuery is the raw request of the subscription table.
type SubscriptionQuery struct {
	Status         string
	PlanID         string
	OrganizationID string
	PageToken      string
	PageSize       int32
}

// SubscriptionRow is one subscription with its organization name.
type SubscriptionRow struct {
	Subscription domain.Subscription
	// OrganizationName is empty when Job cannot answer.
	OrganizationName string
}

// SubscriptionPage is a page of the subscription table.
type SubscriptionPage struct {
	Items []SubscriptionRow
	Total int64
	Next  string
}

var subscriptionStatuses = []string{
	string(domain.SubPending), string(domain.SubActive), string(domain.SubSuspended),
	string(domain.SubExpired), string(domain.SubCancelled),
}

// ListSubscriptions lists every organization's subscriptions (FR-717).
func (s *Service) ListSubscriptions(ctx context.Context, q SubscriptionQuery) (SubscriptionPage, error) {
	var c domain.Checker
	var f SubscriptionFilter
	if st := optionalOneOf(&c, "status", q.Status, subscriptionStatuses...); st != nil {
		v := domain.SubscriptionStatus(*st)
		f.Status = &v
	}
	f.PlanID = optionalID(&c, "plan_id", q.PlanID)
	f.OrganizationID = optionalID(&c, "organization_id", q.OrganizationID)
	if err := c.Err(); err != nil {
		return SubscriptionPage{}, err
	}
	p, err := ParsePage(q.PageToken, q.PageSize)
	if err != nil {
		return SubscriptionPage{}, err
	}
	var (
		subs  []domain.Subscription
		total int64
	)
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		subs, total, err = tx.ListSubscriptions(ctx, f, p)
		return err
	})
	if err != nil {
		return SubscriptionPage{}, err
	}
	ids := make([]uuid.UUID, len(subs))
	for i, sub := range subs {
		ids[i] = sub.OrganizationID
	}
	names := s.names(ctx, ids)
	out := SubscriptionPage{Items: make([]SubscriptionRow, len(subs)), Total: total, Next: p.Next(len(subs), total)}
	for i, sub := range subs {
		out.Items[i] = SubscriptionRow{Subscription: sub, OrganizationName: names[sub.OrganizationID]}
	}
	return out, nil
}

// TransactionQuery is the raw request of the transaction table. From and To
// are inclusive UTC days.
type TransactionQuery struct {
	Status         string
	PaymentMethod  string
	OrganizationID string
	From           string
	To             string
	PageToken      string
	PageSize       int32
}

// TransactionPage is a page of the transaction table.
type TransactionPage struct {
	Items []TransactionRow
	Total int64
	Next  string
}

// ListTransactions lists every payment transaction (FR-718).
func (s *Service) ListTransactions(ctx context.Context, q TransactionQuery) (TransactionPage, error) {
	var c domain.Checker
	f := TransactionFilter{
		Status:         optionalOneOf(&c, "status", q.Status, "pending", domain.TxSuccess, domain.TxFailed),
		PaymentMethod:  optionalOneOf(&c, "payment_method", q.PaymentMethod, "qris", "va", "card", "ewallet"),
		OrganizationID: optionalID(&c, "organization_id", q.OrganizationID),
		From:           optionalDay(&c, "from", q.From),
	}
	if to := optionalDay(&c, "to", q.To); to != nil {
		before := to.AddDate(0, 0, 1)
		f.Before = &before
		if f.From != nil && f.From.After(*to) {
			c.Add("from", domain.CodeOutOfRange)
		}
	}
	if err := c.Err(); err != nil {
		return TransactionPage{}, err
	}
	p, err := ParsePage(q.PageToken, q.PageSize)
	if err != nil {
		return TransactionPage{}, err
	}
	var (
		rows  []TransactionRow
		total int64
	)
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		rows, total, err = tx.ListTransactions(ctx, f, p)
		return err
	})
	if err != nil {
		return TransactionPage{}, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.OrganizationID
	}
	names := s.names(ctx, ids)
	for i := range rows {
		rows[i].OrganizationName = names[rows[i].OrganizationID]
	}
	return TransactionPage{Items: rows, Total: total, Next: p.Next(len(rows), total)}, nil
}

// Plans lists every plan, offered or not, with its active subscriptions
// (FR-719).
func (s *Service) Plans(ctx context.Context) ([]PlanRow, error) {
	var out []PlanRow
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out, err = tx.ListPlans(ctx)
		return err
	})
	return out, err
}

// PlanInput is a new plan.
type PlanInput struct {
	Name             string
	Slug             string
	PriceIDR         int64
	DurationDays     int32
	PostLimit        int32
	FeaturedAllowed  bool
	SponsoredAllowed bool
	HasAnalytics     bool
	HasTalentPool    bool
	Features         []string
	Active           bool
}

// CreatePlan adds a plan (FR-719).
func (s *Service) CreatePlan(ctx context.Context, in PlanInput) (PlanRow, error) {
	var c domain.Checker
	domain.CheckPlanName(&c, in.Name)
	domain.CheckPlanSlug(&c, in.Slug)
	domain.CheckPlanPrice(&c, in.PriceIDR)
	domain.CheckPlanDuration(&c, in.DurationDays)
	domain.CheckPlanPostLimit(&c, in.PostLimit)
	domain.CheckPlanFeatures(&c, in.Features)
	if err := c.Err(); err != nil {
		return PlanRow{}, err
	}
	features := in.Features
	if features == nil {
		features = []string{}
	}
	p := domain.Plan{
		Name: in.Name, Slug: in.Slug, PriceIDR: in.PriceIDR, DurationDays: in.DurationDays, PostLimit: in.PostLimit,
		FeaturedAllowed: in.FeaturedAllowed, SponsoredAllowed: in.SponsoredAllowed, HasAnalytics: in.HasAnalytics,
		HasTalentPool: in.HasTalentPool, Features: features, Active: in.Active,
	}
	var out domain.Plan
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out, err = tx.InsertPlan(ctx, p, s.now())
		return err
	})
	if err != nil {
		return PlanRow{}, err
	}
	return PlanRow{Plan: out}, nil
}

// PlanPatch changes the fields that are set.
type PlanPatch struct {
	Name             *string
	Slug             *string
	PriceIDR         *int64
	DurationDays     *int32
	PostLimit        *int32
	FeaturedAllowed  *bool
	SponsoredAllowed *bool
	HasAnalytics     *bool
	HasTalentPool    *bool
	Features         *[]string
	Active           *bool
}

func (pt PlanPatch) check(c *domain.Checker) {
	if pt.Name != nil {
		domain.CheckPlanName(c, *pt.Name)
	}
	if pt.Slug != nil {
		domain.CheckPlanSlug(c, *pt.Slug)
	}
	if pt.PriceIDR != nil {
		domain.CheckPlanPrice(c, *pt.PriceIDR)
	}
	if pt.DurationDays != nil {
		domain.CheckPlanDuration(c, *pt.DurationDays)
	}
	if pt.PostLimit != nil {
		domain.CheckPlanPostLimit(c, *pt.PostLimit)
	}
	if pt.Features != nil {
		domain.CheckPlanFeatures(c, *pt.Features)
	}
}

func set[T any](dst *T, v *T) {
	if v != nil {
		*dst = *v
	}
}

func (pt PlanPatch) apply(p domain.Plan) domain.Plan {
	set(&p.Name, pt.Name)
	set(&p.Slug, pt.Slug)
	set(&p.PriceIDR, pt.PriceIDR)
	set(&p.DurationDays, pt.DurationDays)
	set(&p.PostLimit, pt.PostLimit)
	set(&p.FeaturedAllowed, pt.FeaturedAllowed)
	set(&p.SponsoredAllowed, pt.SponsoredAllowed)
	set(&p.HasAnalytics, pt.HasAnalytics)
	set(&p.HasTalentPool, pt.HasTalentPool)
	set(&p.Active, pt.Active)
	if pt.Features != nil {
		p.Features = append([]string{}, (*pt.Features)...)
	}
	return p
}

// planID parses the plan of a mutation.
func planID(c *domain.Checker, s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		c.Add("plan_id", domain.CodeInvalidValue)
	}
	return id
}

// UpdatePlan changes a plan (FR-719). Running subscriptions keep their
// posts_limit: the change applies to new checkouts only. The campus
// partnership plan cannot change.
func (s *Service) UpdatePlan(ctx context.Context, id string, pt PlanPatch) (PlanRow, error) {
	var c domain.Checker
	pid := planID(&c, id)
	pt.check(&c)
	if err := c.Err(); err != nil {
		return PlanRow{}, err
	}
	var out PlanRow
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		p, err := tx.LockPlan(ctx, pid)
		if err != nil {
			return err
		}
		if p.Slug == domain.CampusPlanSlug {
			return domain.ErrPlanProtected
		}
		if out.Plan, err = tx.UpdatePlan(ctx, pt.apply(p), s.now()); err != nil {
			return err
		}
		out.ActiveSubscriptions, err = tx.ActiveSubscriptions(ctx, pid)
		return err
	})
	if err != nil {
		return PlanRow{}, err
	}
	return out, nil
}

// DeleteResult is the outcome of DeletePlan.
type DeleteResult struct {
	ID      uuid.UUID
	Deleted bool
	Active  bool
}

// DeletePlan removes a plan no subscription references, or deactivates one
// that only ended subscriptions reference (FR-719). A plan a pending,
// active or suspended subscription uses is domain.ErrPlanInUse.
func (s *Service) DeletePlan(ctx context.Context, id string) (DeleteResult, error) {
	var c domain.Checker
	pid := planID(&c, id)
	if err := c.Err(); err != nil {
		return DeleteResult{}, err
	}
	res := DeleteResult{ID: pid}
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		// The lock waits for, and then blocks, any checkout inserting a
		// subscription of the plan.
		p, err := tx.LockPlan(ctx, pid)
		if err != nil {
			return err
		}
		if p.Slug == domain.CampusPlanSlug {
			return domain.ErrPlanProtected
		}
		u, err := tx.PlanUsage(ctx, pid)
		switch {
		case err != nil:
			return err
		case u.Open > 0:
			return domain.ErrPlanInUse
		case u.Total == 0:
			res.Deleted = true
			return tx.DeletePlan(ctx, pid)
		}
		p.Active = false
		_, err = tx.UpdatePlan(ctx, p, s.now())
		return err
	})
	if err != nil {
		return DeleteResult{}, err
	}
	return res, nil
}

// DailyStats returns the billing counters of one UTC day (YYYY-MM-DD) and
// the subscriptions live now (FR-722, ADR-0030 §7).
func (s *Service) DailyStats(ctx context.Context, date string) (Stats, error) {
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return Stats{}, domain.Invalid("date", domain.CodeInvalidValue)
	}
	var out Stats
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out, err = tx.DailyStats(ctx, day, day.AddDate(0, 0, 1), domain.Date(s.now()))
		return err
	})
	return out, err
}
