package httptransport_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/transport/http/gen"
)

// seedReview stores a review in the Job fake and returns its id.
func (e *env) seedReview(status string) uuid.UUID {
	id := uuid.Must(uuid.NewV7())
	app := uuid.Must(uuid.NewV7())
	title := "Good internship"
	e.reviews.Items[id] = domain.CompanyReview{
		ID: id, OrganizationID: e.org, OrganizationName: "Acme", OrganizationSlug: "acme", UserID: e.seeker,
		ApplicationID: &app, RatingOverall: 5, RatingCulture: 4, RatingCompensation: 3, RatingWorkLifeBalance: 4,
		Title: &title, Body: "Clear tasks and a helpful mentor every week.", Status: status,
		CreatedAt: time.Date(2026, 11, 10, 8, 0, 0, 0, time.UTC),
	}
	return id
}

func reviewPaths(id uuid.UUID) []struct{ method, path, body string } {
	return []struct{ method, path, body string }{
		{http.MethodGet, "/admin/company-reviews", ""},
		{http.MethodPost, "/admin/company-reviews/" + id.String() + "/approve", ""},
		{http.MethodPost, "/admin/company-reviews/" + id.String() + "/reject", `{"reason":"spam"}`},
	}
}

func TestTC_REVIEW_1104_Unauthenticated(t *testing.T) {
	e := newEnv(t)
	id := e.seedReview(domain.CompanyReviewPending)
	for _, c := range reviewPaths(id) {
		code, r := e.do(t, c.method, c.path, "", c.body)
		if code != http.StatusUnauthorized || r.Error.Code != "UNAUTHORIZED" {
			t.Errorf("%s %s without token = %d %s, want 401", c.method, c.path, code, r.Error.Code)
		}
	}
	if len(e.reviews.Calls()) != 0 {
		t.Fatal("an anonymous caller must not reach Job")
	}
}

func TestTC_REVIEW_1104_NonAdminIsForbidden(t *testing.T) {
	e := newEnv(t)
	id := e.seedReview(domain.CompanyReviewPending)
	for _, role := range []string{"seeker", "employer", "campus"} {
		tok := e.token(role, uuid.Must(uuid.NewV7()))
		for _, c := range reviewPaths(id) {
			code, r := e.do(t, c.method, c.path, tok, c.body)
			if code != http.StatusForbidden || r.Error.Code != "ROLE_NOT_ALLOWED" {
				t.Errorf("%s %s %s = %d %s, want 403 ROLE_NOT_ALLOWED", role, c.method, c.path, code, r.Error.Code)
			}
		}
	}
	if len(e.reviews.Calls()) != 0 || len(e.logs.Entries) != 0 {
		t.Fatal("refused calls must not reach Job or the log")
	}
}

func TestTC_REVIEW_1104_ListHTTP(t *testing.T) {
	e := newEnv(t)
	id := e.seedReview(domain.CompanyReviewPending)
	e.seedReview(domain.CompanyReviewApproved)
	e.reviews.Total = 1
	code, r := e.do(t, http.MethodGet, "/admin/company-reviews", e.adminToken(), "")
	if code != http.StatusOK || !r.Success {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	var data []map[string]any
	if err := json.Unmarshal(r.Data, &data); err != nil {
		t.Fatal(err)
	}
	if len(data) != 1 || data[0]["id"] != id.String() || data[0]["status"] != "pending" {
		t.Fatalf("data = %v, want the pending review only", data)
	}
	row := data[0]
	for _, k := range []string{
		"organization_id", "organization_name", "organization_slug", "user_id", "application_id", "rating_overall",
		"rating_culture", "rating_compensation", "rating_work_life_balance", "title", "body", "moderated_by",
		"moderated_at", "created_at",
	} {
		if _, ok := row[k]; !ok {
			t.Errorf("row has no %s", k)
		}
	}
	if row["organization_slug"] != "acme" || row["rating_overall"] != float64(5) || row["user_id"] != e.seeker.String() ||
		row["moderated_by"] != nil || row["moderated_at"] != nil {
		t.Fatalf("row = %v", row)
	}
	var m gen.PageMeta
	if err := json.Unmarshal(r.Meta, &m); err != nil || m != (gen.PageMeta{Page: 1, PerPage: 20, Total: 1, TotalPages: 1}) {
		t.Fatalf("meta = %+v err = %v", m, err)
	}
	c := e.reviews.Calls()[0]
	if f, _ := c.Filter.(domain.CompanyReviewFilter); f.Status != "pending" || f.OrganizationID != nil || c.AdminID != e.admin {
		t.Fatalf("call = %+v", c)
	}
}

func TestTC_REVIEW_1104_ListFiltersHTTP(t *testing.T) {
	e := newEnv(t)
	e.reviews.Total = 45
	code, r := e.do(t, http.MethodGet, "/admin/company-reviews?status=rejected&organization_id="+e.org.String()+"&page=2&per_page=10",
		e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	c := e.reviews.Calls()[0]
	f, _ := c.Filter.(domain.CompanyReviewFilter)
	if f.Status != "rejected" || f.OrganizationID == nil || *f.OrganizationID != e.org || c.Offset != 10 || c.Limit != 10 {
		t.Fatalf("call = %+v", c)
	}
	var data []any
	if err := json.Unmarshal(r.Data, &data); err != nil || data == nil {
		t.Fatalf("an empty page is [], got %s", r.Data)
	}
	for _, q := range []string{"status=deleted", "organization_id=nope", "per_page=101", "page=0"} {
		code, r := e.do(t, http.MethodGet, "/admin/company-reviews?"+q, e.adminToken(), "")
		if code != http.StatusUnprocessableEntity && code != http.StatusBadRequest {
			t.Errorf("%s = %d %s, want 400/422", q, code, r.Error.Code)
		}
	}
}

func TestTC_REVIEW_1104_ApproveHTTP(t *testing.T) {
	e := newEnv(t)
	id := e.seedReview(domain.CompanyReviewRejected)
	code, r := e.do(t, http.MethodPost, "/admin/company-reviews/"+id.String()+"/approve", e.adminToken(), "")
	if code != http.StatusOK || !r.Success {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	var v gen.AdminCompanyReview
	if err := json.Unmarshal(r.Data, &v); err != nil || v.Status != "approved" || v.Id != id || v.ModeratedBy == nil || *v.ModeratedBy != e.admin {
		t.Fatalf("review = %+v err = %v", v, err)
	}
	if len(e.logs.Entries) != 1 {
		t.Fatalf("logs = %+v", e.logs.Entries)
	}
	l := e.logs.Entries[0]
	if l.Action != "approve" || l.EntityType != "company_review" || l.EntityID != id || l.AdminID != e.admin ||
		l.OldValue["status"] != "rejected" || l.NewValue["status"] != "approved" || l.Note != nil {
		t.Fatalf("log = %+v", l)
	}
}

func TestTC_REVIEW_1104_RejectHTTP(t *testing.T) {
	e := newEnv(t)
	id := e.seedReview(domain.CompanyReviewApproved)
	code, r := e.do(t, http.MethodPost, "/admin/company-reviews/"+id.String()+"/reject", e.adminToken(), `{"reason":" Names a colleague "}`)
	if code != http.StatusOK || !r.Success {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	var v gen.AdminCompanyReview
	if err := json.Unmarshal(r.Data, &v); err != nil || v.Status != "rejected" {
		t.Fatalf("review = %+v err = %v", v, err)
	}
	if c := e.reviews.Calls()[0]; c.Action != "reject" || c.Reason != "Names a colleague" {
		t.Fatalf("call = %+v", c)
	}
	l := e.logs.Entries[0]
	if l.Action != "reject" || l.EntityType != "company_review" || l.OldValue["status"] != "approved" ||
		l.NewValue["status"] != "rejected" || l.Note == nil || *l.Note != "Names a colleague" {
		t.Fatalf("log = %+v", l)
	}
}

func TestTC_REVIEW_1104_RejectValidationHTTP(t *testing.T) {
	e := newEnv(t)
	id := e.seedReview(domain.CompanyReviewPending)
	for _, body := range []string{
		`{"reason":""}`, `{"reason":"   "}`, `{}`, `{"reason":"` + strings.Repeat("x", 501) + `"}`,
	} {
		code, r := e.do(t, http.MethodPost, "/admin/company-reviews/"+id.String()+"/reject", e.adminToken(), body)
		if code != http.StatusUnprocessableEntity || r.Error.Code != "VALIDATION_FAILED" {
			t.Errorf("%s = %d %s, want 422", body, code, r.Error.Code)
			continue
		}
		found := false
		for _, fe := range r.Errors {
			found = found || strings.Contains(fe.Field, "reason")
		}
		if !found {
			t.Errorf("%s: errors %+v do not name reason", body, r.Errors)
		}
	}
	if len(e.reviews.Calls()) != 0 || len(e.logs.Entries) != 0 {
		t.Fatal("an invalid reason must not reach Job or the log")
	}
}

// TestTC_REVIEW_1104_ErrorMapping: the gRPC answers of Job as domain errors
// map to 404, 409 INVALID_STATE and 503 (ADR-0032 §5, API.md §10.10).
func TestTC_REVIEW_1104_ErrorMapping(t *testing.T) {
	e := newEnv(t)
	approved := e.seedReview(domain.CompanyReviewApproved)
	rejected := e.seedReview(domain.CompanyReviewRejected)
	tok := e.adminToken()
	cases := []struct {
		name, path, body string
		status           int
		code             string
	}{
		{"approve approved", "/admin/company-reviews/" + approved.String() + "/approve", "", http.StatusConflict, "INVALID_STATE"},
		{"reject rejected", "/admin/company-reviews/" + rejected.String() + "/reject", `{"reason":"spam"}`, http.StatusConflict, "INVALID_STATE"},
		{"approve unknown", "/admin/company-reviews/" + uuid.Must(uuid.NewV7()).String() + "/approve", "", http.StatusNotFound, "NOT_FOUND"},
		{"reject unknown", "/admin/company-reviews/" + uuid.Must(uuid.NewV7()).String() + "/reject", `{"reason":"spam"}`, http.StatusNotFound, "NOT_FOUND"},
	}
	for _, c := range cases {
		code, r := e.do(t, http.MethodPost, c.path, tok, c.body)
		if code != c.status || r.Error.Code != c.code {
			t.Errorf("%s = %d %s, want %d %s", c.name, code, r.Error.Code, c.status, c.code)
		}
	}
	e.reviews.Err["ModerateCompanyReview"] = domain.ErrUnavailable
	e.reviews.Err["ListCompanyReviews"] = domain.ErrUnavailable
	for _, c := range reviewPaths(approved) {
		code, r := e.do(t, c.method, c.path, tok, c.body)
		if code != http.StatusServiceUnavailable || r.Error.Code != "SERVICE_UNAVAILABLE" {
			t.Errorf("%s %s = %d %s, want 503", c.method, c.path, code, r.Error.Code)
		}
	}
	if len(e.logs.Entries) != 0 {
		t.Fatalf("refused decisions must not be logged: %+v", e.logs.Entries)
	}
	code, r := e.do(t, http.MethodPost, "/admin/company-reviews/not-a-uuid/approve", tok, "")
	if code != http.StatusBadRequest && code != http.StatusUnprocessableEntity {
		t.Fatalf("bad id = %d %s, want 400/422", code, r.Error.Code)
	}
}

func TestTC_REVIEW_1104_LogFailureIs500(t *testing.T) {
	e := newEnv(t)
	id := e.seedReview(domain.CompanyReviewPending)
	e.logs.Err = context.DeadlineExceeded
	code, _ := e.do(t, http.MethodPost, "/admin/company-reviews/"+id.String()+"/approve", e.adminToken(), "")
	if code != http.StatusInternalServerError {
		t.Fatalf("= %d, want 500", code)
	}
}

func TestTC_REVIEW_1104_LogsFilterHTTP(t *testing.T) {
	e := newEnv(t)
	code, r := e.do(t, http.MethodGet, "/admin/moderation-logs?entity_type=company_review", e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	if e.logs.Listed.Filter.EntityType != "company_review" {
		t.Fatalf("filter = %+v", e.logs.Listed.Filter)
	}
	id := uuid.Must(uuid.NewV7())
	note := "spam"
	e.logs.Stored = []domain.LogEntry{{
		ID: uuid.Must(uuid.NewV7()), AdminID: e.admin, Action: "reject", EntityType: "company_review", EntityID: id,
		OldValue: map[string]any{"status": "pending"}, NewValue: map[string]any{"status": "rejected"}, Note: &note, CreatedAt: time.Now(),
	}}
	e.logs.Total = 1
	code, r = e.do(t, http.MethodGet, "/admin/moderation-logs", e.adminToken(), "")
	if code != http.StatusOK {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	var data []gen.ModerationLog
	if err := json.Unmarshal(r.Data, &data); err != nil || len(data) != 1 || data[0].EntityType != gen.ModerationEntityTypeCompanyReview {
		t.Fatalf("data = %+v err = %v", data, err)
	}
}

// recordingLimiter denies every request of the operations in deny and
// records the rule of each limited request.
type recordingLimiter struct {
	mu    sync.Mutex
	rules map[string]ratelimit.Rule
	deny  map[string]bool
}

func (l *recordingLimiter) Allow(_ context.Context, rule ratelimit.Rule, _ string) (ratelimit.Decision, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.rules[rule.Name] = rule
	if l.deny[rule.Name] {
		return ratelimit.Decision{Allowed: false, RetryAfter: 30 * time.Second}, nil
	}
	return ratelimit.Decision{Allowed: true}, nil
}

// TestTC_REVIEW_1104_MutationRateLimit: approve and reject are limited to
// 60 per minute per admin, answered 429 with Retry-After (ADR-0032 §5).
func TestTC_REVIEW_1104_MutationRateLimit(t *testing.T) {
	lim := &recordingLimiter{rules: map[string]ratelimit.Rule{}, deny: map[string]bool{
		"AdminApproveCompanyReview": true, "AdminRejectCompanyReview": true,
	}}
	e := newEnvWithLimiter(t, lim)
	id := e.seedReview(domain.CompanyReviewPending)
	for _, c := range reviewPaths(id)[1:] {
		req := httptest.NewRequestWithContext(t.Context(), c.method, "/api/v1"+c.path, strings.NewReader(c.body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+e.adminToken())
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, req)
		if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
			t.Errorf("%s = %d Retry-After %q, want 429 with Retry-After", c.path, rec.Code, rec.Header().Get("Retry-After"))
		}
	}
	for _, name := range []string{"AdminApproveCompanyReview", "AdminRejectCompanyReview"} {
		r, ok := lim.rules[name]
		if !ok || r.Limit != 60 || r.Window != time.Minute {
			t.Errorf("%s rule = %+v (seen %v), want 60 per minute", name, r, ok)
		}
	}
	if len(e.reviews.Calls()) != 0 || len(e.logs.Entries) != 0 {
		t.Fatal("a limited request must not reach Job or the log")
	}
}
