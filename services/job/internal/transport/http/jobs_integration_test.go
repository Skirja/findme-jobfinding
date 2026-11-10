//go:build integration

package httptransport_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs/jobstest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	httptransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/http"
)

type jobsEnv struct {
	*stackEnv
	svc    *jobs.Service
	ents   *jobstest.Entitlements
	skills *jobstest.Skills
	svelte uuid.UUID
	ts     uuid.UUID
}

func newJobsEnv(t *testing.T) *jobsEnv {
	t.Helper()
	return newJobsEnvWith(t)
}

// newJobsEnvWith is newJobsEnv with more transport wiring (S8).
func newJobsEnvWith(t *testing.T, more ...func(*jobsEnv, *stackEnv, *httptransport.Options)) *jobsEnv {
	t.Helper()
	e := &jobsEnv{ents: jobstest.NewEntitlements(), svelte: uuid.Must(uuid.NewV7()), ts: uuid.Must(uuid.NewV7())}
	e.skills = jobstest.NewSkills(map[uuid.UUID]string{e.svelte: "Svelte", e.ts: "TypeScript"})
	e.stackEnv = newStackEnv(t, func(s *stackEnv, o *httptransport.Options) {
		cfg := jobs.DefaultConfig()
		cfg.CommitRetryDelay = 0
		cfg.SkillTTL = 0
		e.svc = jobs.New(cfg, jobs.Deps{
			Store: postgres.NewJobStore(s.pool), Entitlements: e.ents, Skills: e.skills,
			Clock: time.Now, Background: func(f func()) { f() },
		})
		o.Jobs = e.svc
		for _, f := range more {
			f(e, s, o)
		}
	})
	return e
}

// company creates a company organization owned by a new employer and
// returns its id and the owner's token.
func (e *jobsEnv) company(t *testing.T, name string) (uuid.UUID, string) {
	t.Helper()
	_, tok := e.user(t, "employer")
	r := e.do(t, http.MethodPost, "/api/v1/organizations/me", tok, map[string]any{"type": "company", "name": name})
	want(t, r, 201, "")
	return uuid.MustParse(r.data()["id"].(string)), tok
}

func (e *jobsEnv) campus(t *testing.T, name string) (uuid.UUID, string) {
	t.Helper()
	_, tok := e.user(t, "campus")
	r := e.do(t, http.MethodPost, "/api/v1/organizations/me", tok, map[string]any{"type": "campus", "name": name})
	want(t, r, 201, "")
	return uuid.MustParse(r.data()["id"].(string)), tok
}

func jakartaDate(days int) string {
	return time.Now().In(time.FixedZone("WIB", 7*3600)).AddDate(0, 0, days).Format(time.DateOnly)
}

// draftJob is a valid job for the use cases.
func (e *jobsEnv) draftJob() domain.Job {
	return domain.Job{
		Title: "Frontend Intern", Description: strings.Repeat("Membangun antarmuka web dengan Svelte. ", 3),
		EmploymentType: domain.EmploymentInternship, ExperienceLevel: domain.LevelInternship,
		Currency: "IDR", Visibility: domain.VisibilityPublic,
	}
}

func jobBody(extra map[string]any) map[string]any {
	b := map[string]any{
		"title":            "Frontend Intern",
		"description":      strings.Repeat("Membangun antarmuka web dengan Svelte. ", 3),
		"employment_type":  "internship",
		"experience_level": "internship",
	}
	for k, v := range extra {
		b[k] = v
	}
	return b
}

func (e *jobsEnv) create(t *testing.T, tok string, extra map[string]any) map[string]any {
	t.Helper()
	r := e.do(t, http.MethodPost, "/api/v1/jobs", tok, jobBody(extra))
	want(t, r, 201, "")
	return r.data()
}

func (e *jobsEnv) categoryID(t *testing.T, slug string) string {
	t.Helper()
	r := e.do(t, http.MethodGet, "/api/v1/categories", "", nil)
	want(t, r, 200, "")
	cats, _ := r.Body["data"].([]any)
	for _, c := range cats {
		cm := c.(map[string]any)
		if cm["slug"] == slug {
			return cm["id"].(string)
		}
		for _, ch := range cm["children"].([]any) {
			chm := ch.(map[string]any)
			if chm["slug"] == slug {
				return chm["id"].(string)
			}
		}
	}
	t.Fatalf("category %s not in %v", slug, cats)
	return ""
}

// postedEvent returns the findme.job.posted.v1 envelope of a job and checks
// it against contracts/events/job/posted.v1.schema.json.
func (e *jobsEnv) postedEvent(t *testing.T, jobID string) []byte {
	t.Helper()
	var payload []byte
	if err := e.pool.QueryRow(context.Background(),
		`SELECT payload FROM outbox_events WHERE subject = 'findme.job.posted.v1' AND aggregate_id = $1`, jobID).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	eventschema.RequireValidEvent(t, payload)
	return payload
}

func (e *jobsEnv) outboxCount(t *testing.T, jobID string) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE subject = 'findme.job.posted.v1' AND aggregate_id = $1`, jobID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TC-JOB-301: create a draft with every FR-301 field; roles, membership and
// references are checked.
func TestTC_JOB_301_CreateDraft(t *testing.T) {
	e := newJobsEnv(t)
	_, owner := e.company(t, "Tech Startup")
	cat := e.categoryID(t, "frontend")
	d := e.create(t, owner, map[string]any{
		"requirements": "- Svelte\n- TypeScript", "location_city": "Jakarta", "location_province": "DKI Jakarta",
		"is_remote": false, "salary_min": 3000000, "salary_max": 5000000, "currency": "IDR", "duration_months": 3,
		"start_date": jakartaDate(40), "application_deadline": jakartaDate(20), "experience_years_min": 0,
		"category_id": cat, "required_skills": []string{e.svelte.String()}, "nice_to_have_skills": []string{e.ts.String()},
	})
	if d["status"] != "draft" || d["posted_at"] != nil || d["moderation_status"] != "pending" || d["visibility"] != "public" ||
		d["slug"] != "frontend-intern-tech-startup" || d["salary_max"] != float64(5000000) || d["is_featured"] != false {
		t.Fatalf("created = %v", d)
	}
	if c, _ := d["category"].(map[string]any); c["slug"] != "frontend" {
		t.Fatalf("category = %v", d["category"])
	}
	rs := d["required_skills"].([]any)
	if len(rs) != 1 || rs[0].(map[string]any)["name"] != "Svelte" {
		t.Fatalf("skills = %v", rs)
	}
	// The second job with the same title gets a new slug.
	if d2 := e.create(t, owner, nil); d2["slug"] != "frontend-intern-tech-startup-2" {
		t.Fatalf("second slug = %v", d2["slug"])
	}

	_, seeker := e.user(t, "seeker")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs", seeker, jobBody(nil)), 403, "ROLE_NOT_ALLOWED")
	_, admin := e.user(t, "admin")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs", admin, jobBody(nil)), 403, "ROLE_NOT_ALLOWED")
	_, lonely := e.user(t, "employer")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs", lonely, jobBody(nil)), 404, "ORGANIZATION_NOT_FOUND")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs", "", jobBody(nil)), 401, "")

	for name, c := range map[string]struct {
		extra map[string]any
		field string
	}{
		"unknown skill":    {map[string]any{"required_skills": []string{uuid.NewString()}}, "required_skills"},
		"skill twice":      {map[string]any{"required_skills": []string{e.svelte.String()}, "nice_to_have_skills": []string{e.svelte.String()}}, "nice_to_have_skills"},
		"unknown category": {map[string]any{"category_id": uuid.NewString()}, "category_id"},
		"past deadline":    {map[string]any{"application_deadline": jakartaDate(-1)}, "application_deadline"},
		"salary range":     {map[string]any{"salary_min": 6, "salary_max": 5}, "salary_min"},
		"public audience":  {map[string]any{"audience_organization_id": uuid.NewString()}, "audience_organization_id"},
		"no campus":        {map[string]any{"visibility": "campus_only", "audience_organization_id": uuid.NewString()}, "audience_organization_id"},
		"blank title":      {map[string]any{"title": "     Dev  "}, "title"},
	} {
		r := e.do(t, http.MethodPost, "/api/v1/jobs", owner, jobBody(c.extra))
		want(t, r, 422, "VALIDATION_FAILED")
		if _, ok := r.fieldCodes()[c.field]; !ok {
			t.Fatalf("%s: errors = %v", name, r.Body["errors"])
		}
	}

	e.skills.SetDown(true)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs", owner, jobBody(map[string]any{"required_skills": []string{e.svelte.String()}})), 503, "SERVICE_UNAVAILABLE")
	// Without skills to check, User is not needed; names read as null.
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs", owner, jobBody(nil)), 201, "")
	r := e.do(t, http.MethodGet, "/api/v1/jobs/"+d["id"].(string), owner, nil)
	want(t, r, 200, "")
	if n := r.data()["required_skills"].([]any)[0].(map[string]any)["name"]; n != nil {
		t.Fatalf("name while User is down = %v", n)
	}
	e.skills.SetDown(false)
	// A skill User no longer knows keeps its id (name null), so an editor
	// that saves the whole list keeps it too.
	e.skills.Forget(e.ts)
	r = e.do(t, http.MethodGet, "/api/v1/jobs/"+d["id"].(string), owner, nil)
	nice := r.data()["nice_to_have_skills"].([]any)
	if len(nice) != 1 || nice[0].(map[string]any)["id"] != e.ts.String() || nice[0].(map[string]any)["name"] != nil {
		t.Fatalf("unknown skill = %v", nice)
	}
	r = e.do(t, http.MethodPatch, "/api/v1/jobs/"+d["id"].(string), owner, map[string]any{
		"title": "Frontend Intern Renamed", "nice_to_have_skills": []string{e.ts.String()},
	})
	want(t, r, 200, "")
}

// TC-JOB-301, FR-802: a company may target a campus; a campus organization
// posts only campus-only jobs for itself.
func TestTC_JOB_301_Visibility(t *testing.T) {
	e := newJobsEnv(t)
	campusID, campus := e.campus(t, "Universitas Demo")
	otherCampus, _ := e.campus(t, "Kampus Lain")
	companyID, owner := e.company(t, "Tech Co")

	d := e.create(t, owner, map[string]any{"visibility": "campus_only", "audience_organization_id": campusID.String()})
	if d["visibility"] != "campus_only" || d["audience_organization_id"] != campusID.String() {
		t.Fatalf("company campus job = %v", d)
	}
	r := e.do(t, http.MethodPost, "/api/v1/jobs", owner, jobBody(map[string]any{"visibility": "campus_only", "audience_organization_id": companyID.String()}))
	want(t, r, 422, "VALIDATION_FAILED")

	want(t, e.do(t, http.MethodPost, "/api/v1/jobs", campus, jobBody(nil)), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs", campus, jobBody(map[string]any{"visibility": "campus_only", "audience_organization_id": otherCampus.String()})), 422, "VALIDATION_FAILED")
	d = e.create(t, campus, map[string]any{"visibility": "campus_only", "audience_organization_id": campusID.String()})
	want(t, e.do(t, http.MethodPatch, "/api/v1/jobs/"+d["id"].(string), campus, map[string]any{"visibility": "public", "audience_organization_id": nil}), 422, "VALIDATION_FAILED")
}

// TC-JOB-302: partial update, null clears, the merged result is validated
// and only draft and active jobs can change; another organization's job is
// not found (IDOR).
func TestTC_JOB_302_Update(t *testing.T) {
	e := newJobsEnv(t)
	_, owner := e.company(t, "Tech Co")
	_, other := e.company(t, "Other Co")
	d := e.create(t, owner, map[string]any{"requirements": "- Go", "salary_min": 1000, "salary_max": 2000})
	id := d["id"].(string)

	r := e.do(t, http.MethodPatch, "/api/v1/jobs/"+id, owner, map[string]any{"title": "Backend Intern", "requirements": nil})
	want(t, r, 200, "")
	if r.data()["title"] != "Backend Intern" || r.data()["requirements"] != nil || r.data()["salary_min"] != float64(1000) ||
		r.data()["slug"] != d["slug"] {
		t.Fatalf("patched = %v", r.data())
	}
	r = e.do(t, http.MethodPatch, "/api/v1/jobs/"+id, owner, map[string]any{"salary_min": 3000})
	want(t, r, 422, "VALIDATION_FAILED")
	if r.fieldCodes()["salary_min"] == "" {
		t.Fatalf("errors = %v", r.Body["errors"])
	}
	want(t, e.do(t, http.MethodPatch, "/api/v1/jobs/"+id, owner, map[string]any{"application_deadline": jakartaDate(-2)}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPatch, "/api/v1/jobs/"+id, owner, map[string]any{"is_featured": true}), 403, "FORBIDDEN")

	// IDOR: the other organization sees nothing.
	want(t, e.do(t, http.MethodGet, "/api/v1/jobs/"+id, other, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodPatch, "/api/v1/jobs/"+id, other, map[string]any{"title": "Hijacked job"}), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", other, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/close", other, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/duplicate", other, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodDelete, "/api/v1/jobs/"+id, other, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodGet, "/api/v1/jobs/"+uuid.NewString(), owner, nil), 404, "NOT_FOUND")

	// An admin reads any job but changes none; a seeker reads none.
	_, admin := e.user(t, "admin")
	want(t, e.do(t, http.MethodGet, "/api/v1/jobs/"+id, admin, nil), 200, "")
	want(t, e.do(t, http.MethodPatch, "/api/v1/jobs/"+id, admin, map[string]any{"title": "Admin edit"}), 403, "ROLE_NOT_ALLOWED")
	_, seeker := e.user(t, "seeker")
	want(t, e.do(t, http.MethodGet, "/api/v1/jobs/"+id, seeker, nil), 403, "ROLE_NOT_ALLOWED")

	// Closed jobs no longer change.
	orgID := uuid.MustParse(d["organization_id"].(string))
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Starter", Posts: 5})
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil), 200, "")
	want(t, e.do(t, http.MethodPatch, "/api/v1/jobs/"+id, owner, map[string]any{"title": "Active edit"}), 200, "")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/close", owner, nil), 200, "")
	want(t, e.do(t, http.MethodPatch, "/api/v1/jobs/"+id, owner, map[string]any{"title": "Closed edit"}), 409, "INVALID_STATE")
}

// TC-JOB-303: soft delete in any status; the job then reads as not found.
func TestTC_JOB_303_SoftDelete(t *testing.T) {
	e := newJobsEnv(t)
	_, owner := e.company(t, "Tech Co")
	d := e.create(t, owner, nil)
	id := d["id"].(string)
	want(t, e.do(t, http.MethodDelete, "/api/v1/jobs/"+id, owner, nil), 200, "")
	want(t, e.do(t, http.MethodGet, "/api/v1/jobs/"+id, owner, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodDelete, "/api/v1/jobs/"+id, owner, nil), 404, "NOT_FOUND")
	var deleted bool
	if err := e.pool.QueryRow(context.Background(), `SELECT deleted_at IS NOT NULL FROM jobs WHERE id = $1`, id).Scan(&deleted); err != nil || !deleted {
		t.Fatalf("row kept with deleted_at: %v %v", deleted, err)
	}
	r := e.do(t, http.MethodGet, "/api/v1/jobs/my", owner, nil)
	want(t, r, 200, "")
	if items := r.Body["data"].([]any); len(items) != 0 {
		t.Fatalf("listed = %v", items)
	}
}

// TC-JOB-304, TC-PAY-522: publish reserves, stores active + posted_at +
// event, then commits; any failure leaves a draft and holds nothing.
func TestTC_JOB_304_Publish(t *testing.T) {
	e := newJobsEnv(t)
	orgID, owner := e.company(t, "Tech Co")
	d := e.create(t, owner, nil)
	id := d["id"].(string)

	// No plan: 403 ENTITLEMENT_REQUIRED, still a draft, no event.
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil), 403, "ENTITLEMENT_REQUIRED")
	// Payment down: 503, still a draft.
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Starter", Posts: 1, Credits: 1})
	e.ents.SetDown(true)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil), 503, "SERVICE_UNAVAILABLE")
	e.ents.SetDown(false)
	if r := e.do(t, http.MethodGet, "/api/v1/jobs/"+id, owner, nil); r.data()["status"] != "draft" || e.outboxCount(t, id) != 0 {
		t.Fatalf("after failures = %v", r.data())
	}

	r := e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil)
	want(t, r, 200, "")
	if r.data()["status"] != "active" || r.data()["posted_at"] == nil {
		t.Fatalf("published = %v", r.data())
	}
	if e.ents.State(uuid.MustParse(id)) != "committed" || e.outboxCount(t, id) != 1 {
		t.Fatalf("reservation %q, events %d", e.ents.State(uuid.MustParse(id)), e.outboxCount(t, id))
	}
	var ev struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(e.postedEvent(t, id), &ev); err != nil {
		t.Fatal(err)
	}
	if aud, ok := ev.Data["audience_organization_id"]; !ok || aud != nil || ev.Data["visibility"] != "public" ||
		ev.Data["job_id"] != id || ev.Data["organization_id"] != orgID.String() {
		t.Fatalf("event = %v", ev.Data)
	}
	if posts, credits := e.ents.Remaining(orgID); posts != 0 || credits != 1 {
		t.Fatalf("remaining = %d %d, subscription posts go first", posts, credits)
	}
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil), 409, "INVALID_STATE")

	// The credit pays for the next one; then nothing is left.
	d2 := e.create(t, owner, nil)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+d2["id"].(string)+"/publish", owner, nil), 200, "")
	d3 := e.create(t, owner, nil)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+d3["id"].(string)+"/publish", owner, nil), 403, "ENTITLEMENT_REQUIRED")

	// A deadline that passed since the draft was saved fails FR-310 at
	// publish, before any post is held.
	if _, err := e.pool.Exec(context.Background(), `UPDATE jobs SET application_deadline = current_date - 3 WHERE id = $1`, d3["id"]); err != nil {
		t.Fatal(err)
	}
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Starter", Posts: 3})
	reserves, _, _, _ := e.ents.Counts()
	r = e.do(t, http.MethodPost, "/api/v1/jobs/"+d3["id"].(string)+"/publish", owner, nil)
	want(t, r, 422, "VALIDATION_FAILED")
	if after, _, _, _ := e.ents.Counts(); after != reserves || r.fieldCodes()["application_deadline"] == "" {
		t.Fatalf("reserved on invalid publish: %d → %d (%v)", reserves, after, r.Body)
	}

	// A commit that keeps failing does not undo the publish: the job is
	// active and the commit is retried in the background.
	d4 := e.create(t, owner, nil)
	e.ents.FailCommits = 2
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+d4["id"].(string)+"/publish", owner, nil), 200, "")
	if e.ents.State(uuid.MustParse(d4["id"].(string))) != "committed" {
		t.Fatalf("commit not retried: %q", e.ents.State(uuid.MustParse(d4["id"].(string))))
	}
}

// TC-JOB-304: concurrent publishes of one draft hold one post and publish
// once.
func TestTC_JOB_304_ConcurrentPublish(t *testing.T) {
	e := newJobsEnv(t)
	orgID, owner := e.company(t, "Tech Co")
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Starter", Posts: 5})
	id := e.create(t, owner, nil)["id"].(string)
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		status = map[int]int{}
	)
	for range 4 {
		wg.Go(func() {
			r := e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil)
			mu.Lock()
			status[r.Status]++
			mu.Unlock()
		})
	}
	wg.Wait()
	if status[200] != 1 || status[409] != 3 {
		t.Fatalf("statuses = %v", status)
	}
	if posts, _ := e.ents.Remaining(orgID); posts != 4 || e.outboxCount(t, id) != 1 {
		t.Fatalf("posts left %d, events %d", posts, e.outboxCount(t, id))
	}
	if _, _, releases, _ := e.ents.Counts(); releases != 0 {
		t.Fatalf("releases = %d", releases)
	}
}

// TC-JOB-305: close sets closed_at; only an active job closes.
func TestTC_JOB_305_Close(t *testing.T) {
	e := newJobsEnv(t)
	orgID, owner := e.company(t, "Tech Co")
	id := e.create(t, owner, nil)["id"].(string)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/close", owner, nil), 409, "INVALID_STATE")
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Starter", Posts: 1})
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil), 200, "")
	r := e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/close", owner, nil)
	want(t, r, 200, "")
	if r.data()["status"] != "closed" || r.data()["closed_at"] == nil {
		t.Fatalf("closed = %v", r.data())
	}
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/close", owner, nil), 409, "INVALID_STATE")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil), 409, "INVALID_STATE")
}

// TC-JOB-306: list my jobs with status filter, sort, page and counts; every
// member of the organization manages its jobs; other organizations' jobs
// are never listed.
func TestTC_JOB_306_ListMine(t *testing.T) {
	e := newJobsEnv(t)
	orgID, owner := e.company(t, "Tech Co")
	_, other := e.company(t, "Other Co")
	e.create(t, other, nil)
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Starter", Posts: 5})

	// A recruiter joins and manages jobs too.
	want(t, e.do(t, http.MethodPost, "/api/v1/organizations/me/members", owner, map[string]any{"email": "rec@tech.id", "role": "recruiter"}), 201, "")
	_, rec := e.user(t, "employer")
	want(t, e.do(t, http.MethodPost, "/api/v1/organizations/invitations/accept", rec, map[string]any{"token": e.lastToken(t)}), 200, "")

	ids := make([]string, 3)
	for i := range ids {
		ids[i] = e.create(t, rec, map[string]any{"title": fmt.Sprintf("Job number %d", i)})["id"].(string)
	}
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+ids[0]+"/publish", rec, nil), 200, "")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+ids[1]+"/publish", owner, nil), 200, "")
	if _, err := e.pool.Exec(context.Background(), `UPDATE jobs SET application_count = 9 WHERE id = $1`, ids[0]); err != nil {
		t.Fatal(err)
	}

	r := e.do(t, http.MethodGet, "/api/v1/jobs/my", owner, nil)
	want(t, r, 200, "")
	items := r.Body["data"].([]any)
	meta := r.Body["meta"].(map[string]any)
	counts := meta["status_counts"].(map[string]any)
	if len(items) != 3 || meta["total"] != float64(3) || counts["active"] != float64(2) || counts["draft"] != float64(1) {
		t.Fatalf("list = %v %v", items, meta)
	}
	// Default sort: newest posted first, drafts last.
	if items[0].(map[string]any)["id"] != ids[1] || items[2].(map[string]any)["id"] != ids[2] {
		t.Fatalf("order = %v", items)
	}
	r = e.do(t, http.MethodGet, "/api/v1/jobs/my?sort=application_count:desc", owner, nil)
	if r.Body["data"].([]any)[0].(map[string]any)["id"] != ids[0] {
		t.Fatalf("by applications = %v", r.Body["data"])
	}
	r = e.do(t, http.MethodGet, "/api/v1/jobs/my?status=draft", owner, nil)
	if d := r.Body["data"].([]any); len(d) != 1 || d[0].(map[string]any)["id"] != ids[2] {
		t.Fatalf("drafts = %v", d)
	}
	r = e.do(t, http.MethodGet, "/api/v1/jobs/my?per_page=2&page=2", owner, nil)
	if d := r.Body["data"].([]any); len(d) != 1 || r.Body["meta"].(map[string]any)["total_pages"] != float64(2) {
		t.Fatalf("page 2 = %v %v", d, r.Body["meta"])
	}
	want(t, e.do(t, http.MethodGet, "/api/v1/jobs/my?status=archived", owner, nil), 422, "")
	_, seeker := e.user(t, "seeker")
	want(t, e.do(t, http.MethodGet, "/api/v1/jobs/my", seeker, nil), 403, "ROLE_NOT_ALLOWED")
}

// TC-JOB-307, TC-JOB-308, TC-PAY-514: featured and sponsored need the plan
// feature, also at publish time; losing the plan unfeatures the listings.
func TestTC_JOB_307_FeaturedAndSponsored(t *testing.T) {
	e := newJobsEnv(t)
	orgID, owner := e.company(t, "Tech Co")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs", owner, jobBody(map[string]any{"is_featured": true})), 403, "FORBIDDEN")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs", owner, jobBody(map[string]any{"is_sponsored": true})), 403, "FORBIDDEN")

	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Pro", Posts: 5, Featured: true, Sponsored: true})
	r := e.do(t, http.MethodGet, "/api/v1/jobs/entitlements", owner, nil)
	want(t, r, 200, "")
	if r.data()["featured"] != true || r.data()["subscription_posts_remaining"] != float64(5) || r.data()["plan_name"] != "Pro" {
		t.Fatalf("entitlements = %v", r.data())
	}
	d := e.create(t, owner, map[string]any{"is_featured": true, "is_sponsored": true})
	if d["is_featured"] != true || d["is_sponsored"] != true {
		t.Fatalf("premium = %v", d)
	}
	id := d["id"].(string)

	// The plan lost the feature before publish: the publish is refused and
	// holds nothing (the entitlement cache is bypassed for the check).
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Starter", Posts: 5})
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil), 403, "FORBIDDEN")
	if r := e.do(t, http.MethodGet, "/api/v1/jobs/"+id, owner, nil); r.data()["status"] != "draft" {
		t.Fatalf("status = %v", r.data()["status"])
	}
	want(t, e.do(t, http.MethodPatch, "/api/v1/jobs/"+id, owner, map[string]any{"is_featured": false, "is_sponsored": false}), 200, "")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil), 200, "")

	// Losing the plan (subscription.expired) unfeatures active listings.
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Pro", Posts: 5, Featured: true, Sponsored: true})
	f := e.create(t, owner, map[string]any{"is_featured": true, "is_sponsored": true})["id"].(string)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+f+"/publish", owner, nil), 200, "")
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Starter", Posts: 5, Sponsored: true})
	if err := e.svc.ApplyPlanChange(context.Background(), orgID); err != nil {
		t.Fatal(err)
	}
	r = e.do(t, http.MethodGet, "/api/v1/jobs/"+f, owner, nil)
	if r.data()["is_featured"] != false || r.data()["is_sponsored"] != true {
		t.Fatalf("after plan change = %v", r.data())
	}
}

// TC-JOB-309: duplicate makes a new draft without counters or premium flags.
func TestTC_JOB_309_Duplicate(t *testing.T) {
	e := newJobsEnv(t)
	orgID, owner := e.company(t, "Tech Co")
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Pro", Posts: 5, Featured: true})
	src := e.create(t, owner, map[string]any{"is_featured": true, "required_skills": []string{e.svelte.String()}})
	id := src["id"].(string)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil), 200, "")
	if _, err := e.pool.Exec(context.Background(), `UPDATE jobs SET view_count = 50, application_count = 4 WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	r := e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/duplicate", owner, nil)
	want(t, r, 201, "")
	c := r.data()
	if c["id"] == id || c["status"] != "draft" || c["slug"] == src["slug"] || c["posted_at"] != nil || c["view_count"] != float64(0) ||
		c["application_count"] != float64(0) || c["is_featured"] != false || c["title"] != src["title"] || len(c["required_skills"].([]any)) != 1 {
		t.Fatalf("duplicate = %v", c)
	}
}

// TC-JOB-301: the category tree is public.
func TestTC_JOB_301_Categories(t *testing.T) {
	e := newJobsEnv(t)
	r := e.do(t, http.MethodGet, "/api/v1/categories", "", nil)
	want(t, r, 200, "")
	cats := r.Body["data"].([]any)
	if len(cats) < 5 {
		t.Fatalf("categories = %v", cats)
	}
	tech := false
	for _, c := range cats {
		cm := c.(map[string]any)
		if cm["slug"] == "technology" && len(cm["children"].([]any)) > 0 {
			tech = true
		}
	}
	if !tech {
		t.Fatalf("technology with children missing: %v", cats)
	}
}

// TC-JOB-305: an active job whose deadline passed (Asia/Jakarta) becomes
// expired; it then only reads and is listed under expired.
func TestTC_JOB_305_ExpireDue(t *testing.T) {
	e := newJobsEnv(t)
	orgID, owner := e.company(t, "Tech Co")
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Starter", Posts: 3})
	old := e.create(t, owner, map[string]any{"application_deadline": jakartaDate(0)})["id"].(string)
	fresh := e.create(t, owner, map[string]any{"application_deadline": jakartaDate(0)})["id"].(string)
	for _, id := range []string{old, fresh} {
		want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil), 200, "")
	}
	if _, err := e.pool.Exec(context.Background(), `UPDATE jobs SET application_deadline = application_deadline - 1 WHERE id = $1`, old); err != nil {
		t.Fatal(err)
	}
	n, err := e.svc.ExpireDue(context.Background())
	if err != nil || n != 1 {
		t.Fatalf("expired = %d %v", n, err)
	}
	if r := e.do(t, http.MethodGet, "/api/v1/jobs/"+old, owner, nil); r.data()["status"] != "expired" {
		t.Fatalf("old = %v", r.data()["status"])
	}
	if r := e.do(t, http.MethodGet, "/api/v1/jobs/"+fresh, owner, nil); r.data()["status"] != "active" {
		t.Fatalf("deadline today = %v", r.data()["status"])
	}
	want(t, e.do(t, http.MethodPatch, "/api/v1/jobs/"+old, owner, map[string]any{"title": "Revive expired"}), 409, "INVALID_STATE")
	r := e.do(t, http.MethodGet, "/api/v1/jobs/my?status=expired", owner, nil)
	if d := r.Body["data"].([]any); len(d) != 1 {
		t.Fatalf("expired list = %v", d)
	}
	// The public organization profile lists only the active public job, and
	// not once an admin rejected it.
	r = e.do(t, http.MethodGet, "/api/v1/organizations/by-slug/tech-co", "", nil)
	if jobs := r.data()["active_jobs"].([]any); len(jobs) != 1 || jobs[0].(map[string]any)["id"] != fresh {
		t.Fatalf("active_jobs = %v", r.data()["active_jobs"])
	}
	if _, err := e.pool.Exec(context.Background(), `UPDATE jobs SET moderation_status = 'rejected' WHERE id = $1`, fresh); err != nil {
		t.Fatal(err)
	}
	r = e.do(t, http.MethodGet, "/api/v1/organizations/by-slug/tech-co", "", nil)
	if jobs := r.data()["active_jobs"].([]any); len(jobs) != 0 {
		t.Fatalf("rejected job listed = %v", jobs)
	}
}

// TC-JOB-304, TC-PAY-522: a commit retry that is still waiting when the
// service stops makes its last attempt at once, and Run waits for it.
func TestTC_JOB_304_CommitRetryDrainsOnShutdown(t *testing.T) {
	e := newJobsEnv(t)
	ownerID, owner := e.user(t, "employer")
	want(t, e.do(t, http.MethodPost, "/api/v1/organizations/me", owner, map[string]any{"type": "company", "name": "Drain Co"}), 201, "")
	cfg := jobs.DefaultConfig()
	cfg.CommitRetryDelay = time.Hour
	svc := jobs.New(cfg, jobs.Deps{Store: postgres.NewJobStore(e.pool), Entitlements: e.ents, Skills: e.skills})
	a := jobs.Actor{UserID: ownerID, Role: "employer"}
	v, err := svc.Create(context.Background(), a, jobs.CreateInput{Job: e.draftJob()})
	if err != nil {
		t.Fatal(err)
	}
	e.ents.SetPlan(v.Job.OrganizationID, jobstest.Plan{Name: "Starter", Posts: 1})
	e.ents.FailCommits = 1
	if _, err := svc.Publish(context.Background(), a, v.Job.ID); err != nil {
		t.Fatal(err)
	}
	if st := e.ents.State(v.Job.ID); st != "reserved" {
		t.Fatalf("before shutdown = %q", st)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- svc.Run(ctx) }()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("Run did not return")
	}
	if st := e.ents.State(v.Job.ID); st != "committed" {
		t.Fatalf("after shutdown = %q", st)
	}
	// A publish served after the drain retries its commit inline instead of
	// starting a retry nobody waits for.
	e.ents.SetPlan(v.Job.OrganizationID, jobstest.Plan{Name: "Starter", Posts: 1})
	late, err := svc.Create(context.Background(), a, jobs.CreateInput{Job: e.draftJob()})
	if err != nil {
		t.Fatal(err)
	}
	e.ents.FailCommits = 1
	if _, err := svc.Publish(context.Background(), a, late.Job.ID); err != nil {
		t.Fatal(err)
	}
	if st := e.ents.State(late.Job.ID); st != "committed" {
		t.Fatalf("late publish = %q", st)
	}
}

// TC-JOB-301, ADR-0014: the search vector weighs the title A, the
// requirements (skills and keywords) B and the description C.
func TestTC_JOB_301_SearchVectorWeights(t *testing.T) {
	e := newJobsEnv(t)
	_, owner := e.company(t, "Tech Co")
	id := e.create(t, owner, map[string]any{
		"title":        "Kotlinmaster Intern",
		"requirements": "- Flutterskill",
		"description":  "Deskripsi panjang tentang pekerjaan dengan kata unikdeskripsi di dalamnya untuk diuji.",
	})["id"].(string)
	var v string
	if err := e.pool.QueryRow(context.Background(), `SELECT search_vector::text FROM jobs WHERE id = $1`, id).Scan(&v); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"'kotlinmaster':1A", "'flutterskill':", "'unikdeskripsi':"} {
		if !strings.Contains(v, want) {
			t.Fatalf("vector %s lacks %s", v, want)
		}
	}
	if !regexp.MustCompile(`'flutterskill':\d+B`).MatchString(v) || !regexp.MustCompile(`'unikdeskripsi':\d+C`).MatchString(v) {
		t.Fatalf("weights = %s", v)
	}
}
