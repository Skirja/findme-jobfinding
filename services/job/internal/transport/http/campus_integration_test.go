//go:build integration

package httptransport_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications/applicationstest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/campus"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs/jobstest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/saved"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	httptransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/http"
)

// campusEnv is the job stack with search, applications, saved jobs and the
// campus statistics wired to one fake User campus directory (S10).
type campusEnv struct {
	*jobsEnv
	directory *jobstest.Campus
	um        *applicationstest.User
}

func newCampusEnv(t *testing.T) *campusEnv {
	t.Helper()
	e := &campusEnv{directory: jobstest.NewCampus(), um: applicationstest.NewUser()}
	files := applicationstest.NewFiles(e.um)
	e.jobsEnv = newJobsEnvWith(t, func(je *jobsEnv, s *stackEnv, o *httptransport.Options) {
		cfg := jobs.DefaultConfig()
		cfg.CommitRetryDelay = 0
		cfg.SkillTTL = 0
		store := postgres.NewJobStore(s.pool)
		je.svc = jobs.New(cfg, jobs.Deps{
			Store: store, Search: store, Entitlements: je.ents, Skills: je.skills,
			Views: jobstest.NewViews(), Logos: jobstest.Logos{}, Audience: e.directory,
			Clock: time.Now, Background: func(f func()) { f() },
		})
		o.Jobs = je.svc
		o.WebOrigin = testOrigin
		acfg := applications.DefaultConfig()
		acfg.PlanTTL = 0
		o.Applications = applications.New(acfg, applications.Deps{
			Store: postgres.NewApplicationStore(s.pool), Resumes: e.um, Files: files, Profiles: e.um,
			Media: applicationstest.Media{}, Plans: je.ents, Campus: e.directory, Clock: time.Now,
		})
		o.Saved = saved.New(saved.DefaultConfig(), saved.Deps{Store: postgres.NewSavedStore(s.pool), Campus: e.directory, Clock: time.Now})
		o.Campus = campus.New(campus.Deps{Store: postgres.NewCampusStore(s.pool), Students: e.directory, Logos: jobstest.Logos{}, Clock: time.Now})
	})
	return e
}

// campusOrg creates a campus organization with the partnership plan.
func (e *campusEnv) campusOrg(t *testing.T, name string) (uuid.UUID, string) {
	t.Helper()
	org, tok := e.campus(t, name)
	e.ents.SetPlan(org, jobstest.Plan{Name: "Campus Partnership", Unlimited: true})
	return org, tok
}

// employerOrg creates a company with posts left.
func (e *campusEnv) employerOrg(t *testing.T, name string) (uuid.UUID, string) {
	t.Helper()
	org, tok := e.company(t, name)
	e.ents.SetPlan(org, jobstest.Plan{Name: "Pro", Posts: 50})
	return org, tok
}

// publish creates and publishes a job and returns its id and slug.
func (e *campusEnv) publish(t *testing.T, tok string, extra map[string]any) (string, string) {
	t.Helper()
	j := e.create(t, tok, extra)
	id := j["id"].(string)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", tok, nil), 200, "")
	return id, j["slug"].(string)
}

// student creates a seeker with a resume and a profile.
func (e *campusEnv) student(t *testing.T, name string) (uuid.UUID, string, uuid.UUID) {
	t.Helper()
	id, tok := e.user(t, "seeker")
	resume := e.um.AddResume(id, applicationstest.Resume{FileName: name + ".pdf", Body: applicationstest.PDF("cv " + name)})
	e.um.SetProfile(id, applications.Profile{FullName: name, Completeness: 80})
	return id, tok, resume
}

func searchIDs(t *testing.T, e *campusEnv, tok string) []string {
	t.Helper()
	r := e.do(t, http.MethodGet, "/api/v1/jobs?per_page=100", tok, nil)
	want(t, r, 200, "")
	var ids []string
	for _, it := range r.Body["data"].([]any) {
		ids = append(ids, it.(map[string]any)["id"].(string))
	}
	return ids
}

func (e *campusEnv) sitemap(t *testing.T) string {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/sitemaps/jobs.xml", nil)
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("sitemap status = %d", rec.Code)
	}
	return rec.Body.String()
}

// TC-CAMPUS-802: campus_only jobs. A campus posts them for itself only and
// a company may target a campus. Anonymous callers, other roles, seekers
// without a verified affiliation and students of another campus never see
// them in the list, the detail or the sitemap, and cannot apply or save;
// a verified student of the audience campus sees, applies and saves.
func TestTC_CAMPUS_802_CampusOnlyJobs(t *testing.T) {
	e := newCampusEnv(t)
	ui, uiTok := e.campusOrg(t, "Universitas Indonesia")
	itb, _ := e.campusOrg(t, "Institut Teknologi Bandung")
	_, coTok := e.employerOrg(t, "Tokopedia")

	// Creation rules.
	r := e.do(t, http.MethodPost, "/api/v1/jobs", uiTok, jobBody(map[string]any{"visibility": "public"}))
	want(t, r, 422, "VALIDATION_FAILED")
	r = e.do(t, http.MethodPost, "/api/v1/jobs", uiTok, jobBody(map[string]any{"visibility": "campus_only", "audience_organization_id": itb}))
	want(t, r, 422, "VALIDATION_FAILED")
	r = e.do(t, http.MethodPost, "/api/v1/jobs", coTok, jobBody(map[string]any{"visibility": "campus_only"}))
	want(t, r, 422, "VALIDATION_FAILED")

	campusJob, campusSlug := e.publish(t, uiTok, map[string]any{"title": "Asisten Lab Kampus", "visibility": "campus_only", "audience_organization_id": ui})
	targeted, targetedSlug := e.publish(t, coTok, map[string]any{"title": "Magang Khusus UI", "visibility": "campus_only", "audience_organization_id": ui})
	public, publicSlug := e.publish(t, coTok, map[string]any{"title": "Magang Publik"})

	studentID, student, resume := e.student(t, "Sari")
	e.directory.Verify(studentID, ui)
	_, stranger, strangerResume := e.student(t, "Budi")
	otherID, other, _ := e.student(t, "Citra")
	e.directory.Verify(otherID, itb)
	_, employer := e.user(t, "employer")

	// List.
	for name, tok := range map[string]string{"anonymous": "", "stranger": stranger, "other campus": other, "employer": employer, "campus staff": uiTok} {
		ids := searchIDs(t, e, tok)
		if slices.Contains(ids, campusJob) || slices.Contains(ids, targeted) || !slices.Contains(ids, public) {
			t.Fatalf("%s sees %v", name, ids)
		}
	}
	ids := searchIDs(t, e, student)
	if !slices.Contains(ids, campusJob) || !slices.Contains(ids, targeted) || !slices.Contains(ids, public) {
		t.Fatalf("verified student sees %v", ids)
	}

	// Detail.
	for name, tok := range map[string]string{"anonymous": "", "stranger": stranger, "other campus": other, "employer": employer, "campus staff": uiTok} {
		want(t, e.do(t, http.MethodGet, "/api/v1/public/jobs/"+campusSlug, tok, nil), 404, "NOT_FOUND")
		want(t, e.do(t, http.MethodGet, "/api/v1/public/jobs/"+targetedSlug, tok, nil), 404, "NOT_FOUND")
		_ = name
	}
	r = e.do(t, http.MethodGet, "/api/v1/public/jobs/"+campusSlug, student, nil)
	want(t, r, 200, "")
	if d := r.data(); d["visibility"] != "campus_only" || d["audience_organization_id"] != ui.String() {
		t.Fatalf("detail = %v", d)
	}

	// Sitemap: public only.
	sm := e.sitemap(t)
	if strings.Contains(sm, campusSlug) || strings.Contains(sm, targetedSlug) || !strings.Contains(sm, publicSlug) {
		t.Fatalf("sitemap = %s", sm)
	}

	// Apply and save.
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+targeted+"/apply", stranger, map[string]any{"resume_id": strangerResume}), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+targeted+"/save", stranger, nil), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+targeted+"/apply", student, map[string]any{"resume_id": resume}), 201, "")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+campusJob+"/save", student, nil), 201, "")
	r = e.do(t, http.MethodGet, "/api/v1/saved-jobs", student, nil)
	want(t, r, 200, "")
	if items := r.Body["data"].([]any); len(items) != 1 || items[0].(map[string]any)["id"] != campusJob {
		t.Fatalf("saved = %v", items)
	}

	// The audience is fixed once published: a public job cannot become
	// campus-only (saved jobs and applications were made for everyone).
	r = e.do(t, http.MethodPatch, "/api/v1/jobs/"+public, coTok, map[string]any{"visibility": "campus_only", "audience_organization_id": ui})
	want(t, r, 422, "VALIDATION_FAILED")
	r = e.do(t, http.MethodPatch, "/api/v1/jobs/"+targeted, coTok, map[string]any{"audience_organization_id": itb})
	want(t, r, 422, "VALIDATION_FAILED")

	// User unreachable: the list falls back to public jobs, a campus-only
	// detail, apply or save is 503, a public detail still works.
	e.directory.Fail(domain.ErrUnavailable)
	ids = searchIDs(t, e, student)
	if slices.Contains(ids, campusJob) || !slices.Contains(ids, public) {
		t.Fatalf("degraded list = %v", ids)
	}
	want(t, e.do(t, http.MethodGet, "/api/v1/public/jobs/"+campusSlug, student, nil), 503, "SERVICE_UNAVAILABLE")
	want(t, e.do(t, http.MethodGet, "/api/v1/public/jobs/"+publicSlug, student, nil), 200, "")
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+campusJob+"/apply", student, map[string]any{"resume_id": resume}), 503, "SERVICE_UNAVAILABLE")
	// Anonymous callers never ask User.
	want(t, e.do(t, http.MethodGet, "/api/v1/public/jobs/"+campusSlug, "", nil), 404, "NOT_FOUND")
	e.directory.Fail(nil)
}

// TC-CAMPUS-801, TC-CAMPUS-805: the campus statistics count the
// applications of the campus's verified students, by status, the
// internship figures and the active campus-only jobs aimed at the campus.
func TestTC_CAMPUS_805_CampusStats(t *testing.T) {
	e := newCampusEnv(t)
	ui, uiTok := e.campusOrg(t, "Universitas Indonesia")
	itb, itbTok := e.campusOrg(t, "ITB")
	_, coTok := e.employerOrg(t, "Gojek")

	intern, _ := e.publish(t, coTok, map[string]any{"title": "Backend Intern"})
	fulltime, _ := e.publish(t, coTok, map[string]any{"title": "Backend Engineer", "employment_type": "full_time", "experience_level": "entry_level"})
	e.publish(t, uiTok, map[string]any{"title": "Asisten Dosen", "visibility": "campus_only", "audience_organization_id": ui})
	e.publish(t, coTok, map[string]any{"title": "Magang UI", "visibility": "campus_only", "audience_organization_id": ui})
	draft := e.create(t, uiTok, map[string]any{"title": "Draf Kampus", "visibility": "campus_only", "audience_organization_id": ui})
	_ = draft
	e.publish(t, itbTok, map[string]any{"title": "Asisten ITB", "visibility": "campus_only", "audience_organization_id": itb})

	s1, t1, r1 := e.student(t, "Ani")
	s2, t2, r2 := e.student(t, "Budi")
	s3, _, _ := e.student(t, "Citra")
	_, t4, r4 := e.student(t, "Dewi") // not verified by UI
	for _, s := range []uuid.UUID{s1, s2, s3} {
		e.directory.Verify(s, ui)
	}
	apply := func(tok, job string, resume uuid.UUID) string {
		r := e.do(t, http.MethodPost, "/api/v1/jobs/"+job+"/apply", tok, map[string]any{"resume_id": resume})
		want(t, r, 201, "")
		return r.data()["id"].(string)
	}
	a1 := apply(t1, intern, r1)
	apply(t2, intern, r2)
	a3 := apply(t2, fulltime, r2)
	apply(t4, intern, r4)
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/"+a1+"/status", coTok, map[string]any{"status": "offered"}), 200, "")
	want(t, e.do(t, http.MethodPatch, "/api/v1/applications/"+a3+"/status", coTok, map[string]any{"status": "rejected"}), 200, "")

	r := e.do(t, http.MethodGet, "/api/v1/organizations/me/campus-stats", uiTok, nil)
	want(t, r, 200, "")
	d := r.data()
	by := d["applications_by_status"].(map[string]any)
	in := d["internship"].(map[string]any)
	if d["verified_students"] != float64(3) || d["students_with_applications"] != float64(2) ||
		by["submitted"] != float64(1) || by["offered"] != float64(1) || by["rejected"] != float64(1) || by["reviewed"] != float64(0) ||
		d["campus_only_jobs_active"] != float64(2) ||
		in["total"] != float64(2) || in["active"] != float64(1) || in["completed"] != nil || in["dropped_out"] != nil {
		t.Fatalf("stats = %v", d)
	}
	if _, ok := in["completed"]; !ok {
		t.Fatalf("completed missing: %v", in)
	}

	// A date range in the future counts no application.
	r = e.do(t, http.MethodGet, "/api/v1/organizations/me/campus-stats?start_date="+jakartaDate(5), uiTok, nil)
	want(t, r, 200, "")
	if d := r.data(); d["students_with_applications"] != float64(0) || d["verified_students"] != float64(3) {
		t.Fatalf("future = %v", d)
	}
	want(t, e.do(t, http.MethodGet, "/api/v1/organizations/me/campus-stats?start_date="+jakartaDate(2)+"&end_date="+jakartaDate(1), uiTok, nil), 422, "VALIDATION_FAILED")

	// Another campus has its own numbers.
	r = e.do(t, http.MethodGet, "/api/v1/organizations/me/campus-stats", itbTok, nil)
	want(t, r, 200, "")
	if d := r.data(); d["verified_students"] != float64(0) || d["campus_only_jobs_active"] != float64(1) {
		t.Fatalf("itb = %v", d)
	}

	// Access.
	want(t, e.do(t, http.MethodGet, "/api/v1/organizations/me/campus-stats", "", nil), 401, "")
	want(t, e.do(t, http.MethodGet, "/api/v1/organizations/me/campus-stats", t1, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodGet, "/api/v1/organizations/me/campus-stats", coTok, nil), 403, "ROLE_NOT_ALLOWED")
	_, lone := e.user(t, "campus")
	want(t, e.do(t, http.MethodGet, "/api/v1/organizations/me/campus-stats", lone, nil), 404, "ORGANIZATION_NOT_FOUND")
	e.directory.Fail(domain.ErrUnavailable)
	want(t, e.do(t, http.MethodGet, "/api/v1/organizations/me/campus-stats", uiTok, nil), 503, "SERVICE_UNAVAILABLE")
	e.directory.Fail(nil)
}

// The public campus directory lists live campus organizations by name,
// typo tolerant; companies are not campuses.
func TestTC_CAMPUS_803_CampusDirectory(t *testing.T) {
	e := newCampusEnv(t)
	e.campusOrg(t, "Universitas Indonesia")
	e.campusOrg(t, "Institut Teknologi Bandung")
	e.employerOrg(t, "Universitas Startup")

	r := e.do(t, http.MethodGet, "/api/v1/organizations/campuses", "", nil)
	want(t, r, 200, "")
	items := r.Body["data"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["name"] != "Institut Teknologi Bandung" ||
		r.Body["meta"].(map[string]any)["total"] != float64(2) {
		t.Fatalf("campuses = %v", r.Body)
	}
	r = e.do(t, http.MethodGet, "/api/v1/organizations/campuses?q=universtas", "", nil)
	want(t, r, 200, "")
	items = r.Body["data"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["name"] != "Universitas Indonesia" {
		t.Fatalf("typo search = %v", items)
	}
	r = e.do(t, http.MethodGet, "/api/v1/organizations/campuses?q=indo&per_page=1&page=2", "", nil)
	want(t, r, 200, "")
	if items := r.Body["data"].([]any); len(items) != 0 || r.Body["meta"].(map[string]any)["total"] != float64(1) {
		t.Fatalf("page 2 = %v", r.Body)
	}
	want(t, e.do(t, http.MethodGet, "/api/v1/organizations/campuses?q="+strings.Repeat("a", 101), "", nil), 422, "VALIDATION_FAILED")
}
