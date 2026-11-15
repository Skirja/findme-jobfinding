package httptransport_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

func (e *env) status(t *testing.T, method, path, token string) int {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/api/v1"+path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec.Code
}

func decode[T any](t *testing.T, raw json.RawMessage) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("%s: %v", raw, err)
	}
	return v
}

func wantError(t *testing.T, code int, r reply, wantCode int, wantErr string) {
	t.Helper()
	if code != wantCode || r.Error.Code != wantErr {
		t.Fatalf("= %d %s, want %d %s", code, r.Error.Code, wantCode, wantErr)
	}
}

func wantFieldErr(t *testing.T, code int, r reply, field, fieldCode string) {
	t.Helper()
	if code != http.StatusUnprocessableEntity || len(r.Errors) == 0 || r.Errors[0].Field != field || r.Errors[0].Code != fieldCode {
		t.Fatalf("= %d %s %+v, want 422 %s/%s", code, r.Error.Code, r.Errors, field, fieldCode)
	}
}

// s18AdminCalls are every S18 admin operation (ADR-0030 Consequences).
func s18AdminCalls(id string) []struct{ method, path, body string } {
	return []struct{ method, path, body string }{
		{http.MethodGet, "/admin/reports", ""},
		{http.MethodPost, "/admin/reports/" + id + "/resolve", `{"action":"warn"}`},
		{http.MethodGet, "/admin/analytics", ""},
		{http.MethodGet, "/admin/subscriptions", ""},
		{http.MethodGet, "/admin/transactions", ""},
		{http.MethodGet, "/admin/plans", ""},
		{http.MethodPost, "/admin/plans", `{"name":"Pro","slug":"pro","price_idr":1,"duration_days":30,"post_limit":5}`},
		{http.MethodPatch, "/admin/plans/" + id, `{"is_active":false}`},
		{http.MethodDelete, "/admin/plans/" + id, ""},
		{http.MethodGet, "/admin/content", ""},
		{http.MethodPost, "/admin/content", `{"slug":"a","title":"A","body":"B","type":"page"}`},
		{http.MethodGet, "/admin/content/" + id, ""},
		{http.MethodPatch, "/admin/content/" + id, `{"title":"T"}`},
		{http.MethodDelete, "/admin/content/" + id, ""},
		{http.MethodPost, "/admin/content/" + id + "/publish", ""},
	}
}

// TestTC_ADMIN_714_S18NonAdminIsForbidden: every S18 admin endpoint is 403
// ROLE_NOT_ALLOWED for seekers, employers and campus users, and 401
// without a token (POST /reports included).
func TestTC_ADMIN_714_S18NonAdminIsForbidden(t *testing.T) {
	e := newEnv(t)
	id := uuid.Must(uuid.NewV7()).String()
	for _, role := range []string{"seeker", "employer", "campus"} {
		tok := e.token(role, uuid.Must(uuid.NewV7()))
		for _, c := range s18AdminCalls(id) {
			code, r := e.do(t, c.method, c.path, tok, c.body)
			if code != http.StatusForbidden || r.Error.Code != "ROLE_NOT_ALLOWED" {
				t.Errorf("%s %s %s = %d %s, want 403 ROLE_NOT_ALLOWED", role, c.method, c.path, code, r.Error.Code)
			}
		}
	}
	calls := append(s18AdminCalls(id), struct{ method, path, body string }{http.MethodPost, "/reports", `{"target_type":"job","target_id":"` + id + `","reason":"spam"}`})
	for _, c := range calls {
		code, r := e.do(t, c.method, c.path, "", c.body)
		if code != http.StatusUnauthorized || r.Error.Code != "UNAUTHORIZED" {
			t.Errorf("%s %s without token = %d %s, want 401", c.method, c.path, code, r.Error.Code)
		}
	}
	if len(e.payment.Calls()) != 0 || len(e.content.Items) != 0 || len(e.reports.Items) != 0 {
		t.Fatal("refused calls must not reach Payment or the stores")
	}
}

// TestTC_ADMIN_714_CreateReportHTTP: POST /reports for any role, 201 with
// the report; self report 422; duplicate 409 ALREADY_REPORTED.
func TestTC_ADMIN_714_CreateReportHTTP(t *testing.T) {
	e := newEnv(t)
	for _, role := range []string{"seeker", "employer", "campus", "admin"} {
		tok := e.token(role, uuid.Must(uuid.NewV7()))
		code, r := e.do(t, http.MethodPost, "/reports", tok,
			`{"target_type":"job","target_id":"`+e.job.String()+`","reason":"spam","description":"Asks for a fee"}`)
		if code != http.StatusCreated || !r.Success {
			t.Fatalf("%s: = %d %s", role, code, r.Error.Code)
		}
		got := decode[map[string]any](t, r.Data)
		if got["status"] != "pending" || got["target_id"] != e.job.String() || got["description"] != "Asks for a fee" || got["id"] == nil {
			t.Fatalf("%s: data = %v", role, got)
		}
		if _, leaked := got["reporter_id"]; leaked {
			t.Fatalf("%s: the reporter view has no reporter_id: %v", role, got)
		}
		code, r = e.do(t, http.MethodPost, "/reports", tok, `{"target_type":"job","target_id":"`+e.job.String()+`","reason":"fraud"}`)
		wantError(t, code, r, http.StatusConflict, "ALREADY_REPORTED")
	}
	code, r := e.do(t, http.MethodPost, "/reports", e.token("seeker", e.seeker), `{"target_type":"user","target_id":"`+e.seeker.String()+`","reason":"spam"}`)
	wantFieldErr(t, code, r, "target_id", "invalid")
}

// TestTC_ADMIN_714_ListReportsHTTP: the admin row shape and page meta.
func TestTC_ADMIN_714_ListReportsHTTP(t *testing.T) {
	e := newEnv(t)
	if _, err := e.reports.Create(t.Context(), domain.NewReport{ReporterID: e.seeker, TargetType: "job", TargetID: e.job, Reason: "spam"}); err != nil {
		t.Fatal(err)
	}
	code, r := e.do(t, http.MethodGet, "/admin/reports?status=pending&target_type=job&page=1&per_page=10", e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	rows := decode[[]map[string]any](t, r.Data)
	if len(rows) != 1 || rows[0]["reporter_id"] != e.seeker.String() || rows[0]["resolved_by"] != nil || rows[0]["resolved_at"] != nil {
		t.Fatalf("rows = %v", rows)
	}
	for _, k := range []string{"resolution_note", "updated_at", "description"} {
		if _, ok := rows[0][k]; !ok {
			t.Fatalf("row misses %s: %v", k, rows[0])
		}
	}
	if f := e.reports.Listed.Filter; f.Status != "pending" || f.TargetType != "job" || e.reports.Listed.Limit != 10 {
		t.Fatalf("listed = %+v", e.reports.Listed)
	}
}

// TestTC_ADMIN_715_ResolveHTTP maps the resolve rules to HTTP.
func TestTC_ADMIN_715_ResolveHTTP(t *testing.T) {
	e := newEnv(t)
	rep, err := e.reports.Create(t.Context(), domain.NewReport{ReporterID: e.admin, TargetType: "user", TargetID: e.seeker, Reason: "fraud"})
	if err != nil {
		t.Fatal(err)
	}
	path := "/admin/reports/" + rep.ID.String() + "/resolve"
	code, r := e.do(t, http.MethodPost, path, e.adminToken(), `{"action":"remove_job"}`)
	wantFieldErr(t, code, r, "action", "invalid")
	code, r = e.do(t, http.MethodPost, path, e.adminToken(), `{"action":"suspend_user","duration_days":7}`)
	wantFieldErr(t, code, r, "note", "required")

	e.users.Err["Suspend"] = domain.ErrUnavailable
	code, r = e.do(t, http.MethodPost, path, e.adminToken(), `{"action":"suspend_user","note":"Spam","duration_days":7}`)
	wantError(t, code, r, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE")
	delete(e.users.Err, "Suspend")

	code, r = e.do(t, http.MethodPost, path, e.adminToken(), `{"action":"suspend_user","note":"Spam","duration_days":7}`)
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	got := decode[map[string]any](t, r.Data)
	if got["status"] != "resolved" || got["resolved_by"] != e.admin.String() || got["resolution_note"] != "Spam" || got["resolved_at"] == nil {
		t.Fatalf("data = %v", got)
	}
	code, r = e.do(t, http.MethodPost, path, e.adminToken(), `{"action":"dismiss"}`)
	wantError(t, code, r, http.StatusConflict, "INVALID_STATE")
	code, r = e.do(t, http.MethodPost, "/admin/reports/"+uuid.Must(uuid.NewV7()).String()+"/resolve", e.adminToken(), `{"action":"warn"}`)
	wantError(t, code, r, http.StatusNotFound, "NOT_FOUND")
}

// TestTC_ADMIN_716_AnalyticsHTTP: null-filled series, total, and 422 on a
// bad range.
func TestTC_ADMIN_716_AnalyticsHTTP(t *testing.T) {
	e := newEnv(t)
	today := domain.UTCDay(time.Now())
	e.stats.Put(domain.DailyStats{StatDate: today.AddDate(0, 0, -1), Counts: domain.DailyCounts{JobsPosted: 4}})
	start := today.AddDate(0, 0, -2).Format(time.DateOnly)
	code, r := e.do(t, http.MethodGet, "/admin/analytics?metric=jobs&start_date="+start+"&end_date="+today.Format(time.DateOnly), e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	a := decode[struct {
		Metric    string `json:"metric"`
		StartDate string `json:"start_date"`
		Total     int64  `json:"total"`
		Series    []struct {
			Date  string `json:"date"`
			Value *int64 `json:"value"`
		} `json:"series"`
	}](t, r.Data)
	if a.Metric != "jobs" || a.StartDate != start || a.Total != 4 || len(a.Series) != 3 ||
		a.Series[0].Value != nil || a.Series[1].Value == nil || *a.Series[1].Value != 4 || a.Series[2].Value != nil {
		t.Fatalf("analytics = %+v", a)
	}
	code, r = e.do(t, http.MethodGet, "/admin/analytics?start_date="+today.Format(time.DateOnly)+"&end_date="+start, e.adminToken(), "")
	wantFieldErr(t, code, r, "start_date", "invalid")
	code, r = e.do(t, http.MethodGet, "/admin/analytics?end_date="+today.AddDate(0, 0, 2).Format(time.DateOnly), e.adminToken(), "")
	wantFieldErr(t, code, r, "end_date", "invalid")
}

// TestTC_ADMIN_717_SubscriptionsHTTP maps Payment rows to the contract.
func TestTC_ADMIN_717_SubscriptionsHTTP(t *testing.T) {
	e := newEnv(t)
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	e.payment.Total = 1
	e.payment.Subscriptions = []domain.Subscription{{
		ID: uuid.Must(uuid.NewV7()), OrganizationID: e.org, PlanID: uuid.Must(uuid.NewV7()), PlanName: "Basic", PlanSlug: "basic",
		Status: "active", StartDate: &start, PostsUsed: 2, PostsLimit: 5, CreatedAt: start,
	}}
	code, r := e.do(t, http.MethodGet, "/admin/subscriptions?status=active&organization_id="+e.org.String(), e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	rows := decode[[]map[string]any](t, r.Data)
	if len(rows) != 1 || rows[0]["start_date"] != "2026-11-01" || rows[0]["end_date"] != nil || rows[0]["organization_name"] != nil ||
		rows[0]["plan_slug"] != "basic" || rows[0]["posts_limit"] != float64(5) {
		t.Fatalf("rows = %v", rows)
	}
	if e.payment.SubFilter.Status != "active" || *e.payment.SubFilter.OrganizationID != e.org {
		t.Fatalf("filter = %+v", e.payment.SubFilter)
	}
	e.payment.Err["ListSubscriptions"] = domain.ErrUnavailable
	code, r = e.do(t, http.MethodGet, "/admin/subscriptions", e.adminToken(), "")
	wantError(t, code, r, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE")
}

// TestTC_ADMIN_718_TransactionsHTTP maps rows and the date filter.
func TestTC_ADMIN_718_TransactionsHTTP(t *testing.T) {
	e := newEnv(t)
	at := time.Date(2026, 11, 2, 3, 4, 5, 0, time.UTC)
	plan := "Basic"
	e.payment.Transactions = []domain.Transaction{{
		ID: uuid.Must(uuid.NewV7()), InvoiceID: uuid.Must(uuid.NewV7()), InvoiceNumber: "INV-1", OrganizationID: e.org,
		Purpose: "subscription", PlanName: &plan, AmountIDR: 199_000, PaymentMethod: "qris", Status: "success", ProcessedAt: &at, CreatedAt: at,
	}}
	code, r := e.do(t, http.MethodGet, "/admin/transactions?from=2026-11-01&to=2026-11-30&payment_method=qris", e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	rows := decode[[]map[string]any](t, r.Data)
	if len(rows) != 1 || rows[0]["invoice_number"] != "INV-1" || rows[0]["plan_name"] != "Basic" || rows[0]["amount_idr"] != float64(199_000) {
		t.Fatalf("rows = %v", rows)
	}
	f := e.payment.TxFilter
	if f.From == nil || f.From.Format(time.DateOnly) != "2026-11-01" || f.To.Format(time.DateOnly) != "2026-11-30" || f.PaymentMethod != "qris" {
		t.Fatalf("filter = %+v", f)
	}
	code, r = e.do(t, http.MethodGet, "/admin/transactions?from=2026-11-30&to=2026-11-01", e.adminToken(), "")
	wantFieldErr(t, code, r, "from", "invalid")
}

// TestTC_ADMIN_719_PlansHTTP: list, create 201, the 409 codes and 404.
func TestTC_ADMIN_719_PlansHTTP(t *testing.T) {
	e := newEnv(t)
	tok := e.adminToken()
	code, r := e.do(t, http.MethodPost, "/admin/plans", tok,
		`{"name":"Enterprise","slug":"enterprise","price_idr":2999000,"duration_days":365,"post_limit":100,"features":["100 job posts"]}`)
	if code != http.StatusCreated {
		t.Fatalf("create = %d %s", code, r.Error.Code)
	}
	p := decode[map[string]any](t, r.Data)
	if p["is_active"] != true || p["has_talent_pool"] != false || p["slug"] != "enterprise" {
		t.Fatalf("plan = %v", p)
	}
	id := p["id"].(string)
	code, r = e.do(t, http.MethodGet, "/admin/plans", tok, "")
	if code != http.StatusOK || len(decode[[]map[string]any](t, r.Data)) != 1 {
		t.Fatalf("list = %d %s", code, r.Data)
	}
	e.payment.Err["CreatePlan"] = domain.ErrSlugTaken
	code, r = e.do(t, http.MethodPost, "/admin/plans", tok, `{"name":"E","slug":"enterprise","price_idr":1,"duration_days":30,"post_limit":5}`)
	wantError(t, code, r, http.StatusConflict, "SLUG_TAKEN")
	e.payment.Err["UpdatePlan"] = domain.ErrInvalidState
	code, r = e.do(t, http.MethodPatch, "/admin/plans/"+id, tok, `{"price_idr":0}`)
	wantError(t, code, r, http.StatusConflict, "INVALID_STATE")
	e.payment.Err["DeletePlan"] = domain.ErrPlanInUse
	code, r = e.do(t, http.MethodDelete, "/admin/plans/"+id, tok, "")
	wantError(t, code, r, http.StatusConflict, "PLAN_IN_USE")
	delete(e.payment.Err, "DeletePlan")
	code, r = e.do(t, http.MethodDelete, "/admin/plans/"+id, tok, "")
	if code != http.StatusOK {
		t.Fatalf("delete = %d %s", code, r.Error.Code)
	}
	if d := decode[map[string]any](t, r.Data); d["id"] != id || d["deleted"] != false || d["is_active"] != false {
		t.Fatalf("delete = %v", d)
	}
	code, r = e.do(t, http.MethodDelete, "/admin/plans/"+uuid.Must(uuid.NewV7()).String(), tok, "")
	wantError(t, code, r, http.StatusNotFound, "NOT_FOUND")
	code, r = e.do(t, http.MethodPost, "/admin/plans", tok, `{"name":"   ","slug":"x","price_idr":1,"duration_days":30,"post_limit":5}`)
	wantFieldErr(t, code, r, "name", "required")
}

// TestTC_ADMIN_720_ContentHTTP: create, get, slug conflict, parent removal,
// publish twice, delete and 404.
func TestTC_ADMIN_720_ContentHTTP(t *testing.T) {
	e := newEnv(t)
	tok := e.adminToken()
	code, r := e.do(t, http.MethodPost, "/admin/content", tok,
		`{"slug":"help","title":"Help","body":"# Help","type":"page","metadata":{"seo_title":"Help"}}`)
	if code != http.StatusCreated {
		t.Fatalf("create = %d %s %+v", code, r.Error.Code, r.Errors)
	}
	parent := decode[map[string]any](t, r.Data)["id"].(string)
	code, r = e.do(t, http.MethodPost, "/admin/content", tok,
		`{"slug":"apply","title":"Applying","body":"Steps","type":"faq","status":"published","parent_id":"`+parent+`"}`)
	if code != http.StatusCreated {
		t.Fatalf("create child = %d %s", code, r.Error.Code)
	}
	child := decode[map[string]any](t, r.Data)
	if child["parent_id"] != parent || child["published_at"] == nil || child["author_id"] != e.admin.String() {
		t.Fatalf("child = %v", child)
	}
	id := child["id"].(string)
	code, r = e.do(t, http.MethodPost, "/admin/content", tok, `{"slug":"help","title":"Again","body":"x","type":"page"}`)
	wantError(t, code, r, http.StatusConflict, "SLUG_TAKEN")
	code, r = e.do(t, http.MethodPatch, "/admin/content/"+id, tok, `{"parent_id":null}`)
	if code != http.StatusOK || decode[map[string]any](t, r.Data)["parent_id"] != nil {
		t.Fatalf("remove parent = %d %s", code, r.Data)
	}
	code, r = e.do(t, http.MethodPatch, "/admin/content/"+id, tok, `{"parent_id":"`+id+`"}`)
	wantFieldErr(t, code, r, "parent_id", "invalid")
	code, r = e.do(t, http.MethodGet, "/admin/content/"+id, tok, "")
	if code != http.StatusOK || decode[map[string]any](t, r.Data)["body"] != "Steps" {
		t.Fatalf("get = %d %s", code, r.Data)
	}
	code, r = e.do(t, http.MethodGet, "/admin/content?type=faq&q=APPL", tok, "")
	rows := decode[[]map[string]any](t, r.Data)
	if code != http.StatusOK || len(rows) != 1 {
		t.Fatalf("list = %d %v", code, rows)
	}
	if _, ok := rows[0]["body"]; ok {
		t.Fatalf("list rows leave out body: %v", rows[0])
	}
	code, r = e.do(t, http.MethodPost, "/admin/content/"+id+"/publish", tok, "")
	wantError(t, code, r, http.StatusConflict, "INVALID_STATE")
	if code := e.status(t, http.MethodDelete, "/admin/content/"+id, tok); code != http.StatusNoContent {
		t.Fatalf("delete = %d, want 204", code)
	}
	code, r = e.do(t, http.MethodGet, "/admin/content/"+id, tok, "")
	wantError(t, code, r, http.StatusNotFound, "NOT_FOUND")
	code, r = e.do(t, http.MethodPost, "/admin/content", tok, `{"slug":"t","title":"`+strings.Repeat(" ", 3)+`","body":"x","type":"page"}`)
	wantFieldErr(t, code, r, "title", "required")
}
