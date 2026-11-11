package llm_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/llm"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// TC-AI-607: the stub provider answers the job_match prompt with a
// schema-valid, deterministic relevance per job, higher for the job that
// shares the seeker's skills.
func TestTC_AI_607_StubJobMatch(t *testing.T) {
	svelte, excel := uuid.New(), uuid.New()
	profile := recommend.Profile{
		Exists: true, Headline: "Frontend developer",
		Skills:      []recommend.Skill{{ID: svelte, Name: "Svelte"}},
		Experiences: []recommend.Experience{{Position: "Frontend Intern"}},
	}
	fit := recommend.Job{ID: uuid.New(), Title: "Frontend Intern", Description: "Svelte UI", RequiredSkills: []uuid.UUID{svelte}}
	other := recommend.Job{ID: uuid.New(), Title: "Accounting Staff", Description: "Laporan keuangan", RequiredSkills: []uuid.UUID{excel}}
	names := map[uuid.UUID]string{svelte: "Svelte", excel: "Excel"}
	p, err := recommend.JobMatchPrompt(profile, []recommend.Job{fit, other}, names, domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	gen := &llm.Generator{Provider: llm.Stub{}, Cache: llm.NewMemoryCache(), ID: "stub", TTL: time.Hour}
	raw, err := gen.Generate(t.Context(), p)
	if err != nil {
		t.Fatalf("stub answer must satisfy the schema: %v", err)
	}
	var ans struct {
		Matches []struct {
			JobID     string `json:"job_id"`
			Relevance int    `json:"relevance"`
		} `json:"matches"`
	}
	if err := json.Unmarshal(raw, &ans); err != nil || len(ans.Matches) != 2 {
		t.Fatalf("answer %s %v", raw, err)
	}
	rel := map[string]int{}
	for _, m := range ans.Matches {
		rel[m.JobID] = m.Relevance
	}
	if rel[fit.ID.String()] <= rel[other.ID.String()] {
		t.Fatalf("fit %d must rank above other %d", rel[fit.ID.String()], rel[other.ID.String()])
	}
	again, _ := llm.Stub{}.Complete(t.Context(), p, "")
	if again != string(raw) {
		t.Fatal("stub must be deterministic")
	}
}
