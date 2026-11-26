package httptransport_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// u6AdminCalls are the admin operations whose answers changed in U6.
func u6AdminCalls(id string) []struct{ method, path, body string } {
	return []struct{ method, path, body string }{
		{http.MethodGet, "/admin/reports", ""},
		{http.MethodPost, "/admin/reports/" + id + "/resolve", `{"action":"dismiss"}`},
		{http.MethodGet, "/admin/jobs", ""},
		{http.MethodGet, "/admin/moderation-logs?admin_email=admin%40example.com", ""},
	}
}

// TestTC_UX_602_U6NonAdminIsForbidden (Q2 IDOR): the changed endpoints are
// 403 ROLE_NOT_ALLOWED for every other role and 401 without a token, and a
// refused call reaches no other service.
func TestTC_UX_602_U6NonAdminIsForbidden(t *testing.T) {
	e := newEnv(t)
	r, err := e.reports.Create(t.Context(), domain.NewReport{ReporterID: e.seeker, TargetType: "job", TargetID: e.job, Reason: "spam"})
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"seeker", "employer", "campus"} {
		tok := e.token(role, uuid.Must(uuid.NewV7()))
		for _, c := range u6AdminCalls(r.ID.String()) {
			code, rep := e.do(t, c.method, c.path, tok, c.body)
			if code != http.StatusForbidden || rep.Error.Code != "ROLE_NOT_ALLOWED" {
				t.Errorf("%s %s %s = %d %s, want 403 ROLE_NOT_ALLOWED", role, c.method, c.path, code, rep.Error.Code)
			}
		}
	}
	for _, c := range u6AdminCalls(r.ID.String()) {
		if code, rep := e.do(t, c.method, c.path, "", c.body); code != http.StatusUnauthorized || rep.Error.Code != "UNAUTHORIZED" {
			t.Errorf("%s %s without token = %d %s, want 401", c.method, c.path, code, rep.Error.Code)
		}
	}
	if n := e.targets.CallCount() + len(e.users.Calls()) + len(e.jobs.Calls()); n != 0 {
		t.Fatalf("refused calls made %d lookups", n)
	}
	if got, _ := e.reports.Get(t.Context(), r.ID); got.Status != domain.ReportPending {
		t.Fatalf("a refused resolve changed the report: %s", got.Status)
	}
}

// TestTC_UX_602_ReportTargetsHTTP (H-11, FR-714): the report rows carry
// target_label, target_ref and target_resolution, and conform to the
// contract (null label and ref, generic resolution, for a message).
func TestTC_UX_602_ReportTargetsHTTP(t *testing.T) {
	e := newEnv(t)
	e.targets.Jobs[e.job] = domain.JobSummary{ID: e.job, Title: "Intern", Slug: "intern-acme", Listed: true, Visibility: domain.JobVisibilityPublic}
	e.targets.Orgs[e.org] = domain.OrganizationSummary{ID: e.org, Name: "Acme", Slug: "acme"}
	e.targets.Users[e.seeker] = domain.UserSummary{ID: e.seeker, FullName: "Sari Dewi"}
	msg := uuid.Must(uuid.NewV7())
	gone := uuid.Must(uuid.NewV7())
	for _, c := range []struct {
		typ    string
		target uuid.UUID
	}{{"job", e.job}, {"organization", e.org}, {"user", e.seeker}, {"message", msg}, {"job", gone}} {
		if _, err := e.reports.Create(t.Context(), domain.NewReport{ReporterID: e.admin, TargetType: c.typ, TargetID: c.target, Reason: "spam"}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond)
	}
	code, r := e.do(t, http.MethodGet, "/admin/reports?status=pending", e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	rows := decode[[]map[string]any](t, r.Data)
	if len(rows) != 5 {
		t.Fatalf("rows = %v", rows)
	}
	want := map[string][3]any{
		e.job.String():    {"Intern", "/jobs/intern-acme", "resolved"},
		e.org.String():    {"Acme", "/organizations/acme", "resolved"},
		e.seeker.String(): {"Sari Dewi", "/admin/users/" + e.seeker.String(), "resolved"},
		msg.String():      {nil, nil, "generic"},
		gone.String():     {nil, nil, "missing"},
	}
	for _, row := range rows {
		w := want[row["target_id"].(string)]
		for i, k := range []string{"target_label", "target_ref", "target_resolution"} {
			v, ok := row[k]
			if !ok || v != w[i] {
				t.Fatalf("%s %s = %v (present %v), want %v", row["target_type"], k, v, ok, w[i])
			}
		}
	}
}

// TestTC_UX_602_ResolveReportTargetHTTP (FR-715): the resolve answer
// carries the target too, and a Job outage after the decision is still 200
// with target_resolution unavailable.
func TestTC_UX_602_ResolveReportTargetHTTP(t *testing.T) {
	e := newEnv(t)
	e.targets.Err["JobSummaries"] = domain.ErrUnavailable
	rep, err := e.reports.Create(t.Context(), domain.NewReport{ReporterID: e.seeker, TargetType: "job", TargetID: e.job, Reason: "spam"})
	if err != nil {
		t.Fatal(err)
	}
	code, r := e.do(t, http.MethodPost, "/admin/reports/"+rep.ID.String()+"/resolve", e.adminToken(), `{"action":"dismiss"}`)
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	got := decode[map[string]any](t, r.Data)
	if got["status"] != "dismissed" || got["target_resolution"] != "unavailable" || got["target_label"] != nil || got["target_ref"] != nil {
		t.Fatalf("data = %v", got)
	}
}

// TestTC_UX_603_ModerationPreviewHTTP (H-12, FR-711): the moderation rows
// and the approve answer carry the job content and the organization slug.
func TestTC_UX_603_ModerationPreviewHTTP(t *testing.T) {
	e := newEnv(t)
	j := e.jobs.Items[e.job]
	j.OrganizationSlug, j.Description = "acme", "Bangun API untuk tim produk."
	e.jobs.Items[e.job] = j
	other := uuid.Must(uuid.NewV7())
	req := "Go dan SQL"
	e.jobs.Items[other] = domain.Job{
		ID: other, OrganizationID: e.org, OrganizationName: "Acme", OrganizationSlug: "acme", Title: "Data Intern", Slug: "data-intern",
		Description: "Analisis data.", Requirements: &req, Status: "active", ModerationStatus: "pending", EmploymentType: "internship", CreatedAt: time.Now(),
	}
	code, r := e.do(t, http.MethodGet, "/admin/jobs?status=pending", e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	rows := decode[[]map[string]any](t, r.Data)
	byID := map[string]map[string]any{}
	for _, row := range rows {
		byID[row["id"].(string)] = row
	}
	if row := byID[e.job.String()]; row["description"] != "Bangun API untuk tim produk." || row["requirements"] != nil || row["organization_slug"] != "acme" {
		t.Fatalf("row without requirements = %v", row)
	}
	if _, ok := byID[e.job.String()]["requirements"]; !ok {
		t.Fatal("requirements must be present as null")
	}
	if row := byID[other.String()]; row["description"] != "Analisis data." || row["requirements"] != "Go dan SQL" {
		t.Fatalf("row = %v", row)
	}
	code, r = e.do(t, http.MethodPost, "/admin/jobs/"+other.String()+"/approve", e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("approve = %d %s", code, r.Error.Code)
	}
	if got := decode[map[string]any](t, r.Data); got["description"] != "Analisis data." || got["organization_slug"] != "acme" {
		t.Fatalf("approve data = %v", got)
	}
}

// TestTC_UX_604_LogsActorEmailHTTP (campus-admin-08, FR-721): the entries
// carry the masked admin email; admin_email filters through Auth; a
// malformed email is 400; Auth down for the filter is 503.
func TestTC_UX_604_LogsActorEmailHTTP(t *testing.T) {
	e := newEnv(t)
	e.logs.Total = 1
	e.logs.Stored = []domain.LogEntry{{
		ID: uuid.Must(uuid.NewV7()), AdminID: e.admin, Action: "ban", EntityType: "user", EntityID: e.seeker, CreatedAt: time.Now(),
	}}
	code, r := e.do(t, http.MethodGet, "/admin/moderation-logs?admin_email="+url.QueryEscape("Admin@Example.com"), e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	if f := e.logs.Listed.Filter; f.AdminID == nil || *f.AdminID != e.admin {
		t.Fatalf("filter = %+v, want admin %s", f, e.admin)
	}
	rows := decode[[]map[string]any](t, r.Data)
	if len(rows) != 1 || rows[0]["actor_email"] != "a***@example.com" {
		t.Fatalf("rows = %v", rows)
	}

	code, r = e.do(t, http.MethodGet, "/admin/moderation-logs?admin_email=nobody%40example.com", e.adminToken(), "")
	if code != http.StatusOK || len(decode[[]map[string]any](t, r.Data)) != 0 {
		t.Fatalf("unknown admin email = %d %s, want an empty 200", code, r.Data)
	}

	code, _ = e.do(t, http.MethodGet, "/admin/moderation-logs?admin_email=not-an-email", e.adminToken(), "")
	if code != http.StatusBadRequest && code != http.StatusUnprocessableEntity {
		t.Fatalf("malformed email = %d, want 400/422", code)
	}

	e.users.Err["List"] = domain.ErrUnavailable
	code, r = e.do(t, http.MethodGet, "/admin/moderation-logs?admin_email=admin%40example.com", e.adminToken(), "")
	wantError(t, code, r, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE")

	// Without the filter, Auth down only blanks the emails.
	e.users.Err["Get"] = domain.ErrUnavailable
	code, r = e.do(t, http.MethodGet, "/admin/moderation-logs", e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	if rows := decode[[]map[string]any](t, r.Data); len(rows) != 1 || rows[0]["actor_email"] != nil {
		t.Fatalf("rows = %v, want a null actor_email", rows)
	}
}
