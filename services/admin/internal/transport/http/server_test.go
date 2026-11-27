package httptransport_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/blog"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/cms"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation/moderationtest"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/stats"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
	httptransport "github.com/Skirja/findme-jobfinding/services/admin/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/transport/http/gen"
)

type allowAll struct{}

func (allowAll) Allow(context.Context, ratelimit.Rule, string) (ratelimit.Decision, error) {
	return ratelimit.Decision{Allowed: true}, nil
}

type env struct {
	h     http.Handler
	users *moderationtest.Users
	orgs  *moderationtest.Organizations
	jobs  *moderationtest.Jobs
	logs  *moderationtest.Logs
	// S18 stores and Payment.
	reports *moderationtest.Reports
	stats   *moderationtest.Stats
	billing *moderationtest.Billing
	payment *moderationtest.Payment
	content *moderationtest.Content
	// reviews is Job CompanyReviewModerationService (S20).
	reviews *moderationtest.CompanyReviews
	// targets labels the report targets (U6).
	targets *moderationtest.Targets
	admin   uuid.UUID
	seeker  uuid.UUID
	org     uuid.UUID
	job     uuid.UUID
	token   func(role string, sub uuid.UUID) string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	return newEnvWithLimiter(t, allowAll{})
}

func newEnvWithLimiter(t *testing.T, limiter ratelimit.Limiter) *env {
	t.Helper()
	key := testkit.RSAKey(t)
	jwks := testkit.JWKSServer(t, key)
	created := time.Date(2026, 11, 1, 8, 0, 0, 0, time.UTC)
	e := &env{admin: uuid.Must(uuid.NewV7()), seeker: uuid.Must(uuid.NewV7()), org: uuid.Must(uuid.NewV7()), job: uuid.Must(uuid.NewV7())}
	e.token = func(role string, sub uuid.UUID) string {
		return testkit.MintJWT(t, key, testkit.TokenOptions{Role: role, Subject: sub.String()})
	}
	e.users = &moderationtest.Users{Accounts: map[uuid.UUID]domain.User{
		e.seeker: {ID: e.seeker, Email: "seeker@example.com", Role: "seeker", Status: "active", CreatedAt: created},
		e.admin:  {ID: e.admin, Email: "admin@example.com", Role: "admin", Status: "active", CreatedAt: created},
	}, Total: 2, Err: map[string]error{}}
	e.orgs = &moderationtest.Organizations{Orgs: map[uuid.UUID]domain.Organization{
		e.org: {ID: e.org, Name: "Acme", Slug: "acme", Type: "company", OwnerUserID: e.seeker, VerificationStatus: "pending", CreatedAt: created, UpdatedAt: created},
	}, Total: 1, Err: map[string]error{}}
	e.jobs = &moderationtest.Jobs{Items: map[uuid.UUID]domain.Job{
		e.job: {ID: e.job, OrganizationID: e.org, OrganizationName: "Acme", Title: "Intern", Slug: "intern-acme", Status: "active", ModerationStatus: "pending", EmploymentType: "internship", CreatedAt: created},
	}, Total: 1, Err: map[string]error{}}
	e.logs = &moderationtest.Logs{}
	e.reports = moderationtest.NewReports()
	e.stats = moderationtest.NewStats()
	e.billing = &moderationtest.Billing{}
	e.payment = &moderationtest.Payment{Err: map[string]error{}, Plans: map[uuid.UUID]domain.Plan{}}
	e.content = moderationtest.NewContent()
	e.reviews = moderationtest.NewCompanyReviews()
	e.targets = moderationtest.NewTargets()
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	svc := moderation.New(moderation.Deps{
		Users: e.users, Organizations: e.orgs, Jobs: e.jobs, Logs: e.logs,
		Reports: e.reports, Stats: e.stats, Billing: e.billing, CompanyReviews: e.reviews,
		JobTargets: e.targets, UserTargets: e.targets, Now: time.Now, Logger: logger,
	})
	st := stats.New(stats.Deps{Store: e.stats, Users: e.users, Jobs: e.jobs, Billing: e.billing, Now: time.Now, Logger: logger})
	var mountErr error
	h, err := service.NewHTTPHandler(logger, gen.GetSpec, nil, func(api chi.Router) {
		mountErr = httptransport.Mount(api, httptransport.Options{
			Moderation: svc, Stats: st, Billing: billing.New(e.payment), CMS: cms.New(e.content, time.Now),
			Blog: blog.New(e.content), WebOrigin: webOrigin + "/",
			Verifier: authjwt.NewVerifier(authjwt.NewJWKS(jwks)), Limiter: limiter, Logger: logger,
		})
	})
	if err != nil || mountErr != nil {
		t.Fatal(err, mountErr)
	}
	// Contract conformance (ADR-0033): every response is validated against the spec.
	h = testkit.ConformResponses(t, gen.GetSpec, h)
	e.h = h
	return e
}

type reply struct {
	Success bool `json:"success"`
	Error   struct {
		Code string `json:"code"`
	} `json:"error"`
	Errors []struct {
		Field string `json:"field"`
		Code  string `json:"code"`
	} `json:"errors"`
	Data json.RawMessage `json:"data"`
	Meta json.RawMessage `json:"meta"`
}

func (e *env) do(t *testing.T, method, path, token, body string) (int, reply) {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequestWithContext(t.Context(), method, "/api/v1"+path, r)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	var out reply
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("%s %s: %d %q is not JSON", method, path, rec.Code, rec.Body.String())
	}
	return rec.Code, out
}

func (e *env) adminToken() string { return e.token("admin", e.admin) }

func TestTC_ADMIN_702_Unauthenticated(t *testing.T) {
	e := newEnv(t)
	for _, c := range []struct{ method, path, body string }{
		{http.MethodGet, "/admin/dashboard", ""},
		{http.MethodGet, "/admin/users", ""},
		{http.MethodPost, "/admin/users/" + e.seeker.String() + "/ban", `{"reason":"spam"}`},
		{http.MethodGet, "/admin/moderation-logs", ""},
	} {
		code, r := e.do(t, c.method, c.path, "", c.body)
		if code != http.StatusUnauthorized || r.Error.Code != "UNAUTHORIZED" {
			t.Errorf("%s %s without token = %d %s, want 401", c.method, c.path, code, r.Error.Code)
		}
	}
}

func TestTC_ADMIN_702_NonAdminIsForbidden(t *testing.T) {
	e := newEnv(t)
	for _, role := range []string{"seeker", "employer", "campus"} {
		tok := e.token(role, uuid.Must(uuid.NewV7()))
		for _, c := range []struct{ method, path, body string }{
			{http.MethodGet, "/admin/dashboard", ""},
			{http.MethodGet, "/admin/users", ""},
			{http.MethodPost, "/admin/users/" + e.seeker.String() + "/suspend", `{"reason":"spam","duration_days":3}`},
			{http.MethodPost, "/admin/organizations/" + e.org.String() + "/verify", `{}`},
			{http.MethodPost, "/admin/jobs/" + e.job.String() + "/remove", `{"reason":"spam"}`},
			{http.MethodGet, "/admin/moderation-logs", ""},
		} {
			code, r := e.do(t, c.method, c.path, tok, c.body)
			if code != http.StatusForbidden || r.Error.Code != "ROLE_NOT_ALLOWED" {
				t.Errorf("%s %s %s = %d %s, want 403 ROLE_NOT_ALLOWED", role, c.method, c.path, code, r.Error.Code)
			}
		}
	}
	if len(e.logs.Entries) != 0 {
		t.Fatal("refused calls must not be logged")
	}
}

// TestTC_ADMIN_701_DashboardFields: the S17 totals plus the S18 figures of
// ADR-0030 §6, which replaced the "null until S18" rule of ADR-0029 §8:
// pending_reports is a count, revenue_this_month comes from the stats rows
// and Payment, growth figures are null without an earlier window.
func TestTC_ADMIN_701_DashboardFields(t *testing.T) {
	e := newEnv(t)
	// Today's revenue; the month's earlier days have no stats row and are
	// asked for one by one (0 each here, ADR-0030 §6).
	e.billing.ByDate = map[string]domain.BillingStats{time.Now().UTC().Format(time.DateOnly): {RevenueIDR: 125_000}}
	if _, err := e.reports.Create(t.Context(), domain.NewReport{ReporterID: e.seeker, TargetType: "job", TargetID: e.job, Reason: "spam"}); err != nil {
		t.Fatal(err)
	}
	e.users.Stat = domain.UserStats{TotalUsers: 3, ByRole: map[string]int64{"seeker": 2, "admin": 1}}
	e.jobs.Stat = domain.JobStats{TotalJobs: 4, ActiveJobs: 2, TotalApplications: 9, TotalOrganizations: 1, PendingVerifications: 1}
	code, r := e.do(t, http.MethodGet, "/admin/dashboard", e.adminToken(), "")
	if code != http.StatusOK || !r.Success {
		t.Fatalf("dashboard = %d %s", code, r.Error.Code)
	}
	var d map[string]any
	if err := json.Unmarshal(r.Data, &d); err != nil {
		t.Fatal(err)
	}
	if d["pending_reports"] != float64(1) || d["revenue_this_month"] != float64(125_000) {
		t.Errorf("pending_reports = %v, revenue_this_month = %v; want 1 and 125000", d["pending_reports"], d["revenue_this_month"])
	}
	g, ok := d["growth"].(map[string]any)
	if !ok {
		t.Fatalf("growth = %v, want an object", d["growth"])
	}
	for _, k := range []string{"users_growth", "jobs_growth", "applications_growth"} {
		if v, ok := g[k]; !ok || v != nil {
			t.Errorf("growth.%s = %v (present %v), want null without earlier rows", k, v, ok)
		}
	}
	// total_users counts seekers, employers and campus users, not the admin
	// account (API.md §10.1, contracts/openapi/admin/dashboard.yaml).
	if d["total_users"] != float64(2) || d["total_seekers"] != float64(2) || d["total_jobs"] != float64(4) || d["pending_verifications"] != float64(1) {
		t.Fatalf("data = %v", d)
	}
}

func TestTC_ADMIN_701_DashboardUnavailable(t *testing.T) {
	e := newEnv(t)
	e.users.Err["Stats"] = domain.ErrUnavailable
	code, r := e.do(t, http.MethodGet, "/admin/dashboard", e.adminToken(), "")
	if code != http.StatusServiceUnavailable || r.Error.Code != "SERVICE_UNAVAILABLE" {
		t.Fatalf("= %d %s, want 503 SERVICE_UNAVAILABLE", code, r.Error.Code)
	}
}

func TestTC_ADMIN_702_ListUsersPageMeta(t *testing.T) {
	e := newEnv(t)
	e.users.Total = 41
	code, r := e.do(t, http.MethodGet, "/admin/users?role=seeker&status=active&q=acme&sort=email:asc&page=3&per_page=20", e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	var m gen.PageMeta
	if err := json.Unmarshal(r.Meta, &m); err != nil {
		t.Fatal(err)
	}
	if m != (gen.PageMeta{Page: 3, PerPage: 20, Total: 41, TotalPages: 3}) {
		t.Fatalf("meta = %+v", m)
	}
	c := e.users.Calls()[0]
	want := domain.UserFilter{Role: "seeker", Status: "active", Query: "acme", Sort: "email:asc"}
	if c.Offset != 40 || c.Limit != 20 || c.Filter != want || c.AdminID != e.admin {
		t.Fatalf("call = %+v", c)
	}
}

func TestTC_ADMIN_702_ListUsersInvalidQuery(t *testing.T) {
	e := newEnv(t)
	for _, q := range []string{"per_page=101", "page=0", "status=gone", "sort=name:asc", "role=root"} {
		code, r := e.do(t, http.MethodGet, "/admin/users?"+q, e.adminToken(), "")
		if code != http.StatusUnprocessableEntity && code != http.StatusBadRequest {
			t.Errorf("%s = %d %s, want 400/422", q, code, r.Error.Code)
		}
	}
}

func TestTC_ADMIN_702_ListUsersUnavailable(t *testing.T) {
	e := newEnv(t)
	e.users.Err["List"] = domain.ErrUnavailable
	code, r := e.do(t, http.MethodGet, "/admin/users", e.adminToken(), "")
	if code != http.StatusServiceUnavailable || r.Error.Code != "SERVICE_UNAVAILABLE" {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
}

func TestTC_ADMIN_703_GetUserNotFound(t *testing.T) {
	e := newEnv(t)
	code, r := e.do(t, http.MethodGet, "/admin/users/"+uuid.Must(uuid.NewV7()).String(), e.adminToken(), "")
	if code != http.StatusNotFound || r.Error.Code != "NOT_FOUND" {
		t.Fatalf("= %d %s, want 404", code, r.Error.Code)
	}
	code, _ = e.do(t, http.MethodGet, "/admin/users/"+e.seeker.String(), e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("known user = %d", code)
	}
}

func TestTC_ADMIN_704_SuspendHTTP(t *testing.T) {
	e := newEnv(t)
	path := "/admin/users/" + e.seeker.String() + "/suspend"
	code, r := e.do(t, http.MethodPost, path, e.adminToken(), `{"reason":"Spam behavior","duration_days":7}`)
	if code != http.StatusOK || !r.Success {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	var u gen.AdminUser
	if err := json.Unmarshal(r.Data, &u); err != nil || u.Status != "suspended" || u.SuspendedUntil == nil {
		t.Fatalf("user = %+v err = %v", u, err)
	}
	if len(e.logs.Entries) != 1 || e.logs.Entries[0].Action != "suspend" || e.logs.Entries[0].EntityType != "user" {
		t.Fatalf("logs = %+v", e.logs.Entries)
	}
}

func TestTC_ADMIN_704_SuspendValidationHTTP(t *testing.T) {
	e := newEnv(t)
	path := "/admin/users/" + e.seeker.String() + "/suspend"
	for _, c := range []struct{ body, field string }{
		{`{"reason":"spam","duration_days":0}`, "duration_days"},
		{`{"reason":"spam","duration_days":366}`, "duration_days"},
		{`{"reason":"","duration_days":3}`, "reason"},
		{`{"reason":"   ","duration_days":3}`, "reason"},
		{`{"reason":"` + strings.Repeat("x", 501) + `","duration_days":3}`, "reason"},
		{`{"duration_days":3}`, "reason"},
	} {
		code, r := e.do(t, http.MethodPost, path, e.adminToken(), c.body)
		if code != http.StatusUnprocessableEntity || r.Error.Code != "VALIDATION_FAILED" {
			t.Errorf("%s = %d %s, want 422", c.body, code, r.Error.Code)
			continue
		}
		found := false
		for _, fe := range r.Errors {
			found = found || strings.Contains(fe.Field, c.field)
		}
		if !found {
			t.Errorf("%s: errors %+v do not name %s", c.body, r.Errors, c.field)
		}
	}
	if len(e.logs.Entries) != 0 {
		t.Fatal("invalid requests must not be logged")
	}
}

func TestTC_ADMIN_704_SuspendSelfIsConflict(t *testing.T) {
	e := newEnv(t)
	code, r := e.do(t, http.MethodPost, "/admin/users/"+e.admin.String()+"/suspend", e.adminToken(), `{"reason":"spam","duration_days":3}`)
	if code != http.StatusConflict || r.Error.Code != "INVALID_STATE" {
		t.Fatalf("= %d %s, want 409 INVALID_STATE", code, r.Error.Code)
	}
}

func TestTC_ADMIN_705_BanForbiddenByAuth(t *testing.T) {
	e := newEnv(t)
	e.users.Err["Ban"] = domain.ErrForbidden
	code, r := e.do(t, http.MethodPost, "/admin/users/"+e.seeker.String()+"/ban", e.adminToken(), `{"reason":"spam"}`)
	if code != http.StatusForbidden || r.Error.Code != "FORBIDDEN" {
		t.Fatalf("= %d %s, want 403 FORBIDDEN", code, r.Error.Code)
	}
}

func TestTC_ADMIN_706_RestoreConflict(t *testing.T) {
	e := newEnv(t)
	e.users.Err["Restore"] = domain.ErrInvalidState
	code, r := e.do(t, http.MethodPost, "/admin/users/"+e.seeker.String()+"/restore", e.adminToken(), "")
	if code != http.StatusConflict || r.Error.Code != "INVALID_STATE" {
		t.Fatalf("= %d %s, want 409", code, r.Error.Code)
	}
}

func TestTC_ADMIN_707_DeleteLogFailureIs500(t *testing.T) {
	e := newEnv(t)
	e.logs.Err = context.DeadlineExceeded
	code, r := e.do(t, http.MethodDelete, "/admin/users/"+e.seeker.String(), e.adminToken(), "")
	if code != http.StatusInternalServerError || r.Error.Code != "INTERNAL_ERROR" {
		t.Fatalf("= %d %s, want 500 INTERNAL_ERROR", code, r.Error.Code)
	}
}

func TestTC_ADMIN_707_DeleteUnavailable(t *testing.T) {
	e := newEnv(t)
	e.users.Err["Delete"] = domain.ErrUnavailable
	code, r := e.do(t, http.MethodDelete, "/admin/users/"+e.seeker.String(), e.adminToken(), "")
	if code != http.StatusServiceUnavailable || r.Error.Code != "SERVICE_UNAVAILABLE" {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
}

func TestTC_ADMIN_708_PendingOrganizations(t *testing.T) {
	e := newEnv(t)
	code, r := e.do(t, http.MethodGet, "/admin/organizations/pending?type=company&page=1&per_page=5", e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	var orgs []map[string]any
	if err := json.Unmarshal(r.Data, &orgs); err != nil || len(orgs) != 1 {
		t.Fatalf("orgs = %v err = %v", orgs, err)
	}
	if v, ok := orgs[0]["photo_urls"].([]any); !ok || len(v) != 0 {
		t.Fatalf("photo_urls must be an empty array, got %v", orgs[0]["photo_urls"])
	}
	if c := e.orgs.Calls()[0]; c.Filter != "company" || c.Limit != 5 {
		t.Fatalf("call = %+v", c)
	}
}

func TestTC_ADMIN_709_VerifyNotFoundAndConflict(t *testing.T) {
	e := newEnv(t)
	code, r := e.do(t, http.MethodPost, "/admin/organizations/"+uuid.Must(uuid.NewV7()).String()+"/verify", e.adminToken(), `{"note":"ok"}`)
	if code != http.StatusNotFound || r.Error.Code != "NOT_FOUND" {
		t.Fatalf("unknown = %d %s", code, r.Error.Code)
	}
	e.orgs.Err["Review"] = domain.ErrInvalidState
	code, r = e.do(t, http.MethodPost, "/admin/organizations/"+e.org.String()+"/verify", e.adminToken(), `{}`)
	if code != http.StatusConflict || r.Error.Code != "INVALID_STATE" {
		t.Fatalf("not pending = %d %s", code, r.Error.Code)
	}
}

func TestTC_ADMIN_709_VerifyHTTP(t *testing.T) {
	e := newEnv(t)
	code, r := e.do(t, http.MethodPost, "/admin/organizations/"+e.org.String()+"/verify", e.adminToken(), `{"note":"Documents verified"}`)
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	if len(e.logs.Entries) != 1 || e.logs.Entries[0].Action != "verify" || e.logs.Entries[0].EntityType != "organization" {
		t.Fatalf("logs = %+v", e.logs.Entries)
	}
}

func TestTC_ADMIN_710_RejectNeedsReason(t *testing.T) {
	e := newEnv(t)
	for _, body := range []string{`{}`, `{"reason":""}`, `{"reason":"  "}`} {
		code, r := e.do(t, http.MethodPost, "/admin/organizations/"+e.org.String()+"/reject", e.adminToken(), body)
		if code != http.StatusUnprocessableEntity || r.Error.Code != "VALIDATION_FAILED" {
			t.Errorf("%s = %d %s, want 422", body, code, r.Error.Code)
		}
	}
	e.orgs.Err["Review"] = domain.ErrInvalidArgument
	code, r := e.do(t, http.MethodPost, "/admin/organizations/"+e.org.String()+"/reject", e.adminToken(), `{"reason":"bad"}`)
	if code != http.StatusUnprocessableEntity || r.Error.Code != "VALIDATION_FAILED" {
		t.Fatalf("InvalidArgument from Job = %d %s, want 422", code, r.Error.Code)
	}
}

func TestTC_ADMIN_711_ListJobs(t *testing.T) {
	e := newEnv(t)
	code, r := e.do(t, http.MethodGet, "/admin/jobs?status=pending&organization_id="+e.org.String(), e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	if c := e.jobs.Calls()[0]; c.Filter != "pending" || c.ID != e.org || c.Offset != 0 || c.Limit != 20 {
		t.Fatalf("call = %+v", c)
	}
	code, _ = e.do(t, http.MethodGet, "/admin/jobs?status=draft", e.adminToken(), "")
	if code != http.StatusUnprocessableEntity && code != http.StatusBadRequest {
		t.Fatalf("status=draft = %d, want 400/422", code)
	}
}

func TestTC_ADMIN_712_ApproveConflictAndNotFound(t *testing.T) {
	e := newEnv(t)
	code, r := e.do(t, http.MethodPost, "/admin/jobs/"+uuid.Must(uuid.NewV7()).String()+"/approve", e.adminToken(), "")
	if code != http.StatusNotFound || r.Error.Code != "NOT_FOUND" {
		t.Fatalf("unknown = %d %s", code, r.Error.Code)
	}
	e.jobs.Err["Moderate"] = domain.ErrInvalidState
	code, r = e.do(t, http.MethodPost, "/admin/jobs/"+e.job.String()+"/approve", e.adminToken(), "")
	if code != http.StatusConflict || r.Error.Code != "INVALID_STATE" {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
}

func TestTC_ADMIN_713_RemoveDefaults(t *testing.T) {
	e := newEnv(t)
	code, r := e.do(t, http.MethodPost, "/admin/jobs/"+e.job.String()+"/remove", e.adminToken(), `{"reason":"Spam content"}`)
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	c := e.jobs.Calls()[0]
	if c.Action != "remove" || !c.Notify {
		t.Fatalf("defaults: call = %+v, want remove and notify", c)
	}
	if e.logs.Entries[0].Action != "reject" {
		t.Fatalf("remove is logged as reject, got %s", e.logs.Entries[0].Action)
	}
	code, _ = e.do(t, http.MethodPost, "/admin/jobs/"+e.job.String()+"/remove", e.adminToken(), `{"reason":"x","action":"delete"}`)
	if code != http.StatusUnprocessableEntity && code != http.StatusBadRequest {
		t.Fatalf("unknown action = %d, want 400/422", code)
	}
}

func TestTC_ADMIN_713_FlagWithoutNotice(t *testing.T) {
	e := newEnv(t)
	code, r := e.do(t, http.MethodPost, "/admin/jobs/"+e.job.String()+"/remove", e.adminToken(), `{"reason":"check","action":"flag","notify_employer":false}`)
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	if c := e.jobs.Calls()[0]; c.Action != "flag" || c.Notify {
		t.Fatalf("call = %+v", c)
	}
	if e.logs.Entries[0].Action != "flag" {
		t.Fatalf("log action = %s", e.logs.Entries[0].Action)
	}
}

func TestTC_ADMIN_721_ListLogsHTTP(t *testing.T) {
	e := newEnv(t)
	id := uuid.Must(uuid.NewV7())
	e.logs.Total = 1
	e.logs.Stored = []domain.LogEntry{{
		ID: uuid.Must(uuid.NewV7()), AdminID: e.admin, Action: "ban", EntityType: "user", EntityID: id,
		OldValue: map[string]any{"status": "active"}, NewValue: map[string]any{"status": "banned"}, CreatedAt: time.Now(),
	}}
	code, r := e.do(t, http.MethodGet, "/admin/moderation-logs?entity_type=user&action=ban&entity_id="+id.String()+"&admin_id="+e.admin.String(), e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	f := e.logs.Listed.Filter
	if f.Action != "ban" || f.EntityType != "user" || f.EntityID == nil || *f.EntityID != id || f.AdminID == nil || *f.AdminID != e.admin {
		t.Fatalf("filter = %+v", f)
	}
	var logs []gen.ModerationLog
	if err := json.Unmarshal(r.Data, &logs); err != nil || len(logs) != 1 || logs[0].NewValue == nil || (*logs[0].NewValue)["status"] != "banned" {
		t.Fatalf("logs = %+v err = %v", logs, err)
	}
	code, _ = e.do(t, http.MethodGet, "/admin/moderation-logs?action=erase", e.adminToken(), "")
	if code != http.StatusUnprocessableEntity && code != http.StatusBadRequest {
		t.Fatalf("unknown action = %d, want 400/422", code)
	}
}
