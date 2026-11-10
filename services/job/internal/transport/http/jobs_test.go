package httptransport_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	httptransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/http"
)

func newJobsHTTPEnv(t *testing.T) *httpEnv {
	t.Helper()
	return newHTTPEnv(t, organization.New(organization.DefaultConfig(), organization.Deps{}), func(o *httptransport.Options) {
		o.Jobs = jobs.New(jobs.DefaultConfig(), jobs.Deps{})
	})
}

func validJobBody() map[string]any {
	return map[string]any{
		"title": "Frontend Intern", "description": strings.Repeat("x", 60),
		"employment_type": "internship", "experience_level": "internship",
	}
}

// TC-JOB-301..TC-JOB-309: job management needs a bearer token; the category
// tree does not.
func TestTC_JOB_301_AnonymousIsUnauthorized(t *testing.T) {
	e := newJobsHTTPEnv(t)
	for _, p := range []struct {
		method, path string
		body         any
	}{
		{http.MethodPost, "/api/v1/jobs", validJobBody()},
		{http.MethodGet, "/api/v1/jobs/my", nil},
		{http.MethodGet, "/api/v1/jobs/entitlements", nil},
		{http.MethodGet, "/api/v1/jobs/" + someID, nil},
		{http.MethodPatch, "/api/v1/jobs/" + someID, map[string]any{"title": "Backend Intern"}},
		{http.MethodDelete, "/api/v1/jobs/" + someID, nil},
		{http.MethodPost, "/api/v1/jobs/" + someID + "/publish", nil},
		{http.MethodPost, "/api/v1/jobs/" + someID + "/close", nil},
		{http.MethodPost, "/api/v1/jobs/" + someID + "/duplicate", nil},
	} {
		if r := e.do(t, p.method, p.path, "", p.body); r.Status != http.StatusUnauthorized {
			t.Fatalf("%s %s = %d %v", p.method, p.path, r.Status, r.Body)
		}
	}
}

// TC-JOB-310: the contract rejects short titles and descriptions and
// malformed fields before the use case runs.
func TestTC_JOB_310_ContractValidation(t *testing.T) {
	e := newJobsHTTPEnv(t)
	tok := e.token(t, someID, "employer")
	with := func(k string, v any) map[string]any {
		b := validJobBody()
		b[k] = v
		return b
	}
	without := func(k string) map[string]any {
		b := validJobBody()
		delete(b, k)
		return b
	}
	cases := []struct {
		name, method, path string
		body               any
		status             int
		field              string
	}{
		{"title 4 chars", http.MethodPost, "/api/v1/jobs", with("title", "Devs"), 422, "title"},
		{"description 49 chars", http.MethodPost, "/api/v1/jobs", with("description", strings.Repeat("x", 49)), 422, "description"},
		{"no title", http.MethodPost, "/api/v1/jobs", without("title"), 422, "title"},
		{"no employment type", http.MethodPost, "/api/v1/jobs", without("employment_type"), 422, "employment_type"},
		{"bad employment type", http.MethodPost, "/api/v1/jobs", with("employment_type", "volunteer"), 422, "employment_type"},
		{"senior level", http.MethodPost, "/api/v1/jobs", with("experience_level", "senior"), 422, "experience_level"},
		{"negative salary", http.MethodPost, "/api/v1/jobs", with("salary_min", -1), 422, "salary_min"},
		{"bad date", http.MethodPost, "/api/v1/jobs", with("application_deadline", "31-12-2026"), 422, "application_deadline"},
		{"bad currency", http.MethodPost, "/api/v1/jobs", with("currency", "idr"), 422, "currency"},
		{"too many skills", http.MethodPost, "/api/v1/jobs", with("required_skills", make([]string, 21)), 422, "required_skills"},
		{"slug in body", http.MethodPost, "/api/v1/jobs", with("slug", "x"), 422, ""},
		{"status in body", http.MethodPost, "/api/v1/jobs", with("status", "active"), 422, ""},
		{"empty patch", http.MethodPatch, "/api/v1/jobs/" + someID, map[string]any{}, 422, ""},
		{"null title", http.MethodPatch, "/api/v1/jobs/" + someID, map[string]any{"title": nil}, 422, "title"},
		{"malformed json", http.MethodPost, "/api/v1/jobs", "{", 400, ""},
		{"bad job id", http.MethodGet, "/api/v1/jobs/xyz", nil, 422, ""},
		{"bad sort", http.MethodGet, "/api/v1/jobs/my?sort=title", nil, 422, ""},
		{"per page 101", http.MethodGet, "/api/v1/jobs/my?per_page=101", nil, 422, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := e.do(t, tc.method, tc.path, tok, tc.body)
			if r.Status != tc.status {
				t.Fatalf("status = %d, want %d (%v)", r.Status, tc.status, r.Body)
			}
			if tc.field != "" {
				if _, ok := r.fieldCodes()[tc.field]; !ok {
					t.Fatalf("errors = %v, want field %s", r.Body["errors"], tc.field)
				}
			}
		})
	}
}
