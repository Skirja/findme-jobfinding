//go:build integration

package httptransport_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications/applicationstest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs/jobstest"
	eventstransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/events"
	httptransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/http"
)

type appsEnv struct {
	*jobsEnv
	apps  *applications.Service
	um    *applicationstest.User
	files *applicationstest.Files
}

func newAppsEnv(t *testing.T) *appsEnv {
	t.Helper()
	e := &appsEnv{um: applicationstest.NewUser()}
	e.files = applicationstest.NewFiles(e.um)
	e.jobsEnv = newJobsEnvWith(t, func(je *jobsEnv, s *stackEnv, o *httptransport.Options) {
		cfg := applications.DefaultConfig()
		cfg.PlanTTL = 0 // plan changes in the tests apply at once
		e.apps = applications.New(cfg, applications.Deps{
			Store: postgres.NewApplicationStore(s.pool), Resumes: e.um, Files: e.files, Profiles: e.um, Skills: e.um,
			Media: applicationstest.Media{}, Plans: je.ents, Clock: time.Now,
		})
		o.Applications = e.apps
	})
	return e
}

// published creates and publishes a job of a new company and returns the
// job id, the organization id and the owner's token.
func (e *appsEnv) published(t *testing.T, org string, extra map[string]any) (string, uuid.UUID, string) {
	t.Helper()
	orgID, owner := e.company(t, org)
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Pro", Posts: 20})
	id := e.create(t, owner, extra)["id"].(string)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil), 200, "")
	return id, orgID, owner
}

// another publishes one more job of an existing organization.
func (e *appsEnv) another(t *testing.T, owner string) string {
	t.Helper()
	id := e.create(t, owner, nil)["id"].(string)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", owner, nil), 200, "")
	return id
}

// seeker creates a seeker with one PDF resume and a profile.
func (e *appsEnv) seeker(t *testing.T, name string) (uuid.UUID, string, uuid.UUID) {
	t.Helper()
	id, tok := e.user(t, "seeker")
	resume := e.um.AddResume(id, applicationstest.Resume{FileName: name + ".pdf", Body: applicationstest.PDF("cv " + name)})
	city := "Jakarta"
	e.um.SetProfile(id, applications.Profile{FullName: name, City: &city, Completeness: 80})
	return id, tok, resume
}

// doH is do with extra request headers.
func (e *appsEnv) doH(t *testing.T, method, path, tok string, body any, headers map[string]string) response {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequestWithContext(t.Context(), method, path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	out := response{Status: rec.Code, Header: rec.Header()}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out.Body); err != nil {
			t.Fatalf("%s %s: body is not JSON: %q", method, path, rec.Body.String())
		}
	}
	return out
}

func (e *appsEnv) apply(t *testing.T, tok, jobID string, resume uuid.UUID, cover string) map[string]any {
	t.Helper()
	r := e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", tok, map[string]any{"resume_id": resume, "cover_letter": cover})
	want(t, r, 201, "")
	return r.data()
}

// events returns the outbox payloads of a subject for an aggregate,
// checked against the event contracts.
func (e *appsEnv) events(t *testing.T, subject, aggregate string) []map[string]any {
	t.Helper()
	rows, err := e.pool.Query(context.Background(),
		`SELECT payload FROM outbox_events WHERE subject = $1 AND aggregate_id = $2 ORDER BY created_at`, subject, aggregate)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			t.Fatal(err)
		}
		eventschema.RequireValidEvent(t, payload)
		var ev struct {
			Data map[string]any `json:"data"`
		}
		if err := json.Unmarshal(payload, &ev); err != nil {
			t.Fatal(err)
		}
		out = append(out, ev.Data)
	}
	return out
}

func (e *appsEnv) applicationCount(t *testing.T, jobID string) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT application_count FROM jobs WHERE id = $1`, jobID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func list(r response) []map[string]any {
	items, _ := r.Body["data"].([]any)
	out := make([]map[string]any, len(items))
	for i, it := range items {
		out[i], _ = it.(map[string]any)
	}
	return out
}

// TC-JOB-331, TC-JOB-341: a seeker applies with a chosen resume and a
// cover letter; Job stores its own copy of the resume and emits
// application.submitted; roles, job state and input are checked.
func TestTC_JOB_331_Apply(t *testing.T) {
	e := newAppsEnv(t)
	jobID, orgID, owner := e.published(t, "Tech Startup", nil)
	seekerID, seeker, _ := e.seeker(t, "Budi")
	second := e.um.AddResume(seekerID, applicationstest.Resume{FileName: "cv-en.pdf", Body: applicationstest.PDF("english cv")})

	d := e.apply(t, seeker, jobID, second, "Saya tertarik.")
	appID := d["id"].(string)
	if d["status"] != "submitted" || d["job_id"] != jobID || d["resume_url"] != "/api/v1/applications/"+appID+"/resume" || d["applied_at"] == nil {
		t.Fatalf("created = %v", d)
	}
	if n := e.applicationCount(t, jobID); n != 1 {
		t.Fatalf("application_count = %d", n)
	}
	// The snapshot is Job's own copy of the chosen resume.
	var key, name, sum string
	if err := e.pool.QueryRow(context.Background(),
		`SELECT resume_object_key, resume_file_name, resume_checksum_sha256 FROM applications WHERE id = $1`, appID).Scan(&key, &name, &sum); err != nil {
		t.Fatal(err)
	}
	if b, ok := e.files.Object(key); !ok || !bytes.Equal(b, applicationstest.PDF("english cv")) || name != "cv-en.pdf" || len(sum) != 64 {
		t.Fatalf("snapshot %s = %q %v (%s %s)", key, b, ok, name, sum)
	}
	evs := e.events(t, "findme.application.submitted.v1", appID)
	if len(evs) != 1 || evs[0]["job_id"] != jobID || evs[0]["organization_id"] != orgID.String() || evs[0]["user_id"] != seekerID.String() ||
		evs[0]["job_title"] != "Frontend Intern" || evs[0]["organization_name"] != "Tech Startup" || evs[0]["organization_owner_user_id"] == nil {
		t.Fatalf("events = %v", evs)
	}

	// Roles and authentication.
	_, other, otherResume := e.seeker(t, "Sari")
	body := map[string]any{"resume_id": otherResume}
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", "", body), 401, "")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", owner, body), 403, "ROLE_NOT_ALLOWED")
	_, admin := e.user(t, "admin")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", admin, body), 403, "ROLE_NOT_ALLOWED")

	// Another seeker's resume is not usable.
	r := e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", other, map[string]any{"resume_id": second})
	want(t, r, 422, "VALIDATION_FAILED")
	if r.fieldCodes()["resume_id"] == "" {
		t.Fatalf("errors = %v", r.Body["errors"])
	}

	// Jobs that do not accept applications.
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+uuid.NewString()+"/apply", other, body), 404, "NOT_FOUND")
	draft := e.create(t, owner, nil)["id"].(string)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+draft+"/apply", other, body), 404, "NOT_FOUND")
	closed := e.another(t, owner)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+closed+"/close", owner, nil), 200, "")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+closed+"/apply", other, body), 404, "NOT_FOUND")

	// Input bounds (contract and use case).
	long := make([]byte, 5001)
	for i := range long {
		long[i] = 'a'
	}
	r = e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", other, map[string]any{"resume_id": otherResume, "cover_letter": string(long)})
	want(t, r, 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", other, map[string]any{}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", other, map[string]any{"resume_id": "nope"}), 422, "VALIDATION_FAILED")

	// A file that is not a PDF or DOCX is refused; a corrupted transfer and
	// a User outage store nothing.
	bogusID, bogusTok := e.user(t, "seeker")
	bad := e.um.AddResume(bogusID, applicationstest.Resume{FileName: "x.pdf", Body: []byte("GIF89a not a pdf")})
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", bogusTok, map[string]any{"resume_id": bad}), 422, "INVALID_FILE")
	corrupt := e.um.AddResume(bogusID, applicationstest.Resume{FileName: "y.pdf", Body: applicationstest.PDF("y"), BadChecksum: true})
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", bogusTok, map[string]any{"resume_id": corrupt}), 503, "SERVICE_UNAVAILABLE")
	e.um.SetDown(true)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", other, body), 503, "SERVICE_UNAVAILABLE")
	e.um.SetDown(false)
	e.files.FailPut = true
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", other, body), 503, "SERVICE_UNAVAILABLE")
	if n := e.files.Len(); n != 1 {
		t.Fatalf("stored copies = %d, want 1", n)
	}
	if n := e.applicationCount(t, jobID); n != 1 {
		t.Fatalf("application_count = %d", n)
	}
	// After the failures the same seeker still applies.
	e.apply(t, other, jobID, otherResume, "")
}

// TC-JOB-332: quick apply uses the primary resume and no cover letter; a
// seeker without a resume is told so.
func TestTC_JOB_332_QuickApply(t *testing.T) {
	e := newAppsEnv(t)
	jobID, _, _ := e.published(t, "Tech Startup", nil)
	seekerID, seeker, primary := e.seeker(t, "Budi")
	e.um.AddResume(seekerID, applicationstest.Resume{FileName: "other.pdf", Body: applicationstest.PDF("other")})

	r := e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/quick-apply", seeker, nil)
	want(t, r, 201, "")
	appID := r.data()["id"].(string)
	d := e.do(t, http.MethodGet, "/api/v1/applications/"+appID, seeker, nil)
	want(t, d, 200, "")
	if d.data()["cover_letter"] != nil {
		t.Fatalf("detail = %v", d.data())
	}
	if res, _ := d.data()["resume"].(map[string]any); res["file_name"] != "Budi.pdf" {
		t.Fatalf("resume = %v", d.data()["resume"])
	}
	var src string
	if err := e.pool.QueryRow(context.Background(), `SELECT resume_id::text FROM applications WHERE id = $1`, appID).Scan(&src); err != nil || src != primary.String() {
		t.Fatalf("source resume = %s %v, want %s", src, err, primary)
	}

	_, empty := e.user(t, "seeker")
	r = e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/quick-apply", empty, nil)
	want(t, r, 422, "VALIDATION_FAILED")
	if r.fieldCodes()["resume_id"] != "required" {
		t.Fatalf("errors = %v", r.Body["errors"])
	}
	_, employer := e.user(t, "employer")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/quick-apply", employer, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/quick-apply", "", nil), 401, "")
}

// TC-NFR-410: copies of one apply sent at the same time (one Idempotency-Key
// and body, as a client retrying a slow request) all answer 201 with the same
// application, and the resume is copied once: the copies share one apply
// instead of each copying the resume and dropping it again (ADR-0035).
func TestTC_NFR_410_ConcurrentReplaysShareOneApply(t *testing.T) {
	e := newAppsEnv(t)
	jobID, _, _ := e.published(t, "Burst Co", nil)
	_, seeker, resume := e.seeker(t, "Burst")
	key := map[string]string{"Idempotency-Key": "burst-1"}
	body := map[string]any{"resume_id": resume}
	before := e.files.Puts()
	e.files.SetDownloadDelay(100 * time.Millisecond)
	t.Cleanup(func() { e.files.SetDownloadDelay(0) })

	var wg sync.WaitGroup
	res := make([]response, 8)
	for i := range res {
		wg.Go(func() {
			res[i] = e.doH(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", seeker, body, key)
		})
	}
	wg.Wait()
	id := res[0].data()["id"]
	for _, r := range res {
		if r.Status != 201 || r.data()["id"] != id {
			t.Fatalf("status %d id %v, want 201 %v", r.Status, r.data()["id"], id)
		}
	}
	if n := e.applicationCount(t, jobID); n != 1 {
		t.Fatalf("application_count = %d", n)
	}
	if n := e.files.Puts() - before; n != 1 {
		t.Fatalf("resume copied %d times, want 1", n)
	}
}

// TC-JOB-333: one application per seeker and job, also under concurrency;
// an Idempotency-Key replays; apply allows 10 per minute per user.
func TestTC_JOB_333_DuplicateApply(t *testing.T) {
	e := newAppsEnv(t)
	jobID, _, owner := e.published(t, "Tech Startup", nil)
	_, seeker, resume := e.seeker(t, "Budi")
	key := map[string]string{"Idempotency-Key": "apply-1"}
	body := map[string]any{"resume_id": resume, "cover_letter": "Halo"}

	first := e.doH(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", seeker, body, key)
	want(t, first, 201, "")
	replay := e.doH(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", seeker, body, key)
	want(t, replay, 201, "")
	if replay.data()["id"] != first.data()["id"] {
		t.Fatalf("replay = %v, first = %v", replay.data(), first.data())
	}
	want(t, e.doH(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", seeker, map[string]any{"resume_id": resume, "cover_letter": "Lain"}, key), 409, "IDEMPOTENCY_KEY_REUSED")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", seeker, body), 409, "ALREADY_APPLIED")
	want(t, e.doH(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", seeker, body, map[string]string{"Idempotency-Key": "apply-2"}), 409, "ALREADY_APPLIED")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/quick-apply", seeker, nil), 409, "ALREADY_APPLIED")
	if n := e.applicationCount(t, jobID); n != 1 {
		t.Fatalf("application_count = %d", n)
	}
	if n := len(e.events(t, "findme.application.submitted.v1", first.data()["id"].(string))); n != 1 {
		t.Fatalf("submitted events = %d", n)
	}
	// After the job closed, a retry still replays and a second apply is
	// still ALREADY_APPLIED, not 404.
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/close", owner, nil), 200, "")
	if r := e.doH(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/apply", seeker, body, key); r.Status != 201 || r.data()["id"] != first.data()["id"] {
		t.Fatalf("replay after close = %d %v", r.Status, r.Body)
	}
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+jobID+"/quick-apply", seeker, nil), 409, "ALREADY_APPLIED")

	// Concurrent applies of one seeker: exactly one wins.
	job2, _, _ := e.published(t, "Other Co", nil)
	_, racer, racerResume := e.seeker(t, "Racer")
	var wg sync.WaitGroup
	codes := make([]int, 6)
	for i := range codes {
		wg.Go(func() {
			codes[i] = e.do(t, http.MethodPost, "/api/v1/jobs/"+job2+"/apply", racer, map[string]any{"resume_id": racerResume}).Status
		})
	}
	wg.Wait()
	created := 0
	for _, c := range codes {
		switch c {
		case 201:
			created++
		case 409:
		default:
			t.Fatalf("codes = %v", codes)
		}
	}
	if created != 1 || e.applicationCount(t, job2) != 1 {
		t.Fatalf("codes = %v, count = %d", codes, e.applicationCount(t, job2))
	}

	// Concurrent applies of different seekers to one job all succeed and
	// are all counted (no deadlock on the job row).
	job3, _, _ := e.published(t, "Third Co", nil)
	toks := make([]string, 6)
	resumes := make([]uuid.UUID, 6)
	for i := range toks {
		_, toks[i], resumes[i] = e.seeker(t, fmt.Sprintf("Crowd %d", i))
	}
	for i := range codes {
		wg.Go(func() {
			codes[i] = e.do(t, http.MethodPost, "/api/v1/jobs/"+job3+"/apply", toks[i], map[string]any{"resume_id": resumes[i]}).Status
		})
	}
	wg.Wait()
	for _, c := range codes {
		if c != 201 {
			t.Fatalf("crowd codes = %v", codes)
		}
	}
	if n := e.applicationCount(t, job3); n != len(toks) {
		t.Fatalf("crowd count = %d", n)
	}

	// Apply allows 10 per minute per user (TDD §5.3); quick apply has its
	// own counter with the same limit and code.
	_, limited, limitedResume := e.seeker(t, "Limit")
	for _, op := range []string{"apply", "quick-apply"} {
		var last response
		for i := range 11 {
			var b any
			if op == "apply" {
				b = map[string]any{"resume_id": limitedResume}
			}
			last = e.do(t, http.MethodPost, "/api/v1/jobs/"+uuid.NewString()+"/"+op, limited, b)
			if i < 10 && last.Status != 404 {
				t.Fatalf("%s call %d = %d %v", op, i, last.Status, last.Body)
			}
		}
		want(t, last, 429, "APPLICATION_LIMIT_REACHED")
		if last.Header.Get("Retry-After") == "" {
			t.Fatalf("%s: 429 without Retry-After", op)
		}
	}
}

// TC-JOB-334, TC-JOB-335: the seeker lists, filters and sorts their own
// applications and reads one; nobody else can.
func TestTC_JOB_334_SeekerApplications(t *testing.T) {
	e := newAppsEnv(t)
	job1, _, owner := e.published(t, "Tech Startup", nil)
	job2 := e.another(t, owner)
	job3 := e.another(t, owner)
	_, seeker, resume := e.seeker(t, "Budi")
	a1 := e.apply(t, seeker, job1, resume, "Satu")["id"].(string)
	a2 := e.apply(t, seeker, job2, resume, "")["id"].(string)
	a3 := e.apply(t, seeker, job3, resume, "")["id"].(string)
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/"+a1+"/status", owner, map[string]any{"status": "shortlisted"}), 200, "")

	r := e.do(t, http.MethodGet, "/api/v1/applications", seeker, nil)
	want(t, r, 200, "")
	items := list(r)
	if len(items) != 3 || items[0]["id"] != a3 || items[2]["id"] != a1 {
		t.Fatalf("default order = %v", items)
	}
	job, _ := items[2]["job"].(map[string]any)
	org, _ := job["organization"].(map[string]any)
	if job["title"] != "Frontend Intern" || job["status"] != "active" || org["name"] != "Tech Startup" || items[2]["status"] != "shortlisted" {
		t.Fatalf("item = %v", items[2])
	}
	if m, _ := r.Body["meta"].(map[string]any); m["total"] != float64(3) || m["page"] != float64(1) {
		t.Fatalf("meta = %v", r.Body["meta"])
	}
	r = e.do(t, http.MethodGet, "/api/v1/applications?sort=status_updated_at:desc", seeker, nil)
	if items := list(r); len(items) != 3 || items[0]["id"] != a1 {
		t.Fatalf("by status update = %v", items)
	}
	r = e.do(t, http.MethodGet, "/api/v1/applications?status=submitted&per_page=1&page=2", seeker, nil)
	want(t, r, 200, "")
	if items := list(r); len(items) != 1 || items[0]["id"] != a2 {
		t.Fatalf("filtered page 2 = %v", items)
	}
	if m, _ := r.Body["meta"].(map[string]any); m["total"] != float64(2) || m["total_pages"] != float64(2) {
		t.Fatalf("meta = %v", r.Body["meta"])
	}
	want(t, e.do(t, http.MethodGet, "/api/v1/applications?status=hired", seeker, nil), 422, "VALIDATION_FAILED")
	// job_id narrows to the application to one job (the job page's applied state).
	if items := list(e.do(t, http.MethodGet, "/api/v1/applications?job_id="+job2, seeker, nil)); len(items) != 1 || items[0]["id"] != a2 {
		t.Fatalf("by job = %v", items)
	}
	if items := list(e.do(t, http.MethodGet, "/api/v1/applications?job_id="+uuid.NewString(), seeker, nil)); len(items) != 0 {
		t.Fatalf("other job = %v", items)
	}

	// Detail (FR-335).
	r = e.do(t, http.MethodGet, "/api/v1/applications/"+a1, seeker, nil)
	want(t, r, 200, "")
	if r.data()["cover_letter"] != "Satu" || r.data()["status"] != "shortlisted" || r.data()["status_updated_at"] == r.data()["applied_at"] {
		t.Fatalf("detail = %v", r.data())
	}

	// Other people.
	_, stranger, _ := e.seeker(t, "Sari")
	if items := list(e.do(t, http.MethodGet, "/api/v1/applications", stranger, nil)); len(items) != 0 {
		t.Fatalf("stranger sees %v", items)
	}
	want(t, e.do(t, http.MethodGet, "/api/v1/applications/"+a1, stranger, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodGet, "/api/v1/applications/"+a1, owner, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodGet, "/api/v1/applications", owner, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodGet, "/api/v1/applications", "", nil), 401, "")
	want(t, e.do(t, http.MethodGet, "/api/v1/applications/"+uuid.NewString(), seeker, nil), 404, "NOT_FOUND")
}

// TC-JOB-336: members list a job's applicants with their profile and
// projection, filter by status, skill and ATS score, and sort by score;
// another organization cannot.
func TestTC_JOB_336_ListApplicants(t *testing.T) {
	e := newAppsEnv(t)
	jobID, _, owner := e.published(t, "Tech Startup", nil)
	budiID, budi, budiResume := e.seeker(t, "Budi")
	sariID, sari, sariResume := e.seeker(t, "Sari")
	goneID, gone, goneResume := e.seeker(t, "Gone")
	aBudi := e.apply(t, budi, jobID, budiResume, "Halo")["id"].(string)
	aSari := e.apply(t, sari, jobID, sariResume, "")["id"].(string)
	aGone := e.apply(t, gone, jobID, goneResume, "")["id"].(string)
	// Gone deleted the account: User no longer knows the profile.
	e.um.RemoveProfile(goneID)

	// The projection: Budi knows Svelte and scores 85, Sari scores 60.
	ctx := t.Context()
	if _, err := e.apps.ApplySkillProfile(ctx, uuid.Must(uuid.NewV7()), applications.SkillProfile{UserID: budiID, Version: 2, SkillIDs: []uuid.UUID{e.svelte}}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.apps.ApplySkillProfile(ctx, uuid.Must(uuid.NewV7()), applications.SkillProfile{UserID: sariID, Version: 1, SkillIDs: []uuid.UUID{e.ts}}); err != nil {
		t.Fatal(err)
	}
	// An older profile version changes nothing.
	if changed, err := e.apps.ApplySkillProfile(ctx, uuid.Must(uuid.NewV7()), applications.SkillProfile{UserID: budiID, Version: 1, SkillIDs: []uuid.UUID{e.ts}}); err != nil || changed {
		t.Fatalf("stale version applied = %v %v", changed, err)
	}
	for user, score := range map[uuid.UUID]int{budiID: 85, sariID: 60} {
		if _, err := e.pool.Exec(ctx, `UPDATE applicant_search_projection SET ats_score = $2 WHERE user_id = $1`, user, score); err != nil {
			t.Fatal(err)
		}
	}

	path := "/api/v1/jobs/" + jobID + "/applicants"
	r := e.do(t, http.MethodGet, path, owner, nil)
	want(t, r, 200, "")
	items := list(r)
	if len(items) != 3 || items[0]["id"] != aGone || items[2]["id"] != aBudi {
		t.Fatalf("default order = %v", items)
	}
	if u, _ := items[0]["user"].(map[string]any); u["id"] != goneID.String() || u["full_name"] != nil || u["profile_completeness"] != nil {
		t.Fatalf("deleted applicant = %v", items[0])
	}
	budiItem := items[2]
	u, _ := budiItem["user"].(map[string]any)
	if u["id"] != budiID.String() || u["full_name"] != "Budi" || u["location_city"] != "Jakarta" || u["profile_completeness"] != float64(80) ||
		budiItem["cover_letter"] != "Halo" || budiItem["ats_score"] != float64(85) || budiItem["status"] != "submitted" {
		t.Fatalf("budi = %v", budiItem)
	}
	if b, ok := budiItem["skill_badges"].([]any); !ok || len(b) != 0 {
		t.Fatalf("badges = %v", budiItem["skill_badges"])
	}
	if res, _ := budiItem["resume"].(map[string]any); res["url"] != "/api/v1/applications/"+aBudi+"/resume" {
		t.Fatalf("resume = %v", budiItem["resume"])
	}

	r = e.do(t, http.MethodGet, path+"?sort=ats_score:desc", owner, nil)
	if items := list(r); len(items) != 3 || items[0]["id"] != aBudi || items[1]["id"] != aSari || items[2]["id"] != aGone {
		t.Fatalf("by score = %v", items)
	}
	if items := list(e.do(t, http.MethodGet, path+"?skill_id="+e.svelte.String(), owner, nil)); len(items) != 1 || items[0]["id"] != aBudi {
		t.Fatalf("by skill = %v", items)
	}
	if items := list(e.do(t, http.MethodGet, path+"?min_ats_score=70", owner, nil)); len(items) != 1 || items[0]["id"] != aBudi {
		t.Fatalf("by score floor = %v", items)
	}
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/"+aSari+"/status", owner, map[string]any{"status": "reviewed"}), 200, "")
	r = e.do(t, http.MethodGet, path+"?status=reviewed&per_page=1", owner, nil)
	if items := list(r); len(items) != 1 || items[0]["id"] != aSari {
		t.Fatalf("by status = %v", items)
	}
	if m, _ := r.Body["meta"].(map[string]any); m["total"] != float64(1) {
		t.Fatalf("meta = %v", r.Body["meta"])
	}
	want(t, e.do(t, http.MethodGet, path+"?per_page=51", owner, nil), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodGet, path+"?min_ats_score=101", owner, nil), 422, "VALIDATION_FAILED")

	// Access.
	_, otherOwner := e.company(t, "Other Co")
	want(t, e.do(t, http.MethodGet, path, otherOwner, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodGet, path, budi, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodGet, path, "", nil), 401, "")
	_, lonely := e.user(t, "employer")
	want(t, e.do(t, http.MethodGet, path, lonely, nil), 404, "ORGANIZATION_NOT_FOUND")
	e.um.SetDown(true)
	want(t, e.do(t, http.MethodGet, path, owner, nil), 503, "SERVICE_UNAVAILABLE")
}

// TC-JOB-340: the applicant projection takes the newest resume analysis
// and one badge per skill from AI's events, idempotently; the applicant
// list shows the ATS score and the named badges, filters by badge and
// sorts by score.
func TestTC_JOB_340_ApplicantAISignals(t *testing.T) {
	e := newAppsEnv(t)
	e.um.SetSkill(e.svelte, applications.Skill{Name: "Svelte", Category: "technical"})
	e.um.SetSkill(e.ts, applications.Skill{Name: "TypeScript", Category: "technical"})
	jobID, _, owner := e.published(t, "Tech Startup", nil)
	budiID, budi, budiResume := e.seeker(t, "Budi")
	sariID, sari, sariResume := e.seeker(t, "Sari")
	_, dewi, dewiResume := e.seeker(t, "Dewi")
	aBudi := e.apply(t, budi, jobID, budiResume, "")["id"].(string)
	aSari := e.apply(t, sari, jobID, sariResume, "")["id"].(string)
	aDewi := e.apply(t, dewi, jobID, dewiResume, "")["id"].(string)
	ctx := t.Context()
	base := time.Date(2026, 11, 12, 8, 0, 0, 0, time.UTC)
	newEvent := func() uuid.UUID { return uuid.Must(uuid.NewV7()) }
	type row struct {
		resume   *uuid.UUID
		score    *int16
		analyzed *time.Time
		analysis *uuid.UUID
		badges   []map[string]any
		badgeEv  *uuid.UUID
		skills   []uuid.UUID
	}
	read := func(user uuid.UUID) row {
		t.Helper()
		var r row
		var badges, skills []byte
		if err := e.pool.QueryRow(ctx, `SELECT latest_resume_id, ats_score, ats_analyzed_at, analysis_source_event_id, skill_badges, badge_source_event_id, skill_ids
			FROM applicant_search_projection WHERE user_id = $1`, user).Scan(&r.resume, &r.score, &r.analyzed, &r.analysis, &badges, &r.badgeEv, &skills); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(badges, &r.badges); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(skills, &r.skills); err != nil {
			t.Fatal(err)
		}
		return r
	}

	// Analyses: a missing row is created; only a newer analysis applies.
	firstResume, ev1 := uuid.Must(uuid.NewV7()), newEvent()
	if changed, err := e.apps.ApplyResumeAnalysis(ctx, ev1, applications.ResumeAnalysis{UserID: budiID, ResumeID: firstResume, AtsScore: 70, AnalyzedAt: base}); err != nil || !changed {
		t.Fatalf("first analysis = %v %v", changed, err)
	}
	if r := read(budiID); *r.resume != firstResume || *r.score != 70 || !r.analyzed.Equal(base) || *r.analysis != ev1 || len(r.badges) != 0 {
		t.Fatalf("after first analysis = %+v", r)
	}
	for _, at := range []time.Time{base.Add(-time.Hour), base} {
		if changed, err := e.apps.ApplyResumeAnalysis(ctx, newEvent(), applications.ResumeAnalysis{UserID: budiID, ResumeID: uuid.Must(uuid.NewV7()), AtsScore: 10, AnalyzedAt: at}); err != nil || changed {
			t.Fatalf("analysis at %s applied = %v %v", at, changed, err)
		}
	}
	// A redelivered event changes nothing either.
	if changed, err := e.apps.ApplyResumeAnalysis(ctx, ev1, applications.ResumeAnalysis{UserID: budiID, ResumeID: firstResume, AtsScore: 70, AnalyzedAt: base}); err != nil || changed {
		t.Fatalf("replayed analysis = %v %v", changed, err)
	}
	newResume, ev2 := uuid.Must(uuid.NewV7()), newEvent()
	if changed, err := e.apps.ApplyResumeAnalysis(ctx, ev2, applications.ResumeAnalysis{UserID: budiID, ResumeID: newResume, AtsScore: 82, AnalyzedAt: base.Add(time.Minute)}); err != nil || !changed {
		t.Fatalf("newer analysis = %v %v", changed, err)
	}
	if r := read(budiID); *r.resume != newResume || *r.score != 82 || !r.analyzed.Equal(base.Add(time.Minute)) || *r.analysis != ev2 {
		t.Fatalf("after newer analysis = %+v", r)
	}

	// The analysis and the skill profile keep each other's columns.
	if _, err := e.apps.ApplySkillProfile(ctx, newEvent(), applications.SkillProfile{UserID: sariID, Version: 1, SkillIDs: []uuid.UUID{e.ts}}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.apps.ApplyResumeAnalysis(ctx, newEvent(), applications.ResumeAnalysis{UserID: sariID, ResumeID: uuid.Must(uuid.NewV7()), AtsScore: 60, AnalyzedAt: base}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.apps.ApplySkillProfile(ctx, newEvent(), applications.SkillProfile{UserID: budiID, Version: 1, SkillIDs: []uuid.UUID{e.svelte}}); err != nil {
		t.Fatal(err)
	}
	if r := read(sariID); *r.score != 60 || len(r.skills) != 1 || r.skills[0] != e.ts {
		t.Fatalf("sari = %+v", r)
	}
	if r := read(budiID); *r.score != 82 || len(r.skills) != 1 || r.skills[0] != e.svelte {
		t.Fatalf("budi after profile = %+v", r)
	}

	// Badges merge by skill: a new badge of the same skill replaces the
	// old one. The first goes through the consumer's handler and
	// transaction.
	oldSvelte, tsBadge, newSvelte := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	handler := eventstransport.ApplicantAIHandler(e.apps, postgres.NewApplicationStore(e.pool))
	tx, err := e.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	payload := `{"user_id":"` + budiID.String() + `","skill_id":"` + e.svelte.String() + `","badge_id":"` + oldSvelte.String() +
		`","score":75,"issued_at":"` + base.Format(time.RFC3339Nano) + `"}`
	if err := handler(ctx, tx, natsx.Event{ID: newEvent(), Type: eventstransport.SubjectSkillBadgeIssued, Data: []byte(payload)}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if b := read(budiID).badges; len(b) != 1 || b[0]["id"] != oldSvelte.String() {
		t.Fatalf("badge through the consumer = %v", b)
	}
	if _, err := e.apps.ApplySkillBadge(ctx, newEvent(), applications.IssuedBadge{UserID: budiID, SkillID: e.ts, BadgeID: tsBadge, Score: 90, IssuedAt: base.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	lastEv := newEvent()
	badge := applications.IssuedBadge{UserID: budiID, SkillID: e.svelte, BadgeID: newSvelte, Score: 95, IssuedAt: base.Add(2 * time.Hour)}
	for range 2 { // the second is a redelivery
		if _, err := e.apps.ApplySkillBadge(ctx, lastEv, badge); err != nil {
			t.Fatal(err)
		}
	}
	r := read(budiID)
	if len(r.badges) != 2 || *r.badgeEv != lastEv || *r.score != 82 {
		t.Fatalf("budi badges = %+v", r)
	}
	bySkill := map[string]map[string]any{}
	for _, b := range r.badges {
		if len(b) != 4 {
			t.Fatalf("badge entry = %v", b)
		}
		bySkill[b["skill_id"].(string)] = b
	}
	if b := bySkill[e.svelte.String()]; b["id"] != newSvelte.String() || b["score"] != float64(95) {
		t.Fatalf("svelte badge = %v", b)
	}
	if b := bySkill[e.ts.String()]; b["id"] != tsBadge.String() || b["score"] != float64(90) {
		t.Fatalf("ts badge = %v", b)
	}
	// A badge creates a missing row.
	stranger := uuid.Must(uuid.NewV7())
	if _, err := e.apps.ApplySkillBadge(ctx, newEvent(), applications.IssuedBadge{UserID: stranger, SkillID: e.ts, BadgeID: uuid.Must(uuid.NewV7()), Score: 70, IssuedAt: base}); err != nil {
		t.Fatal(err)
	}
	if r := read(stranger); len(r.badges) != 1 || r.score != nil {
		t.Fatalf("new row = %+v", r)
	}

	// The applicant list.
	path := "/api/v1/jobs/" + jobID + "/applicants"
	res := e.do(t, http.MethodGet, path+"?sort=ats_score:desc", owner, nil)
	want(t, res, 200, "")
	items := list(res)
	if len(items) != 3 || items[0]["id"] != aBudi || items[1]["id"] != aSari || items[2]["id"] != aDewi {
		t.Fatalf("by score = %v", items)
	}
	if items[0]["ats_score"] != float64(82) || items[1]["ats_score"] != float64(60) || items[2]["ats_score"] != nil {
		t.Fatalf("scores = %v %v %v", items[0]["ats_score"], items[1]["ats_score"], items[2]["ats_score"])
	}
	badges, _ := items[0]["skill_badges"].([]any)
	if len(badges) != 2 {
		t.Fatalf("budi badges = %v", items[0]["skill_badges"])
	}
	// Newest first, with the skill named by User.
	first, _ := badges[0].(map[string]any)
	sk, _ := first["skill"].(map[string]any)
	if first["id"] != newSvelte.String() || first["score"] != float64(95) || first["issued_at"] != "2026-11-12T10:00:00Z" ||
		sk["id"] != e.svelte.String() || sk["name"] != "Svelte" || sk["category"] != "technical" {
		t.Fatalf("first badge = %v", first)
	}
	second, _ := badges[1].(map[string]any)
	if sk, _ := second["skill"].(map[string]any); second["id"] != tsBadge.String() || sk["name"] != "TypeScript" {
		t.Fatalf("second badge = %v", second)
	}
	if b, ok := items[1]["skill_badges"].([]any); !ok || len(b) != 0 {
		t.Fatalf("sari badges = %v", items[1]["skill_badges"])
	}

	// The badge filter, alone and with the other filters.
	if items := list(e.do(t, http.MethodGet, path+"?badge_skill_id="+e.ts.String(), owner, nil)); len(items) != 1 || items[0]["id"] != aBudi {
		t.Fatalf("by ts badge = %v", items)
	}
	if items := list(e.do(t, http.MethodGet, path+"?badge_skill_id="+e.svelte.String()+"&min_ats_score=90", owner, nil)); len(items) != 0 {
		t.Fatalf("by badge and score = %v", items)
	}
	// Sari lists TypeScript on her profile but holds no badge for it.
	if items := list(e.do(t, http.MethodGet, path+"?skill_id="+e.ts.String(), owner, nil)); len(items) != 1 || items[0]["id"] != aSari {
		t.Fatalf("by ts skill = %v", items)
	}
	none := e.do(t, http.MethodGet, path+"?badge_skill_id="+uuid.NewString(), owner, nil)
	want(t, none, 200, "")
	if m, _ := none.Body["meta"].(map[string]any); len(list(none)) != 0 || m["total"] != float64(0) {
		t.Fatalf("unknown badge = %v", none.Body)
	}
	if items := list(e.do(t, http.MethodGet, path+"?min_ats_score=65", owner, nil)); len(items) != 1 || items[0]["id"] != aBudi {
		t.Fatalf("by score floor = %v", items)
	}

	// GetSkills down: the list still answers with the profiles, scores and
	// filters, and only the badges (which have no names) are left out.
	e.um.SetSkillsDown(true)
	res = e.do(t, http.MethodGet, path+"?sort=ats_score:desc", owner, nil)
	want(t, res, 200, "")
	items = list(res)
	if len(items) != 3 || items[0]["id"] != aBudi || items[1]["id"] != aSari || items[2]["id"] != aDewi {
		t.Fatalf("by score with skills down = %v", items)
	}
	if items[0]["ats_score"] != float64(82) || items[1]["ats_score"] != float64(60) || items[2]["ats_score"] != nil {
		t.Fatalf("scores with skills down = %v %v %v", items[0]["ats_score"], items[1]["ats_score"], items[2]["ats_score"])
	}
	for i, name := range []string{"Budi", "Sari", "Dewi"} {
		if u, _ := items[i]["user"].(map[string]any); u["full_name"] != name {
			t.Fatalf("user with skills down = %v", items[i]["user"])
		}
		if b, ok := items[i]["skill_badges"].([]any); !ok || len(b) != 0 {
			t.Fatalf("%s badges with skills down = %v", name, items[i]["skill_badges"])
		}
	}
	byBadge := e.do(t, http.MethodGet, path+"?badge_skill_id="+e.ts.String(), owner, nil)
	want(t, byBadge, 200, "")
	if items := list(byBadge); len(items) != 1 || items[0]["id"] != aBudi {
		t.Fatalf("by ts badge with skills down = %v", items)
	}
	e.um.SetSkillsDown(false)

	// Another organization sees nothing; User down (profiles unreadable)
	// fails the read.
	_, otherOwner := e.company(t, "Other Co")
	want(t, e.do(t, http.MethodGet, path+"?badge_skill_id="+e.ts.String(), otherOwner, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodGet, path, budi, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodGet, path, "", nil), 401, "")
	e.um.SetDown(true)
	want(t, e.do(t, http.MethodGet, path, owner, nil), 503, "SERVICE_UNAVAILABLE")
}

// TC-JOB-337, TC-JOB-338: members move an application along the pipeline;
// each change emits application.status_changed (the seeker's email);
// invalid transitions and other organizations are refused.
func TestTC_JOB_337_UpdateStatus(t *testing.T) {
	e := newAppsEnv(t)
	jobID, _, owner := e.published(t, "Tech Startup", nil)
	seekerID, seeker, resume := e.seeker(t, "Budi")
	appID := e.apply(t, seeker, jobID, resume, "")["id"].(string)
	path := "/api/v1/applications/" + appID + "/status"

	r := e.do(t, http.MethodPatch, path, owner, map[string]any{"status": "shortlisted"})
	want(t, r, 200, "")
	if r.data()["id"] != appID || r.data()["status"] != "shortlisted" || r.data()["status_updated_at"] == nil {
		t.Fatalf("updated = %v", r.data())
	}
	evs := e.events(t, "findme.application.status_changed.v1", appID)
	if len(evs) != 1 || evs[0]["status"] != "shortlisted" || evs[0]["user_id"] != seekerID.String() || evs[0]["job_id"] != jobID ||
		evs[0]["job_title"] != "Frontend Intern" || evs[0]["organization_name"] != "Tech Startup" {
		t.Fatalf("events = %v", evs)
	}
	want(t, e.do(t, http.MethodPatch, path, owner, map[string]any{"status": "reviewed"}), 409, "INVALID_STATE")
	want(t, e.do(t, http.MethodPatch, path, owner, map[string]any{"status": "shortlisted"}), 409, "INVALID_STATE")
	want(t, e.do(t, http.MethodPatch, path, owner, map[string]any{"status": "submitted"}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPatch, path, owner, map[string]any{"status": "offered", "note": "x"}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPatch, path, owner, map[string]any{"status": "offered"}), 200, "")
	want(t, e.do(t, http.MethodPatch, path, owner, map[string]any{"status": "rejected"}), 409, "INVALID_STATE")
	if n := len(e.events(t, "findme.application.status_changed.v1", appID)); n != 2 {
		t.Fatalf("events = %d", n)
	}

	// Other people.
	other := e.apply(t, seeker, e.another(t, owner), resume, "")["id"].(string)
	_, otherOwner := e.company(t, "Other Co")
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/"+other+"/status", otherOwner, map[string]any{"status": "reviewed"}), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/"+other+"/status", seeker, map[string]any{"status": "reviewed"}), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/"+uuid.NewString()+"/status", owner, map[string]any{"status": "reviewed"}), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/"+other+"/status", "", map[string]any{"status": "reviewed"}), 401, "")
	if n := len(e.events(t, "findme.application.status_changed.v1", other)); n != 0 {
		t.Fatalf("refused changes emitted %d events", n)
	}
	// The seeker sees the change.
	if d := e.do(t, http.MethodGet, "/api/v1/applications/"+appID, seeker, nil).data(); d["status"] != "offered" {
		t.Fatalf("seeker sees %v", d)
	}
}

// TC-JOB-339: bulk status changes are all or nothing.
func TestTC_JOB_339_BulkStatus(t *testing.T) {
	e := newAppsEnv(t)
	jobID, _, owner := e.published(t, "Tech Startup", nil)
	ids := make([]string, 3)
	for i := range ids {
		_, tok, resume := e.seeker(t, fmt.Sprintf("Seeker %d", i))
		ids[i] = e.apply(t, tok, jobID, resume, "")["id"].(string)
	}
	r := e.do(t, http.MethodPatch, "/api/v1/applications/bulk-status", owner, map[string]any{"application_ids": ids[:2], "status": "reviewed"})
	want(t, r, 200, "")
	if items := list(r); len(items) != 2 || items[0]["status"] != "reviewed" || items[1]["status"] != "reviewed" {
		t.Fatalf("bulk = %v", items)
	}
	for _, id := range ids[:2] {
		if n := len(e.events(t, "findme.application.status_changed.v1", id)); n != 1 {
			t.Fatalf("events of %s = %d", id, n)
		}
	}

	// One invalid transition: nothing changes.
	r = e.do(t, http.MethodPatch, "/api/v1/applications/bulk-status", owner, map[string]any{"application_ids": []string{ids[2], ids[0]}, "status": "reviewed"})
	want(t, r, 409, "INVALID_STATE")
	if _, ok := r.fieldCodes()["application_ids[1]"]; !ok {
		t.Fatalf("errors = %v", r.Body["errors"])
	}
	// One application of another organization: nothing changes, 404.
	otherJob, _, _ := e.published(t, "Other Co", nil)
	_, tok, resume := e.seeker(t, "Outsider")
	foreign := e.apply(t, tok, otherJob, resume, "")["id"].(string)
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/bulk-status", owner, map[string]any{"application_ids": []string{ids[2], foreign}, "status": "rejected"}), 404, "NOT_FOUND")
	if d := e.do(t, http.MethodGet, "/api/v1/applications/"+ids[2], tok, nil); d.Status != 404 {
		t.Fatalf("outsider reads another application: %d", d.Status)
	}
	var st string
	if err := e.pool.QueryRow(context.Background(), `SELECT status FROM applications WHERE id = $1`, ids[2]).Scan(&st); err != nil || st != "submitted" {
		t.Fatalf("status after refused bulk = %s %v", st, err)
	}

	// Bounds and access.
	many := make([]string, 101)
	for i := range many {
		many[i] = uuid.NewString()
	}
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/bulk-status", owner, map[string]any{"application_ids": many, "status": "reviewed"}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/bulk-status", owner, map[string]any{"application_ids": []string{}, "status": "reviewed"}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/bulk-status", owner, map[string]any{"application_ids": []string{ids[2], ids[2]}, "status": "reviewed"}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/bulk-status", tok, map[string]any{"application_ids": []string{ids[2]}, "status": "reviewed"}), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/bulk-status", "", map[string]any{"application_ids": []string{ids[2]}, "status": "reviewed"}), 401, "")
}

// TC-JOB-341: the snapshot does not follow later resume changes, and only
// the applicant and the job's organization may download it.
func TestTC_JOB_341_ResumeSnapshot(t *testing.T) {
	e := newAppsEnv(t)
	jobID, _, owner := e.published(t, "Tech Startup", nil)
	seekerID, seeker, resume := e.seeker(t, "Budi")
	appID := e.apply(t, seeker, jobID, resume, "")["id"].(string)
	var key string
	if err := e.pool.QueryRow(context.Background(), `SELECT resume_object_key FROM applications WHERE id = $1`, appID).Scan(&key); err != nil {
		t.Fatal(err)
	}
	e.um.ReplaceResume(seekerID, resume, applicationstest.PDF("brand new cv"))
	e.um.DeleteResumes(seekerID)
	if b, ok := e.files.Object(key); !ok || !bytes.Equal(b, applicationstest.PDF("cv Budi")) {
		t.Fatalf("snapshot changed: %q %v", b, ok)
	}

	path := "/api/v1/applications/" + appID + "/resume"
	for _, tok := range []string{seeker, owner} {
		r := e.do(t, http.MethodGet, path, tok, nil)
		want(t, r, 200, "")
		if u, _ := r.data()["url"].(string); u == "" || r.data()["expires_at"] == nil {
			t.Fatalf("download = %v", r.data())
		}
	}
	_, stranger, _ := e.seeker(t, "Sari")
	want(t, e.do(t, http.MethodGet, path, stranger, nil), 404, "NOT_FOUND")
	_, otherOwner := e.company(t, "Other Co")
	want(t, e.do(t, http.MethodGet, path, otherOwner, nil), 404, "NOT_FOUND")
	_, admin := e.user(t, "admin")
	want(t, e.do(t, http.MethodGet, path, admin, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodGet, path, "", nil), 401, "")
}

// TC-JOB-341: the sweep removes only resume copies that no application
// refers to and that are older than the grace period (ADR-0020).
func TestTC_JOB_341_SweepOrphanSnapshots(t *testing.T) {
	e := newAppsEnv(t)
	jobID, _, _ := e.published(t, "Tech Startup", nil)
	_, seeker, resume := e.seeker(t, "Budi")
	appID := e.apply(t, seeker, jobID, resume, "")["id"].(string)
	used := applications.SnapshotPrefix + appID
	old, fresh := applications.SnapshotPrefix+uuid.NewString(), applications.SnapshotPrefix+uuid.NewString()
	other := "job/logo/" + uuid.NewString()
	for _, k := range []string{old, fresh, other} {
		if err := e.files.Put(t.Context(), k, "application/pdf", applicationstest.PDF("x")); err != nil {
			t.Fatal(err)
		}
	}
	past := time.Now().Add(-2 * time.Hour)
	for _, k := range []string{used, old, other} {
		e.files.Backdate(k, past)
	}
	n, err := e.apps.SweepSnapshots(t.Context())
	if err != nil || n != 1 {
		t.Fatalf("swept = %d %v", n, err)
	}
	for k, want := range map[string]bool{used: true, old: false, fresh: true, other: true} {
		if _, ok := e.files.Object(k); ok != want {
			t.Fatalf("%s kept = %v, want %v", k, ok, want)
		}
	}
	// The application's resume still downloads.
	want(t, e.do(t, http.MethodGet, "/api/v1/applications/"+appID+"/resume", seeker, nil), 200, "")
}

// Employer analytics (API.md §6.13, ADR-0020): gated by the plan's
// analytics feature; untracked metrics are null.
func TestTC_JOB_336_EmployerAnalytics(t *testing.T) {
	e := newAppsEnv(t)
	jobID, orgID, owner := e.published(t, "Tech Startup", nil)
	idle := e.another(t, owner)
	ids := make([]string, 2)
	for i := range ids {
		_, tok, resume := e.seeker(t, fmt.Sprintf("Seeker %d", i))
		ids[i] = e.apply(t, tok, jobID, resume, "")["id"].(string)
	}
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/"+ids[0]+"/status", owner, map[string]any{"status": "offered"}), 200, "")
	if _, err := e.pool.Exec(context.Background(), `UPDATE jobs SET view_count = 40 WHERE id = $1`, jobID); err != nil {
		t.Fatal(err)
	}

	// Without the feature.
	want(t, e.do(t, http.MethodGet, "/api/v1/analytics/listings", owner, nil), 403, "FORBIDDEN")
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Business", Posts: 20, Analytics: true})

	r := e.do(t, http.MethodGet, "/api/v1/analytics/listings", owner, nil)
	want(t, r, 200, "")
	rows := list(r)
	if len(rows) != 2 {
		t.Fatalf("rows = %v", rows)
	}
	var row map[string]any
	for _, x := range rows {
		if x["job_id"] == jobID {
			row = x
		}
	}
	if row["views"] != float64(40) || row["applications"] != float64(2) || row["conversion_rate"] != float64(5) ||
		row["clicks"] != nil || row["time_to_hire_days"] == nil || row["job_title"] != "Frontend Intern" {
		t.Fatalf("row = %v", row)
	}
	r = e.do(t, http.MethodGet, "/api/v1/analytics/listings?job_id="+idle, owner, nil)
	if rows := list(r); len(rows) != 1 || rows[0]["conversion_rate"] != nil || rows[0]["applications"] != float64(0) {
		t.Fatalf("idle = %v", rows)
	}
	tomorrow := time.Now().UTC().AddDate(0, 0, 1).Format(time.DateOnly)
	r = e.do(t, http.MethodGet, "/api/v1/analytics/listings?job_id="+jobID+"&start_date="+tomorrow, owner, nil)
	if rows := list(r); len(rows) != 1 || rows[0]["applications"] != float64(0) {
		t.Fatalf("future range = %v", rows)
	}
	want(t, e.do(t, http.MethodGet, "/api/v1/analytics/listings?start_date=2026-02-02&end_date=2026-02-01", owner, nil), 422, "VALIDATION_FAILED")

	r = e.do(t, http.MethodGet, "/api/v1/analytics/funnel", owner, nil)
	want(t, r, 200, "")
	f := r.data()
	by, _ := f["by_status"].(map[string]any)
	if f["total_applications"] != float64(2) || by["submitted"] != float64(1) || by["offered"] != float64(1) || by["rejected"] != float64(0) ||
		f["source_breakdown"] != nil || f["avg_time_to_hire_days"] == nil {
		t.Fatalf("funnel = %v", f)
	}
	r = e.do(t, http.MethodGet, "/api/v1/analytics/organization", owner, nil)
	want(t, r, 200, "")
	o := r.data()
	if o["total_jobs"] != float64(2) || o["active_jobs"] != float64(2) || o["total_applications"] != float64(2) || o["profile_views"] != nil || o["followers"] != nil {
		t.Fatalf("organization = %v", o)
	}

	// Access.
	_, seeker, _ := e.seeker(t, "Budi")
	want(t, e.do(t, http.MethodGet, "/api/v1/analytics/funnel", seeker, nil), 403, "ROLE_NOT_ALLOWED")
	_, campus := e.campus(t, "Kampus")
	want(t, e.do(t, http.MethodGet, "/api/v1/analytics/funnel", campus, nil), 403, "ROLE_NOT_ALLOWED")
	_, lonely := e.user(t, "employer")
	want(t, e.do(t, http.MethodGet, "/api/v1/analytics/funnel", lonely, nil), 404, "ORGANIZATION_NOT_FOUND")
	_, other := e.company(t, "Other Co")
	want(t, e.do(t, http.MethodGet, "/api/v1/analytics/listings?job_id="+jobID, other, nil), 403, "FORBIDDEN")
	e.ents.SetDown(true)
	want(t, e.do(t, http.MethodGet, "/api/v1/analytics/organization", owner, nil), 503, "SERVICE_UNAVAILABLE")
}
