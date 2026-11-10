//go:build integration

package httptransport_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs/jobstest"
	httptransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/http"
)

// searchEnv is the job stack with the S7 ports: the per-day view dedup and
// the logo signer.
type searchEnv struct {
	*jobsEnv
	views *jobstest.Views
}

const testOrigin = "https://findme.test"

func newSearchEnv(t *testing.T) *searchEnv {
	t.Helper()
	e := &searchEnv{jobsEnv: &jobsEnv{ents: jobstest.NewEntitlements(), svelte: uuid.Must(uuid.NewV7())}, views: jobstest.NewViews()}
	e.skills = jobstest.NewSkills(map[uuid.UUID]string{e.svelte: "Svelte"})
	e.stackEnv = newStackEnv(t, func(s *stackEnv, o *httptransport.Options) {
		cfg := jobs.DefaultConfig()
		cfg.CommitRetryDelay = 0
		store := postgres.NewJobStore(s.pool)
		e.svc = jobs.New(cfg, jobs.Deps{
			Store: store, Search: store, Entitlements: e.ents, Skills: e.skills,
			Views: e.views, Logos: jobstest.Logos{},
			Clock: time.Now, Background: func(f func()) { f() },
		})
		o.Jobs = e.svc
		o.WebOrigin = testOrigin
	})
	return e
}

// employer creates a company with a plan of many posts.
func (e *searchEnv) employer(t *testing.T, name string) (uuid.UUID, string) {
	t.Helper()
	org, tok := e.company(t, name)
	e.ents.SetPlan(org, jobstest.Plan{Name: "Pro", Posts: 500, Featured: true, Sponsored: true})
	return org, tok
}

// post creates a job through the API and makes it active (publishing
// itself is covered by S6; the publish rate limit would cap the fixtures).
func (e *searchEnv) post(t *testing.T, tok string, extra map[string]any) (string, string) {
	t.Helper()
	d := e.create(t, tok, extra)
	id := d["id"].(string)
	e.exec(t, `UPDATE jobs SET status = 'active', posted_at = now() WHERE id = $1`, id)
	return id, d["slug"].(string)
}

// backdate moves posted_at so the newest-first order is deterministic.
func (e *searchEnv) backdate(t *testing.T, id string, hours int) {
	t.Helper()
	e.exec(t, `UPDATE jobs SET posted_at = now() - make_interval(hours => $2) WHERE id = $1`, id, hours)
}

func (e *searchEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// search runs GET /jobs with the query and returns the response.
func (e *searchEnv) search(t *testing.T, query string) response {
	t.Helper()
	return e.do(t, http.MethodGet, "/api/v1/jobs?"+query, "", nil)
}

// titles are the result titles in order.
func titles(t *testing.T, r response) []string {
	t.Helper()
	want(t, r, 200, "")
	items, _ := r.Body["data"].([]any)
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.(map[string]any)["title"].(string)
	}
	return out
}

func meta(r response) map[string]any {
	m, _ := r.Body["meta"].(map[string]any)
	return m
}

func sameSet(got, want []string) bool {
	a, b := slices.Clone(got), slices.Clone(want)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

const longDesc = "Bergabung dengan tim untuk membangun produk digital yang dipakai jutaan pengguna setiap hari."

// TC-JOB-311, TC-JOB-318: keyword search over title, requirements and
// description; typo-tolerant title and organization name; relevance order.
func TestTC_JOB_311_KeywordSearch(t *testing.T) {
	e := newSearchEnv(t)
	_, tok := e.employer(t, "Tokopedia")
	_, other := e.employer(t, "Kopi Kenangan")
	e.post(t, tok, map[string]any{"title": "Software Engineer Intern", "description": longDesc})
	e.post(t, tok, map[string]any{"title": "Graphic Designer", "description": longDesc + " Kami memakai Figma.", "requirements": "- Illustrator"})
	e.post(t, other, map[string]any{"title": "Barista Part Time", "description": longDesc + " Peran ini butuh engineer kopi."})

	tests := []struct {
		name, q string
		want    []string
	}{
		{"title word", "engineer", []string{"Software Engineer Intern", "Barista Part Time"}},
		{"description word", "figma", []string{"Graphic Designer"}},
		{"requirements word", "illustrator", []string{"Graphic Designer"}},
		{"case insensitive", "GRAPHIC", []string{"Graphic Designer"}},
		{"typo in title", "enginer", []string{"Software Engineer Intern"}},
		{"typo in organization name", "Tokopdia", []string{"Software Engineer Intern", "Graphic Designer"}},
		{"prefix of a title word", "softwar", []string{"Software Engineer Intern"}},
		{"no match", "astronaut", []string{}},
		{"blank is ignored", "   ", []string{"Software Engineer Intern", "Graphic Designer", "Barista Part Time"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := titles(t, e.search(t, "q="+url.QueryEscape(tt.q)))
			if !sameSet(got, tt.want) {
				t.Fatalf("q=%q got %v, want %v", tt.q, got, tt.want)
			}
		})
	}

	t.Run("relevance puts the title match first", func(t *testing.T) {
		got := titles(t, e.search(t, "q=engineer&sort=relevance"))
		if len(got) != 2 || got[0] != "Software Engineer Intern" {
			t.Fatalf("relevance order = %v", got)
		}
	})
	t.Run("query too long is 422", func(t *testing.T) {
		want(t, e.search(t, "q="+strings.Repeat("a", 201)), 422, "VALIDATION_FAILED")
	})
}

// TC-JOB-312: every filter and a combination.
func TestTC_JOB_312_Filters(t *testing.T) {
	e := newSearchEnv(t)
	orgA, tok := e.employer(t, "Alpha Labs")
	_, tokB := e.employer(t, "Beta Corp")
	frontend := e.categoryID(t, "frontend")
	backend := e.categoryID(t, "backend")
	design := e.categoryID(t, "ui-ux-design")
	e.post(t, tok, map[string]any{
		"title": "Frontend Intern", "description": longDesc, "employment_type": "internship", "experience_level": "internship",
		"location_city": "Jakarta", "location_province": "DKI Jakarta", "salary_min": 3000000, "salary_max": 5000000,
		"category_id": frontend, "experience_years_min": 0,
	})
	e.post(t, tok, map[string]any{
		"title": "Backend Developer", "description": longDesc, "employment_type": "full_time", "experience_level": "entry_level",
		"location_city": "Bandung", "location_province": "Jawa Barat", "salary_min": 8000000,
		"category_id": backend, "experience_years_min": 2,
	})
	e.post(t, tokB, map[string]any{
		"title": "Remote Designer", "description": longDesc, "employment_type": "contract", "experience_level": "entry_level",
		"is_remote": true, "salary_max": 6000000, "category_id": design, "experience_years_min": 1,
	})
	e.post(t, tokB, map[string]any{
		"title": "Freelance Writer", "description": longDesc, "employment_type": "freelance", "experience_level": "entry_level",
		"location_city": "Jakarta", "location_province": "DKI Jakarta",
	})

	all := []string{"Frontend Intern", "Backend Developer", "Remote Designer", "Freelance Writer"}
	tests := []struct {
		name, query string
		want        []string
	}{
		{"none", "", all},
		{"employment type", "employment_type=internship", []string{"Frontend Intern"}},
		{"employment type multi-select", "employment_type=internship&employment_type=contract", []string{"Frontend Intern", "Remote Designer"}},
		{"experience level", "experience_level=entry_level", []string{"Backend Developer", "Remote Designer", "Freelance Writer"}},
		{"experience level multi-select", "experience_level=entry_level&experience_level=internship", all},
		{"city, any case", "location_city=jakarta", []string{"Frontend Intern", "Freelance Writer"}},
		{"province", "location_province=Jawa%20Barat", []string{"Backend Developer"}},
		{"remote only", "is_remote=true", []string{"Remote Designer"}},
		{"on-site only", "is_remote=false", []string{"Frontend Intern", "Backend Developer", "Freelance Writer"}},
		{"salary at least", "salary_min=5500000", []string{"Backend Developer", "Remote Designer"}},
		{"salary at most", "salary_max=4000000", []string{"Frontend Intern"}},
		{"salary range", "salary_min=4000000&salary_max=7000000", []string{"Frontend Intern", "Remote Designer"}},
		{"subcategory", "category_id=" + frontend, []string{"Frontend Intern"}},
		{"top-level category includes its subcategories", "category_id=" + e.categoryID(t, "technology"), []string{"Frontend Intern", "Backend Developer"}},
		{"organization", "organization_id=" + orgA.String(), []string{"Frontend Intern", "Backend Developer"}},
		{"experience years", "experience_years_min=1", []string{"Frontend Intern", "Remote Designer", "Freelance Writer"}},
		{"experience years zero", "experience_years_min=0", []string{"Frontend Intern", "Freelance Writer"}},
		{"combination", "location_city=Jakarta&employment_type=internship&employment_type=freelance&experience_level=entry_level", []string{"Freelance Writer"}},
		{"combination with keyword", "q=developer&organization_id=" + orgA.String() + "&salary_min=1", []string{"Backend Developer"}},
		{"nothing matches", "location_city=Medan", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := titles(t, e.search(t, tt.query))
			if !sameSet(got, tt.want) {
				t.Fatalf("%s: got %v, want %v", tt.query, got, tt.want)
			}
		})
	}

	t.Run("invalid values", func(t *testing.T) {
		for _, q := range []string{"employment_type=boss", "experience_level=senior", "is_remote=maybe", "salary_min=-1",
			"category_id=nope", "experience_years_min=51", "sort=random", "page=0"} {
			want(t, e.search(t, q), 422, "VALIDATION_FAILED")
		}
	})
	t.Run("salary_min above salary_max is 422", func(t *testing.T) {
		r := e.search(t, "salary_min=9&salary_max=1")
		want(t, r, 422, "VALIDATION_FAILED")
		if r.fieldCodes()["salary_min"] == "" {
			t.Fatalf("errors = %v", r.Body["errors"])
		}
	})
}

// TC-JOB-313: newest first by default, salary order, featured and sponsored
// first in every order.
func TestTC_JOB_313_Sort(t *testing.T) {
	e := newSearchEnv(t)
	_, tok := e.employer(t, "Sort Co")
	old, _ := e.post(t, tok, map[string]any{"title": "Oldest Job", "description": longDesc, "salary_max": 9000000})
	mid, _ := e.post(t, tok, map[string]any{"title": "Middle Job", "description": longDesc})
	newest, _ := e.post(t, tok, map[string]any{"title": "Newest Job", "description": longDesc, "salary_min": 4000000})
	e.backdate(t, old, 30)
	e.backdate(t, mid, 20)
	e.backdate(t, newest, 10)

	if got := titles(t, e.search(t, "")); !slices.Equal(got, []string{"Newest Job", "Middle Job", "Oldest Job"}) {
		t.Fatalf("default order = %v", got)
	}
	if got := titles(t, e.search(t, "sort=posted_at:desc")); got[0] != "Newest Job" {
		t.Fatalf("posted order = %v", got)
	}
	if got := titles(t, e.search(t, "sort=salary:desc")); !slices.Equal(got, []string{"Oldest Job", "Newest Job", "Middle Job"}) {
		t.Fatalf("salary order = %v", got)
	}
	if got := titles(t, e.search(t, "sort=relevance")); got[0] != "Newest Job" {
		t.Fatalf("relevance without q = %v", got)
	}

	e.exec(t, `UPDATE jobs SET is_featured = true WHERE id = $1`, old)
	e.exec(t, `UPDATE jobs SET is_sponsored = true WHERE id = $1`, mid)
	got := titles(t, e.search(t, ""))
	if !slices.Equal(got, []string{"Middle Job", "Oldest Job", "Newest Job"}) {
		t.Fatalf("premium order = %v", got)
	}
	r := e.search(t, "sort=salary:desc")
	first := r.Body["data"].([]any)[0].(map[string]any)
	if first["is_sponsored"] != true || first["title"] != "Middle Job" {
		t.Fatalf("sponsored first in salary order: %v", first)
	}
}

// TC-JOB-314: default page size 20, the cap of 100 and the page meta.
func TestTC_JOB_314_Pagination(t *testing.T) {
	e := newSearchEnv(t)
	_, tok := e.employer(t, "Paging Co")
	for i := range 23 {
		id, _ := e.post(t, tok, map[string]any{"title": fmt.Sprintf("Paged Job %02d", i), "description": longDesc})
		e.backdate(t, id, 100-i)
	}
	r := e.search(t, "")
	if n := len(titles(t, r)); n != 20 {
		t.Fatalf("default page has %d items", n)
	}
	m := meta(r)
	if m["page"] != 1.0 || m["per_page"] != 20.0 || m["total"] != 23.0 || m["total_pages"] != 2.0 {
		t.Fatalf("meta = %v", m)
	}
	if got := titles(t, e.search(t, "page=2")); len(got) != 3 || got[2] != "Paged Job 00" {
		t.Fatalf("page 2 = %v", got)
	}
	p1 := titles(t, e.search(t, "per_page=5&page=1"))
	p2 := titles(t, e.search(t, "per_page=5&page=2"))
	if len(p1) != 5 || len(p2) != 5 || slices.ContainsFunc(p2, func(s string) bool { return slices.Contains(p1, s) }) {
		t.Fatalf("pages overlap: %v %v", p1, p2)
	}
	if got := titles(t, e.search(t, "per_page=100")); len(got) != 23 {
		t.Fatalf("per_page=100 gave %d", len(got))
	}
	want(t, e.search(t, "per_page=101"), 422, "VALIDATION_FAILED")
	want(t, e.search(t, "per_page=0"), 422, "VALIDATION_FAILED")
	r = e.search(t, "page=9")
	if len(titles(t, r)) != 0 || meta(r)["total"] != 23.0 {
		t.Fatalf("page past the end: %v", r.Body)
	}
}

// TC-JOB-311, TC-JOB-320: only live public postings are searchable; the same
// rule keeps the others out of the sitemap.
func TestTC_JOB_311_ExcludesNonPublic(t *testing.T) {
	e := newSearchEnv(t)
	_, tok := e.employer(t, "Visible Co")
	deadOrg, deadTok := e.employer(t, "Gone Co")
	e.post(t, tok, map[string]any{"title": "Live Job", "description": longDesc, "application_deadline": jakartaDate(0)})
	e.create(t, tok, map[string]any{"title": "Draft Job", "description": longDesc})
	closed, _ := e.post(t, tok, map[string]any{"title": "Closed Job", "description": longDesc})
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+closed+"/close", tok, nil), 200, "")
	expired, _ := e.post(t, tok, map[string]any{"title": "Expired Job", "description": longDesc})
	e.exec(t, `UPDATE jobs SET status = 'expired' WHERE id = $1`, expired)
	pastDeadline, _ := e.post(t, tok, map[string]any{"title": "Past Deadline Job", "description": longDesc})
	e.exec(t, `UPDATE jobs SET application_deadline = current_date - 3 WHERE id = $1`, pastDeadline)
	rejected, _ := e.post(t, tok, map[string]any{"title": "Rejected Job", "description": longDesc})
	e.exec(t, `UPDATE jobs SET moderation_status = 'rejected' WHERE id = $1`, rejected)
	deleted, _ := e.post(t, tok, map[string]any{"title": "Deleted Job", "description": longDesc})
	want(t, e.do(t, http.MethodDelete, "/api/v1/jobs/"+deleted, tok, nil), 200, "")
	e.post(t, deadTok, map[string]any{"title": "Orphan Job", "description": longDesc})
	e.exec(t, `UPDATE organizations SET deleted_at = now() WHERE id = $1`, deadOrg)
	campusOrg, _ := e.campus(t, "Kampus Satu")
	campusJob, _ := e.post(t, tok, map[string]any{"title": "Campus Only Job", "description": longDesc,
		"visibility": "campus_only", "audience_organization_id": campusOrg.String()})
	_ = campusJob

	if got := titles(t, e.search(t, "")); !slices.Equal(got, []string{"Live Job"}) {
		t.Fatalf("search = %v", got)
	}
	_, seeker := e.user(t, "seeker")
	r := e.do(t, http.MethodGet, "/api/v1/jobs", seeker, nil)
	if got := titles(t, r); !slices.Equal(got, []string{"Live Job"}) {
		t.Fatalf("seeker search = %v", got)
	}
	body := e.raw(t, "/sitemaps/jobs.xml", "").body
	for _, s := range []string{"draft-job", "closed-job", "expired-job", "past-deadline-job", "rejected-job", "deleted-job", "orphan-job", "campus-only-job"} {
		if strings.Contains(body, s) {
			t.Fatalf("sitemap lists %s:\n%s", s, body)
		}
	}
	if !strings.Contains(body, "/jobs/live-job-") {
		t.Fatalf("sitemap misses the live job:\n%s", body)
	}
}

// TC-JOB-311: the list item shape (API.md §6.3).
func TestTC_JOB_311_ListItem(t *testing.T) {
	e := newSearchEnv(t)
	org, tok := e.employer(t, "Shape Co")
	e.exec(t, `UPDATE organizations SET logo_url = 'logos/shape.png', verification_status = 'verified' WHERE id = $1`, org)
	_, slug := e.post(t, tok, map[string]any{"title": "Shape Intern", "description": longDesc, "location_city": "Surabaya",
		"duration_months": 3, "salary_min": 1000000})
	r := e.search(t, "")
	want(t, r, 200, "")
	it := r.Body["data"].([]any)[0].(map[string]any)
	if it["slug"] != slug || it["location_city"] != "Surabaya" || it["duration_months"] != 3.0 || it["currency"] != "IDR" ||
		it["view_count"] != 0.0 || it["application_count"] != 0.0 || it["posted_at"] == nil {
		t.Fatalf("item = %v", it)
	}
	o := it["organization"].(map[string]any)
	if o["id"] != org.String() || o["name"] != "Shape Co" || o["slug"] != "shape-co" || o["verification_status"] != "verified" ||
		o["type"] != "company" || o["logo_url"] != "https://cdn.test/logos/shape.png" {
		t.Fatalf("organization = %v", o)
	}
	for _, k := range []string{"description", "requirements", "status", "moderation_status"} {
		if _, ok := it[k]; ok {
			t.Fatalf("list item leaks %s", k)
		}
	}
}

// TC-JOB-315, TC-JOB-319: the public detail by slug with the organization,
// requirements, skills and similar jobs; non-public jobs are 404.
func TestTC_JOB_315_PublicDetail(t *testing.T) {
	e := newSearchEnv(t)
	org, tok := e.employer(t, "Detail Co")
	svelte := e.svelte
	frontend := e.categoryID(t, "frontend")
	_, slug := e.post(t, tok, map[string]any{
		"title": "Frontend Intern", "description": longDesc, "requirements": "- Svelte\n- TypeScript",
		"category_id": frontend, "required_skills": []string{svelte.String()}, "application_deadline": jakartaDate(10),
		"location_province": "DKI Jakarta", "start_date": jakartaDate(20),
	})
	sameCat, _ := e.post(t, tok, map[string]any{"title": "Svelte Developer", "description": longDesc, "category_id": frontend, "employment_type": "full_time"})
	sameType, _ := e.post(t, tok, map[string]any{"title": "Marketing Intern", "description": longDesc})
	e.backdate(t, sameCat, 5)
	e.backdate(t, sameType, 1)
	e.post(t, tok, map[string]any{"title": "Unrelated Contract", "description": longDesc, "employment_type": "contract"})

	if !strings.HasPrefix(slug, "frontend-intern-detail-co") || strings.ContainsAny(slug, " _ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
		t.Fatalf("slug %q is not SEO friendly", slug)
	}
	r := e.do(t, http.MethodGet, "/api/v1/public/jobs/"+slug, "", nil)
	want(t, r, 200, "")
	d := r.data()
	if d["slug"] != slug || d["title"] != "Frontend Intern" || d["requirements"] != "- Svelte\n- TypeScript" ||
		d["status"] != "active" || d["visibility"] != "public" || d["application_deadline"] != jakartaDate(10) ||
		d["location_province"] != "DKI Jakarta" || d["application_count"] != 0.0 || d["updated_at"] == nil {
		t.Fatalf("detail = %v", d)
	}
	o := d["organization"].(map[string]any)
	if o["id"] != org.String() || o["slug"] != "detail-co" || o["name"] != "Detail Co" {
		t.Fatalf("organization = %v", o)
	}
	if c := d["category"].(map[string]any); c["slug"] != "frontend" {
		t.Fatalf("category = %v", c)
	}
	if s := d["required_skills"].([]any); len(s) != 1 || s[0].(map[string]any)["name"] != "Svelte" {
		t.Fatalf("skills = %v", s)
	}
	var sim []string
	for _, s := range d["similar_jobs"].([]any) {
		sim = append(sim, s.(map[string]any)["title"].(string))
	}
	if !slices.Equal(sim, []string{"Svelte Developer", "Marketing Intern"}) {
		t.Fatalf("similar = %v", sim)
	}
	for _, k := range []string{"moderation_status", "organization_id", "created_at"} {
		if _, ok := d[k]; ok {
			t.Fatalf("detail leaks %s", k)
		}
	}

	t.Run("closed job keeps its page", func(t *testing.T) {
		id, s := e.post(t, tok, map[string]any{"title": "Closed Role", "description": longDesc})
		want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/close", tok, nil), 200, "")
		r := e.do(t, http.MethodGet, "/api/v1/public/jobs/"+s, "", nil)
		want(t, r, 200, "")
		if r.data()["status"] != "closed" || r.data()["closed_at"] == nil {
			t.Fatalf("closed detail = %v", r.data())
		}
	})
	t.Run("not public is 404", func(t *testing.T) {
		draft := e.create(t, tok, map[string]any{"title": "Draft Role", "description": longDesc})["slug"].(string)
		rejID, rej := e.post(t, tok, map[string]any{"title": "Rejected Role", "description": longDesc})
		e.exec(t, `UPDATE jobs SET moderation_status = 'rejected' WHERE id = $1`, rejID)
		delID, del := e.post(t, tok, map[string]any{"title": "Deleted Role", "description": longDesc})
		want(t, e.do(t, http.MethodDelete, "/api/v1/jobs/"+delID, tok, nil), 200, "")
		campus, _ := e.campus(t, "Kampus Dua")
		_, camp := e.post(t, tok, map[string]any{"title": "Campus Role", "description": longDesc,
			"visibility": "campus_only", "audience_organization_id": campus.String()})
		gone, goneTok := e.employer(t, "Gone Detail Co")
		_, orphan := e.post(t, goneTok, map[string]any{"title": "Orphan Role", "description": longDesc})
		e.exec(t, `UPDATE organizations SET deleted_at = now() WHERE id = $1`, gone)
		_, seeker := e.user(t, "seeker")
		for _, s := range []string{draft, rej, del, camp, orphan, "no-such-job"} {
			want(t, e.do(t, http.MethodGet, "/api/v1/public/jobs/"+s, "", nil), 404, "NOT_FOUND")
			want(t, e.do(t, http.MethodGet, "/api/v1/public/jobs/"+s, seeker, nil), 404, "NOT_FOUND")
		}
	})
	t.Run("malformed slug is 422", func(t *testing.T) {
		want(t, e.do(t, http.MethodGet, "/api/v1/public/jobs/Bad_Slug", "", nil), 422, "VALIDATION_FAILED")
	})
	t.Run("an invalid token is served as anonymous, an expired one is 401", func(t *testing.T) {
		want(t, e.do(t, http.MethodGet, "/api/v1/public/jobs/"+slug, "garbage", nil), 200, "")
		want(t, e.do(t, http.MethodGet, "/api/v1/jobs", "garbage", nil), 200, "")
		expired := testkit.MintJWT(t, e.key, testkit.TokenOptions{
			Subject: uuid.NewString(), Role: "seeker", IssuedAt: time.Now().Add(-time.Hour), TTL: time.Minute,
		})
		want(t, e.do(t, http.MethodGet, "/api/v1/public/jobs/"+slug, expired, nil), 401, "TOKEN_EXPIRED")
		want(t, e.do(t, http.MethodGet, "/api/v1/jobs", expired, nil), 401, "TOKEN_EXPIRED")
	})
}

// TC-JOB-316: view_count counts one view per viewer per day; the detail
// shows it with application_count.
func TestTC_JOB_316_ViewCount(t *testing.T) {
	e := newSearchEnv(t)
	_, tok := e.employer(t, "Views Co")
	id, slug := e.post(t, tok, map[string]any{"title": "Viewed Job", "description": longDesc})
	view := func(ip, token string) float64 {
		t.Helper()
		r := e.rawJSON(t, "/api/v1/public/jobs/"+slug, ip, token)
		want(t, r, 200, "")
		return r.data()["view_count"].(float64)
	}
	if n := view("203.0.113.7", ""); n != 1 {
		t.Fatalf("first view = %v", n)
	}
	if n := view("203.0.113.7", ""); n != 1 {
		t.Fatalf("repeat view from the same IP counted: %v", n)
	}
	if n := view("203.0.113.8", ""); n != 2 {
		t.Fatalf("second IP = %v", n)
	}
	_, seeker := e.user(t, "seeker")
	if n := view("203.0.113.7", seeker); n != 3 {
		t.Fatalf("signed-in viewer = %v", n)
	}
	if n := view("198.51.100.1", seeker); n != 3 {
		t.Fatalf("the same user from another IP counted: %v", n)
	}
	e.views.NextDay()
	if n := view("203.0.113.7", ""); n != 4 {
		t.Fatalf("next day = %v", n)
	}
	r := e.search(t, "")
	if it := r.Body["data"].([]any)[0].(map[string]any); it["view_count"] != 4.0 {
		t.Fatalf("search view_count = %v", it["view_count"])
	}

	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/close", tok, nil), 200, "")
	if n := view("192.0.2.200", ""); n != 4 {
		t.Fatalf("a closed job counted a view: %v", n)
	}

	t.Run("dedup store down does not fail the read", func(t *testing.T) {
		_, s := e.post(t, tok, map[string]any{"title": "Fragile Job", "description": longDesc})
		e.views.SetDown(true)
		defer e.views.SetDown(false)
		r := e.rawJSON(t, "/api/v1/public/jobs/"+s, "203.0.113.9", "")
		want(t, r, 200, "")
		if r.data()["view_count"] != 0.0 {
			t.Fatalf("count without dedup = %v", r.data()["view_count"])
		}
	})
}

// TC-JOB-317: the category tree is hierarchical and filters by parent.
func TestTC_JOB_317_CategoryTree(t *testing.T) {
	e := newSearchEnv(t)
	r := e.do(t, http.MethodGet, "/api/v1/categories", "", nil)
	want(t, r, 200, "")
	for _, c := range r.Body["data"].([]any) {
		cm := c.(map[string]any)
		if cm["slug"] == "technology" {
			var kids []string
			for _, ch := range cm["children"].([]any) {
				kids = append(kids, ch.(map[string]any)["slug"].(string))
			}
			if !slices.Contains(kids, "frontend") || !slices.Contains(kids, "backend") {
				t.Fatalf("technology children = %v", kids)
			}
			return
		}
	}
	t.Fatal("technology not found")
}
