//go:build integration

package httptransport_test

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/llm"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/resumefile"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/assessment"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/assessment/assessmenttest"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/career"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/jobdesc"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend/recommendtest"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/resume"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/resume/resumetest"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/config"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
	httptransport "github.com/Skirja/findme-jobfinding/services/ai/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/transport/http/gen"
	"github.com/Skirja/findme-jobfinding/services/ai/migrations"
)

type memLimiter struct {
	mu sync.Mutex
	n  map[string]int
}

func (l *memLimiter) Allow(_ context.Context, rule ratelimit.Rule, key string) (ratelimit.Decision, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.n[rule.Name+key]++
	if l.n[rule.Name+key] > rule.Limit {
		return ratelimit.Decision{Allowed: false, RetryAfter: 42 * time.Second}, nil
	}
	return ratelimit.Decision{Allowed: true}, nil
}

type keySource struct{ key *rsa.PrivateKey }

func (k keySource) Key(context.Context, string) (any, error) { return &k.key.PublicKey, nil }

// switchLLM is the stub generator with an injectable failure.
type switchLLM struct {
	mu  sync.Mutex
	gen *llm.Generator
	err error
}

func (s *switchLLM) set(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.err = err
}

func (s *switchLLM) Generate(ctx context.Context, p domain.Prompt) (json.RawMessage, error) {
	s.mu.Lock()
	err := s.err
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	return s.gen.Generate(ctx, p)
}

// careerProfiles adapts the resume test profiles to career.Profiles.
type careerProfiles struct{ p *resumetest.Profiles }

func (c careerProfiles) Skills(ctx context.Context, u uuid.UUID) ([]career.ProfileSkill, error) {
	s, err := c.p.Skills(ctx, u)
	out := make([]career.ProfileSkill, len(s))
	for i, v := range s {
		out[i] = career.ProfileSkill{Name: v.Name, Level: v.Level}
	}
	return out, err
}

// gapSkill is the skill of the jobs the skill gap tests target.
var gapSkill = uuid.MustParse("00000000-0000-7000-8000-0000000000f1")

// careerJobs serves career.Jobs from the recommendation test jobs.
type careerJobs struct{ j *recommendtest.Jobs }

func (c careerJobs) TargetJob(ctx context.Context, id uuid.UUID) (career.TargetJob, error) {
	live, err := c.j.LiveJobs(ctx, []uuid.UUID{id})
	if err != nil {
		return career.TargetJob{}, err
	}
	l, ok := live[id]
	if !ok {
		return career.TargetJob{}, domain.ErrNotFound
	}
	return career.TargetJob{Title: l.Title, Status: l.Status, Visibility: "public", Required: []uuid.UUID{gapSkill}}, nil
}

type noCampuses struct{}

func (noCampuses) VerifiedCampuses(context.Context, uuid.UUID) ([]uuid.UUID, error) { return nil, nil }

type env struct {
	h        http.Handler
	key      *rsa.PrivateKey
	pool     *pgxpool.Pool
	resumes  *resumetest.Resumes
	profiles *resumetest.Profiles
	llm      *switchLLM
	recUsers *recommendtest.Profiles
	recJobs  *recommendtest.Jobs
	// users and assess serve the skill assessments (ADR-0026).
	users  *assessmenttest.Users
	assess *assessment.Service
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	if err := service.Migrate(context.Background(), dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e := &env{
		key: testkit.RSAKey(t), pool: pool, resumes: resumetest.NewResumes(), profiles: resumetest.NewProfiles(),
		llm:      &switchLLM{gen: &llm.Generator{Provider: llm.Stub{}, Cache: llm.NewMemoryCache(), ID: "stub", TTL: time.Hour}},
		recUsers: recommendtest.NewProfiles(), recJobs: recommendtest.NewJobs(), users: assessmenttest.NewUsers(),
	}
	store := postgres.NewStore(pool)
	resumes := resume.New(resume.DefaultConfig(), resume.Deps{
		Resumes: e.resumes, Files: e.resumes, Extractor: resumefile.Extractor{}, Profiles: e.profiles,
		LLM: e.llm, Store: store, Clock: time.Now,
	})
	careers := career.New(career.Deps{
		Profiles: careerProfiles{e.profiles}, LLM: e.llm, Store: store, Clock: time.Now,
		Jobs: careerJobs{e.recJobs}, Skills: recommendtest.Skills{gapSkill: "Kubernetes"}, Campuses: noCampuses{},
	})
	recs := recommend.New(recommend.Deps{
		Profiles: e.recUsers, Jobs: e.recJobs, Skills: recommendtest.Skills{}, Logos: recommendtest.Logos{},
		LLM: e.llm, Store: store, Clock: time.Now,
	})
	e.assess = assessment.New(assessment.DefaultConfig(), assessment.Deps{
		Profiles: e.users, Skills: e.users, Verifier: e.users, LLM: e.llm, Store: store, Clock: time.Now,
	})
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	h, err := service.NewHTTPHandler(logger, gen.GetSpec, nil, func(api chi.Router) {
		if err := httptransport.Mount(api, httptransport.Options{
			Resume: resumes, Career: careers, Recommend: recs, Assessment: e.assess, JobDesc: jobdesc.New(jobdesc.Deps{LLM: e.llm}),
			Verifier: authjwt.NewVerifier(keySource{e.key}),
			Limiter:  &memLimiter{n: map[string]int{}}, Logger: logger,
		}); err != nil {
			t.Fatal(err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	// Contract conformance (ADR-0033): every response is validated against the spec.
	h = testkit.ConformResponses(t, gen.GetSpec, h)
	e.h = h
	return e
}

func (e *env) token(t *testing.T, user uuid.UUID, role string) string {
	return testkit.MintJWT(t, e.key, testkit.TokenOptions{Subject: user.String(), Role: role})
}

type result struct {
	Code   int
	Header http.Header
	Body   map[string]any
}

func (e *env) do(t *testing.T, method, path, token string, body any, hdr ...string) result {
	t.Helper()
	var r io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		r = bytes.NewReader([]byte(b))
	default:
		raw, _ := json.Marshal(b)
		r = bytes.NewReader(raw)
	}
	req := httptest.NewRequestWithContext(t.Context(), method, path, r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	out := result{Code: rec.Code, Header: rec.Header()}
	_ = json.Unmarshal(rec.Body.Bytes(), &out.Body)
	return out
}

func code(r result) string {
	if e, ok := r.Body["error"].(map[string]any); ok {
		s, _ := e["code"].(string)
		return s
	}
	return ""
}

func data(r result) map[string]any {
	d, _ := r.Body["data"].(map[string]any)
	return d
}

func list(r result) []any {
	d, _ := r.Body["data"].([]any)
	return d
}

func firstField(r result) string {
	errs, _ := r.Body["errors"].([]any)
	if len(errs) == 0 {
		return ""
	}
	f, _ := errs[0].(map[string]any)
	return fmt.Sprintf("%v:%v", f["field"], f["code"])
}

func want(t *testing.T, r result, status int, errCode string) {
	t.Helper()
	if r.Code != status || code(r) != errCode {
		t.Fatalf("got %d %q, want %d %q: %v", r.Code, code(r), status, errCode, r.Body)
	}
}

const analyze = "/api/v1/ai/resume-analyze"

// TC-AI-611, TC-AI-612, TC-AI-614, TC-AI-615, TC-AI-616: analyze a resume,
// then read it back from the history.
func TestTC_AI_611_AnalyzeAndHistory(t *testing.T) {
	e := newEnv(t)
	owner, other := uuid.New(), uuid.New()
	e.profiles.Set(owner, resume.ProfileSkill{Name: "Svelte", Level: "intermediate"})
	rid := e.resumes.Add(owner, "cv.pdf", resumetest.PDFType, resumetest.PDF(resumetest.SampleResume))
	tok, otherTok := e.token(t, owner, "seeker"), e.token(t, other, "seeker")

	r := e.do(t, "POST", analyze, tok, map[string]any{"resume_id": rid}, "Accept-Language", "en-US,en;q=0.9")
	if r.Code != http.StatusOK {
		t.Fatalf("analyze %d %v", r.Code, r.Body)
	}
	a := data(r)
	for _, k := range []string{"id", "resume_id", "resume_file_name", "ats_score", "score_breakdown", "suggestions", "keywords_found", "keywords_missing", "format_issues", "language", "analyzed_at"} {
		if _, ok := a[k]; !ok {
			t.Fatalf("missing %s in %v", k, a)
		}
	}
	if a["language"] != "en" || a["resume_file_name"] != "cv.pdf" || a["resume_id"] != rid.String() {
		t.Fatalf("analysis %v", a)
	}
	id := a["id"].(string)

	var n int
	if err := e.pool.QueryRow(t.Context(),
		`SELECT count(*) FROM ai.outbox_events WHERE subject = 'findme.resume.analysis_completed.v1' AND aggregate_id = $1`, id).Scan(&n); err != nil || n != 1 {
		t.Fatalf("outbox rows %d %v", n, err)
	}
	var raw *string
	if err := e.pool.QueryRow(t.Context(), `SELECT ai_raw_response FROM ai.resume_analyses WHERE id = $1`, id).Scan(&raw); err != nil || raw == nil {
		t.Fatalf("raw response %v %v", raw, err)
	}

	got := e.do(t, "GET", "/api/v1/ai/resume-analyses/"+id, tok, nil)
	if got.Code != http.StatusOK || data(got)["ats_score"] != a["ats_score"] {
		t.Fatalf("get %d %v", got.Code, got.Body)
	}
	want(t, e.do(t, "GET", "/api/v1/ai/resume-analyses/"+id, otherTok, nil), 404, "NOT_FOUND")
	want(t, e.do(t, "GET", "/api/v1/ai/resume-analyses/"+uuid.NewString(), tok, nil), 404, "NOT_FOUND")

	if r := e.do(t, "POST", analyze, tok, map[string]any{"resume_id": rid}); r.Code != 200 || data(r)["language"] != "id" {
		t.Fatalf("second analyze %d %v", r.Code, r.Body)
	}
	l := e.do(t, "GET", "/api/v1/ai/resume-analyses?per_page=1", tok, nil)
	meta, _ := l.Body["meta"].(map[string]any)
	if l.Code != 200 || len(list(l)) != 1 || meta["total"] != float64(2) || meta["total_pages"] != float64(2) {
		t.Fatalf("list %d %v", l.Code, l.Body)
	}
	if first, _ := list(l)[0].(map[string]any); first["id"] == id {
		t.Fatal("history is not newest first")
	}
	if l := e.do(t, "GET", "/api/v1/ai/resume-analyses", otherTok, nil); l.Code != 200 || len(list(l)) != 0 {
		t.Fatalf("other's list %d %v", l.Code, l.Body)
	}
	if l := e.do(t, "GET", "/api/v1/ai/resume-analyses?resume_id="+uuid.NewString(), tok, nil); l.Code != 200 || len(list(l)) != 0 {
		t.Fatalf("filtered list %v", l.Body)
	}
	want(t, e.do(t, "GET", "/api/v1/ai/resume-analyses?per_page=51", tok, nil), 422, "VALIDATION_FAILED")
}

// TC-AI-611: access control and validation of the analyzer.
func TestTC_AI_611_AnalyzeRefusals(t *testing.T) {
	e := newEnv(t)
	owner, other := uuid.New(), uuid.New()
	rid := e.resumes.Add(owner, "cv.pdf", resumetest.PDFType, resumetest.PDF(resumetest.SampleResume))
	scan := e.resumes.Add(owner, "scan.pdf", resumetest.PDFType, resumetest.PDF(nil))
	body := map[string]any{"resume_id": rid}

	want(t, e.do(t, "POST", analyze, "", body), 401, "UNAUTHORIZED")
	want(t, e.do(t, "GET", "/api/v1/ai/resume-analyses", "", nil), 401, "UNAUTHORIZED")
	for _, role := range []string{"employer", "campus", "admin"} {
		want(t, e.do(t, "POST", analyze, e.token(t, owner, role), body), 403, "ROLE_NOT_ALLOWED")
		want(t, e.do(t, "GET", "/api/v1/ai/resume-analyses", e.token(t, owner, role), nil), 403, "ROLE_NOT_ALLOWED")
	}
	want(t, e.do(t, "POST", analyze, e.token(t, other, "seeker"), body), 404, "NOT_FOUND")
	tok := e.token(t, owner, "seeker")
	want(t, e.do(t, "POST", analyze, tok, map[string]any{"resume_id": "nope"}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, "POST", analyze, tok, map[string]any{}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, "POST", analyze, tok, `{"resume_id":`), 400, "INVALID_REQUEST")
	r := e.do(t, "POST", analyze, tok, map[string]any{"resume_id": scan})
	want(t, r, 422, "VALIDATION_FAILED")
	if firstField(r) != "resume_id:unreadable" {
		t.Fatalf("errors %v", r.Body["errors"])
	}
	e.resumes.Down = true
	want(t, e.do(t, "POST", analyze, tok, body), 503, "SERVICE_UNAVAILABLE")
}

// TC-AI-617: an LLM timeout is a graceful 503 with a retry hint; a provider
// error is 502 AI_SERVICE_ERROR.
func TestTC_AI_617_ProviderErrors(t *testing.T) {
	e := newEnv(t)
	owner := uuid.New()
	rid := e.resumes.Add(owner, "cv.pdf", resumetest.PDFType, resumetest.PDF(resumetest.SampleResume))
	tok := e.token(t, owner, "seeker")
	for _, tc := range []struct {
		path string
		body any
	}{
		{analyze, map[string]any{"resume_id": rid}},
		{"/api/v1/ai/career-guide", map[string]any{"target_role": "Data Analyst"}},
		{"/api/v1/ai/skill-gap", map[string]any{"target_role": "Data Analyst"}},
	} {
		e.llm.set(domain.ErrLLMUnavailable)
		r := e.do(t, "POST", tc.path, tok, tc.body)
		want(t, r, 503, "SERVICE_UNAVAILABLE")
		if r.Header.Get("Retry-After") != "30" {
			t.Fatalf("%s Retry-After %q", tc.path, r.Header.Get("Retry-After"))
		}
		e.llm.set(domain.ErrLLMFailed)
		want(t, e.do(t, "POST", tc.path, tok, tc.body), 502, "AI_SERVICE_ERROR")
	}
	e.llm.set(nil)
	var n int
	_ = e.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM ai.resume_analyses) + (SELECT count(*) FROM ai.career_paths)`).Scan(&n)
	if n != 0 {
		t.Fatalf("failed calls stored %d rows", n)
	}
}

// TC-AI-621–TC-AI-625: career guide, history and skill gap.
func TestTC_AI_621_CareerGuide(t *testing.T) {
	e := newEnv(t)
	owner, other := uuid.New(), uuid.New()
	e.profiles.Set(owner, resume.ProfileSkill{Name: "JavaScript", Level: "advanced"})
	tok, otherTok := e.token(t, owner, "seeker"), e.token(t, other, "seeker")

	r := e.do(t, "POST", "/api/v1/ai/career-guide", tok, map[string]any{"target_role": " Frontend  Developer "})
	if r.Code != 200 {
		t.Fatalf("guide %d %v", r.Code, r.Body)
	}
	p := data(r)
	if p["target_role"] != "Frontend Developer" {
		t.Fatalf("target role %v", p["target_role"])
	}
	for _, k := range []string{"current_skills", "gap_skills", "suggested_path", "resources"} {
		if l, _ := p[k].([]any); len(l) == 0 {
			t.Fatalf("empty %s: %v", k, p)
		}
	}
	id := p["id"].(string)
	if g := e.do(t, "GET", "/api/v1/ai/career-paths/"+id, tok, nil); g.Code != 200 || data(g)["id"] != id {
		t.Fatalf("get %d %v", g.Code, g.Body)
	}
	want(t, e.do(t, "GET", "/api/v1/ai/career-paths/"+id, otherTok, nil), 404, "NOT_FOUND")
	if l := e.do(t, "GET", "/api/v1/ai/career-paths", tok, nil); l.Code != 200 || len(list(l)) != 1 {
		t.Fatalf("list %v", l.Body)
	}
	if l := e.do(t, "GET", "/api/v1/ai/career-paths", otherTok, nil); l.Code != 200 || len(list(l)) != 0 {
		t.Fatalf("other's list %v", l.Body)
	}

	g := e.do(t, "POST", "/api/v1/ai/skill-gap", tok, map[string]any{"target_role": "Frontend Developer"})
	if g.Code != 200 {
		t.Fatalf("skill gap %d %v", g.Code, g.Body)
	}
	if _, ok := data(g)["matched_percentage"].(float64); !ok {
		t.Fatalf("skill gap %v", g.Body)
	}

	for _, path := range []string{"/api/v1/ai/career-guide", "/api/v1/ai/skill-gap"} {
		r := e.do(t, "POST", path, tok, map[string]any{"target_role": "A"})
		want(t, r, 422, "VALIDATION_FAILED")
		if firstField(r) != "target_role:too_short" {
			t.Fatalf("errors %v", r.Body["errors"])
		}
		want(t, e.do(t, "POST", path, "", map[string]any{"target_role": "Data Analyst"}), 401, "UNAUTHORIZED")
		want(t, e.do(t, "POST", path, e.token(t, owner, "employer"), map[string]any{"target_role": "Data Analyst"}), 403, "ROLE_NOT_ALLOWED")
	}
	want(t, e.do(t, "GET", "/api/v1/ai/career-paths", e.token(t, owner, "campus"), nil), 403, "ROLE_NOT_ALLOWED")
}

// The LLM endpoints are rate limited per user (ADR-0024 §12).
func TestTC_AI_617_RateLimited(t *testing.T) {
	e := newEnv(t)
	tok := e.token(t, uuid.New(), "seeker")
	for i := range 10 {
		if r := e.do(t, "POST", "/api/v1/ai/career-guide", tok, map[string]any{"target_role": "Data Analyst"}); r.Code != 200 {
			t.Fatalf("call %d: %d %v", i, r.Code, r.Body)
		}
	}
	r := e.do(t, "POST", "/api/v1/ai/career-guide", tok, map[string]any{"target_role": "Data Analyst"})
	want(t, r, 429, "RATE_LIMITED")
	if r.Header.Get("Retry-After") == "" {
		t.Fatal("no Retry-After")
	}
}
