package moderation_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

func strOf(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

func wantTarget(t *testing.T, name string, got domain.ReportTarget, label, ref *string, resolution string) {
	t.Helper()
	if strOf(got.Label) != strOf(label) || strOf(got.Ref) != strOf(ref) || got.Resolution != resolution {
		t.Fatalf("%s: target = {label %s, ref %s, %s}, want {label %s, ref %s, %s}",
			name, strOf(got.Label), strOf(got.Ref), got.Resolution, strOf(label), strOf(ref), resolution)
	}
}

func newID() uuid.UUID { return uuid.Must(uuid.NewV7()) }

// targetFixture stores one report per kind of target and returns the
// report ids by name.
func targetFixture(t *testing.T, f *fixture) map[string]uuid.UUID {
	t.Helper()
	listed, hidden, goneJob := newID(), newID(), newID()
	org, goneOrg := newID(), newID()
	named, unnamed, goneUser := newID(), newID(), newID()
	f.targets.Jobs[listed] = domain.JobSummary{ID: listed, Title: "Backend Intern", Slug: "backend-intern-acme", Listed: true, Visibility: domain.JobVisibilityPublic}
	f.targets.Jobs[hidden] = domain.JobSummary{ID: hidden, Title: "Hidden Intern", Slug: "hidden-intern-acme", Listed: false, Visibility: domain.JobVisibilityPublic}
	f.targets.Orgs[org] = domain.OrganizationSummary{ID: org, Name: "Acme", Slug: "acme"}
	f.targets.Users[named] = domain.UserSummary{ID: named, FullName: "Sari Dewi"}
	f.targets.Users[unnamed] = domain.UserSummary{ID: unnamed}
	ids := map[string]uuid.UUID{}
	for i, c := range []struct {
		name, typ string
		target    uuid.UUID
	}{
		{"listed job", domain.TargetJob, listed},
		{"hidden job", domain.TargetJob, hidden},
		{"deleted job", domain.TargetJob, goneJob},
		{"second report on the listed job", domain.TargetJob, listed},
		{"organization", domain.TargetOrganization, org},
		{"deleted organization", domain.TargetOrganization, goneOrg},
		{"named user", domain.TargetUser, named},
		{"user without a name", domain.TargetUser, unnamed},
		{"user without a profile", domain.TargetUser, goneUser},
		{"message", domain.TargetMessage, newID()},
		{"company review", domain.TargetCompanyReview, newID()},
	} {
		r := pendingReport(f, c.typ, c.target, domain.ReportPending)
		r.CreatedAt = r.CreatedAt.Add(time.Duration(i) * time.Second)
		f.reports.Put(r)
		ids[c.name] = r.ID
	}
	return ids
}

// TestTC_UX_602_ReportTargetsResolved (H-11, FR-714): every listed report
// carries its target's label and link, read from the owning service and
// never from the reporter; deleted targets are "missing", message and
// company review targets are "generic" and are not looked up.
func TestTC_UX_602_ReportTargetsResolved(t *testing.T) {
	f := newFixture(t)
	ids := targetFixture(t, f)
	res, err := f.svc.ListReports(context.Background(), f.admin, domain.ReportFilter{}, domain.PageRequest{Page: 1, PerPage: 50})
	if err != nil {
		t.Fatal(err)
	}
	byID := map[uuid.UUID]domain.ReportView{}
	for _, v := range res.Items {
		byID[v.ID] = v
	}
	if len(byID) != len(ids) {
		t.Fatalf("listed %d reports, want %d", len(byID), len(ids))
	}
	get := func(name string) domain.ReportView { return byID[ids[name]] }
	wantTarget(t, "listed job", get("listed job").Target, ptr("Backend Intern"), ptr("/jobs/backend-intern-acme"), domain.TargetResolved)
	wantTarget(t, "second report", get("second report on the listed job").Target, ptr("Backend Intern"), ptr("/jobs/backend-intern-acme"), domain.TargetResolved)
	// A job that is not publicly listed has no public page to link to.
	wantTarget(t, "hidden job", get("hidden job").Target, ptr("Hidden Intern"), nil, domain.TargetResolved)
	wantTarget(t, "deleted job", get("deleted job").Target, nil, nil, domain.TargetMissing)
	wantTarget(t, "organization", get("organization").Target, ptr("Acme"), ptr("/organizations/acme"), domain.TargetResolved)
	wantTarget(t, "deleted organization", get("deleted organization").Target, nil, nil, domain.TargetMissing)
	named := get("named user")
	wantTarget(t, "named user", named.Target, ptr("Sari Dewi"), ptr("/admin/users/"+named.TargetID.String()), domain.TargetResolved)
	unnamed := get("user without a name")
	wantTarget(t, "user without a name", unnamed.Target, nil, ptr("/admin/users/"+unnamed.TargetID.String()), domain.TargetResolved)
	gone := get("user without a profile")
	wantTarget(t, "user without a profile", gone.Target, nil, ptr("/admin/users/"+gone.TargetID.String()), domain.TargetMissing)
	wantTarget(t, "message", get("message").Target, nil, nil, domain.TargetGeneric)
	wantTarget(t, "company review", get("company review").Target, nil, nil, domain.TargetGeneric)

	// One batch call per looked-up type, each id once.
	for m, want := range map[string]int{"JobSummaries": 3, "OrganizationSummaries": 2, "UserSummaries": 3} {
		calls := f.targets.Calls(m)
		if len(calls) != 1 || len(calls[0]) != want {
			t.Fatalf("%s calls = %v, want one call with %d distinct ids", m, calls, want)
		}
		seen := map[uuid.UUID]bool{}
		for _, id := range calls[0] {
			if seen[id] {
				t.Fatalf("%s asked %s twice", m, id)
			}
			seen[id] = true
		}
	}
	if f.targets.CallCount() != 3 {
		t.Fatalf("calls = %d, want 3 (messages and company reviews are not looked up)", f.targets.CallCount())
	}
}

// TestTC_UX_602_CampusOnlyJobTargetHasNoPublicLink (H-11, API.md §10.5): a
// listed campus_only job has no public page (Job answers 404 to anyone
// but its campus's verified students), so it is labelled without a link.
func TestTC_UX_602_CampusOnlyJobTargetHasNoPublicLink(t *testing.T) {
	f := newFixture(t)
	campus, public := newID(), newID()
	f.targets.Jobs[campus] = domain.JobSummary{ID: campus, Title: "Campus Intern", Slug: "campus-intern", Listed: true, Visibility: "campus_only"}
	f.targets.Jobs[public] = domain.JobSummary{ID: public, Title: "Public Intern", Slug: "public-intern", Listed: true, Visibility: domain.JobVisibilityPublic}
	rc := pendingReport(f, domain.TargetJob, campus, domain.ReportPending)
	rp := pendingReport(f, domain.TargetJob, public, domain.ReportPending)
	res, err := f.svc.ListReports(context.Background(), f.admin, domain.ReportFilter{}, domain.PageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	byID := map[uuid.UUID]domain.ReportView{}
	for _, v := range res.Items {
		byID[v.ID] = v
	}
	wantTarget(t, "campus-only job", byID[rc.ID].Target, ptr("Campus Intern"), nil, domain.TargetResolved)
	wantTarget(t, "public job", byID[rp.ID].Target, ptr("Public Intern"), ptr("/jobs/public-intern"), domain.TargetResolved)
}

// TestTC_UX_602_ReportTargetsSkipUnusedLookups: a page without a target
// type makes no call for that type, and an empty page makes none.
func TestTC_UX_602_ReportTargetsSkipUnusedLookups(t *testing.T) {
	f := newFixture(t)
	if _, err := f.svc.ListReports(context.Background(), f.admin, domain.ReportFilter{}, domain.PageRequest{}); err != nil {
		t.Fatal(err)
	}
	if n := f.targets.CallCount(); n != 0 {
		t.Fatalf("empty page made %d lookups", n)
	}
	pendingReport(f, domain.TargetMessage, newID(), domain.ReportPending)
	res, err := f.svc.ListReports(context.Background(), f.admin, domain.ReportFilter{}, domain.PageRequest{})
	if err != nil || len(res.Items) != 1 {
		t.Fatalf("list = %+v %v", res, err)
	}
	if n := f.targets.CallCount(); n != 0 {
		t.Fatalf("a message-only page made %d lookups", n)
	}
	wantTarget(t, "message", res.Items[0].Target, nil, nil, domain.TargetGeneric)
}

// TestTC_UX_602_ReportTargetsUnavailable: a failing lookup does not fail
// the list; only the rows of that service are "unavailable".
func TestTC_UX_602_ReportTargetsUnavailable(t *testing.T) {
	f := newFixture(t)
	ids := targetFixture(t, f)
	f.targets.Err["JobSummaries"] = domain.ErrUnavailable
	f.targets.Err["UserSummaries"] = errors.New("boom")
	res, err := f.svc.ListReports(context.Background(), f.admin, domain.ReportFilter{}, domain.PageRequest{Page: 1, PerPage: 50})
	if err != nil {
		t.Fatalf("a failed lookup must not fail the list: %v", err)
	}
	byID := map[uuid.UUID]domain.ReportView{}
	for _, v := range res.Items {
		byID[v.ID] = v
	}
	for _, name := range []string{"listed job", "hidden job", "deleted job"} {
		wantTarget(t, name, byID[ids[name]].Target, nil, nil, domain.TargetUnavailable)
	}
	u := byID[ids["named user"]]
	// The admin account view does not depend on User, so the link stays.
	wantTarget(t, "named user", u.Target, nil, ptr("/admin/users/"+u.TargetID.String()), domain.TargetUnavailable)
	wantTarget(t, "organization", byID[ids["organization"]].Target, ptr("Acme"), ptr("/organizations/acme"), domain.TargetResolved)
	wantTarget(t, "message", byID[ids["message"]].Target, nil, nil, domain.TargetGeneric)
}

// TestTC_UX_602_ResolveReportCarriesTarget (FR-715): the report returned
// after a decision carries its target like the list.
func TestTC_UX_602_ResolveReportCarriesTarget(t *testing.T) {
	f := newFixture(t)
	f.targets.Jobs[f.job] = domain.JobSummary{ID: f.job, Title: "Intern", Slug: "intern-acme", Listed: true, Visibility: domain.JobVisibilityPublic}
	r := pendingReport(f, domain.TargetJob, f.job, domain.ReportPending)
	got, err := f.svc.ResolveReport(context.Background(), f.admin, r.ID, moderation.ResolveInput{Action: domain.ReportWarn})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.ReportResolved {
		t.Fatalf("status = %s", got.Status)
	}
	wantTarget(t, "resolved report", got.Target, ptr("Intern"), ptr("/jobs/intern-acme"), domain.TargetResolved)

	// A lookup failure after the decision still answers the decision.
	f.targets.Err["JobSummaries"] = domain.ErrUnavailable
	r2 := pendingReport(f, domain.TargetJob, f.job, domain.ReportPending)
	got, err = f.svc.ResolveReport(context.Background(), f.admin, r2.ID, moderation.ResolveInput{Action: domain.ReportDismiss})
	if err != nil || got.Status != domain.ReportDismissed {
		t.Fatalf("dismiss with Job down = %+v, %v", got.Report, err)
	}
	wantTarget(t, "dismissed report", got.Target, nil, nil, domain.TargetUnavailable)
}

// TestTC_UX_602_ReportTargetsAdminOnly: a non-admin never reaches the
// target lookups (ADR-0029 §1).
func TestTC_UX_602_ReportTargetsAdminOnly(t *testing.T) {
	f := newFixture(t)
	targetFixture(t, f)
	for _, a := range roles() {
		if _, err := f.svc.ListReports(context.Background(), a, domain.ReportFilter{}, domain.PageRequest{}); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("%q: err = %v, want ErrRoleNotAllowed", a.Role, err)
		}
	}
	if n := f.targets.CallCount(); n != 0 {
		t.Fatalf("refused calls made %d lookups", n)
	}
}

// storeLogs puts entries by admins into the fake log store.
func storeLogs(f *fixture, admins ...uuid.UUID) {
	f.logs.Stored = nil
	for _, id := range admins {
		f.logs.Stored = append(f.logs.Stored, domain.LogEntry{
			ID: newID(), AdminID: id, Action: domain.ActionBan, EntityType: domain.EntityUser, EntityID: newID(), CreatedAt: now,
		})
	}
	f.logs.Total = int64(len(admins))
}

func getCalls(f *fixture) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range f.users.Calls() {
		if c.Method == "Get" {
			out = append(out, c.ID)
		}
	}
	return out
}

// TestTC_UX_604_LogActorEmailMasked (campus-admin-08, FR-721): each entry
// carries the acting admin's masked email, read once per admin of the
// page; an admin Auth does not know has none.
func TestTC_UX_604_LogActorEmailMasked(t *testing.T) {
	f := newFixture(t)
	unknown := newID()
	storeLogs(f, f.admin.UserID, f.otherAdmin, f.admin.UserID, unknown)
	res, err := f.svc.ListLogs(context.Background(), f.admin, domain.LogFilter{}, domain.PageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"m***@example.com", "a***@example.com", "m***@example.com", "<nil>"}
	for i, e := range res.Items {
		if strOf(e.ActorEmail) != want[i] {
			t.Fatalf("entry %d actor_email = %s, want %s", i, strOf(e.ActorEmail), want[i])
		}
	}
	gets := getCalls(f)
	if len(gets) != 3 || !slices.Contains(gets, f.admin.UserID) || !slices.Contains(gets, f.otherAdmin) || !slices.Contains(gets, unknown) {
		t.Fatalf("Auth GetUser calls = %v, want one per distinct admin", gets)
	}
	for _, c := range f.users.Calls() {
		if c.AdminID != f.admin.UserID {
			t.Fatalf("lookup made for %s, want the acting admin %s", c.AdminID, f.admin.UserID)
		}
	}
}

// TestTC_UX_604_LogActorEmailAuthDown: Auth not answering leaves the
// emails null and still lists the entries.
func TestTC_UX_604_LogActorEmailAuthDown(t *testing.T) {
	f := newFixture(t)
	storeLogs(f, f.otherAdmin)
	f.users.Err["Get"] = domain.ErrUnavailable
	res, err := f.svc.ListLogs(context.Background(), f.admin, domain.LogFilter{}, domain.PageRequest{})
	if err != nil || len(res.Items) != 1 || res.Items[0].ActorEmail != nil {
		t.Fatalf("list = %+v, %v; want the entry with a null actor_email", res.Items, err)
	}
}

// TestTC_UX_604_LogFilterByAdminEmail (campus-admin-08): the admin email
// is resolved through Auth (role admin) to the admin id, ignoring case; no
// such admin is an empty page without a store query; Auth not answering is
// ErrUnavailable.
func TestTC_UX_604_LogFilterByAdminEmail(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	storeLogs(f, f.otherAdmin)
	res, err := f.svc.ListLogs(ctx, f.admin, domain.LogFilter{AdminEmail: "  A@Example.com "}, domain.PageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.logs.Listed.Filter.AdminID; got == nil || *got != f.otherAdmin {
		t.Fatalf("store filter admin = %v, want %s", got, f.otherAdmin)
	}
	if f.logs.Listed.Filter.AdminEmail != "" {
		t.Fatalf("the store must not see the email: %+v", f.logs.Listed.Filter)
	}
	var asked []any
	for _, c := range f.users.Calls() {
		if c.Method == "List" {
			asked = append(asked, c.Filter)
		}
	}
	if len(asked) != 1 {
		t.Fatalf("Auth GetAllUsers calls = %v, want one", asked)
	}
	if flt, ok := asked[0].(domain.UserFilter); !ok || flt.Role != domain.RoleAdmin || flt.Query != "a@example.com" {
		t.Fatalf("Auth filter = %+v, want role admin and the trimmed, lower-cased email", asked[0])
	}
	if len(res.Items) != 1 || strOf(res.Items[0].ActorEmail) != "a***@example.com" {
		t.Fatalf("items = %+v", res.Items)
	}

	// A seeker's email, or an unknown one, matches no admin: empty page.
	for _, email := range []string{"s@example.com", "nobody@example.com", "example.com"} {
		f.logs.Listed.Filter = domain.LogFilter{Action: "untouched"}
		res, err := f.svc.ListLogs(ctx, f.admin, domain.LogFilter{AdminEmail: email}, domain.PageRequest{})
		if err != nil || len(res.Items) != 0 || res.Meta.Total != 0 || res.Meta.Page != 1 {
			t.Fatalf("%s: %+v %v, want an empty first page", email, res, err)
		}
		if f.logs.Listed.Filter.Action != "untouched" {
			t.Fatalf("%s: the store was queried", email)
		}
	}

	// admin_id and admin_email must both match.
	other := newID()
	f.logs.Listed.Filter = domain.LogFilter{Action: "untouched"}
	res, err = f.svc.ListLogs(ctx, f.admin, domain.LogFilter{AdminEmail: "a@example.com", AdminID: &other}, domain.PageRequest{})
	if err != nil || len(res.Items) != 0 || f.logs.Listed.Filter.Action != "untouched" {
		t.Fatalf("mismatching admin_id: %+v %v", res, err)
	}

	f.users.Err["List"] = domain.ErrUnavailable
	if _, err := f.svc.ListLogs(ctx, f.admin, domain.LogFilter{AdminEmail: "a@example.com"}, domain.PageRequest{}); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("Auth down = %v, want ErrUnavailable", err)
	}
}

// TestTC_UX_604_LogFilterFindsDeletedAdmin (campus-admin-08): a removed
// admin's entries keep their masked email, so filtering by that admin's
// full email finds them too. Auth GetAllUsers leaves soft-deleted accounts
// out unless asked for status "deleted", which is asked only when no live
// admin has the email.
func TestTC_UX_604_LogFilterFindsDeletedAdmin(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	gone := newID()
	at := now.Add(-time.Hour)
	f.users.Accounts[gone] = domain.User{ID: gone, Email: "gone@example.com", Role: domain.RoleAdmin, Status: "active", DeletedAt: &at}
	storeLogs(f, gone)
	res, err := f.svc.ListLogs(ctx, f.admin, domain.LogFilter{AdminEmail: "Gone@Example.com"}, domain.PageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.logs.Listed.Filter.AdminID; got == nil || *got != gone {
		t.Fatalf("store filter admin = %v, want the deleted admin %s", got, gone)
	}
	if len(res.Items) != 1 || strOf(res.Items[0].ActorEmail) != "g***@example.com" {
		t.Fatalf("items = %+v", res.Items)
	}
	var statuses []string
	for _, c := range f.users.Calls() {
		if c.Method == "List" {
			statuses = append(statuses, c.Filter.(domain.UserFilter).Status)
		}
	}
	if !slices.Equal(statuses, []string{"", "deleted"}) {
		t.Fatalf("Auth GetAllUsers statuses = %q, want live accounts first, then deleted ones", statuses)
	}
}

// TestTC_UX_604_LogFilterLongAdminEmail: the contract accepts an email of
// up to 254 characters, while Auth GetAllUsers takes a query of at most 100
// (API.md §10.2). A longer email is searched by its first 100 characters,
// which every account with that email contains, and still matched in full.
func TestTC_UX_604_LogFilterLongAdminEmail(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	long := newID()
	email := strings.Repeat("a", 140) + "@example.com"
	f.users.Accounts[long] = domain.User{ID: long, Email: email, Role: domain.RoleAdmin, Status: "active"}
	storeLogs(f, long)
	res, err := f.svc.ListLogs(ctx, f.admin, domain.LogFilter{AdminEmail: email}, domain.PageRequest{})
	if err != nil {
		t.Fatalf("a contract-valid email of %d characters: %v", len(email), err)
	}
	if got := f.logs.Listed.Filter.AdminID; got == nil || *got != long {
		t.Fatalf("store filter admin = %v, want %s", got, long)
	}
	if len(res.Items) != 1 {
		t.Fatalf("items = %+v", res.Items)
	}
	for _, c := range f.users.Calls() {
		if c.Method != "List" {
			continue
		}
		q := c.Filter.(domain.UserFilter).Query
		if utf8.RuneCountInString(q) > 100 || !strings.Contains(email, q) {
			t.Fatalf("Auth query = %q (%d runes), want at most 100 runes of the email", q, utf8.RuneCountInString(q))
		}
	}
}

// TestTC_UX_604_LogsAdminOnly: a non-admin reaches neither Auth nor the
// store.
func TestTC_UX_604_LogsAdminOnly(t *testing.T) {
	f := newFixture(t)
	storeLogs(f, f.otherAdmin)
	for _, a := range roles() {
		if _, err := f.svc.ListLogs(context.Background(), a, domain.LogFilter{AdminEmail: "a@example.com"}, domain.PageRequest{}); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("%q: err = %v", a.Role, err)
		}
	}
	if n := len(f.users.Calls()); n != 0 {
		t.Fatalf("refused calls reached Auth %d times", n)
	}
}
