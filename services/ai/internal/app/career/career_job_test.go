package career_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/llm"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/career"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

var (
	skGo     = uuid.MustParse("00000000-0000-7000-8000-000000000101")
	skSQL    = uuid.MustParse("00000000-0000-7000-8000-000000000102")
	skDocker = uuid.MustParse("00000000-0000-7000-8000-000000000103")
	skGit    = uuid.MustParse("00000000-0000-7000-8000-000000000104")
	campusA  = uuid.MustParse("00000000-0000-7000-8000-0000000001c1")
)

type jobs map[uuid.UUID]career.TargetJob

func (j jobs) TargetJob(_ context.Context, id uuid.UUID) (career.TargetJob, error) {
	t, ok := j[id]
	if !ok {
		return career.TargetJob{}, domain.ErrNotFound
	}
	return t, nil
}

type skillNames map[uuid.UUID]string

func (s skillNames) Names(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := map[uuid.UUID]string{}
	for _, id := range ids {
		if n, ok := s[id]; ok {
			out[id] = n
		}
	}
	return out, nil
}

type campuses map[uuid.UUID][]uuid.UUID

func (c campuses) VerifiedCampuses(_ context.Context, u uuid.UUID) ([]uuid.UUID, error) {
	return c[u], nil
}

type jobEnv struct {
	svc      *career.Service
	prof     *profiles
	jobs     jobs
	campuses campuses
	llm      *fakeLLM
}

func newJobEnv() *jobEnv {
	e := &jobEnv{
		prof: &profiles{skills: map[uuid.UUID][]career.ProfileSkill{}}, jobs: jobs{}, campuses: campuses{},
		llm: &fakeLLM{gen: &llm.Generator{Provider: llm.Stub{}, Cache: llm.NewMemoryCache(), ID: "stub", TTL: time.Hour}},
	}
	e.svc = career.New(career.Deps{
		Profiles: e.prof, LLM: e.llm, Store: &store{}, Clock: time.Now,
		Jobs: e.jobs, Skills: skillNames{skGo: "Go", skSQL: "SQL", skDocker: "Docker", skGit: "Git"}, Campuses: e.campuses,
	})
	return e
}

// TC-AI-621 (ADR-0025 §13): a skill gap against a job uses the job's own
// skills (required high, nice-to-have medium) and calls no LLM.
func TestTC_AI_621_SkillGapForJob(t *testing.T) {
	e := newJobEnv()
	a := seeker()
	e.prof.skills[a.UserID] = []career.ProfileSkill{{Name: "go", Level: "intermediate"}, {Name: "Figma", Level: "beginner"}}
	id := uuid.New()
	e.jobs[id] = career.TargetJob{
		Title: "Backend Intern", Status: "active", Visibility: "public",
		Required: []uuid.UUID{skGo, skSQL}, Nice: []uuid.UUID{skDocker},
	}
	g, err := e.svc.SkillGapForJob(t.Context(), a, id, domain.LangEN)
	if err != nil {
		t.Fatal(err)
	}
	if g.TargetRole != "Backend Intern" || !slices.Equal(g.RequiredSkills, []string{"Go", "SQL", "Docker"}) {
		t.Fatalf("gap %+v", g)
	}
	if !slices.Equal(g.CurrentSkills, []string{"go", "Figma"}) {
		t.Fatalf("current %v", g.CurrentSkills)
	}
	want := []domain.SkillGapItem{
		{Skill: "SQL", Priority: domain.PriorityHigh, EstimatedTime: "4 weeks"},
		{Skill: "Docker", Priority: domain.PriorityMedium, EstimatedTime: "2 weeks"},
	}
	if !slices.Equal(g.GapSkills, want) {
		t.Fatalf("gap skills %+v", g.GapSkills)
	}
	if g.MatchedPercentage != 33.3 {
		t.Fatalf("matched %v", g.MatchedPercentage)
	}
	if e.llm.calls != 0 {
		t.Fatal("a job gap must not call the LLM")
	}
	id2, _ := e.svc.SkillGapForJob(t.Context(), a, id, domain.LangID)
	if id2.GapSkills[0].EstimatedTime != "4 minggu" {
		t.Fatalf("id estimate %q", id2.GapSkills[0].EstimatedTime)
	}
}

// TC-AI-621: an unknown, inactive or not-visible job is not found; only
// seekers may ask.
func TestTC_AI_621_SkillGapForJobRefusals(t *testing.T) {
	e := newJobEnv()
	a := seeker()
	closed, campusJob := uuid.New(), uuid.New()
	e.jobs[closed] = career.TargetJob{Title: "Old", Status: "closed", Visibility: "public"}
	e.jobs[campusJob] = career.TargetJob{Title: "Lab", Status: "active", Visibility: "campus_only", Audience: campusA, Required: []uuid.UUID{skGit}}
	for name, id := range map[string]uuid.UUID{"unknown": uuid.New(), "closed": closed, "campus": campusJob} {
		if _, err := e.svc.SkillGapForJob(t.Context(), a, id, domain.LangEN); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("%s: %v", name, err)
		}
	}
	e.campuses[a.UserID] = []uuid.UUID{campusA}
	if g, err := e.svc.SkillGapForJob(t.Context(), a, campusJob, domain.LangEN); err != nil || g.TargetRole != "Lab" {
		t.Fatalf("verified student: %+v %v", g, err)
	}
	if _, err := e.svc.SkillGapForJob(t.Context(), domain.Actor{UserID: a.UserID, Role: "employer"}, campusJob, domain.LangEN); !errors.Is(err, domain.ErrRoleNotAllowed) {
		t.Fatalf("employer: %v", err)
	}
}
