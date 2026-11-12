package llm_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/llm"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/jobdesc"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

func jobdescInput() domain.JobDescriptionInput {
	return domain.JobDescriptionInput{
		Title: "Frontend Intern", Keywords: []string{"Svelte", "TypeScript", "Tailwind"},
		EmploymentType: "internship", ExperienceLevel: "internship", CompanyName: "PT Maju",
	}
}

func generateWithStub(t *testing.T, in domain.JobDescriptionInput, lang domain.Language) domain.JobDescriptionDraft {
	t.Helper()
	gen := &llm.Generator{Provider: llm.Stub{}, Cache: llm.NewMemoryCache(), ID: "stub", TTL: time.Hour}
	d, err := jobdesc.New(jobdesc.Deps{LLM: gen}).Generate(t.Context(), domain.Actor{UserID: uuid.New(), Role: domain.RoleEmployer}, in, lang)
	if err != nil {
		t.Fatalf("stub answer must satisfy the schema and the check: %v", err)
	}
	return d
}

// TC-AI-641: the stub provider answers the job description prompt with a
// deterministic draft that names the title, the company and the keywords,
// in the requested language, and passes the job limits.
func TestTC_AI_641_StubDeterministic(t *testing.T) {
	a := generateWithStub(t, jobdescInput(), domain.LangID)
	b := generateWithStub(t, jobdescInput(), domain.LangID)
	if a != b {
		t.Fatalf("same input, different drafts:\n%+v\n%+v", a, b)
	}
	if len([]rune(a.Description)) < domain.JobDescriptionMin || a.Requirements == "" {
		t.Fatalf("draft too short: %+v", a)
	}
	for _, want := range []string{"Frontend Intern", "PT Maju", "Svelte"} {
		if !strings.Contains(a.Description, want) {
			t.Fatalf("description lacks %q: %s", want, a.Description)
		}
	}
	for _, kw := range []string{"Svelte", "TypeScript", "Tailwind"} {
		if !strings.Contains(a.Requirements, "- ") || !strings.Contains(a.Requirements, kw) {
			t.Fatalf("requirements lack %q: %s", kw, a.Requirements)
		}
	}
	en := generateWithStub(t, jobdescInput(), domain.LangEN)
	if en.Description == a.Description || en.Language != domain.LangEN || a.Language != domain.LangID {
		t.Fatalf("language not applied: %+v / %+v", a, en)
	}
	other := jobdescInput()
	other.Keywords = []string{"Go"}
	if o := generateWithStub(t, other, domain.LangID); o.Requirements == a.Requirements {
		t.Fatal("other keywords gave the same requirements")
	}
	// Without keywords, company or type the draft still passes the limits.
	bare := generateWithStub(t, domain.JobDescriptionInput{Title: "Staff Admin"}, domain.LangID)
	if strings.Contains(bare.Description, "  ") || len([]rune(bare.Description)) < domain.JobDescriptionMin {
		t.Fatalf("bare draft %q", bare.Description)
	}
}

// TC-AI-642: the generator uses the OpenAI-compatible chat completions
// endpoint with a JSON schema response format named after the prompt.
func TestTC_AI_642_OpenAICompatibleJobDescription(t *testing.T) {
	var (
		mu   sync.Mutex
		got  map[string]any
		path string
	)
	answer, _ := json.Marshal(map[string]string{
		"description":  "Kami mencari Frontend Intern untuk membangun antarmuka web bersama tim produk kami.",
		"requirements": "- Paham Svelte\n- Paham TypeScript",
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		path = r.URL.Path
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got)
		_, _ = io.WriteString(w, completion(string(answer)))
	}))
	defer srv.Close()
	gen := &llm.Generator{Provider: newClient(srv.URL + "/v1"), Cache: llm.NewMemoryCache(), ID: "openai", TTL: time.Hour}
	d, err := jobdesc.New(jobdesc.Deps{LLM: gen}).Generate(t.Context(), domain.Actor{UserID: uuid.New(), Role: domain.RoleEmployer}, jobdescInput(), domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(d.Description, "Kami mencari Frontend Intern") || d.Requirements != "- Paham Svelte\n- Paham TypeScript" {
		t.Fatalf("draft %+v", d)
	}
	mu.Lock()
	defer mu.Unlock()
	if path != "/v1/chat/completions" {
		t.Fatalf("path %q", path)
	}
	rf, _ := got["response_format"].(map[string]any)
	js, _ := rf["json_schema"].(map[string]any)
	if rf["type"] != "json_schema" || js["name"] != domain.PromptJobDescription || js["schema"] == nil {
		t.Fatalf("response_format %v", rf)
	}
	msgs, _ := got["messages"].([]any)
	if len(msgs) != 2 {
		t.Fatalf("messages %v", msgs)
	}
	user, _ := msgs[1].(map[string]any)
	if c, _ := user["content"].(string); !strings.Contains(c, `"title":"Frontend Intern"`) || !strings.Contains(c, "Tailwind") {
		t.Fatalf("user message %v", user)
	}
}

// TC-AI-642: a provider answer too short for a job description is retried
// once with a note, then fails cleanly.
func TestTC_AI_642_ShortAnswerFails(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_, _ = io.WriteString(w, completion(`{"description":"Too short","requirements":"- x"}`))
	}))
	defer srv.Close()
	gen := &llm.Generator{Provider: newClient(srv.URL), Cache: llm.NewMemoryCache(), ID: "openai", TTL: time.Hour}
	_, err := jobdesc.New(jobdesc.Deps{LLM: gen}).Generate(t.Context(), domain.Actor{UserID: uuid.New(), Role: domain.RoleEmployer}, jobdescInput(), domain.LangID)
	if !errors.Is(err, domain.ErrLLMFailed) || calls.Load() != 2 {
		t.Fatalf("err %v after %d calls, want a failure after 2", err, calls.Load())
	}
}
