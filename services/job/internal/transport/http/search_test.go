package httptransport_test

import (
	"net/http"
	"strings"
	"testing"
)

// TC-JOB-311..TC-JOB-314: search and the public detail are open to
// anonymous callers (a token that is not valid is ignored); the contract
// rejects parameters outside the schema before the use case runs, as
// 422 VALIDATION_FAILED (API.md §1: 400 is only an unparsable request).
func TestTC_JOB_314_SearchContract(t *testing.T) {
	e := newJobsHTTPEnv(t)
	for _, q := range []string{
		"per_page=101", "per_page=0", "page=0", "page=x", "sort=salary", "employment_type=boss",
		"experience_level=senior", "is_remote=yes", "salary_min=-5", "salary_max=abc", "category_id=1",
		"organization_id=zz", "experience_years_min=51", "experience_years_min=-1", "q=" + strings.Repeat("k", 201),
		"location_city=" + strings.Repeat("c", 101),
	} {
		r := e.do(t, http.MethodGet, "/api/v1/jobs?"+q, "", nil)
		if r.Status != http.StatusUnprocessableEntity || errCode(r) != "VALIDATION_FAILED" {
			t.Errorf("%s: status %d, want 422 (%v)", q, r.Status, r.Body)
		}
	}
	if r := e.do(t, http.MethodGet, "/api/v1/public/jobs/Not_A_Slug", "", nil); r.Status != http.StatusUnprocessableEntity {
		t.Errorf("bad slug: %d", r.Status)
	}
}

// TC-JOB-312: a salary range whose minimum exceeds its maximum is a
// semantic error, reported before the store is read.
func TestTC_JOB_312_SalaryRangeIsUnprocessable(t *testing.T) {
	e := newJobsHTTPEnv(t)
	r := e.do(t, http.MethodGet, "/api/v1/jobs?salary_min=5000000&salary_max=1000000", "", nil)
	if r.Status != http.StatusUnprocessableEntity || r.fieldCodes()["salary_min"] != "out_of_range" {
		t.Fatalf("status %d %v", r.Status, r.Body)
	}
}

func errCode(r response) string {
	e, _ := r.Body["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}
