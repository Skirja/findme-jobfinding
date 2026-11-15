//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"io"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/config"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/admin/migrations"
	"github.com/Skirja/findme-jobfinding/services/admin/seeds"
)

func migratedPool(t *testing.T) *pgxpool.Pool {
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
	return pool
}

func sptr(s string) *string { return &s }

// TestTC_ADMIN_714_ReportsStore covers the open-report unique index, the
// list filters and the count of open reports (ERD §10.1, ADR-0030 §1, §2).
func TestTC_ADMIN_714_ReportsStore(t *testing.T) {
	pool := migratedPool(t)
	ctx := context.Background()
	s := postgres.NewReports(pool)
	reporter, job, user := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())

	r, err := s.Create(ctx, domain.NewReport{ReporterID: reporter, TargetType: domain.TargetJob, TargetID: job, Reason: "spam", Description: sptr("Fee")})
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != domain.ReportPending || r.ID == uuid.Nil || r.ResolvedBy != nil || r.Description == nil || *r.Description != "Fee" {
		t.Fatalf("report = %+v", r)
	}
	if _, err := s.Create(ctx, domain.NewReport{ReporterID: reporter, TargetType: domain.TargetJob, TargetID: job, Reason: "fraud"}); !errors.Is(err, domain.ErrAlreadyReported) {
		t.Fatalf("duplicate: %v, want ErrAlreadyReported", err)
	}
	// Another reporter, or another target type with the same id, is fine.
	if _, err := s.Create(ctx, domain.NewReport{ReporterID: uuid.Must(uuid.NewV7()), TargetType: domain.TargetJob, TargetID: job, Reason: "spam"}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	u, err := s.Create(ctx, domain.NewReport{ReporterID: reporter, TargetType: domain.TargetUser, TargetID: user, Reason: "other"})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := s.CountOpen(ctx); err != nil || n != 3 {
		t.Fatalf("open = %d %v, want 3", n, err)
	}
	all, total, err := s.List(ctx, domain.ReportFilter{}, 0, 10)
	if err != nil || total != 3 || len(all) != 3 || all[0].ID != u.ID {
		t.Fatalf("list: total %d first %+v err %v (want newest first)", total, all, err)
	}
	jobs, total, err := s.List(ctx, domain.ReportFilter{TargetType: domain.TargetJob, Status: domain.ReportPending}, 1, 1)
	if err != nil || total != 2 || len(jobs) != 1 {
		t.Fatalf("filtered: total %d len %d err %v", total, len(jobs), err)
	}
	if _, err := s.Get(ctx, uuid.Must(uuid.NewV7())); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown: %v", err)
	}
	bad := domain.NewReport{ReporterID: reporter, TargetType: "post", TargetID: job, Reason: "spam"}
	if _, err := s.Create(ctx, bad); err == nil {
		t.Fatal("the target_type CHECK must refuse an unknown type")
	}
}

// TestTC_ADMIN_715_DecideInOneTransaction: the conditional update and the
// log rows commit together; a stale status writes nothing; a resolved
// report frees the reporter to report the target again.
func TestTC_ADMIN_715_DecideInOneTransaction(t *testing.T) {
	pool := migratedPool(t)
	ctx := context.Background()
	s := postgres.NewReports(pool)
	logs := postgres.NewModerationLogs(pool)
	admin, reporter, target := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	r, err := s.Create(ctx, domain.NewReport{ReporterID: reporter, TargetType: domain.TargetUser, TargetID: target, Reason: "fraud"})
	if err != nil {
		t.Fatal(err)
	}
	reviewed, err := s.Decide(ctx, domain.ReportDecision{ReportID: r.ID, AdminID: admin, From: domain.ReportReview.From(), To: domain.ReportReviewed},
		[]domain.NewLog{{AdminID: admin, Action: domain.ActionReview, EntityType: domain.EntityReport, EntityID: r.ID,
			OldValue: map[string]any{"status": "pending"}, NewValue: map[string]any{"status": "reviewed", "action": "review"}}})
	if err != nil || reviewed.Status != domain.ReportReviewed || reviewed.ResolvedAt != nil || reviewed.ResolvedBy == nil || *reviewed.ResolvedBy != admin {
		t.Fatalf("review = %+v %v", reviewed, err)
	}
	note := "Spam"
	resolved, err := s.Decide(ctx, domain.ReportDecision{ReportID: r.ID, AdminID: admin, From: domain.ReportBanUser.From(), To: domain.ReportResolved, Note: &note},
		[]domain.NewLog{
			{AdminID: admin, Action: domain.ActionBan, EntityType: domain.EntityUser, EntityID: target, Note: &note},
			{AdminID: admin, Action: domain.ActionResolve, EntityType: domain.EntityReport, EntityID: r.ID, Note: &note},
		})
	if err != nil || resolved.Status != domain.ReportResolved || resolved.ResolvedAt == nil || resolved.ResolutionNote == nil || *resolved.ResolutionNote != note {
		t.Fatalf("resolve = %+v %v", resolved, err)
	}
	// Stale: a resolved report cannot be dismissed; nothing is logged.
	if _, err := s.Decide(ctx, domain.ReportDecision{ReportID: r.ID, AdminID: admin, From: domain.ReportDismiss.From(), To: domain.ReportDismissed},
		[]domain.NewLog{{AdminID: admin, Action: domain.ActionDismiss, EntityType: domain.EntityReport, EntityID: r.ID}}); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("stale: %v, want ErrInvalidState", err)
	}
	if _, err := s.Decide(ctx, domain.ReportDecision{ReportID: uuid.Must(uuid.NewV7()), AdminID: admin, From: domain.ReportWarn.From(), To: domain.ReportResolved}, nil); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown: %v, want ErrNotFound", err)
	}
	// A failing log row rolls the update back.
	r2, err := s.Create(ctx, domain.NewReport{ReporterID: uuid.Must(uuid.NewV7()), TargetType: domain.TargetJob, TargetID: target, Reason: "spam"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Decide(ctx, domain.ReportDecision{ReportID: r2.ID, AdminID: admin, From: domain.ReportWarn.From(), To: domain.ReportResolved},
		[]domain.NewLog{{AdminID: admin, Action: "erase", EntityType: domain.EntityReport, EntityID: r2.ID}}); err == nil {
		t.Fatal("an invalid log action must fail the decision")
	}
	if got, _ := s.Get(ctx, r2.ID); got.Status != domain.ReportPending {
		t.Fatalf("report changed although its log row failed: %+v", got)
	}

	entries, total, err := logs.List(ctx, domain.LogFilter{AdminID: &admin}, 0, 10)
	if err != nil || total != 3 {
		t.Fatalf("logs: total %d %+v %v, want review, ban and resolve", total, entries, err)
	}
	if entries[2].Action != domain.ActionReview || entries[2].NewValue["action"] != "review" {
		t.Fatalf("first log = %+v", entries[2])
	}
	// The reporter may report the same target again once it is resolved.
	if _, err := s.Create(ctx, domain.NewReport{ReporterID: reporter, TargetType: domain.TargetUser, TargetID: target, Reason: "fraud"}); err != nil {
		t.Fatalf("report after resolution: %v", err)
	}
}

// TestTC_ADMIN_720_ContentStore covers the partial slug index (reuse after
// soft delete), the parent foreign key, the locked update, the list filters
// and the soft delete (ERD §10.3, ADR-0030 §8).
func TestTC_ADMIN_720_ContentStore(t *testing.T) {
	pool := migratedPool(t)
	ctx := context.Background()
	s := postgres.NewContent(pool)
	author := uuid.Must(uuid.NewV7())
	newPage := func(slug, title string) domain.Content {
		return domain.Content{Slug: slug, Title: title, Body: "# " + title, Type: "page", Status: domain.ContentDraft, AuthorID: author}
	}
	about := newPage("about-us", "About FINDME")
	about.Metadata = domain.ContentMetadata{SEOTitle: sptr("About"), OGImage: sptr("https://cdn.example.com/og.png")}
	a, err := s.Create(ctx, about)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID == uuid.Nil || a.Metadata.SEOTitle == nil || *a.Metadata.SEOTitle != "About" || a.Metadata.SEODescription != nil || a.CreatedAt.IsZero() {
		t.Fatalf("created = %+v", a)
	}
	if _, err := s.Create(ctx, newPage("about-us", "Again")); !errors.Is(err, domain.ErrSlugTaken) {
		t.Fatalf("duplicate slug: %v, want ErrSlugTaken", err)
	}
	child := newPage("about-team", "Team")
	child.ParentID = &a.ID
	c, err := s.Create(ctx, child)
	if err != nil || c.ParentID == nil || *c.ParentID != a.ID {
		t.Fatalf("child = %+v %v", c, err)
	}
	orphan := newPage("orphan", "Orphan")
	missing := uuid.Must(uuid.NewV7())
	orphan.ParentID = &missing
	var fe *domain.FieldError
	if _, err := s.Create(ctx, orphan); !errors.As(err, &fe) || fe.Field != "parent_id" {
		t.Fatalf("unknown parent: %v, want parent_id field error", err)
	}

	published := time.Date(2026, 11, 14, 9, 0, 0, 0, time.UTC)
	up, err := s.Update(ctx, c.ID, func(cur domain.Content) (domain.Content, error) {
		cur.Status, cur.PublishedAt, cur.ParentID, cur.Title = domain.ContentPublished, &published, nil, "Our team"
		return cur, nil
	})
	if err != nil || up.Status != domain.ContentPublished || up.PublishedAt == nil || !up.PublishedAt.Equal(published) ||
		up.ParentID != nil || up.Title != "Our team" || !up.UpdatedAt.After(c.UpdatedAt) {
		t.Fatalf("update = %+v %v", up, err)
	}
	if _, err := s.Update(ctx, c.ID, func(cur domain.Content) (domain.Content, error) {
		cur.Slug = "about-us"
		return cur, nil
	}); !errors.Is(err, domain.ErrSlugTaken) {
		t.Fatalf("update to a taken slug: %v", err)
	}
	refused := errors.New("refused")
	if _, err := s.Update(ctx, c.ID, func(domain.Content) (domain.Content, error) { return domain.Content{}, refused }); !errors.Is(err, refused) {
		t.Fatalf("fn error: %v", err)
	}

	rows, total, err := s.List(ctx, domain.ContentFilter{Query: "TEAM"}, 0, 10)
	if err != nil || total != 1 || len(rows) != 1 || rows[0].ID != c.ID || rows[0].Body != "" {
		t.Fatalf("list q: total %d %+v %v", total, rows, err)
	}
	rows, total, err = s.List(ctx, domain.ContentFilter{Type: "page", Status: domain.ContentDraft}, 0, 10)
	if err != nil || total != 1 || rows[0].ID != a.ID {
		t.Fatalf("list type/status: total %d %+v %v", total, rows, err)
	}
	// The most recently updated item comes first.
	rows, _, err = s.List(ctx, domain.ContentFilter{}, 0, 10)
	if err != nil || len(rows) != 2 || rows[0].ID != c.ID {
		t.Fatalf("order = %+v %v", rows, err)
	}

	if err := s.Delete(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, a.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second delete: %v", err)
	}
	if _, err := s.Get(ctx, a.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("get deleted: %v", err)
	}
	if ok, err := s.Exists(ctx, a.ID); err != nil || ok {
		t.Fatalf("exists deleted = %v %v", ok, err)
	}
	if _, err := s.Update(ctx, a.ID, func(cur domain.Content) (domain.Content, error) { return cur, nil }); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("update deleted: %v", err)
	}
	if _, err := s.Create(ctx, newPage("about-us", "About again")); err != nil {
		t.Fatalf("slug after soft delete: %v", err)
	}
}

// TestTC_ADMIN_720_ContentTreeRules: the ancestor-chain query finds a cycle
// over live rows only and stops at its bound; a delete is refused while the
// item has live children (ADR-0030 §8).
func TestTC_ADMIN_720_ContentTreeRules(t *testing.T) {
	pool := migratedPool(t)
	ctx := context.Background()
	s := postgres.NewContent(pool)
	author := uuid.Must(uuid.NewV7())
	mk := func(slug string, parent *uuid.UUID) domain.Content {
		t.Helper()
		c, err := s.Create(ctx, domain.Content{Slug: slug, Title: slug, Body: "x", Type: "page", Status: domain.ContentDraft, AuthorID: author, ParentID: parent})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	// root <- mid <- leaf, and a separate other.
	root := mk("root", nil)
	mid := mk("mid", &root.ID)
	leaf := mk("leaf", &mid.ID)
	other := mk("other", nil)
	chain := func(start, item uuid.UUID) bool {
		t.Helper()
		ok, err := s.InAncestorChain(ctx, start, item)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	for name, c := range map[string]struct {
		start, item uuid.UUID
		want        bool
	}{
		"self":              {root.ID, root.ID, true},
		"child under root":  {mid.ID, root.ID, true},
		"grandchild":        {leaf.ID, root.ID, true},
		"leaf under mid":    {leaf.ID, mid.ID, true},
		"root above leaf":   {root.ID, leaf.ID, false},
		"other tree":        {other.ID, root.ID, false},
		"unknown start":     {uuid.Must(uuid.NewV7()), root.ID, false},
		"root under other":  {root.ID, other.ID, false},
		"mid not ancestors": {mid.ID, leaf.ID, false},
	} {
		if got := chain(c.start, c.item); got != c.want {
			t.Errorf("%s: InAncestorChain = %v, want %v", name, got, c.want)
		}
	}

	// Delete: refused while a live child exists, inside the transaction.
	if err := s.Delete(ctx, mid.ID); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("delete mid with a live child = %v, want ErrInvalidState", err)
	}
	if ok, err := s.Exists(ctx, mid.ID); err != nil || !ok {
		t.Fatalf("refused delete removed mid: %v %v", ok, err)
	}
	if err := s.Delete(ctx, leaf.ID); err != nil {
		t.Fatal(err)
	}
	// A deleted child neither blocks the delete nor counts in the chain.
	if chain(leaf.ID, root.ID) {
		t.Fatal("deleted leaf still walks up to root")
	}
	if err := s.Delete(ctx, mid.ID); err != nil {
		t.Fatalf("delete mid after its child = %v", err)
	}
	// mid is deleted: the chain from a live child of a deleted row stops.
	if chain(mid.ID, root.ID) {
		t.Fatal("deleted mid still walks up to root")
	}

	// An existing cycle in the data (not possible through the service) ends
	// at the depth bound instead of looping.
	a, b := mk("cycle-a", nil), mk("cycle-b", nil)
	if _, err := pool.Exec(ctx, "UPDATE cms_content SET parent_id = $2 WHERE id = $1", a.ID, b.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "UPDATE cms_content SET parent_id = $2 WHERE id = $1", b.ID, a.ID); err != nil {
		t.Fatal(err)
	}
	if chain(a.ID, root.ID) {
		t.Fatal("cycle a<->b reaches root")
	}
	if !chain(a.ID, b.ID) {
		t.Fatal("cycle a<->b: b not found above a")
	}

	// The bound: a chain deeper than ContentAncestorDepth is not walked to
	// its end.
	prev := mk("deep-0", nil)
	top := prev
	for i := 1; i <= domain.ContentAncestorDepth; i++ {
		prev = mk("deep-"+strconv.Itoa(i), &prev.ID)
	}
	if chain(prev.ID, top.ID) {
		t.Fatalf("the walk passed %d levels", domain.ContentAncestorDepth)
	}
	if !chain(prev.ID, prev.ID) {
		t.Fatal("start itself not found")
	}
}

// TestTC_ADMIN_722_StatsStore: the upsert is idempotent per stat_date and
// extra_stats round-trips (ERD §10.4, ADR-0030 §4).
func TestTC_ADMIN_722_StatsStore(t *testing.T) {
	pool := migratedPool(t)
	ctx := context.Background()
	s := postgres.NewStats(pool)
	d1, d2 := time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC), time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC)
	row := domain.DailyStats{
		StatDate: d1, TotalUsers: 12, TotalSeekers: 8, TotalEmployers: 3, TotalOrganizations: 5, TotalJobs: 20,
		TotalActiveJobs: 15, TotalApplications: 60, RevenueIDR: 499_000,
		Counts: domain.DailyCounts{NewUsers: 3, NewUsersByRole: map[string]int64{"seeker": 2, "employer": 1}, JobsPosted: 3,
			ApplicationsSubmitted: 9, OrganizationsCreated: 1, CompletedPayments: 2, NewSubscriptions: 1, ActiveSubscriptions: 4,
			ActiveSubscriptionsByPlan: map[string]int64{"basic": 4}, PostCreditsSold: 5},
	}
	if err := s.Upsert(ctx, row); err != nil {
		t.Fatal(err)
	}
	row.Counts.JobsPosted, row.TotalJobs = 6, 21
	if err := s.Upsert(ctx, row); err != nil {
		t.Fatal(err)
	}
	if err := s.Upsert(ctx, domain.DailyStats{StatDate: d2}); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM platform_stats").Scan(&n); err != nil || n != 2 {
		t.Fatalf("rows = %d %v, want one per date", n, err)
	}
	got, err := s.Range(ctx, d1, d2)
	if err != nil || len(got) != 2 {
		t.Fatalf("range = %+v %v", got, err)
	}
	g := got[0]
	if !g.StatDate.Equal(d1) || g.TotalJobs != 21 || g.Counts.JobsPosted != 6 || g.RevenueIDR != 499_000 || g.Counts.NewUsersByRole["seeker"] != 2 ||
		g.Counts.ActiveSubscriptions != 4 || g.Counts.ActiveSubscriptionsByPlan["basic"] != 4 || g.Counts.PostCreditsSold != 5 {
		t.Fatalf("row = %+v", g)
	}
	if only, err := s.Range(ctx, d2, d2); err != nil || len(only) != 1 || !only[0].StatDate.Equal(d2) {
		t.Fatalf("one day = %+v %v", only, err)
	}
}

// TestTC_ADMIN_722_StatsStoreDayCounts: the past-day upsert writes a
// missing row in full; an existing row keeps its totals and the stored
// active_subscriptions and takes revenue_idr and the day's counts (ERD
// §10.4, ADR-0030 §4).
func TestTC_ADMIN_722_StatsStoreDayCounts(t *testing.T) {
	pool := migratedPool(t)
	ctx := context.Background()
	s := postgres.NewStats(pool)
	d1, d2, d3 := time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC), time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC), time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC)
	stored := domain.DailyStats{
		StatDate: d1, TotalUsers: 10, TotalSeekers: 7, TotalEmployers: 2, TotalOrganizations: 4, TotalJobs: 18,
		TotalActiveJobs: 14, TotalApplications: 55, RevenueIDR: 100,
		Counts: domain.DailyCounts{NewUsers: 1, JobsPosted: 1, ActiveSubscriptions: 3, ActiveSubscriptionsByPlan: map[string]int64{"basic": 3}},
	}
	if err := s.Upsert(ctx, stored); err != nil {
		t.Fatal(err)
	}
	later := domain.DailyStats{
		StatDate: d1, TotalUsers: 12, TotalSeekers: 8, TotalEmployers: 3, TotalOrganizations: 5, TotalJobs: 20,
		TotalActiveJobs: 15, TotalApplications: 60, RevenueIDR: 499_000,
		Counts: domain.DailyCounts{NewUsers: 3, NewUsersByRole: map[string]int64{"seeker": 2}, JobsPosted: 3, ApplicationsSubmitted: 9,
			OrganizationsCreated: 1, CompletedPayments: 2, NewSubscriptions: 1, ActiveSubscriptions: 4,
			ActiveSubscriptionsByPlan: map[string]int64{"basic": 3, "pro": 1}, PostCreditsSold: 5},
	}
	if err := s.UpsertDayCounts(ctx, later); err != nil {
		t.Fatal(err)
	}
	// A missing row is written in full.
	missing := later
	missing.StatDate = d2
	if err := s.UpsertDayCounts(ctx, missing); err != nil {
		t.Fatal(err)
	}
	// A row without active_subscriptions in extra_stats takes the new one.
	if _, err := pool.Exec(ctx, "INSERT INTO platform_stats (stat_date, total_users, extra_stats) VALUES ($1, 9, NULL)", d3); err != nil {
		t.Fatal(err)
	}
	bare := later
	bare.StatDate = d3
	if err := s.UpsertDayCounts(ctx, bare); err != nil {
		t.Fatal(err)
	}

	got, err := s.Range(ctx, d1, d3)
	if err != nil || len(got) != 3 {
		t.Fatalf("range = %+v %v", got, err)
	}
	g := got[0]
	if g.TotalUsers != 10 || g.TotalSeekers != 7 || g.TotalEmployers != 2 || g.TotalOrganizations != 4 || g.TotalJobs != 18 ||
		g.TotalActiveJobs != 14 || g.TotalApplications != 55 {
		t.Fatalf("kept totals = %+v", g)
	}
	if g.RevenueIDR != 499_000 || g.Counts.NewUsers != 3 || g.Counts.NewUsersByRole["seeker"] != 2 || g.Counts.JobsPosted != 3 ||
		g.Counts.ApplicationsSubmitted != 9 || g.Counts.OrganizationsCreated != 1 || g.Counts.CompletedPayments != 2 ||
		g.Counts.NewSubscriptions != 1 || g.Counts.PostCreditsSold != 5 {
		t.Fatalf("day counts = %+v", g)
	}
	if g.Counts.ActiveSubscriptions != 3 || len(g.Counts.ActiveSubscriptionsByPlan) != 1 || g.Counts.ActiveSubscriptionsByPlan["basic"] != 3 {
		t.Fatalf("kept active subscriptions = %d %v", g.Counts.ActiveSubscriptions, g.Counts.ActiveSubscriptionsByPlan)
	}
	for _, r := range got[1:] {
		if r.StatDate.Equal(d2) && r.TotalUsers != 12 {
			t.Fatalf("missing row not written in full: %+v", r)
		}
		if r.StatDate.Equal(d3) && r.TotalUsers != 9 {
			t.Fatalf("bare row totals changed: %+v", r)
		}
		if r.RevenueIDR != 499_000 || r.Counts.JobsPosted != 3 || r.Counts.ActiveSubscriptions != 4 || r.Counts.ActiveSubscriptionsByPlan["pro"] != 1 {
			t.Fatalf("row %s = %+v", r.StatDate.Format(time.DateOnly), r)
		}
	}
	if got[1].TotalJobs != 20 || got[1].TotalApplications != 60 {
		t.Fatalf("missing row totals = %+v", got[1])
	}
}

// TestTC_ADMIN_722_S18MigrationDown: the S18 migration has a working Down
// section and the moderation log keeps its S18 rows on the way down.
func TestTC_ADMIN_722_S18MigrationDown(t *testing.T) {
	pool := migratedPool(t)
	ctx := context.Background()
	admin := uuid.Must(uuid.NewV7())
	if err := postgres.NewModerationLogs(pool).Insert(ctx, domain.NewLog{AdminID: admin, Action: domain.ActionResolve, EntityType: domain.EntityReport, EntityID: uuid.Must(uuid.NewV7())}); err != nil {
		t.Fatal(err)
	}
	dsn := pool.Config().ConnString()
	for _, step := range []string{"down", "up"} {
		if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, step, io.Discard); err != nil {
			t.Fatalf("migrate %s: %v", step, err)
		}
	}
	// The tables were recreated: drop connections that cached their plans.
	pool.Reset()
	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM moderation_logs WHERE action = 'resolve'").Scan(&n); err != nil || n != 1 {
		t.Fatalf("resolve rows after down and up = %d %v", n, err)
	}
	if _, err := postgres.NewReports(pool).Create(ctx, domain.NewReport{ReporterID: admin, TargetType: domain.TargetJob, TargetID: admin, Reason: "spam"}); err != nil {
		t.Fatalf("reports after down and up: %v", err)
	}
}

// TestTC_ADMIN_716_SeedS18: the S18 demo seed applies twice without error
// and fills 45 days of stats that the analytics store reads back.
func TestTC_ADMIN_716_SeedS18(t *testing.T) {
	pool := migratedPool(t)
	ctx := context.Background()
	dsn := pool.Config().ConnString()
	for range 2 {
		if err := service.Seed(ctx, dsn, seeds.FS, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	today := domain.UTCDay(time.Now())
	rows, err := postgres.NewStats(pool).Range(ctx, today.AddDate(0, 0, -45), today)
	if err != nil || len(rows) != 45 {
		t.Fatalf("stats rows = %d %v, want 45", len(rows), err)
	}
	if rows[0].Counts.NewUsers == 0 || rows[0].TotalUsers == 0 {
		t.Fatalf("first row = %+v", rows[0])
	}
	if n, err := postgres.NewReports(pool).CountOpen(ctx); err != nil || n != 3 {
		t.Fatalf("open reports = %d %v, want 3", n, err)
	}
	// Six S18 items (pages, terms, privacy, FAQ); later seeds add their own
	// rows (S19: blog articles), so only the S18 ids are counted.
	items, _, err := postgres.NewContent(pool).List(ctx, domain.ContentFilter{}, 0, 100)
	if err != nil {
		t.Fatalf("content: %v", err)
	}
	s18 := 0
	for _, c := range items {
		if strings.HasPrefix(c.ID.String(), "01990000-0000-7000-8000-0000000018") {
			s18++
		}
	}
	if s18 != 6 {
		t.Fatalf("S18 content = %d, want 6", s18)
	}
}
