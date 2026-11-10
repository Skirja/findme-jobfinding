//go:build integration

package httptransport_test

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs/jobstest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/saved"
	httptransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/http"
)

const subjectAlert = "findme.job.alert_triggered.v1"

type savedEnv struct {
	*jobsEnv
	saved *saved.Service
	clock *testClock
}

// testClock is a settable clock for the digest windows.
type testClock struct{ t time.Time }

func (c *testClock) now() time.Time { return c.t }

func newSavedEnv(t *testing.T) *savedEnv {
	t.Helper()
	e := &savedEnv{clock: &testClock{t: time.Now()}}
	e.jobsEnv = newJobsEnvWith(t, func(je *jobsEnv, s *stackEnv, o *httptransport.Options) {
		// The search and job detail carry is_saved: wire the S7 ports.
		cfg := jobs.DefaultConfig()
		cfg.CommitRetryDelay = 0
		cfg.SkillTTL = 0
		store := postgres.NewJobStore(s.pool)
		je.svc = jobs.New(cfg, jobs.Deps{
			Store: store, Search: store, Entitlements: je.ents, Skills: je.skills,
			Views: jobstest.NewViews(), Logos: jobstest.Logos{},
			Clock: time.Now, Background: func(f func()) { f() },
		})
		o.Jobs = je.svc
		e.saved = saved.New(saved.DefaultConfig(), saved.Deps{Store: postgres.NewSavedStore(s.pool), Clock: e.clock.now})
		o.Saved = e.saved
	})
	return e
}

// publishedJob publishes a job of a new company and returns its id and the
// owner's token.
func (e *savedEnv) publishedJob(t *testing.T, org string, extra map[string]any) (string, string) {
	t.Helper()
	orgID, owner := e.company(t, org)
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Pro", Posts: 20})
	return e.publishMore(t, owner, extra), owner
}

func (e *savedEnv) publishMore(t *testing.T, owner string, extra map[string]any) string {
	t.Helper()
	id := e.create(t, owner, extra)["id"].(string)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil), 200, "")
	return id
}

func (e *savedEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// alerts returns the alert events of a saved search, checked against the
// event contract.
func (e *savedEnv) alerts(t *testing.T, searchID string) []map[string]any {
	t.Helper()
	ae := &appsEnv{jobsEnv: e.jobsEnv}
	return ae.events(t, subjectAlert, searchID)
}

func (e *savedEnv) createSearch(t *testing.T, tok string, body map[string]any) map[string]any {
	t.Helper()
	r := e.do(t, http.MethodPost, "/api/v1/saved-searches", tok, body)
	want(t, r, 201, "")
	return r.data()
}

func jobIDs(ev map[string]any) []string {
	ids, _ := ev["job_ids"].([]any)
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i], _ = id.(string)
	}
	return out
}

func savedFlag(t *testing.T, items []map[string]any, id string) bool {
	t.Helper()
	for _, it := range items {
		if it["id"] == id {
			v, ok := it["is_saved"].(bool)
			if !ok {
				t.Fatalf("is_saved missing in %v", it)
			}
			return v
		}
	}
	t.Fatalf("job %s not in %v", id, items)
	return false
}

// TC-JOB-351: a seeker saves a job; saving again is idempotent; only a job
// with a public page can be saved; search and detail show is_saved to that
// seeker only.
func TestTC_JOB_351_SaveJob(t *testing.T) {
	e := newSavedEnv(t)
	jobID, owner := e.publishedJob(t, "Tech Startup", nil)
	_, seeker := e.user(t, "seeker")
	_, other := e.user(t, "seeker")

	r := e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/save", seeker, nil)
	want(t, r, 201, "")
	first := r.data()
	if first["job_id"] != jobID || first["saved_at"] == nil {
		t.Fatalf("saved = %v", first)
	}
	r = e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/save", seeker, nil)
	want(t, r, 200, "")
	if r.data()["saved_at"] != first["saved_at"] {
		t.Fatalf("second save changed saved_at: %v vs %v", r.data(), first)
	}
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM saved_jobs WHERE job_id = $1`, jobID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("rows = %d %v", n, err)
	}

	// is_saved in search results and the job detail.
	search := e.do(t, http.MethodGet, "/api/v1/jobs", seeker, nil)
	want(t, search, 200, "")
	if !savedFlag(t, list(search), jobID) {
		t.Fatal("search: is_saved false for the saver")
	}
	for _, tok := range []string{other, owner, ""} {
		r := e.do(t, http.MethodGet, "/api/v1/jobs", tok, nil)
		want(t, r, 200, "")
		if savedFlag(t, list(r), jobID) {
			t.Fatalf("search: is_saved true for another caller %q", tok)
		}
	}
	slug := list(search)[0]["slug"].(string)
	d := e.do(t, http.MethodGet, "/api/v1/public/jobs/"+slug, seeker, nil)
	want(t, d, 200, "")
	if d.data()["is_saved"] != true {
		t.Fatalf("detail is_saved = %v", d.data()["is_saved"])
	}
	d = e.do(t, http.MethodGet, "/api/v1/public/jobs/"+slug, "", nil)
	want(t, d, 200, "")
	if d.data()["is_saved"] != false {
		t.Fatalf("anonymous detail is_saved = %v", d.data()["is_saved"])
	}

	// A closed job keeps its page and can be saved.
	closed := e.publishMore(t, owner, map[string]any{"title": "Backend Intern"})
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+closed+"/close", owner, nil), 200, "")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+closed+"/save", seeker, nil), 201, "")

	// Jobs without a public page.
	draft := e.create(t, owner, nil)["id"].(string)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+draft+"/save", seeker, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+uuid.NewString()+"/save", seeker, nil), 404, "NOT_FOUND")
	rejected := e.publishMore(t, owner, map[string]any{"title": "Data Intern"})
	e.exec(t, `UPDATE jobs SET moderation_status = 'rejected' WHERE id = $1`, rejected)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+rejected+"/save", seeker, nil), 404, "NOT_FOUND")
	campus := e.publishMore(t, owner, map[string]any{"title": "QA Intern"})
	e.exec(t, `UPDATE jobs SET visibility = 'campus_only', audience_organization_id = organization_id WHERE id = $1`, campus)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+campus+"/save", seeker, nil), 404, "NOT_FOUND")

	// Roles and input.
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/save", "", nil), 401, "")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/save", owner, nil), 403, "ROLE_NOT_ALLOWED")
	_, admin := e.user(t, "admin")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/save", admin, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/not-a-uuid/save", seeker, nil), 422, "VALIDATION_FAILED")
}

// TC-JOB-352: unsave removes the bookmark and is idempotent.
func TestTC_JOB_352_UnsaveJob(t *testing.T) {
	e := newSavedEnv(t)
	jobID, owner := e.publishedJob(t, "Tech Startup", nil)
	_, seeker := e.user(t, "seeker")
	_, other := e.user(t, "seeker")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/save", seeker, nil), 201, "")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/save", other, nil), 201, "")

	want(t, e.do(t, http.MethodDelete, "/api/v1/jobs/"+jobID+"/save", seeker, nil), 200, "")
	want(t, e.do(t, http.MethodDelete, "/api/v1/jobs/"+jobID+"/save", seeker, nil), 200, "")
	want(t, e.do(t, http.MethodDelete, "/api/v1/jobs/"+uuid.NewString()+"/save", seeker, nil), 200, "")
	r := e.do(t, http.MethodGet, "/api/v1/saved-jobs", seeker, nil)
	want(t, r, 200, "")
	if len(list(r)) != 0 {
		t.Fatalf("saved after unsave = %v", list(r))
	}
	// Another seeker's bookmark is untouched.
	r = e.do(t, http.MethodGet, "/api/v1/saved-jobs", other, nil)
	want(t, r, 200, "")
	if len(list(r)) != 1 {
		t.Fatalf("other's saved = %v", list(r))
	}
	search := e.do(t, http.MethodGet, "/api/v1/jobs", seeker, nil)
	want(t, search, 200, "")
	if savedFlag(t, list(search), jobID) {
		t.Fatal("is_saved still true after unsave")
	}

	want(t, e.do(t, http.MethodDelete, "/api/v1/jobs/"+jobID+"/save", "", nil), 401, "")
	want(t, e.do(t, http.MethodDelete, "/api/v1/jobs/"+jobID+"/save", owner, nil), 403, "ROLE_NOT_ALLOWED")
}

// TC-JOB-353: the saved list is the caller's, newest save first, paged,
// keeps closed jobs with their status and leaves out jobs without a page.
func TestTC_JOB_353_ListSavedJobs(t *testing.T) {
	e := newSavedEnv(t)
	first, owner := e.publishedJob(t, "Tech Startup", map[string]any{"title": "Frontend Intern"})
	second := e.publishMore(t, owner, map[string]any{"title": "Backend Intern"})
	third := e.publishMore(t, owner, map[string]any{"title": "Mobile Intern"})
	gone := e.publishMore(t, owner, map[string]any{"title": "Gone Intern"})
	_, seeker := e.user(t, "seeker")
	_, other := e.user(t, "seeker")

	for _, id := range []string{first, second, third, gone} {
		want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/save", seeker, nil), 201, "")
		e.clock.t = e.clock.t.Add(time.Second)
	}
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+first+"/close", owner, nil), 200, "")
	e.exec(t, `UPDATE jobs SET deleted_at = now() WHERE id = $1`, gone)

	r := e.do(t, http.MethodGet, "/api/v1/saved-jobs", seeker, nil)
	want(t, r, 200, "")
	items := list(r)
	if len(items) != 3 || items[0]["id"] != third || items[1]["id"] != second || items[2]["id"] != first {
		t.Fatalf("saved = %v", items)
	}
	if items[2]["status"] != "closed" || items[0]["status"] != "active" || items[0]["title"] != "Mobile Intern" ||
		items[0]["saved_at"] == nil || items[0]["organization"].(map[string]any)["name"] != "Tech Startup" {
		t.Fatalf("items = %v", items)
	}
	meta := r.Body["meta"].(map[string]any)
	if meta["total"] != float64(3) || meta["page"] != float64(1) {
		t.Fatalf("meta = %v", meta)
	}
	r = e.do(t, http.MethodGet, "/api/v1/saved-jobs?per_page=2&page=2", seeker, nil)
	want(t, r, 200, "")
	if items := list(r); len(items) != 1 || items[0]["id"] != first || r.Body["meta"].(map[string]any)["total_pages"] != float64(2) {
		t.Fatalf("page 2 = %v %v", items, r.Body["meta"])
	}
	want(t, e.do(t, http.MethodGet, "/api/v1/saved-jobs?per_page=101", seeker, nil), 422, "VALIDATION_FAILED")

	// Another seeker sees none of them.
	r = e.do(t, http.MethodGet, "/api/v1/saved-jobs", other, nil)
	want(t, r, 200, "")
	if len(list(r)) != 0 || r.Body["meta"].(map[string]any)["total"] != float64(0) {
		t.Fatalf("other = %v", r.Body)
	}
	want(t, e.do(t, http.MethodGet, "/api/v1/saved-jobs", "", nil), 401, "")
	want(t, e.do(t, http.MethodGet, "/api/v1/saved-jobs", owner, nil), 403, "ROLE_NOT_ALLOWED")
}

// TC-JOB-354: a seeker creates saved searches with filters and a
// frequency; input and the cap of 20 are checked.
func TestTC_JOB_354_CreateSavedSearch(t *testing.T) {
	e := newSavedEnv(t)
	_, owner := e.company(t, "Tech Startup")
	_, seeker := e.user(t, "seeker")

	d := e.createSearch(t, seeker, map[string]any{
		"name": "  Frontend Intern in Jakarta ",
		"filter_params": map[string]any{
			"q": "frontend", "employment_type": []string{"internship"}, "experience_level": []string{"internship"},
			"location_city": "Jakarta", "salary_min": 3000000, "is_remote": false,
		},
		"alert_frequency": "daily",
	})
	if d["name"] != "Frontend Intern in Jakarta" || d["alert_frequency"] != "daily" || d["last_alert_at"] != nil || d["id"] == nil {
		t.Fatalf("created = %v", d)
	}
	f := d["filter_params"].(map[string]any)
	if f["q"] != "frontend" || f["location_city"] != "Jakarta" || f["salary_min"] != float64(3000000) || f["is_remote"] != false ||
		f["employment_type"].([]any)[0] != "internship" {
		t.Fatalf("filter = %v", f)
	}
	// The frequency defaults to off.
	d = e.createSearch(t, seeker, map[string]any{"name": "Remote", "filter_params": map[string]any{"is_remote": true}})
	if d["alert_frequency"] != "off" {
		t.Fatalf("default frequency = %v", d["alert_frequency"])
	}
	r := e.do(t, http.MethodGet, "/api/v1/saved-searches", seeker, nil)
	want(t, r, 200, "")
	if items := list(r); len(items) != 2 || items[0]["name"] != "Remote" {
		t.Fatalf("list = %v", items)
	}

	// Validation.
	for _, body := range []map[string]any{
		{"name": "   ", "filter_params": map[string]any{}},
		{"name": "x", "filter_params": map[string]any{}, "alert_frequency": "hourly"},
		{"name": "x", "filter_params": map[string]any{"salary_min": 5000000, "salary_max": 1000000}},
		{"name": "x", "filter_params": map[string]any{"employment_type": []string{"volunteer"}}},
		{"name": "x", "filter_params": map[string]any{"unknown": 1}},
		{"name": "x"},
		{"name": strings.Repeat("a", 101), "filter_params": map[string]any{}},
	} {
		want(t, e.do(t, http.MethodPost, "/api/v1/saved-searches", seeker, body), 422, "VALIDATION_FAILED")
	}

	// The cap of 20.
	for i := 2; i < 20; i++ {
		e.createSearch(t, seeker, map[string]any{"name": "s" + strconv.Itoa(i), "filter_params": map[string]any{}})
	}
	want(t, e.do(t, http.MethodPost, "/api/v1/saved-searches", seeker, map[string]any{"name": "21", "filter_params": map[string]any{}}), 422, "LIMIT_REACHED")

	// Roles.
	body := map[string]any{"name": "x", "filter_params": map[string]any{}}
	want(t, e.do(t, http.MethodPost, "/api/v1/saved-searches", "", body), 401, "")
	want(t, e.do(t, http.MethodPost, "/api/v1/saved-searches", owner, body), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodGet, "/api/v1/saved-searches", owner, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodGet, "/api/v1/saved-searches", "", nil), 401, "")
}

// TC-JOB-356: a seeker updates and deletes their own saved searches only.
func TestTC_JOB_356_UpdateDeleteSavedSearch(t *testing.T) {
	e := newSavedEnv(t)
	_, owner := e.company(t, "Tech Startup")
	_, seeker := e.user(t, "seeker")
	_, other := e.user(t, "seeker")
	id := e.createSearch(t, seeker, map[string]any{"name": "Frontend", "filter_params": map[string]any{"q": "frontend"}})["id"].(string)
	path := "/api/v1/saved-searches/" + id

	r := e.do(t, http.MethodPatch, path, seeker, map[string]any{"alert_frequency": "weekly"})
	want(t, r, 200, "")
	if d := r.data(); d["alert_frequency"] != "weekly" || d["name"] != "Frontend" || d["filter_params"].(map[string]any)["q"] != "frontend" {
		t.Fatalf("patched = %v", d)
	}
	r = e.do(t, http.MethodPatch, path, seeker, map[string]any{"name": "Svelte", "filter_params": map[string]any{"q": "svelte", "is_remote": true}})
	want(t, r, 200, "")
	if d := r.data(); d["name"] != "Svelte" || d["alert_frequency"] != "weekly" || d["filter_params"].(map[string]any)["is_remote"] != true {
		t.Fatalf("patched = %v", d)
	}

	want(t, e.do(t, http.MethodPatch, path, seeker, map[string]any{}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPatch, path, seeker, map[string]any{"name": ""}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPatch, path, seeker, map[string]any{"alert_frequency": "monthly"}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPatch, path, other, map[string]any{"name": "Mine"}), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodPatch, "/api/v1/saved-searches/"+uuid.NewString(), seeker, map[string]any{"name": "x"}), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodPatch, path, owner, map[string]any{"name": "x"}), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodPatch, path, "", map[string]any{"name": "x"}), 401, "")

	want(t, e.do(t, http.MethodDelete, path, other, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodDelete, path, owner, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodDelete, path, seeker, nil), 200, "")
	want(t, e.do(t, http.MethodDelete, path, seeker, nil), 404, "NOT_FOUND")
	r = e.do(t, http.MethodGet, "/api/v1/saved-searches", seeker, nil)
	want(t, r, 200, "")
	if len(list(r)) != 0 {
		t.Fatalf("after delete = %v", list(r))
	}
}

// TC-JOB-355: instant searches are alerted when a matching job is posted;
// other frequencies and non-matching searches are not; the same job is
// never alerted twice to the same search.
func TestTC_JOB_355_InstantAlerts(t *testing.T) {
	e := newSavedEnv(t)
	seekerID, seeker := e.user(t, "seeker")
	match := e.createSearch(t, seeker, map[string]any{"name": "Frontend Jakarta", "alert_frequency": "instant",
		"filter_params": map[string]any{"q": "frontend", "employment_type": []string{"internship"}, "location_city": "jakarta"}})["id"].(string)
	miss := e.createSearch(t, seeker, map[string]any{"name": "Backend", "alert_frequency": "instant",
		"filter_params": map[string]any{"q": "backend"}})["id"].(string)
	remote := e.createSearch(t, seeker, map[string]any{"name": "Remote only", "alert_frequency": "instant",
		"filter_params": map[string]any{"is_remote": true}})["id"].(string)
	daily := e.createSearch(t, seeker, map[string]any{"name": "Daily frontend", "alert_frequency": "daily",
		"filter_params": map[string]any{"q": "frontend"}})["id"].(string)
	off := e.createSearch(t, seeker, map[string]any{"name": "Off", "filter_params": map[string]any{"q": "frontend"}})["id"].(string)

	jobID, _ := e.publishedJob(t, "Tech Startup", map[string]any{"location_city": "Jakarta"})
	n, err := e.saved.MatchPosted(t.Context(), uuid.MustParse(jobID))
	if err != nil || n != 1 {
		t.Fatalf("MatchPosted = %d, %v", n, err)
	}
	evs := e.alerts(t, match)
	if len(evs) != 1 {
		t.Fatalf("alerts = %v", evs)
	}
	ev := evs[0]
	jobs, _ := ev["jobs"].([]any)
	if ev["user_id"] != seekerID.String() || ev["alert_frequency"] != "instant" || ev["saved_search_name"] != "Frontend Jakarta" ||
		len(jobIDs(ev)) != 1 || jobIDs(ev)[0] != jobID || len(jobs) != 1 ||
		jobs[0].(map[string]any)["title"] != "Frontend Intern" || jobs[0].(map[string]any)["organization_name"] != "Tech Startup" {
		t.Fatalf("event = %v", ev)
	}
	for _, id := range []string{miss, remote, daily, off} {
		if evs := e.alerts(t, id); len(evs) != 0 {
			t.Fatalf("search %s alerted: %v", id, evs)
		}
	}
	r := e.do(t, http.MethodGet, "/api/v1/saved-searches", seeker, nil)
	for _, s := range list(r) {
		if (s["id"] == match) != (s["last_alert_at"] != nil) {
			t.Fatalf("last_alert_at = %v", s)
		}
	}

	// A redelivered event alerts nothing again.
	if n, err := e.saved.MatchPosted(t.Context(), uuid.MustParse(jobID)); err != nil || n != 0 {
		t.Fatalf("replay = %d, %v", n, err)
	}
	// Changing the frequency or the filters never re-alerts the job.
	want(t, e.do(t, http.MethodPatch, "/api/v1/saved-searches/"+match, seeker, map[string]any{"filter_params": map[string]any{"q": "frontend intern"}}), 200, "")
	if n, err := e.saved.MatchPosted(t.Context(), uuid.MustParse(jobID)); err != nil || n != 0 {
		t.Fatalf("after patch = %d, %v", n, err)
	}
	if len(e.alerts(t, match)) != 1 {
		t.Fatal("job alerted twice to the same search")
	}
}

// TC-JOB-355: daily and weekly searches get one digest per window with
// the new matches posted after the search was saved, at most 20 jobs, and
// no job twice.
func TestTC_JOB_355_DigestAlerts(t *testing.T) {
	e := newSavedEnv(t)
	_, seeker := e.user(t, "seeker")
	daily := e.createSearch(t, seeker, map[string]any{"name": "Daily", "alert_frequency": "daily",
		"filter_params": map[string]any{"q": "intern"}})["id"].(string)
	weekly := e.createSearch(t, seeker, map[string]any{"name": "Weekly", "alert_frequency": "weekly",
		"filter_params": map[string]any{"employment_type": []string{"internship"}}})["id"].(string)
	instant := e.createSearch(t, seeker, map[string]any{"name": "Instant", "alert_frequency": "instant",
		"filter_params": map[string]any{"q": "intern"}})["id"].(string)
	// The searches were saved three days ago.
	e.exec(t, `UPDATE saved_searches SET created_at = now() - interval '3 days'`)

	old, owner := e.publishedJob(t, "Tech Startup", map[string]any{"title": "Old Intern"})
	e.exec(t, `UPDATE jobs SET posted_at = now() - interval '4 days' WHERE id = $1`, old)
	a := e.publishMore(t, owner, map[string]any{"title": "Frontend Intern"})
	b := e.publishMore(t, owner, map[string]any{"title": "Backend Intern"})
	e.exec(t, `UPDATE jobs SET posted_at = now() - interval '1 hour' WHERE id = $1`, a)
	closed := e.publishMore(t, owner, map[string]any{"title": "Closed Intern"})
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+closed+"/close", owner, nil), 200, "")

	n, err := e.saved.RunDigest(t.Context())
	if err != nil || n != 1 {
		t.Fatalf("RunDigest = %d, %v", n, err)
	}
	evs := e.alerts(t, daily)
	if len(evs) != 1 || evs[0]["alert_frequency"] != "daily" {
		t.Fatalf("daily alerts = %v", evs)
	}
	if ids := jobIDs(evs[0]); len(ids) != 2 || ids[0] != b || ids[1] != a {
		t.Fatalf("daily jobs = %v (want %s, %s; old %s and closed %s left out)", ids, b, a, old, closed)
	}
	// The weekly search is not due yet, the instant one is not a digest.
	if len(e.alerts(t, weekly)) != 0 || len(e.alerts(t, instant)) != 0 {
		t.Fatal("weekly or instant search got a digest")
	}

	// Within the window nothing more is sent, even with a new match.
	c := e.publishMore(t, owner, map[string]any{"title": "Data Intern"})
	if n, err := e.saved.RunDigest(t.Context()); err != nil || n != 0 {
		t.Fatalf("within window = %d, %v", n, err)
	}
	// One window later only the new job is sent.
	e.clock.t = e.clock.t.Add(25 * time.Hour)
	if n, err := e.saved.RunDigest(t.Context()); err != nil || n != 1 {
		t.Fatalf("next window = %d, %v", n, err)
	}
	evs = e.alerts(t, daily)
	if len(evs) != 2 || len(jobIDs(evs[1])) != 1 || jobIDs(evs[1])[0] != c {
		t.Fatalf("second digest = %v", evs)
	}
	// Nothing new: no alert, and the search stays due for the next match.
	e.clock.t = e.clock.t.Add(25 * time.Hour)
	if n, err := e.saved.RunDigest(t.Context()); err != nil || n != 0 {
		t.Fatalf("no new match = %d, %v", n, err)
	}

	// The weekly search is due a week after it was saved.
	e.clock.t = e.clock.t.Add(5 * 24 * time.Hour)
	if _, err := e.saved.RunDigest(t.Context()); err != nil {
		t.Fatal(err)
	}
	if evs := e.alerts(t, weekly); len(evs) != 1 || len(jobIDs(evs[0])) != 3 || evs[0]["alert_frequency"] != "weekly" {
		t.Fatalf("weekly = %v", evs)
	}
}

// TC-JOB-355: one alert names at most 20 jobs; the rest follow in the next
// one. Alerts older than the retention are removed.
func TestTC_JOB_355_AlertCapAndRetention(t *testing.T) {
	e := newSavedEnv(t)
	_, seeker := e.user(t, "seeker")
	daily := e.createSearch(t, seeker, map[string]any{"name": "All", "alert_frequency": "daily", "filter_params": map[string]any{}})["id"].(string)
	e.exec(t, `UPDATE saved_searches SET created_at = now() - interval '2 days'`)
	// Publishing is limited to 10 per minute per user: three companies.
	for c := range 3 {
		_, owner := e.publishedJob(t, "Corp "+strconv.Itoa(c), map[string]any{"title": "Intern " + strconv.Itoa(c)})
		for i := range 6 + c/2 { // 7 + 7 + 8 = 22 jobs
			e.publishMore(t, owner, map[string]any{"title": "Intern " + strconv.Itoa(c) + "-" + strconv.Itoa(i)})
		}
	}
	if n, err := e.saved.RunDigest(t.Context()); err != nil || n != 1 {
		t.Fatalf("RunDigest = %d, %v", n, err)
	}
	e.clock.t = e.clock.t.Add(25 * time.Hour)
	if n, err := e.saved.RunDigest(t.Context()); err != nil || n != 1 {
		t.Fatalf("RunDigest 2 = %d, %v", n, err)
	}
	evs := e.alerts(t, daily)
	if len(evs) != 2 || len(jobIDs(evs[0])) != 20 || len(jobIDs(evs[1])) != 2 {
		t.Fatalf("alerts = %d", len(evs))
	}

	e.exec(t, `UPDATE job_alerts SET sent_at = now() - interval '91 days' WHERE jobs_snapshot @> jsonb_build_array(jsonb_build_object('id', $1::uuid))`, jobIDs(evs[1])[0])
	if _, err := e.saved.SweepAlerts(t.Context()); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM job_alerts`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("job_alerts after retention = %d, %v", n, err)
	}
}

// TC-JOB-355: a saved search whose digest fails is logged and skipped; the
// other due searches still get their alert.
func TestTC_JOB_355_DigestSkipsFailingSearch(t *testing.T) {
	e := newSavedEnv(t)
	seekerID, seeker := e.user(t, "seeker")
	// Stored without the API, with a filter the matcher cannot read; its id
	// is older, so it is handled first.
	e.exec(t, `INSERT INTO saved_searches (user_id, name, filter_params, alert_frequency, created_at)
		VALUES ($1, 'Broken', '{"employment_type": "internship"}', 'daily', now() - interval '2 days')`, seekerID)
	good := e.createSearch(t, seeker, map[string]any{"name": "Good", "alert_frequency": "daily", "filter_params": map[string]any{}})["id"].(string)
	e.exec(t, `UPDATE saved_searches SET created_at = now() - interval '2 days'`)
	e.publishedJob(t, "Tech Startup", nil)

	if n, err := e.saved.RunDigest(t.Context()); err != nil || n != 1 {
		t.Fatalf("RunDigest = %d, %v", n, err)
	}
	if evs := e.alerts(t, good); len(evs) != 1 {
		t.Fatalf("good search alerts = %v", evs)
	}
}
