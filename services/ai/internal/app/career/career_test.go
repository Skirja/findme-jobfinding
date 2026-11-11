package career_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/llm"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/career"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

type profiles struct {
	skills map[uuid.UUID][]career.ProfileSkill
	down   bool
}

func (p *profiles) Skills(_ context.Context, u uuid.UUID) ([]career.ProfileSkill, error) {
	if p.down {
		return nil, domain.ErrUnavailable
	}
	return p.skills[u], nil
}

type store struct {
	mu    sync.Mutex
	paths []domain.CareerPath
}

func (s *store) SaveCareerPath(_ context.Context, p domain.CareerPath) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.paths = append(s.paths, p)
	return nil
}

func (s *store) ListCareerPaths(_ context.Context, u uuid.UUID, limit, offset int) ([]domain.CareerPath, int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var mine []domain.CareerPath
	for _, p := range slices.Backward(s.paths) {
		if p.UserID == u {
			mine = append(mine, p)
		}
	}
	if offset >= len(mine) {
		return nil, int64(len(mine)), nil
	}
	return mine[offset:min(offset+limit, len(mine))], int64(len(mine)), nil
}

func (s *store) GetCareerPath(_ context.Context, u, id uuid.UUID) (domain.CareerPath, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.paths {
		if p.ID == id && p.UserID == u {
			return p, nil
		}
	}
	return domain.CareerPath{}, domain.ErrNotFound
}

type fakeLLM struct {
	gen   *llm.Generator
	err   error
	calls int
}

func (f *fakeLLM) Generate(ctx context.Context, p domain.Prompt) (json.RawMessage, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.gen.Generate(ctx, p)
}

type env struct {
	svc   *career.Service
	prof  *profiles
	store *store
	llm   *fakeLLM
}

func newEnv() *env {
	e := &env{
		prof: &profiles{skills: map[uuid.UUID][]career.ProfileSkill{}}, store: &store{},
		llm: &fakeLLM{gen: &llm.Generator{Provider: llm.Stub{}, Cache: llm.NewMemoryCache(), ID: "stub", TTL: time.Hour}},
	}
	e.svc = career.New(career.Deps{Profiles: e.prof, LLM: e.llm, Store: e.store, Clock: time.Now})
	return e
}

func seeker() domain.Actor { return domain.Actor{UserID: uuid.New(), Role: domain.RoleSeeker} }

func names[T any](list []T, name func(T) string) []string {
	out := make([]string, len(list))
	for i, v := range list {
		out[i] = strings.ToLower(name(v))
	}
	return out
}

// TC-AI-621, TC-AI-622: the guide compares the profile skills with the
// target role and lists the gap with priority and estimated time.
func TestTC_AI_621_GapAnalysis(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.prof.skills[s.UserID] = []career.ProfileSkill{{Name: "JavaScript", Level: "advanced"}, {Name: "svelte", Level: "intermediate"}}
	p, err := e.svc.Guide(t.Context(), s, "  Senior   Frontend Developer ", domain.LangEN)
	if err != nil {
		t.Fatal(err)
	}
	if p.TargetRole != "Senior Frontend Developer" || p.UserID != s.UserID || p.Language != domain.LangEN {
		t.Fatalf("path %+v", p)
	}
	cur := names(p.CurrentSkills, func(c domain.CurrentSkill) string { return c.Name })
	if !slices.Equal(cur, []string{"javascript", "svelte"}) || p.CurrentSkills[0].Level != "advanced" {
		t.Fatalf("current %+v", p.CurrentSkills)
	}
	if len(p.GapSkills) == 0 {
		t.Fatal("no gap skills")
	}
	for _, g := range p.GapSkills {
		if slices.Contains(cur, strings.ToLower(g.Name)) {
			t.Fatalf("gap skill %q is already on the profile", g.Name)
		}
		if g.Priority.Rank() > 2 || g.EstimatedTime == "" {
			t.Fatalf("gap skill %+v", g)
		}
	}
}

// TC-AI-623, TC-AI-624: the path has numbered steps with resources, and the
// resources are http(s) links.
func TestTC_AI_623_PathAndResources(t *testing.T) {
	e := newEnv()
	s := seeker()
	p, err := e.svc.Guide(t.Context(), s, "Backend Developer", domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.SuggestedPath) < 3 || len(p.SuggestedPath) > 8 {
		t.Fatalf("steps %d", len(p.SuggestedPath))
	}
	check := func(r domain.Resource) {
		u, err := url.Parse(r.URL)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || r.Title == "" {
			t.Fatalf("resource %+v", r)
		}
	}
	for i, st := range p.SuggestedPath {
		if st.Step != i+1 || st.Title == "" || st.Description == "" || st.EstimatedTime == "" {
			t.Fatalf("step %+v", st)
		}
		for _, r := range st.Resources {
			check(r)
		}
	}
	if len(p.Resources) == 0 {
		t.Fatal("no resources")
	}
	for _, r := range p.Resources {
		check(r)
	}
}

// TC-AI-625: career paths are stored and scoped to their owner.
func TestTC_AI_625_History(t *testing.T) {
	e := newEnv()
	owner, other := seeker(), seeker()
	var ids []uuid.UUID
	for _, role := range []string{"Data Analyst", "UI/UX Designer"} {
		p, err := e.svc.Guide(t.Context(), owner, role, domain.LangID)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, p.ID)
	}
	theirs, err := e.svc.Guide(t.Context(), other, "Data Analyst", domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	page, err := e.svc.List(t.Context(), owner, 1, 10)
	if err != nil || page.Total != 2 || page.Items[0].ID != ids[1] || page.Items[1].ID != ids[0] {
		t.Fatalf("list %+v %v", page, err)
	}
	if _, err := e.svc.Get(t.Context(), owner, theirs.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other's path: %v", err)
	}
	if got, err := e.svc.Get(t.Context(), owner, ids[0]); err != nil || got.TargetRole != "Data Analyst" {
		t.Fatalf("own path %+v %v", got, err)
	}
}

func TestTC_AI_621_ValidationAndRoles(t *testing.T) {
	e := newEnv()
	s := seeker()
	for _, tc := range []struct{ role, code string }{
		{"", "required"}, {"   ", "required"}, {"A", "too_short"},
		{strings.Repeat("x", 101), "too_long"}, {"Dev\u0000ops", "invalid"},
	} {
		_, err := e.svc.Guide(t.Context(), s, tc.role, domain.LangID)
		var fe *domain.FieldError
		if !errors.As(err, &fe) || fe.Field != "target_role" || fe.Code != tc.code {
			t.Fatalf("%q: %v, want %s", tc.role, err, tc.code)
		}
		if _, err := e.svc.SkillGap(t.Context(), s, tc.role, domain.LangID); !errors.As(err, &fe) {
			t.Fatalf("skill gap %q: %v", tc.role, err)
		}
	}
	for _, role := range []string{"employer", "campus", "admin"} {
		a := domain.Actor{UserID: s.UserID, Role: role}
		if _, err := e.svc.Guide(t.Context(), a, "Data Analyst", domain.LangID); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("%s guide: %v", role, err)
		}
		if _, err := e.svc.SkillGap(t.Context(), a, "Data Analyst", domain.LangID); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("%s gap: %v", role, err)
		}
		if _, err := e.svc.List(t.Context(), a, 1, 10); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("%s list: %v", role, err)
		}
	}
	if e.llm.calls != 0 {
		t.Fatalf("refused requests reached the LLM %d times", e.llm.calls)
	}
}

func TestTC_AI_621_FailuresStoreNothing(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.prof.down = true
	if _, err := e.svc.Guide(t.Context(), s, "Data Analyst", domain.LangID); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("user down: %v", err)
	}
	e.prof.down = false
	e.llm.err = domain.ErrLLMUnavailable
	if _, err := e.svc.Guide(t.Context(), s, "Data Analyst", domain.LangID); !errors.Is(err, domain.ErrLLMUnavailable) {
		t.Fatalf("llm down: %v", err)
	}
	if len(e.store.paths) != 0 {
		t.Fatal("stored after a failure")
	}
}

// TC-AI-621: the skill gap analysis reports the required skills, the gap and
// the matched percentage, and stores nothing.
func TestTC_AI_621_SkillGap(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.prof.skills[s.UserID] = []career.ProfileSkill{{Name: "SQL", Level: "intermediate"}, {Name: "Go", Level: "beginner"}}
	g, err := e.svc.SkillGap(t.Context(), s, "Backend Developer", domain.LangEN)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.RequiredSkills) == 0 || !slices.Equal(g.CurrentSkills, []string{"SQL", "Go"}) {
		t.Fatalf("gap %+v", g)
	}
	matched := 0
	for _, r := range g.RequiredSkills {
		if slices.ContainsFunc(g.CurrentSkills, func(c string) bool { return strings.EqualFold(c, r) }) {
			matched++
		}
	}
	if matched == 0 {
		t.Fatalf("expected the stub's backend skills to include SQL or Go: %v", g.RequiredSkills)
	}
	if len(g.GapSkills) != len(g.RequiredSkills)-matched {
		t.Fatalf("gap %d required %d matched %d", len(g.GapSkills), len(g.RequiredSkills), matched)
	}
	want := float64(int(1000*float64(matched)/float64(len(g.RequiredSkills))+0.5)) / 10
	if g.MatchedPercentage != want {
		t.Fatalf("matched %% %v, want %v", g.MatchedPercentage, want)
	}
	if len(e.store.paths) != 0 {
		t.Fatal("skill gap was stored")
	}
}

// TC-AI-624: resources with the same URL are kept once, so the page never
// lists a link twice.
func TestTC_AI_624_ResourcesDeduplicated(t *testing.T) {
	e := newEnv()
	e.llm.gen.Provider = dupProvider{}
	p, err := e.svc.Guide(t.Context(), seeker(), "Data Analyst", domain.LangEN)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Resources) != 1 || len(p.SuggestedPath[0].Resources) != 1 {
		t.Fatalf("resources %+v step %+v", p.Resources, p.SuggestedPath[0].Resources)
	}
}

type dupProvider struct{}

func (dupProvider) Complete(context.Context, domain.Prompt, string) (string, error) {
	r := `{"type":"doc","title":"SQL","url":"https://example.com/sql"}`
	return `{"required_skills":[],"suggested_path":[{"title":"Learn SQL","description":"d","estimated_time":"1 week","resources":[` +
		r + `,` + r + `]}],"resources":[` + r + `,` + r + `]}`, nil
}
