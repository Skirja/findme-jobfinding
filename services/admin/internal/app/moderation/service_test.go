package moderation_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation/moderationtest"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

var now = time.Date(2026, 11, 13, 23, 30, 0, 0, time.FixedZone("WIB", 7*3600))

type fixture struct {
	svc   *moderation.Service
	users *moderationtest.Users
	orgs  *moderationtest.Organizations
	jobs  *moderationtest.Jobs
	logs  *moderationtest.Logs
	// S18 stores and Payment.
	reports *moderationtest.Reports
	stats   *moderationtest.Stats
	billing *moderationtest.Billing
	// targets labels the report targets (U6).
	targets *moderationtest.Targets
	admin   domain.Actor
	// seeker, banned and otherAdmin are known accounts.
	seeker, banned, otherAdmin uuid.UUID
	org, job                   uuid.UUID
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{
		admin:      domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleAdmin},
		seeker:     uuid.Must(uuid.NewV7()),
		banned:     uuid.Must(uuid.NewV7()),
		otherAdmin: uuid.Must(uuid.NewV7()),
		org:        uuid.Must(uuid.NewV7()),
		job:        uuid.Must(uuid.NewV7()),
	}
	created := now.Add(-48 * time.Hour)
	reason := "fraud"
	f.users = &moderationtest.Users{Accounts: map[uuid.UUID]domain.User{
		f.seeker:       {ID: f.seeker, Email: "s@example.com", Role: "seeker", Status: "active", CreatedAt: created},
		f.banned:       {ID: f.banned, Email: "b@example.com", Role: "employer", Status: "banned", StatusReason: &reason, CreatedAt: created},
		f.otherAdmin:   {ID: f.otherAdmin, Email: "a@example.com", Role: "admin", Status: "active", CreatedAt: created},
		f.admin.UserID: {ID: f.admin.UserID, Email: "me@example.com", Role: "admin", Status: "active", CreatedAt: created},
	}, Total: 4, Err: map[string]error{}}
	f.orgs = &moderationtest.Organizations{Orgs: map[uuid.UUID]domain.Organization{
		f.org: {ID: f.org, Name: "Acme", Type: "company", VerificationStatus: "pending", CreatedAt: created},
	}, Total: 1, Err: map[string]error{}}
	f.jobs = &moderationtest.Jobs{Items: map[uuid.UUID]domain.Job{
		f.job: {ID: f.job, OrganizationID: f.org, Title: "Intern", Status: "active", ModerationStatus: "pending", CreatedAt: created},
	}, Total: 1, Err: map[string]error{}}
	f.logs = &moderationtest.Logs{}
	f.reports = moderationtest.NewReports()
	f.stats = moderationtest.NewStats()
	f.billing = &moderationtest.Billing{}
	f.targets = moderationtest.NewTargets()
	f.svc = moderation.New(moderation.Deps{
		Users: f.users, Organizations: f.orgs, Jobs: f.jobs, Logs: f.logs,
		Reports: f.reports, Stats: f.stats, Billing: f.billing,
		JobTargets: f.targets, UserTargets: f.targets,
		Now:    func() time.Time { return now },
		Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	return f
}

func roles() []domain.Actor {
	var out []domain.Actor
	for _, r := range []string{"seeker", "employer", "campus", ""} {
		out = append(out, domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: r})
	}
	return out
}

func lastLog(t *testing.T, f *fixture) domain.NewLog {
	t.Helper()
	if len(f.logs.Entries) != 1 {
		t.Fatalf("want exactly one moderation log entry, got %d", len(f.logs.Entries))
	}
	return f.logs.Entries[0]
}

func wantLog(t *testing.T, got domain.NewLog, admin uuid.UUID, action, entity string, id uuid.UUID) {
	t.Helper()
	if got.AdminID != admin || got.Action != action || got.EntityType != entity || got.EntityID != id {
		t.Fatalf("log = %+v, want admin %s action %s entity %s/%s", got, admin, action, entity, id)
	}
}

func wantField(t *testing.T, err error, field, code string) {
	t.Helper()
	var fe *domain.FieldError
	if !errors.As(err, &fe) || fe.Field != field || fe.Code != code {
		t.Fatalf("err = %v, want field error %s/%s", err, field, code)
	}
}

// TestTC_ADMIN_701_RoleNotAllowed covers ADR-0029 §1: every admin use case
// refuses seekers, employers and campus users before any RPC.
func TestTC_ADMIN_701_RoleNotAllowed(t *testing.T) {
	ctx := context.Background()
	for _, a := range roles() {
		f := newFixture(t)
		id := f.seeker
		calls := map[string]func() error{
			"dashboard": func() error { _, err := f.svc.Dashboard(ctx, a); return err },
			"users":     func() error { _, err := f.svc.ListUsers(ctx, a, domain.UserFilter{}, domain.PageRequest{}); return err },
			"user":      func() error { _, err := f.svc.GetUser(ctx, a, id); return err },
			"suspend":   func() error { _, err := f.svc.SuspendUser(ctx, a, id, "spam", 7); return err },
			"ban":       func() error { _, err := f.svc.BanUser(ctx, a, id, "spam"); return err },
			"restore":   func() error { _, err := f.svc.RestoreUser(ctx, a, id); return err },
			"delete":    func() error { _, err := f.svc.DeleteUser(ctx, a, id); return err },
			"orgs": func() error {
				_, err := f.svc.ListPendingOrganizations(ctx, a, "", domain.PageRequest{})
				return err
			},
			"verify": func() error { _, err := f.svc.VerifyOrganization(ctx, a, f.org, nil); return err },
			"reject": func() error { _, err := f.svc.RejectOrganization(ctx, a, f.org, "bad"); return err },
			"jobs":   func() error { _, err := f.svc.ListJobs(ctx, a, "", nil, domain.PageRequest{}); return err },
			"approve": func() error {
				_, err := f.svc.ApproveJob(ctx, a, f.job)
				return err
			},
			"remove": func() error {
				_, err := f.svc.RemoveJob(ctx, a, f.job, domain.JobRemove, "spam", true)
				return err
			},
			"logs": func() error { _, err := f.svc.ListLogs(ctx, a, domain.LogFilter{}, domain.PageRequest{}); return err },
		}
		for name, call := range calls {
			if err := call(); !errors.Is(err, domain.ErrRoleNotAllowed) {
				t.Errorf("role %q %s: err = %v, want ErrRoleNotAllowed", a.Role, name, err)
			}
		}
		if n := len(f.users.Calls()) + len(f.orgs.Calls()) + len(f.jobs.Calls()); n != 0 {
			t.Errorf("role %q: %d RPCs made, want none", a.Role, n)
		}
		if len(f.logs.Entries) != 0 {
			t.Errorf("role %q: a refused call must not be logged", a.Role)
		}
	}
}

// TestTC_ADMIN_701_DashboardTotals: live totals from Auth and Job for today
// (UTC). The S18 figures (pending_reports, revenue_this_month, growth) are
// covered by TestTC_ADMIN_701_DashboardS18*: ADR-0030 §6 replaced the
// "null until S18" rule of ADR-0029 §8.
func TestTC_ADMIN_701_DashboardTotals(t *testing.T) {
	f := newFixture(t)
	f.users.Stat = domain.UserStats{TotalUsers: 10, ByRole: map[string]int64{"seeker": 6, "employer": 3, "campus": 1}}
	f.jobs.Stat = domain.JobStats{TotalJobs: 7, ActiveJobs: 5, TotalApplications: 40, TotalOrganizations: 4, PendingVerifications: 2}
	d, err := f.svc.Dashboard(context.Background(), f.admin)
	if err != nil {
		t.Fatal(err)
	}
	want := domain.Dashboard{
		TotalUsers: 10, TotalSeekers: 6, TotalEmployers: 3, TotalCampusUsers: 1,
		TotalOrganizations: 4, TotalJobs: 7, TotalActiveJobs: 5, TotalApplications: 40, PendingVerifications: 2,
	}
	got := d
	got.PendingReports, got.RevenueThisMonth, got.Growth = nil, nil, nil
	if got != want {
		t.Fatalf("dashboard = %+v, want %+v", got, want)
	}
	// 23:30 WIB on 13 Nov is 16:30 UTC on 13 Nov.
	for _, calls := range [][]moderationtest.Call{f.users.Calls(), f.jobs.Calls()} {
		if len(calls) != 1 || calls[0].Method != "Stats" || calls[0].Reason != "2026-11-13" || calls[0].AdminID != f.admin.UserID {
			t.Fatalf("stats calls = %+v, want one for 2026-11-13 by the admin", calls)
		}
	}
}

// TestTC_ADMIN_701_DashboardTotalExcludesAdmins: total_users counts the
// platform users (seekers, employers and campus users), so the role totals
// add up to it; admin accounts are not counted (API.md §10.1).
func TestTC_ADMIN_701_DashboardTotalExcludesAdmins(t *testing.T) {
	f := newFixture(t)
	f.users.Stat = domain.UserStats{TotalUsers: 12, ByRole: map[string]int64{"seeker": 6, "employer": 3, "campus": 1, "admin": 2}}
	d, err := f.svc.Dashboard(context.Background(), f.admin)
	if err != nil {
		t.Fatal(err)
	}
	if d.TotalUsers != 10 || d.TotalUsers != d.TotalSeekers+d.TotalEmployers+d.TotalCampusUsers {
		t.Fatalf("total_users = %d, want 10 (seekers + employers + campus users)", d.TotalUsers)
	}
}

func TestTC_ADMIN_701_DashboardDependencyDown(t *testing.T) {
	f := newFixture(t)
	f.jobs.Err["Stats"] = domain.ErrUnavailable
	if _, err := f.svc.Dashboard(context.Background(), f.admin); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
	f = newFixture(t)
	f.users.Err["Stats"] = domain.ErrUnavailable
	if _, err := f.svc.Dashboard(context.Background(), f.admin); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}

// TestTC_ADMIN_702_ListUsersPaging maps page/per_page to the offset and
// the total to the page meta.
func TestTC_ADMIN_702_ListUsersPaging(t *testing.T) {
	f := newFixture(t)
	f.users.Total = 45
	flt := domain.UserFilter{Role: "seeker", Status: "active", Query: "acme", Sort: "email:asc"}
	p, err := f.svc.ListUsers(context.Background(), f.admin, flt, domain.PageRequest{Page: 3, PerPage: 20})
	if err != nil {
		t.Fatal(err)
	}
	c := f.users.Calls()[0]
	if c.Method != "List" || c.Offset != 40 || c.Limit != 20 || c.AdminID != f.admin.UserID || c.Filter != flt {
		t.Fatalf("call = %+v", c)
	}
	if p.Meta != (domain.PageMeta{Page: 3, PerPage: 20, Total: 45, TotalPages: 3}) {
		t.Fatalf("meta = %+v", p.Meta)
	}
	if len(p.Items) != 4 {
		t.Fatalf("items = %d", len(p.Items))
	}
}

func TestTC_ADMIN_702_ListUsersDefaultsPage(t *testing.T) {
	f := newFixture(t)
	f.users.Total = 0
	p, err := f.svc.ListUsers(context.Background(), f.admin, domain.UserFilter{}, domain.PageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	c := f.users.Calls()[0]
	if c.Offset != 0 || c.Limit != 20 {
		t.Fatalf("defaults: offset %d limit %d, want 0 and 20", c.Offset, c.Limit)
	}
	if p.Meta != (domain.PageMeta{Page: 1, PerPage: 20, Total: 0, TotalPages: 0}) {
		t.Fatalf("meta = %+v", p.Meta)
	}
}

func TestTC_ADMIN_702_ListUsersUnavailable(t *testing.T) {
	f := newFixture(t)
	f.users.Err["List"] = domain.ErrUnavailable
	if _, err := f.svc.ListUsers(context.Background(), f.admin, domain.UserFilter{}, domain.PageRequest{}); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("err = %v", err)
	}
}

func TestTC_ADMIN_703_GetUser(t *testing.T) {
	f := newFixture(t)
	u, err := f.svc.GetUser(context.Background(), f.admin, f.seeker)
	if err != nil || u.ID != f.seeker {
		t.Fatalf("u = %+v err = %v", u, err)
	}
	if _, err := f.svc.GetUser(context.Background(), f.admin, uuid.Must(uuid.NewV7())); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown user: err = %v, want ErrNotFound", err)
	}
	if len(f.logs.Entries) != 0 {
		t.Fatal("a read must not be logged")
	}
}

func TestTC_ADMIN_704_SuspendIsLogged(t *testing.T) {
	f := newFixture(t)
	u, err := f.svc.SuspendUser(context.Background(), f.admin, f.seeker, "  Spam behavior  ", 7)
	if err != nil {
		t.Fatal(err)
	}
	if u.Status != "suspended" {
		t.Fatalf("status = %s", u.Status)
	}
	var call moderationtest.Call
	for _, c := range f.users.Calls() {
		if c.Method == "Suspend" {
			call = c
		}
	}
	if call.Reason != "Spam behavior" || call.Days != 7 || call.AdminID != f.admin.UserID {
		t.Fatalf("suspend call = %+v, want the trimmed reason, 7 days, the admin", call)
	}
	l := lastLog(t, f)
	wantLog(t, l, f.admin.UserID, domain.ActionSuspend, domain.EntityUser, f.seeker)
	if l.OldValue["status"] != "active" || l.NewValue["status"] != "suspended" || l.NewValue["suspended_until"] == nil {
		t.Fatalf("old %v new %v", l.OldValue, l.NewValue)
	}
	if l.Note == nil || *l.Note != "Spam behavior" {
		t.Fatalf("note = %v", l.Note)
	}
	for _, v := range []map[string]any{l.OldValue, l.NewValue} {
		for k := range v {
			if k == "email" || k == "status_reason" {
				t.Fatalf("log values must hold statuses only, got %q", k)
			}
		}
	}
}

func TestTC_ADMIN_704_SuspendValidation(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	_, err := f.svc.SuspendUser(ctx, f.admin, f.seeker, "   ", 7)
	wantField(t, err, "reason", domain.CodeRequired)
	_, err = f.svc.SuspendUser(ctx, f.admin, f.seeker, strings.Repeat("x", 501), 7)
	wantField(t, err, "reason", domain.CodeTooLong)
	_, err = f.svc.SuspendUser(ctx, f.admin, f.seeker, "spam", 0)
	wantField(t, err, "duration_days", domain.CodeInvalid)
	_, err = f.svc.SuspendUser(ctx, f.admin, f.seeker, "spam", 366)
	wantField(t, err, "duration_days", domain.CodeInvalid)
	if _, err = f.svc.SuspendUser(ctx, f.admin, f.seeker, strings.Repeat("x", 500), 365); err != nil {
		t.Fatalf("boundaries 500 chars / 365 days must pass: %v", err)
	}
}

func TestTC_ADMIN_704_SuspendAdminOrSelfIsInvalidState(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	if _, err := f.svc.SuspendUser(ctx, f.admin, f.admin.UserID, "spam", 7); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("self: err = %v", err)
	}
	if _, err := f.svc.SuspendUser(ctx, f.admin, f.otherAdmin, "spam", 7); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("admin account: err = %v", err)
	}
	for _, c := range f.users.Calls() {
		if c.Method == "Suspend" {
			t.Fatal("an admin account must not reach SuspendUser")
		}
	}
	if len(f.logs.Entries) != 0 {
		t.Fatal("a refused action must not be logged")
	}
}

func TestTC_ADMIN_704_SuspendErrorsAreNotLogged(t *testing.T) {
	for _, e := range []error{domain.ErrNotFound, domain.ErrInvalidState, domain.ErrUnavailable, domain.ErrForbidden} {
		f := newFixture(t)
		f.users.Err["Suspend"] = e
		if _, err := f.svc.SuspendUser(context.Background(), f.admin, f.seeker, "spam", 7); !errors.Is(err, e) {
			t.Fatalf("err = %v, want %v", err, e)
		}
		if len(f.logs.Entries) != 0 {
			t.Fatalf("%v: a failed action must not be logged", e)
		}
	}
	f := newFixture(t)
	if _, err := f.svc.SuspendUser(context.Background(), f.admin, uuid.Must(uuid.NewV7()), "spam", 7); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown user: err = %v", err)
	}
}

func TestTC_ADMIN_704_DeletedAccountIsNotFound(t *testing.T) {
	f := newFixture(t)
	u := f.users.Accounts[f.seeker]
	at := now
	u.DeletedAt = &at
	f.users.Accounts[f.seeker] = u
	ctx := context.Background()
	if _, err := f.svc.SuspendUser(ctx, f.admin, f.seeker, "spam", 7); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("suspend: %v", err)
	}
	if _, err := f.svc.BanUser(ctx, f.admin, f.seeker, "spam"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("ban: %v", err)
	}
	if _, err := f.svc.RestoreUser(ctx, f.admin, f.seeker); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("restore: %v", err)
	}
	if _, err := f.svc.DeleteUser(ctx, f.admin, f.seeker); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("delete: %v", err)
	}
}

func TestTC_ADMIN_704_LogFailureIsInternalError(t *testing.T) {
	f := newFixture(t)
	f.logs.Err = errors.New("db down")
	_, err := f.svc.SuspendUser(context.Background(), f.admin, f.seeker, "spam", 7)
	if err == nil {
		t.Fatal("a log insert failure after a successful action must fail the request")
	}
	for _, e := range []error{domain.ErrNotFound, domain.ErrInvalidState, domain.ErrUnavailable, domain.ErrForbidden, domain.ErrInvalidArgument, domain.ErrRoleNotAllowed} {
		if errors.Is(err, e) {
			t.Fatalf("err = %v must be an internal error, not %v", err, e)
		}
	}
	if f.users.Accounts[f.seeker].Status != "suspended" {
		t.Fatal("the action is not rolled back")
	}
}

func TestTC_ADMIN_705_BanIsLogged(t *testing.T) {
	f := newFixture(t)
	if _, err := f.svc.BanUser(context.Background(), f.admin, f.seeker, "Fraudulent activity"); err != nil {
		t.Fatal(err)
	}
	l := lastLog(t, f)
	wantLog(t, l, f.admin.UserID, domain.ActionBan, domain.EntityUser, f.seeker)
	if l.OldValue["status"] != "active" || l.NewValue["status"] != "banned" || *l.Note != "Fraudulent activity" {
		t.Fatalf("log = %+v", l)
	}
	_, err := f.svc.BanUser(context.Background(), f.admin, f.seeker, "")
	wantField(t, err, "reason", domain.CodeRequired)
}

func TestTC_ADMIN_706_RestoreIsLogged(t *testing.T) {
	f := newFixture(t)
	if _, err := f.svc.RestoreUser(context.Background(), f.admin, f.banned); err != nil {
		t.Fatal(err)
	}
	l := lastLog(t, f)
	wantLog(t, l, f.admin.UserID, domain.ActionRestore, domain.EntityUser, f.banned)
	if l.OldValue["status"] != "banned" || l.NewValue["status"] != "active" || l.Note != nil {
		t.Fatalf("log = %+v", l)
	}
	f = newFixture(t)
	f.users.Err["Restore"] = domain.ErrInvalidState
	if _, err := f.svc.RestoreUser(context.Background(), f.admin, f.seeker); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("restore of an active account: %v", err)
	}
}

func TestTC_ADMIN_707_DeleteIsLogged(t *testing.T) {
	f := newFixture(t)
	u, err := f.svc.DeleteUser(context.Background(), f.admin, f.seeker)
	if err != nil || u.DeletedAt == nil {
		t.Fatalf("u = %+v err = %v", u, err)
	}
	l := lastLog(t, f)
	wantLog(t, l, f.admin.UserID, domain.ActionDelete, domain.EntityUser, f.seeker)
	if l.OldValue["status"] != "active" || l.NewValue["deleted_at"] == nil {
		t.Fatalf("log = %+v", l)
	}
	if _, err := f.svc.DeleteUser(context.Background(), f.admin, f.otherAdmin); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("delete of an admin: %v", err)
	}
}

func TestTC_ADMIN_708_ListPendingOrganizations(t *testing.T) {
	f := newFixture(t)
	f.orgs.Total = 21
	p, err := f.svc.ListPendingOrganizations(context.Background(), f.admin, "campus", domain.PageRequest{Page: 2, PerPage: 10})
	if err != nil {
		t.Fatal(err)
	}
	c := f.orgs.Calls()[0]
	if c.Method != "ListPending" || c.Filter != "campus" || c.Offset != 10 || c.Limit != 10 || c.AdminID != f.admin.UserID {
		t.Fatalf("call = %+v", c)
	}
	if p.Meta != (domain.PageMeta{Page: 2, PerPage: 10, Total: 21, TotalPages: 3}) || len(p.Items) != 1 {
		t.Fatalf("page = %+v", p)
	}
}

func TestTC_ADMIN_709_VerifyIsLogged(t *testing.T) {
	f := newFixture(t)
	note := "  Documents verified "
	o, err := f.svc.VerifyOrganization(context.Background(), f.admin, f.org, &note)
	if err != nil || o.VerificationStatus != "verified" {
		t.Fatalf("o = %+v err = %v", o, err)
	}
	c := f.orgs.Calls()[0]
	if c.Action != string(domain.ReviewVerify) || c.Reason != "Documents verified" {
		t.Fatalf("call = %+v", c)
	}
	l := lastLog(t, f)
	wantLog(t, l, f.admin.UserID, domain.ActionVerify, domain.EntityOrganization, f.org)
	if l.OldValue["verification_status"] != "pending" || l.NewValue["verification_status"] != "verified" || *l.Note != "Documents verified" {
		t.Fatalf("log = %+v", l)
	}
}

func TestTC_ADMIN_709_VerifyWithoutNote(t *testing.T) {
	f := newFixture(t)
	blank := "   "
	if _, err := f.svc.VerifyOrganization(context.Background(), f.admin, f.org, &blank); err != nil {
		t.Fatal(err)
	}
	if l := lastLog(t, f); l.Note != nil {
		t.Fatalf("a blank note is stored as null, got %q", *l.Note)
	}
	long := strings.Repeat("n", 501)
	_, err := f.svc.VerifyOrganization(context.Background(), f.admin, f.org, &long)
	wantField(t, err, "note", domain.CodeTooLong)
}

func TestTC_ADMIN_709_VerifyErrors(t *testing.T) {
	for _, e := range []error{domain.ErrNotFound, domain.ErrInvalidState, domain.ErrUnavailable} {
		f := newFixture(t)
		f.orgs.Err["Review"] = e
		if _, err := f.svc.VerifyOrganization(context.Background(), f.admin, f.org, nil); !errors.Is(err, e) {
			t.Fatalf("err = %v, want %v", err, e)
		}
		if len(f.logs.Entries) != 0 {
			t.Fatal("a failed review must not be logged")
		}
	}
}

func TestTC_ADMIN_710_RejectIsLogged(t *testing.T) {
	f := newFixture(t)
	if _, err := f.svc.RejectOrganization(context.Background(), f.admin, f.org, "Invalid business registration"); err != nil {
		t.Fatal(err)
	}
	c := f.orgs.Calls()[0]
	if c.Action != string(domain.ReviewReject) || c.Reason != "Invalid business registration" {
		t.Fatalf("call = %+v", c)
	}
	l := lastLog(t, f)
	wantLog(t, l, f.admin.UserID, domain.ActionReject, domain.EntityOrganization, f.org)
	if l.NewValue["verification_status"] != "rejected" || *l.Note != "Invalid business registration" {
		t.Fatalf("log = %+v", l)
	}
	_, err := f.svc.RejectOrganization(context.Background(), f.admin, f.org, " ")
	wantField(t, err, "reason", domain.CodeRequired)
}

func TestTC_ADMIN_711_ListJobs(t *testing.T) {
	f := newFixture(t)
	f.jobs.Total = 101
	org := f.org
	p, err := f.svc.ListJobs(context.Background(), f.admin, "flagged", &org, domain.PageRequest{Page: 2, PerPage: 100})
	if err != nil {
		t.Fatal(err)
	}
	c := f.jobs.Calls()[0]
	if c.Filter != "flagged" || c.ID != org || c.Offset != 100 || c.Limit != 100 {
		t.Fatalf("call = %+v", c)
	}
	if p.Meta.TotalPages != 2 || p.Meta.Total != 101 {
		t.Fatalf("meta = %+v", p.Meta)
	}
}

func TestTC_ADMIN_712_ApproveIsLogged(t *testing.T) {
	f := newFixture(t)
	j, err := f.svc.ApproveJob(context.Background(), f.admin, f.job)
	if err != nil || j.ModerationStatus != "approved" {
		t.Fatalf("j = %+v err = %v", j, err)
	}
	if c := f.jobs.Calls()[0]; c.Action != string(domain.JobApprove) || c.AdminID != f.admin.UserID {
		t.Fatalf("call = %+v", c)
	}
	l := lastLog(t, f)
	wantLog(t, l, f.admin.UserID, domain.ActionApprove, domain.EntityJob, f.job)
	if l.OldValue["moderation_status"] != "pending" || l.NewValue["moderation_status"] != "approved" || l.Note != nil {
		t.Fatalf("log = %+v", l)
	}
	f = newFixture(t)
	f.jobs.Err["Moderate"] = domain.ErrInvalidState
	if _, err := f.svc.ApproveJob(context.Background(), f.admin, f.job); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("err = %v", err)
	}
	if len(f.logs.Entries) != 0 {
		t.Fatal("a refused approval must not be logged")
	}
}

func TestTC_ADMIN_713_RemoveIsLoggedAsReject(t *testing.T) {
	f := newFixture(t)
	j, err := f.svc.RemoveJob(context.Background(), f.admin, f.job, domain.JobRemove, " Spam content ", true)
	if err != nil || j.ModerationStatus != "rejected" {
		t.Fatalf("j = %+v err = %v", j, err)
	}
	c := f.jobs.Calls()[0]
	if c.Action != string(domain.JobRemove) || c.Reason != "Spam content" || !c.Notify {
		t.Fatalf("call = %+v", c)
	}
	l := lastLog(t, f)
	wantLog(t, l, f.admin.UserID, domain.ActionReject, domain.EntityJob, f.job)
	if l.OldValue["moderation_status"] != "pending" || l.NewValue["moderation_status"] != "rejected" || *l.Note != "Spam content" {
		t.Fatalf("log = %+v", l)
	}
}

func TestTC_ADMIN_713_FlagIsLoggedAsFlag(t *testing.T) {
	f := newFixture(t)
	if _, err := f.svc.RemoveJob(context.Background(), f.admin, f.job, domain.JobFlag, "check salary", false); err != nil {
		t.Fatal(err)
	}
	if c := f.jobs.Calls()[0]; c.Action != string(domain.JobFlag) || c.Notify {
		t.Fatalf("call = %+v", c)
	}
	l := lastLog(t, f)
	wantLog(t, l, f.admin.UserID, domain.ActionFlag, domain.EntityJob, f.job)
	if l.OldValue["moderation_status"] != "pending" || l.NewValue["moderation_status"] != "flagged" {
		t.Fatalf("log = %+v", l)
	}
}

func TestTC_ADMIN_713_RemoveValidation(t *testing.T) {
	f := newFixture(t)
	_, err := f.svc.RemoveJob(context.Background(), f.admin, f.job, domain.JobRemove, "  ", true)
	wantField(t, err, "reason", domain.CodeRequired)
	_, err = f.svc.RemoveJob(context.Background(), f.admin, f.job, domain.JobApprove, "spam", true)
	wantField(t, err, "action", domain.CodeInvalid)
	if len(f.jobs.Calls()) != 0 {
		t.Fatal("an invalid request must not reach Job")
	}
	f.jobs.Err["Moderate"] = domain.ErrInvalidState
	if _, err := f.svc.RemoveJob(context.Background(), f.admin, f.job, domain.JobRemove, "spam", true); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("rejected job: %v", err)
	}
}

func TestTC_ADMIN_721_ListLogsFilters(t *testing.T) {
	f := newFixture(t)
	f.logs.Total = 3
	adminID, entityID := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	flt := domain.LogFilter{AdminID: &adminID, Action: "flag", EntityType: "job", EntityID: &entityID}
	p, err := f.svc.ListLogs(context.Background(), f.admin, flt, domain.PageRequest{Page: 2, PerPage: 2})
	if err != nil {
		t.Fatal(err)
	}
	if f.logs.Listed.Filter != flt || f.logs.Listed.Offset != 2 || f.logs.Listed.Limit != 2 {
		t.Fatalf("listed = %+v", f.logs.Listed)
	}
	if p.Meta != (domain.PageMeta{Page: 2, PerPage: 2, Total: 3, TotalPages: 2}) {
		t.Fatalf("meta = %+v", p.Meta)
	}
}

// TestTC_ADMIN_721_ActionSurvivesCancelledCaller: a caller that goes away
// does not cancel the owning service's mutation, which runs on a live
// context bounded by a timeout, and the action is still logged (ADR-0029
// §7).
func TestTC_ADMIN_721_ActionSurvivesCancelledCaller(t *testing.T) {
	cases := map[string]struct {
		calls func(f *fixture) []moderationtest.Call
		act   func(ctx context.Context, f *fixture) error
	}{
		"suspend": {func(f *fixture) []moderationtest.Call { return f.users.Calls() }, func(ctx context.Context, f *fixture) error {
			_, err := f.svc.SuspendUser(ctx, f.admin, f.seeker, "spam", 7)
			return err
		}},
		"ban": {func(f *fixture) []moderationtest.Call { return f.users.Calls() }, func(ctx context.Context, f *fixture) error {
			_, err := f.svc.BanUser(ctx, f.admin, f.seeker, "fraud")
			return err
		}},
		"restore": {func(f *fixture) []moderationtest.Call { return f.users.Calls() }, func(ctx context.Context, f *fixture) error {
			_, err := f.svc.RestoreUser(ctx, f.admin, f.banned)
			return err
		}},
		"delete": {func(f *fixture) []moderationtest.Call { return f.users.Calls() }, func(ctx context.Context, f *fixture) error {
			_, err := f.svc.DeleteUser(ctx, f.admin, f.seeker)
			return err
		}},
		"verify": {func(f *fixture) []moderationtest.Call { return f.orgs.Calls() }, func(ctx context.Context, f *fixture) error {
			_, err := f.svc.VerifyOrganization(ctx, f.admin, f.org, nil)
			return err
		}},
		"reject": {func(f *fixture) []moderationtest.Call { return f.orgs.Calls() }, func(ctx context.Context, f *fixture) error {
			_, err := f.svc.RejectOrganization(ctx, f.admin, f.org, "invalid")
			return err
		}},
		"approve": {func(f *fixture) []moderationtest.Call { return f.jobs.Calls() }, func(ctx context.Context, f *fixture) error {
			_, err := f.svc.ApproveJob(ctx, f.admin, f.job)
			return err
		}},
		"remove": {func(f *fixture) []moderationtest.Call { return f.jobs.Calls() }, func(ctx context.Context, f *fixture) error {
			_, err := f.svc.RemoveJob(ctx, f.admin, f.job, domain.JobRemove, "spam", true)
			return err
		}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if err := c.act(ctx, f); err != nil {
				t.Fatal(err)
			}
			calls := c.calls(f)
			m := calls[len(calls)-1]
			if m.CtxErr != nil || !m.Deadline {
				t.Fatalf("%s ran on a context with err %v, deadline %v; want a live context with a deadline", m.Method, m.CtxErr, m.Deadline)
			}
			lastLog(t, f)
		})
	}
}
