//go:build integration

package httptransport_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

const recommendations = "/api/v1/ai/recommendations"

var (
	skA = uuid.MustParse("00000000-0000-7000-8000-000000000011")
	skB = uuid.MustParse("00000000-0000-7000-8000-000000000012")
)

// seedRecommendations gives the seeker a profile and publishes two jobs:
// a close fit and a weak one.
func (e *env) seedRecommendations(seeker uuid.UUID) (good, weak recommend.Job) {
	org := domain.JobOrganization{ID: uuid.New(), Type: "company", Name: "Acme", LogoKey: "orgs/acme.png", Verified: true}
	e.recJobs.SetOrg(org)
	e.recUsers.Set(seeker, recommend.Profile{
		Exists: true, City: "Jakarta", Province: "DKI Jakarta",
		Skills:      []recommend.Skill{{ID: skA, Name: "Svelte"}, {ID: skB, Name: "TypeScript"}},
		Preferences: recommend.Preferences{EmploymentTypes: []string{"internship"}, ExperienceLevels: []string{"internship"}},
	})
	good = recommend.Job{
		ID: uuid.Must(uuid.NewV7()), OrganizationID: org.ID, Slug: "frontend-intern", Title: "Frontend Intern",
		EmploymentType: "internship", ExperienceLevel: "internship", City: "Jakarta", Province: "DKI Jakarta",
		SalaryMax: 5_000_000, RequiredSkills: []uuid.UUID{skA, skB},
	}
	weak = recommend.Job{
		ID: uuid.Must(uuid.NewV7()), OrganizationID: org.ID, Slug: "sales", Title: "Sales",
		EmploymentType: "full_time", ExperienceLevel: "entry_level", City: "Medan", Province: "Sumatera Utara",
		ExperienceYearsMin: 2, RequiredSkills: []uuid.UUID{uuid.New()},
	}
	e.recJobs.AddJob(good)
	e.recJobs.AddJob(weak)
	return good, weak
}

func meta(r result) map[string]any {
	m, _ := r.Body["meta"].(map[string]any)
	return m
}

// TC-AI-601–TC-AI-605: list recommendations, read the match data and
// dismiss one.
func TestTC_AI_601_RecommendationsAPI(t *testing.T) {
	e := newEnv(t)
	seeker, other := uuid.New(), uuid.New()
	good, weak := e.seedRecommendations(seeker)
	tok, otherTok := e.token(t, seeker, "seeker"), e.token(t, other, "seeker")

	r := e.do(t, "GET", recommendations, tok, nil, "Accept-Language", "en")
	if r.Code != 200 {
		t.Fatalf("list %d %v", r.Code, r.Body)
	}
	items := list(r)
	if len(items) != 1 {
		t.Fatalf("default min_score 50 must leave only the good fit: %v", items)
	}
	it := items[0].(map[string]any)
	job := it["job"].(map[string]any)
	org := job["organization"].(map[string]any)
	if job["id"] != good.ID.String() || job["slug"] != "frontend-intern" || job["status"] != "active" ||
		org["name"] != "Acme" || org["logo_url"] != "https://s3.test/orgs/acme.png" || org["verified"] != true {
		t.Fatalf("job %v", job)
	}
	if s, _ := it["match_score"].(float64); s < 50 || s > 100 {
		t.Fatalf("score %v", it["match_score"])
	}
	reasons, _ := it["match_reasons"].([]any)
	if len(reasons) == 0 || !strings.HasPrefix(reasons[0].(string), "Skills match") {
		t.Fatalf("reasons %v", reasons)
	}
	if m, _ := it["matched_skills"].([]any); len(m) != 2 {
		t.Fatalf("matched %v", it["matched_skills"])
	}
	if m := meta(r); m["has_more"] != false || m["next_cursor"] != nil || m["limit"] != float64(10) {
		t.Fatalf("meta %v", m)
	}

	all := e.do(t, "GET", recommendations+"?min_score=0&limit=1", tok, nil)
	if all.Code != 200 || len(list(all)) != 1 || meta(all)["has_more"] != true {
		t.Fatalf("page 1 %v", all.Body)
	}
	cur, _ := meta(all)["next_cursor"].(string)
	next := e.do(t, "GET", recommendations+"?min_score=0&limit=1&cursor="+cur, tok, nil)
	if next.Code != 200 || len(list(next)) != 1 || list(next)[0].(map[string]any)["job"].(map[string]any)["id"] != weak.ID.String() {
		t.Fatalf("page 2 %v", next.Body)
	}

	for _, q := range []string{"?limit=0", "?limit=51", "?min_score=101", "?min_score=-1"} {
		want(t, e.do(t, "GET", recommendations+q, tok, nil), 422, "VALIDATION_FAILED")
	}
	bad := e.do(t, "GET", recommendations+"?cursor=zz", tok, nil)
	want(t, bad, 422, "VALIDATION_FAILED")
	if firstField(bad) != "cursor:invalid" {
		t.Fatalf("cursor error %v", bad.Body["errors"])
	}
	want(t, e.do(t, "GET", recommendations, "", nil), 401, "UNAUTHORIZED")
	want(t, e.do(t, "GET", recommendations, e.token(t, seeker, "employer"), nil), 403, "ROLE_NOT_ALLOWED")

	id := it["id"].(string)
	dismiss := recommendations + "/" + id + "/dismiss"
	want(t, e.do(t, "POST", dismiss, otherTok, nil), 404, "NOT_FOUND")
	want(t, e.do(t, "POST", dismiss, e.token(t, seeker, "campus"), nil), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, "POST", dismiss, "", nil), 401, "UNAUTHORIZED")
	want(t, e.do(t, "POST", recommendations+"/not-a-uuid/dismiss", tok, nil), 422, "VALIDATION_FAILED")
	want(t, e.do(t, "POST", recommendations+"/"+uuid.NewString()+"/dismiss", tok, nil), 404, "NOT_FOUND")
	for range 2 {
		d := e.do(t, "POST", dismiss, tok, nil)
		if d.Code != 200 || data(d)["id"] != id || data(d)["is_dismissed"] != true {
			t.Fatalf("dismiss %d %v", d.Code, d.Body)
		}
	}
	if l := e.do(t, "GET", recommendations+"?min_score=0", tok, nil); len(list(l)) != 1 ||
		list(l)[0].(map[string]any)["job"].(map[string]any)["id"] != weak.ID.String() {
		t.Fatalf("dismissed job still listed: %v", l.Body)
	}
	if l := e.do(t, "GET", recommendations, otherTok, nil); l.Code != 200 || len(list(l)) != 0 {
		t.Fatalf("a seeker without a profile has no recommendations: %v", l.Body)
	}
}

// TC-AI-606: a closed job leaves the cached list; Job unreachable without a
// cached list is 503 with Retry-After.
func TestTC_AI_606_RecommendationsLivenessAndOutage(t *testing.T) {
	e := newEnv(t)
	seeker := uuid.New()
	good, _ := e.seedRecommendations(seeker)
	tok := e.token(t, seeker, "seeker")
	if r := e.do(t, "GET", recommendations, tok, nil); r.Code != 200 || len(list(r)) != 1 {
		t.Fatalf("list %v", r.Body)
	}
	e.recJobs.Close(good.ID)
	if r := e.do(t, "GET", recommendations, tok, nil); r.Code != 200 || len(list(r)) != 0 {
		t.Fatalf("closed job listed: %v", r.Body)
	}

	fresh := uuid.New()
	e.seedRecommendations(fresh)
	e.recJobs.Fail(domain.ErrUnavailable)
	r := e.do(t, "GET", recommendations, e.token(t, fresh, "seeker"), nil)
	want(t, r, 503, "SERVICE_UNAVAILABLE")
	if r.Header.Get("Retry-After") != "30" {
		t.Fatalf("Retry-After %q", r.Header.Get("Retry-After"))
	}
}

// TC-AI-621 (ADR-0025 §13): a skill gap against a job; exactly one target;
// an unknown or closed job is 404.
func TestTC_AI_621_SkillGapForJobAPI(t *testing.T) {
	e := newEnv(t)
	seeker := uuid.New()
	good, _ := e.seedRecommendations(seeker)
	tok := e.token(t, seeker, "seeker")
	r := e.do(t, "POST", "/api/v1/ai/skill-gap", tok, map[string]any{"target_job_id": good.ID}, "Accept-Language", "en")
	if r.Code != 200 {
		t.Fatalf("gap %d %v", r.Code, r.Body)
	}
	g := data(r)
	if g["target_role"] != "Frontend Intern" || g["matched_percentage"] != float64(0) {
		t.Fatalf("gap %v", g)
	}
	gaps, _ := g["gap_skills"].([]any)
	if len(gaps) != 1 || gaps[0].(map[string]any)["skill"] != "Kubernetes" || gaps[0].(map[string]any)["priority"] != "high" {
		t.Fatalf("gap skills %v", gaps)
	}
	want(t, e.do(t, "POST", "/api/v1/ai/skill-gap", tok, map[string]any{"target_job_id": uuid.New()}), 404, "NOT_FOUND")
	e.recJobs.Close(good.ID)
	want(t, e.do(t, "POST", "/api/v1/ai/skill-gap", tok, map[string]any{"target_job_id": good.ID}), 404, "NOT_FOUND")
	both := e.do(t, "POST", "/api/v1/ai/skill-gap", tok, map[string]any{"target_job_id": good.ID, "target_role": "Data Analyst"})
	want(t, both, 422, "VALIDATION_FAILED")
	if firstField(both) != "target_job_id:invalid" {
		t.Fatalf("both %v", both.Body["errors"])
	}
	none := e.do(t, "POST", "/api/v1/ai/skill-gap", tok, map[string]any{})
	want(t, none, 422, "VALIDATION_FAILED")
	if firstField(none) != "target_role:required" {
		t.Fatalf("none %v", none.Body["errors"])
	}
}
