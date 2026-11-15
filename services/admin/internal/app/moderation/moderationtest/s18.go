package moderationtest

import (
	"context"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/cms"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/stats"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Reports is an in-memory admin.reports store with the open-report unique
// rule of ERD §10.1. Decided holds the log rows written with decisions.
type Reports struct {
	mu      sync.Mutex
	Items   map[uuid.UUID]domain.Report
	Decided []domain.NewLog
	// Err, when set for a method name, is returned by that method.
	Err map[string]error
	// Listed is the last List filter, offset and limit.
	Listed struct {
		Filter domain.ReportFilter
		Offset int64
		Limit  int32
	}
	// Total overrides the List total when set.
	Total int64
}

var _ moderation.Reports = (*Reports)(nil)

// NewReports builds an empty store.
func NewReports() *Reports {
	return &Reports{Items: map[uuid.UUID]domain.Report{}, Err: map[string]error{}}
}

func open(status string) bool {
	return status == domain.ReportPending || status == domain.ReportReviewed
}

// Create implements moderation.Reports.
func (f *Reports) Create(_ context.Context, r domain.NewReport) (domain.Report, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.Err["Create"]; err != nil {
		return domain.Report{}, err
	}
	for _, x := range f.Items {
		if x.ReporterID == r.ReporterID && x.TargetType == r.TargetType && x.TargetID == r.TargetID && open(x.Status) {
			return domain.Report{}, domain.ErrAlreadyReported
		}
	}
	now := time.Now().UTC()
	out := domain.Report{
		ID: uuid.Must(uuid.NewV7()), ReporterID: r.ReporterID, TargetType: r.TargetType, TargetID: r.TargetID,
		Reason: r.Reason, Description: r.Description, Status: domain.ReportPending, CreatedAt: now, UpdatedAt: now,
	}
	f.Items[out.ID] = out
	return out, nil
}

// Put stores a report as is.
func (f *Reports) Put(r domain.Report) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Items[r.ID] = r
}

// Get implements moderation.Reports.
func (f *Reports) Get(_ context.Context, id uuid.UUID) (domain.Report, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.Err["Get"]; err != nil {
		return domain.Report{}, err
	}
	r, ok := f.Items[id]
	if !ok {
		return r, domain.ErrNotFound
	}
	return r, nil
}

// List implements moderation.Reports.
func (f *Reports) List(_ context.Context, flt domain.ReportFilter, offset int64, limit int32) ([]domain.Report, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Listed.Filter, f.Listed.Offset, f.Listed.Limit = flt, offset, limit
	var out []domain.Report
	for _, r := range f.Items {
		if (flt.Status == "" || r.Status == flt.Status) && (flt.TargetType == "" || r.TargetType == flt.TargetType) {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	total := int64(len(out))
	if f.Total != 0 {
		total = f.Total
	}
	return out, total, nil
}

// Decide implements moderation.Reports.
func (f *Reports) Decide(_ context.Context, d domain.ReportDecision, logs []domain.NewLog) (domain.Report, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.Err["Decide"]; err != nil {
		return domain.Report{}, err
	}
	r, ok := f.Items[d.ReportID]
	if !ok {
		return r, domain.ErrNotFound
	}
	if !slices.Contains(d.From, r.Status) {
		return domain.Report{}, domain.ErrInvalidState
	}
	now := time.Now().UTC()
	admin := d.AdminID
	r.Status, r.ResolvedBy, r.ResolutionNote, r.UpdatedAt = d.To, &admin, d.Note, now
	if d.To == domain.ReportResolved || d.To == domain.ReportDismissed {
		r.ResolvedAt = &now
	}
	f.Items[r.ID] = r
	f.Decided = append(f.Decided, logs...)
	return r, nil
}

// CountOpen implements moderation.Reports.
func (f *Reports) CountOpen(context.Context) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.Err["CountOpen"]; err != nil {
		return 0, err
	}
	var n int64
	for _, r := range f.Items {
		if open(r.Status) {
			n++
		}
	}
	return n, nil
}

// Stats is an in-memory admin.platform_stats table.
type Stats struct {
	mu   sync.Mutex
	Rows map[time.Time]domain.DailyStats
	// Upserts counts the writes.
	Upserts int
	Err     error
}

var (
	_ moderation.Stats = (*Stats)(nil)
	_ stats.Store      = (*Stats)(nil)
)

// NewStats builds an empty table.
func NewStats() *Stats { return &Stats{Rows: map[time.Time]domain.DailyStats{}} }

// Put stores a row.
func (f *Stats) Put(s domain.DailyStats) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Rows[s.StatDate] = s
}

// Range implements moderation.Stats and stats.Store.
func (f *Stats) Range(_ context.Context, from, to time.Time) ([]domain.DailyStats, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	var out []domain.DailyStats
	for d, s := range f.Rows {
		if !d.Before(from) && !d.After(to) {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StatDate.Before(out[j].StatDate) })
	return out, nil
}

// Upsert implements stats.Store.
func (f *Stats) Upsert(_ context.Context, s domain.DailyStats) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Upserts++
	f.Rows[s.StatDate] = s
	return nil
}

// UpsertDayCounts implements stats.Store like the SQL: an existing row
// keeps its totals and active subscriptions.
func (f *Stats) UpsertDayCounts(_ context.Context, s domain.DailyStats) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Upserts++
	cur, ok := f.Rows[s.StatDate]
	if !ok {
		f.Rows[s.StatDate] = s
		return nil
	}
	active, byPlan := cur.Counts.ActiveSubscriptions, cur.Counts.ActiveSubscriptionsByPlan
	cur.RevenueIDR, cur.Counts = s.RevenueIDR, s.Counts
	cur.Counts.ActiveSubscriptions, cur.Counts.ActiveSubscriptionsByPlan = active, byPlan
	f.Rows[s.StatDate] = cur
	return nil
}

// Billing is a fake Payment GetDailyStats. ByDate overrides Stat for a date.
type Billing struct {
	Recorder
	Stat   domain.BillingStats
	ByDate map[string]domain.BillingStats
	Err    error
}

var (
	_ moderation.Billing = (*Billing)(nil)
	_ stats.Billing      = (*Billing)(nil)
)

// DailyStats implements moderation.Billing and stats.Billing.
func (f *Billing) DailyStats(_ context.Context, adminID uuid.UUID, date string) (domain.BillingStats, error) {
	f.add(Call{Method: "DailyStats", AdminID: adminID, Reason: date})
	if f.Err != nil {
		return domain.BillingStats{}, f.Err
	}
	if s, ok := f.ByDate[date]; ok {
		return s, nil
	}
	return f.Stat, nil
}

// Payment is a fake Payment PaymentAdminService.
type Payment struct {
	Recorder
	Subscriptions []domain.Subscription
	Transactions  []domain.Transaction
	Plans         map[uuid.UUID]domain.Plan
	Total         int64
	Err           map[string]error
	// Filters holds the last subscription and transaction filters, and
	// Inputs the plan inputs of the last create or update.
	SubFilter domain.SubscriptionFilter
	TxFilter  domain.TransactionFilter
	Input     domain.PlanInput
	Deletion  domain.PlanDeletion
}

var _ billing.Payment = (*Payment)(nil)

// ListSubscriptions implements billing.Payment.
func (f *Payment) ListSubscriptions(_ context.Context, adminID uuid.UUID, flt domain.SubscriptionFilter, offset int64, limit int32) ([]domain.Subscription, int64, error) {
	f.add(Call{Method: "ListSubscriptions", AdminID: adminID, Offset: offset, Limit: limit})
	f.SubFilter = flt
	if err := f.Err["ListSubscriptions"]; err != nil {
		return nil, 0, err
	}
	return f.Subscriptions, f.Total, nil
}

// ListTransactions implements billing.Payment.
func (f *Payment) ListTransactions(_ context.Context, adminID uuid.UUID, flt domain.TransactionFilter, offset int64, limit int32) ([]domain.Transaction, int64, error) {
	f.add(Call{Method: "ListTransactions", AdminID: adminID, Offset: offset, Limit: limit})
	f.TxFilter = flt
	if err := f.Err["ListTransactions"]; err != nil {
		return nil, 0, err
	}
	return f.Transactions, f.Total, nil
}

// ListPlans implements billing.Payment.
func (f *Payment) ListPlans(_ context.Context, adminID uuid.UUID) ([]domain.Plan, error) {
	f.add(Call{Method: "ListPlans", AdminID: adminID})
	if err := f.Err["ListPlans"]; err != nil {
		return nil, err
	}
	out := make([]domain.Plan, 0, len(f.Plans))
	for _, p := range f.Plans {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PriceIDR < out[j].PriceIDR })
	return out, nil
}

// CreatePlan implements billing.Payment.
func (f *Payment) CreatePlan(_ context.Context, adminID uuid.UUID, in domain.PlanInput) (domain.Plan, error) {
	f.add(Call{Method: "CreatePlan", AdminID: adminID})
	f.Input = in
	if err := f.Err["CreatePlan"]; err != nil {
		return domain.Plan{}, err
	}
	p := domain.Plan{ID: uuid.Must(uuid.NewV7())}
	apply(&p, in)
	if f.Plans == nil {
		f.Plans = map[uuid.UUID]domain.Plan{}
	}
	f.Plans[p.ID] = p
	return p, nil
}

// UpdatePlan implements billing.Payment.
func (f *Payment) UpdatePlan(_ context.Context, adminID, planID uuid.UUID, in domain.PlanInput) (domain.Plan, error) {
	f.add(Call{Method: "UpdatePlan", AdminID: adminID, ID: planID})
	f.Input = in
	if err := f.Err["UpdatePlan"]; err != nil {
		return domain.Plan{}, err
	}
	p, ok := f.Plans[planID]
	if !ok {
		return p, domain.ErrNotFound
	}
	apply(&p, in)
	f.Plans[planID] = p
	return p, nil
}

// DeletePlan implements billing.Payment.
func (f *Payment) DeletePlan(_ context.Context, adminID, planID uuid.UUID) (domain.PlanDeletion, error) {
	f.add(Call{Method: "DeletePlan", AdminID: adminID, ID: planID})
	if err := f.Err["DeletePlan"]; err != nil {
		return domain.PlanDeletion{}, err
	}
	if _, ok := f.Plans[planID]; !ok {
		return domain.PlanDeletion{}, domain.ErrNotFound
	}
	d := f.Deletion
	d.ID = planID
	return d, nil
}

func apply(p *domain.Plan, in domain.PlanInput) {
	set := func(dst *string, v *string) {
		if v != nil {
			*dst = *v
		}
	}
	set(&p.Name, in.Name)
	set(&p.Slug, in.Slug)
	if in.PriceIDR != nil {
		p.PriceIDR = *in.PriceIDR
	}
	if in.DurationDays != nil {
		p.DurationDays = *in.DurationDays
	}
	if in.PostLimit != nil {
		p.PostLimit = *in.PostLimit
	}
	flag := func(dst *bool, v *bool) {
		if v != nil {
			*dst = *v
		}
	}
	flag(&p.IsFeaturedAllowed, in.IsFeaturedAllowed)
	flag(&p.IsSponsoredAllowed, in.IsSponsoredAllowed)
	flag(&p.HasAnalytics, in.HasAnalytics)
	flag(&p.HasTalentPool, in.HasTalentPool)
	flag(&p.IsActive, in.IsActive)
	if in.Features != nil {
		p.Features = append([]string(nil), (*in.Features)...)
	}
}

// Content is an in-memory admin.cms_content table with the live-slug
// unique rule of ERD §10.3.
type Content struct {
	mu      sync.Mutex
	Items   map[uuid.UUID]domain.Content
	Deleted map[uuid.UUID]bool
	Total   int64
	Listed  domain.ContentFilter
	Err     error
}

var _ cms.Store = (*Content)(nil)

// NewContent builds an empty table.
func NewContent() *Content {
	return &Content{Items: map[uuid.UUID]domain.Content{}, Deleted: map[uuid.UUID]bool{}}
}

func (f *Content) slugTaken(slug string, except uuid.UUID) bool {
	for id, c := range f.Items {
		if id != except && !f.Deleted[id] && c.Slug == slug {
			return true
		}
	}
	return false
}

// Create implements cms.Store.
func (f *Content) Create(_ context.Context, c domain.Content) (domain.Content, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return domain.Content{}, f.Err
	}
	if f.slugTaken(c.Slug, uuid.Nil) {
		return domain.Content{}, domain.ErrSlugTaken
	}
	now := time.Now().UTC()
	c.ID, c.CreatedAt, c.UpdatedAt = uuid.Must(uuid.NewV7()), now, now
	f.Items[c.ID] = c
	return c, nil
}

// Get implements cms.Store.
func (f *Content) Get(_ context.Context, id uuid.UUID) (domain.Content, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c, ok := f.Items[id]
	if !ok || f.Deleted[id] {
		return domain.Content{}, domain.ErrNotFound
	}
	return c, nil
}

// List implements cms.Store.
func (f *Content) List(_ context.Context, flt domain.ContentFilter, _ int64, _ int32) ([]domain.Content, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Listed = flt
	var out []domain.Content
	for id, c := range f.Items {
		if f.Deleted[id] {
			continue
		}
		if (flt.Type == "" || c.Type == flt.Type) && (flt.Status == "" || c.Status == flt.Status) &&
			(flt.Query == "" || strings.Contains(strings.ToLower(c.Title), strings.ToLower(flt.Query))) {
			c.Body = ""
			out = append(out, c)
		}
	}
	return out, int64(len(out)), nil
}

// Update implements cms.Store.
func (f *Content) Update(_ context.Context, id uuid.UUID, fn func(domain.Content) (domain.Content, error)) (domain.Content, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cur, ok := f.Items[id]
	if !ok || f.Deleted[id] {
		return domain.Content{}, domain.ErrNotFound
	}
	next, err := fn(cur)
	if err != nil {
		return domain.Content{}, err
	}
	if f.slugTaken(next.Slug, id) {
		return domain.Content{}, domain.ErrSlugTaken
	}
	next.ID, next.CreatedAt, next.AuthorID, next.UpdatedAt = cur.ID, cur.CreatedAt, cur.AuthorID, time.Now().UTC()
	f.Items[id] = next
	return next, nil
}

// Delete implements cms.Store: an item with live children is
// domain.ErrInvalidState.
func (f *Content) Delete(_ context.Context, id uuid.UUID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.Items[id]; !ok || f.Deleted[id] {
		return domain.ErrNotFound
	}
	for cid, c := range f.Items {
		if !f.Deleted[cid] && c.ParentID != nil && *c.ParentID == id {
			return domain.ErrInvalidState
		}
	}
	f.Deleted[id] = true
	return nil
}

// Exists implements cms.Store.
func (f *Content) Exists(_ context.Context, id uuid.UUID) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.Items[id]
	return ok && !f.Deleted[id], nil
}

// InAncestorChain implements cms.Store over the live items.
func (f *Content) InAncestorChain(_ context.Context, start, item uuid.UUID) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cur := start
	for range domain.ContentAncestorDepth {
		c, ok := f.Items[cur]
		if !ok || f.Deleted[cur] {
			return false, nil
		}
		if cur == item {
			return true, nil
		}
		if c.ParentID == nil {
			return false, nil
		}
		cur = *c.ParentID
	}
	return false, nil
}
