package recommend_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend/recommendtest"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// fakeLLM answers the job_match prompt with fixed relevances.
type fakeLLM struct {
	mu        sync.Mutex
	relevance map[uuid.UUID]int
	err       error
	calls     int
	last      domain.Prompt
	// block makes Generate wait for the context to end.
	block bool
}

func (f *fakeLLM) Generate(ctx context.Context, p domain.Prompt) (json.RawMessage, error) {
	f.mu.Lock()
	block := f.block
	f.mu.Unlock()
	if block {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.last = p
	if f.err != nil {
		return nil, f.err
	}
	type match struct {
		JobID     string `json:"job_id"`
		Relevance int    `json:"relevance"`
	}
	out := struct {
		Matches []match `json:"matches"`
	}{Matches: []match{}}
	for id, r := range f.relevance {
		out.Matches = append(out.Matches, match{JobID: id.String(), Relevance: r})
	}
	b, _ := json.Marshal(out)
	return b, nil
}

// memStore is an in-memory recommendation store.
type memStore struct {
	mu   sync.Mutex
	recs map[uuid.UUID]domain.Recommendation
	runs map[uuid.UUID]domain.RecommendationRun
}

func newStore() *memStore {
	return &memStore{recs: map[uuid.UUID]domain.Recommendation{}, runs: map[uuid.UUID]domain.RecommendationRun{}}
}

func (m *memStore) Run(_ context.Context, u uuid.UUID) (domain.RecommendationRun, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.runs[u]
	return r, ok, nil
}

func (m *memStore) DismissedJobIDs(_ context.Context, u uuid.UUID) ([]uuid.UUID, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []uuid.UUID
	for _, r := range m.recs {
		if r.UserID == u && r.Dismissed {
			out = append(out, r.JobID)
		}
	}
	return out, nil
}

func (m *memStore) Replace(_ context.Context, run domain.RecommendationRun, recs []domain.Recommendation, drop []uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	keep := map[uuid.UUID]bool{}
	for _, r := range recs {
		keep[r.JobID] = true
	}
	for id, r := range m.recs {
		if r.UserID == run.UserID && ((!r.Dismissed && !keep[r.JobID]) || slices.Contains(drop, r.JobID)) {
			delete(m.recs, id)
		}
	}
	for _, r := range recs {
		for id, old := range m.recs {
			if old.UserID == r.UserID && old.JobID == r.JobID {
				if old.Dismissed {
					r.ID = uuid.Nil
					break
				}
				r.ID = id
			}
		}
		if r.ID != uuid.Nil {
			m.recs[r.ID] = r
		}
	}
	m.runs[run.UserID] = run
	return nil
}

func (m *memStore) List(_ context.Context, u uuid.UUID) ([]domain.Recommendation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Recommendation
	for _, r := range m.recs {
		if r.UserID == u && !r.Dismissed {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].ID.String() < out[j].ID.String()
	})
	return out, nil
}

func (m *memStore) Delete(_ context.Context, u uuid.UUID, ids []uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, id := range ids {
		if r, ok := m.recs[id]; ok && r.UserID == u {
			delete(m.recs, id)
		}
	}
	return nil
}

func (m *memStore) Dismiss(_ context.Context, u, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.recs[id]
	if !ok || r.UserID != u {
		return domain.ErrNotFound
	}
	r.Dismissed = true
	m.recs[id] = r
	return nil
}

func (m *memStore) OldDismissed(_ context.Context, before time.Time, after uuid.UUID, limit int) ([]domain.Recommendation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Recommendation
	for _, r := range m.recs {
		if r.Dismissed && r.GeneratedAt.Before(before) && r.ID.String() > after.String() {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID.String() < out[j].ID.String() })
	return out[:min(len(out), limit)], nil
}

func (m *memStore) DeleteDismissed(_ context.Context, ids []uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, id := range ids {
		if r, ok := m.recs[id]; ok && r.Dismissed {
			delete(m.recs, id)
		}
	}
	return nil
}

func (m *memStore) invalidate(u uuid.UUID) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.runs[u]
	r.Invalidated = true
	m.runs[u] = r
}

type fixture struct {
	svc      *recommend.Service
	profiles *recommendtest.Profiles
	jobs     *recommendtest.Jobs
	llm      *fakeLLM
	store    *memStore
	clock    *time.Time
	seeker   domain.Actor
}

func newFixture(t *testing.T, jobs ...recommend.Job) *fixture {
	t.Helper()
	seeker := domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleSeeker}
	clock := now
	f := &fixture{
		profiles: recommendtest.NewProfiles(), jobs: recommendtest.NewJobs(jobs...),
		llm: &fakeLLM{}, store: newStore(), clock: &clock, seeker: seeker,
	}
	f.profiles.Set(seeker.UserID, fixtureProfile())
	f.jobs.SetOrg(domain.JobOrganization{ID: orgA, Type: "company", Name: "Acme", LogoKey: "orgs/a/logo.png", Verified: true})
	f.jobs.SetOrg(domain.JobOrganization{ID: orgB, Type: "company", Name: "Beta"})
	f.svc = f.service(0, 0)
	return f
}

// service builds a Service over the fixture's fakes with the given job cap
// and semantic deadline (0 keeps the defaults).
func (f *fixture) service(maxJobs int, semantic time.Duration) *recommend.Service {
	skills := recommendtest.Skills{skSvelteKit: "SvelteKit", skTailwind: "Tailwind", skPostgres: "PostgreSQL", skGo: "Go"}
	return recommend.New(recommend.Deps{
		Profiles: f.profiles, Jobs: f.jobs, Skills: skills, Logos: recommendtest.Logos{}, LLM: f.llm, Store: f.store,
		Clock: func() time.Time { return *f.clock }, MaxJobs: maxJobs, SemanticTimeout: semantic,
		// Background regenerations run at once, so the tests are deterministic.
		Async: func(fn func(context.Context)) { fn(context.Background()) },
	})
}

func (f *fixture) list(t *testing.T, q recommend.Query) recommend.Page {
	t.Helper()
	p, err := f.svc.List(t.Context(), f.seeker, q)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func jobIDs(p recommend.Page) []uuid.UUID {
	out := make([]uuid.UUID, len(p.Items))
	for i, it := range p.Items {
		out[i] = it.JobID
	}
	return out
}

var all = recommend.Query{Limit: 50, MinScore: 0, Lang: domain.LangEN}

// TC-AI-601: recommendations come from the active jobs, best match first,
// without the jobs the seeker applied to.
func TestTC_AI_601_RecommendsActiveJobsWithoutApplied(t *testing.T) {
	f := newFixture(t, jobB(), jobA(), jobC())
	f.jobs.Apply(f.seeker.UserID, jobC().ID)
	p := f.list(t, all)
	if got := jobIDs(p); !slices.Equal(got, []uuid.UUID{jobA().ID, jobB().ID}) {
		t.Fatalf("jobs %v", got)
	}
	a := p.Items[0]
	if a.Job.Title != "Frontend Intern" || a.Job.Slug != "frontend-intern" || a.Job.Organization.Name != "Acme" ||
		!a.Job.Organization.Verified || a.LogoURL != "https://s3.test/orgs/a/logo.png" || a.Job.City != "Jakarta" {
		t.Fatalf("display data %+v logo %q", a.Job, a.LogoURL)
	}
	if p.Items[1].LogoURL != "" {
		t.Fatalf("no logo key must give no URL: %q", p.Items[1].LogoURL)
	}
	if p.HasMore || p.NextCursor != "" {
		t.Fatalf("one page expected: %+v", p)
	}
}

// TC-AI-601: only seekers get recommendations; a profile not created yet
// gives an empty list.
func TestTC_AI_601_RolesAndMissingProfile(t *testing.T) {
	f := newFixture(t, jobA())
	for _, role := range []string{"employer", "campus", "admin"} {
		if _, err := f.svc.List(t.Context(), domain.Actor{UserID: f.seeker.UserID, Role: role}, all); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("%s: %v", role, err)
		}
		if err := f.svc.Dismiss(t.Context(), domain.Actor{UserID: f.seeker.UserID, Role: role}, uuid.New()); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("dismiss %s: %v", role, err)
		}
	}
	other := domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleSeeker}
	p, err := f.svc.List(t.Context(), other, all)
	if err != nil || len(p.Items) != 0 {
		t.Fatalf("missing profile: %v %+v", err, p)
	}
}

// TC-AI-602: min_score filters, limit and cursor page through the list in
// a stable order.
func TestTC_AI_602_MinScoreAndCursor(t *testing.T) {
	f := newFixture(t, jobA(), jobB(), jobC())
	if got := jobIDs(f.list(t, recommend.Query{Limit: 10, MinScore: 50, Lang: domain.LangEN})); !slices.Equal(got, []uuid.UUID{jobA().ID}) {
		t.Fatalf("min_score 50: %v", got)
	}
	p1 := f.list(t, recommend.Query{Limit: 2, MinScore: 0, Lang: domain.LangEN})
	if len(p1.Items) != 2 || !p1.HasMore || p1.NextCursor == "" || p1.Limit != 2 {
		t.Fatalf("page 1 %+v", p1)
	}
	p2 := f.list(t, recommend.Query{Limit: 2, MinScore: 0, Cursor: p1.NextCursor, Lang: domain.LangEN})
	if got := jobIDs(p2); !slices.Equal(got, []uuid.UUID{jobB().ID}) || p2.HasMore || p2.NextCursor != "" {
		t.Fatalf("page 2 %v %+v", got, p2)
	}
	_, err := f.svc.List(t.Context(), f.seeker, recommend.Query{Limit: 2, Cursor: "not-a-cursor"})
	var fe *domain.FieldError
	if !errors.As(err, &fe) || fe.Field != "cursor" {
		t.Fatalf("bad cursor: %v", err)
	}
}

// TC-AI-603, TC-AI-604: the served item carries rendered reasons and the
// skill names.
func TestTC_AI_604_ServedSkillsAndReasons(t *testing.T) {
	f := newFixture(t, jobA())
	it := f.list(t, all).Items[0]
	if !slices.Equal(it.MatchedSkills, []string{"Svelte", "TypeScript"}) || !slices.Equal(it.GapSkills, []string{"SvelteKit", "Tailwind"}) {
		t.Fatalf("skills %v / %v", it.MatchedSkills, it.GapSkills)
	}
	if len(it.ReasonTexts) == 0 || it.ReasonTexts[0] != recommend.RenderReason(it.Reasons[0], domain.LangEN) {
		t.Fatalf("reasons %v", it.ReasonTexts)
	}
	id := f.list(t, recommend.Query{Limit: 50, Lang: domain.LangID}).Items[0]
	if id.ReasonTexts[0] == it.ReasonTexts[0] {
		t.Fatal("reasons must follow the request language")
	}
}

// TC-AI-605: a dismissed recommendation disappears and its job never comes
// back, even after a regeneration; another seeker cannot dismiss it.
func TestTC_AI_605_DismissedNeverReappears(t *testing.T) {
	f := newFixture(t, jobA(), jobB())
	first := f.list(t, all).Items[0]
	other := domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleSeeker}
	if err := f.svc.Dismiss(t.Context(), other, first.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other seeker: %v", err)
	}
	if err := f.svc.Dismiss(t.Context(), f.seeker, first.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Dismiss(t.Context(), f.seeker, first.ID); err != nil {
		t.Fatalf("dismiss must be idempotent: %v", err)
	}
	if got := jobIDs(f.list(t, all)); slices.Contains(got, jobA().ID) {
		t.Fatalf("dismissed job served: %v", got)
	}
	*f.clock = f.clock.Add(25 * time.Hour)
	f.store.invalidate(f.seeker.UserID)
	if got := jobIDs(f.list(t, all)); slices.Contains(got, jobA().ID) || len(got) != 1 {
		t.Fatalf("dismissed job regenerated: %v", got)
	}
	if err := f.svc.Dismiss(t.Context(), f.seeker, uuid.New()); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown id: %v", err)
	}
}

// TC-AI-606: the list is cached and regenerated only after 24 hours, a
// profile change or a newly posted job.
func TestTC_AI_606_CacheAndRefresh(t *testing.T) {
	f := newFixture(t, jobA(), jobB())
	f.list(t, all)
	f.list(t, all)
	if f.jobs.Scans() != 1 {
		t.Fatalf("cached list rescanned: %d", f.jobs.Scans())
	}
	*f.clock = f.clock.Add(23 * time.Hour)
	f.list(t, all)
	if f.jobs.Scans() != 1 {
		t.Fatal("rescanned before 24 h")
	}
	*f.clock = f.clock.Add(2 * time.Hour)
	f.list(t, all)
	if f.jobs.Scans() != 2 {
		t.Fatal("not regenerated after 24 h")
	}
	p := fixtureProfile()
	p.City = "Bandung"
	f.profiles.Set(f.seeker.UserID, p)
	f.list(t, all)
	if f.jobs.Scans() != 3 {
		t.Fatal("not regenerated after a profile change")
	}
	f.jobs.AddJob(jobC())
	f.store.invalidate(f.seeker.UserID)
	// Stale-while-revalidate (ADR-0025 §5): the stored list answers and the
	// regeneration runs in the background; the next read has the new job.
	if got := jobIDs(f.list(t, all)); f.jobs.Scans() != 4 || slices.Contains(got, jobC().ID) {
		t.Fatalf("a stale list must be served while regenerating: scans %d jobs %v", f.jobs.Scans(), got)
	}
	if got := jobIDs(f.list(t, all)); f.jobs.Scans() != 4 || !slices.Contains(got, jobC().ID) {
		t.Fatalf("not regenerated after a new job: scans %d jobs %v", f.jobs.Scans(), got)
	}
}

// TC-AI-606: closed jobs and jobs applied to since the generation are left
// out of a cached list.
func TestTC_AI_606_ClosedAndAppliedExcludedFromCache(t *testing.T) {
	f := newFixture(t, jobA(), jobB(), jobC())
	f.list(t, all)
	f.jobs.Close(jobA().ID)
	f.jobs.Apply(f.seeker.UserID, jobB().ID)
	if got := jobIDs(f.list(t, all)); !slices.Equal(got, []uuid.UUID{jobC().ID}) {
		t.Fatalf("closed or applied job served: %v", got)
	}
	if f.jobs.Scans() != 1 {
		t.Fatal("liveness must not rescan")
	}
	if left, _ := f.store.List(t.Context(), f.seeker.UserID); len(left) != 1 {
		t.Fatalf("dropped rows must leave the cache: %d", len(left))
	}
}

// TC-AI-606: an unreachable dependency serves the stored list when there is
// one, and is 503 when there is none.
func TestTC_AI_606_Unavailable(t *testing.T) {
	f := newFixture(t, jobA())
	f.profiles.Fail(domain.ErrUnavailable)
	if _, err := f.svc.List(t.Context(), f.seeker, all); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("first read with User down: %v", err)
	}
	f.profiles.Fail(nil)
	f.list(t, all)
	f.profiles.Fail(domain.ErrUnavailable)
	if got := jobIDs(f.list(t, all)); !slices.Equal(got, []uuid.UUID{jobA().ID}) {
		t.Fatalf("stored list not served: %v", got)
	}
	f.profiles.Fail(nil)
	f.jobs.Fail(domain.ErrUnavailable)
	if _, err := f.svc.List(t.Context(), f.seeker, all); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("Job down: %v", err)
	}
}

// TC-AI-607: the LLM rates the best candidates and is blended 80/20 with
// the rule score; an LLM failure falls back to the rule score.
func TestTC_AI_607_SemanticAssist(t *testing.T) {
	f := newFixture(t, jobA(), jobB())
	f.llm.relevance = map[uuid.UUID]int{jobA().ID: 90}
	p := f.list(t, all)
	if f.llm.calls != 1 || f.llm.last.Name != domain.PromptJobMatch || len(f.llm.last.Schema) == 0 {
		t.Fatalf("llm calls %d prompt %q", f.llm.calls, f.llm.last.Name)
	}
	rule := recommend.Score(fixtureProfile(), jobA(), now).Rule
	if got, want := p.Items[0].Score, round2(0.8*rule+0.2*90); got != want {
		t.Fatalf("blended %v, want %v", got, want)
	}
	if !slices.Contains(kinds(p.Items[0].Reasons), domain.ReasonSemantic) {
		t.Fatal("a high relevance adds the semantic reason")
	}
	if got, want := p.Items[1].Score, round2(recommend.Score(fixtureProfile(), jobB(), now).Rule); got != want {
		t.Fatalf("unrated job %v, want rule %v", got, want)
	}

	g := newFixture(t, jobA())
	g.llm.err = domain.ErrLLMUnavailable
	q := g.list(t, all)
	if len(q.Items) != 1 || q.Items[0].Score != round2(rule) {
		t.Fatalf("fallback %+v", q.Items)
	}
}

// TC-AI-602, TC-AI-606: a continuation page never regenerates, so the cursor
// stays consistent with the list it came from; the next first page does.
func TestTC_AI_606_CursorPageServesStoredList(t *testing.T) {
	f := newFixture(t, jobA(), jobB(), jobC())
	p1 := f.list(t, recommend.Query{Limit: 1, Lang: domain.LangEN})
	f.store.invalidate(f.seeker.UserID)
	p2 := f.list(t, recommend.Query{Limit: 1, Cursor: p1.NextCursor, Lang: domain.LangEN})
	if f.jobs.Scans() != 1 {
		t.Fatalf("a cursor page regenerated: %d scans", f.jobs.Scans())
	}
	if len(p2.Items) != 1 || p2.Items[0].JobID == p1.Items[0].JobID {
		t.Fatalf("page 2 %+v", p2.Items)
	}
	f.list(t, recommend.Query{Limit: 1, Lang: domain.LangEN})
	if f.jobs.Scans() != 2 {
		t.Fatal("the first page must regenerate a stale list")
	}
}

// TC-AI-605: a capped scan does not drop a dismissal; an uncapped scan that
// no longer returns the job does.
func TestTC_AI_605_DismissalSurvivesCappedScan(t *testing.T) {
	f := newFixture(t, jobB(), jobA())
	var a recommend.View
	for _, it := range f.list(t, all).Items {
		if it.JobID == jobA().ID {
			a = it
		}
	}
	if err := f.svc.Dismiss(t.Context(), f.seeker, a.ID); err != nil {
		t.Fatal(err)
	}
	capped := f.service(1, 0)
	f.store.invalidate(f.seeker.UserID)
	if _, err := capped.List(t.Context(), f.seeker, all); err != nil {
		t.Fatal(err)
	}
	if d, _ := f.store.DismissedJobIDs(t.Context(), f.seeker.UserID); !slices.Equal(d, []uuid.UUID{jobA().ID}) {
		t.Fatalf("dismissal dropped by a capped scan: %v", d)
	}
	f.jobs.Close(jobA().ID)
	f.store.invalidate(f.seeker.UserID)
	f.list(t, all)
	if d, _ := f.store.DismissedJobIDs(t.Context(), f.seeker.UserID); len(d) != 0 {
		t.Fatalf("dismissal of a gone job kept: %v", d)
	}
}

// TC-AI-607: a slow LLM cannot hold the list: the assist has its own
// deadline and the rule score is served.
func TestTC_AI_607_SemanticDeadline(t *testing.T) {
	f := newFixture(t, jobA())
	f.llm.block = true
	svc := f.service(0, 20*time.Millisecond)
	start := time.Now()
	p, err := svc.List(t.Context(), f.seeker, all)
	if err != nil || len(p.Items) != 1 {
		t.Fatalf("list %v %+v", err, p)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("assist not bounded: %v", time.Since(start))
	}
	if want := round2(recommend.Score(fixtureProfile(), jobA(), now).Rule); p.Items[0].Score != want {
		t.Fatalf("score %v, want rule %v", p.Items[0].Score, want)
	}
}

// TC-AI-605: a job that stays recommended keeps its id across a
// regeneration, so a dismiss sent from an older page still works.
func TestTC_AI_605_IDsSurviveRegeneration(t *testing.T) {
	f := newFixture(t, jobA(), jobB())
	before := f.list(t, all).Items[0]
	f.store.invalidate(f.seeker.UserID)
	after := f.list(t, all).Items[0]
	if f.jobs.Scans() != 2 || after.ID != before.ID || after.JobID != before.JobID {
		t.Fatalf("id changed on regeneration: %v -> %v", before.ID, after.ID)
	}
	if err := f.svc.Dismiss(t.Context(), f.seeker, before.ID); err != nil {
		t.Fatalf("dismiss with the pre-regeneration id: %v", err)
	}
}

// TC-AI-606: a list that is only stale is regenerated once in the
// background, not on every read while the regeneration runs.
func TestTC_AI_606_BackgroundRefreshRunsOnce(t *testing.T) {
	f := newFixture(t, jobA(), jobB())
	f.list(t, all)
	var queued []func(context.Context)
	svc := recommend.New(recommend.Deps{
		Profiles: f.profiles, Jobs: f.jobs, Skills: recommendtest.Skills{}, Logos: recommendtest.Logos{},
		LLM: f.llm, Store: f.store, Clock: func() time.Time { return *f.clock },
		Async: func(fn func(context.Context)) { queued = append(queued, fn) },
	})
	f.store.invalidate(f.seeker.UserID)
	for range 3 {
		if p, err := svc.List(t.Context(), f.seeker, all); err != nil || len(p.Items) != 2 {
			t.Fatalf("stale list not served: %v %+v", err, p)
		}
	}
	if len(queued) != 1 {
		t.Fatalf("background regenerations queued: %d, want 1", len(queued))
	}
	queued[0](t.Context())
	if f.jobs.Scans() != 2 {
		t.Fatalf("scans %d", f.jobs.Scans())
	}
	if run, _, _ := f.store.Run(t.Context(), f.seeker.UserID); run.Invalidated {
		t.Fatal("the background regeneration must clear the invalidation")
	}
}

// ERD §15.3, ADR-0025 §10: old dismissals are purged only when their job is
// gone; a dismissal of a job that is still active stays (FR-605).
func TestTC_AI_605_PurgeDismissedOnlyForGoneJobs(t *testing.T) {
	f := newFixture(t, jobA(), jobB())
	for _, it := range f.list(t, all).Items {
		if err := f.svc.Dismiss(t.Context(), f.seeker, it.ID); err != nil {
			t.Fatal(err)
		}
	}
	f.jobs.Close(jobA().ID)
	n, err := f.svc.PurgeDismissed(t.Context(), now.Add(time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("purged %d %v", n, err)
	}
	if d, _ := f.store.DismissedJobIDs(t.Context(), f.seeker.UserID); !slices.Equal(d, []uuid.UUID{jobB().ID}) {
		t.Fatalf("dismissed left %v", d)
	}
	if n, _ := f.svc.PurgeDismissed(t.Context(), now.Add(-time.Hour)); n != 0 {
		t.Fatalf("recent dismissals purged: %d", n)
	}
}

// TC-AI-601 (ADR-0025 §12): a campus-only job is recommended to the
// students its campus verified, and to nobody else; losing the verification
// regenerates the list without it.
func TestTC_AI_601_CampusOnlyForVerifiedStudents(t *testing.T) {
	campus := uuid.MustParse("00000000-0000-7000-8000-0000000000c1")
	cj := jobA()
	cj.ID = uuid.MustParse("00000000-0000-7000-8000-00000000d001")
	cj.Slug, cj.Visibility, cj.AudienceOrgID = "campus-intern", "campus_only", campus
	f := newFixture(t, jobB(), cj)
	if got := jobIDs(f.list(t, all)); slices.Contains(got, cj.ID) {
		t.Fatalf("a student of no campus got a campus-only job: %v", got)
	}
	p := fixtureProfile()
	p.Campuses = []uuid.UUID{campus}
	f.profiles.Set(f.seeker.UserID, p)
	got := f.list(t, all)
	var found bool
	for _, it := range got.Items {
		if it.JobID == cj.ID {
			found = it.Job.Visibility == "campus_only"
		}
	}
	if !found {
		t.Fatalf("verified student did not get the campus job: %v", jobIDs(got))
	}
	if run, _, _ := f.store.Run(t.Context(), f.seeker.UserID); !slices.Equal(run.CampusIDs, []uuid.UUID{campus}) {
		t.Fatalf("run campuses %v", run.CampusIDs)
	}
	f.profiles.Set(f.seeker.UserID, fixtureProfile())
	if got := jobIDs(f.list(t, all)); slices.Contains(got, cj.ID) {
		t.Fatalf("campus job kept after the verification was lost: %v", got)
	}
}

// panickyJobs panics on the job scan, as a bug in a dependency would.
type panickyJobs struct{ *recommendtest.Jobs }

func (panickyJobs) ActiveJobs(context.Context, int, []uuid.UUID) ([]recommend.Job, error) {
	panic("scan bug")
}

// TC-AI-606: a panic in a background regeneration is contained: the stale
// list is still served and the service keeps running.
func TestTC_AI_606_BackgroundPanicIsContained(t *testing.T) {
	f := newFixture(t, jobA())
	f.list(t, all)
	svc := recommend.New(recommend.Deps{
		Profiles: f.profiles, Jobs: panickyJobs{f.jobs}, Skills: recommendtest.Skills{}, Logos: recommendtest.Logos{},
		LLM: f.llm, Store: f.store, Clock: func() time.Time { return *f.clock },
		Async: func(fn func(context.Context)) { fn(t.Context()) },
	})
	f.store.invalidate(f.seeker.UserID)
	p, err := svc.List(t.Context(), f.seeker, all)
	if err != nil || len(p.Items) != 1 {
		t.Fatalf("stale list %v %+v", err, p)
	}
	// The in-flight marker was released, so a later read may try again.
	if _, err := svc.List(t.Context(), f.seeker, all); err != nil {
		t.Fatal(err)
	}
}
