package jobdesc_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/jobdesc"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// fakeLLM answers a fixed JSON (or error) and records the prompts it got.
type fakeLLM struct {
	answer  string
	err     error
	prompts []domain.Prompt
}

func (f *fakeLLM) Generate(_ context.Context, p domain.Prompt) (json.RawMessage, error) {
	f.prompts = append(f.prompts, p)
	if f.err != nil {
		return nil, f.err
	}
	return json.RawMessage(f.answer), nil
}

const goodAnswer = `{"description":"  Kami mencari Frontend Intern yang bersemangat untuk membangun antarmuka web.\r\n\r\n- Membangun komponen Svelte  ","requirements":"\n- Paham Svelte\r\n- Paham TypeScript\n"}`

var employer = domain.Actor{UserID: uuid.New(), Role: domain.RoleEmployer}

func input() domain.JobDescriptionInput {
	return domain.JobDescriptionInput{
		Title: "  Frontend   Intern ", Keywords: []string{" Svelte ", "TypeScript", "svelte", "Tailwind"},
		EmploymentType: "internship", ExperienceLevel: "internship", CompanyName: " PT  Maju ",
	}
}

// TC-AI-641: only employers may generate a job description; every other
// role is refused before any LLM call.
func TestTC_AI_641_EmployerOnly(t *testing.T) {
	for _, role := range []string{"seeker", "campus", "admin", ""} {
		f := &fakeLLM{answer: goodAnswer}
		_, err := jobdesc.New(jobdesc.Deps{LLM: f}).Generate(t.Context(), domain.Actor{UserID: uuid.New(), Role: role}, input(), domain.LangID)
		if !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("role %q: err %v", role, err)
		}
		if len(f.prompts) != 0 {
			t.Fatalf("role %q called the LLM", role)
		}
	}
}

// TC-AI-641: the input is checked before the LLM is called (title 5–255,
// keywords 1–50 characters and at most 20, company at most 255, no control
// characters).
func TestTC_AI_641_InputValidation(t *testing.T) {
	many := make([]string, 21)
	for i := range many {
		many[i] = "kw" + strings.Repeat("x", i)
	}
	cases := []struct {
		name  string
		edit  func(*domain.JobDescriptionInput)
		field string
		code  string
	}{
		{"empty title", func(in *domain.JobDescriptionInput) { in.Title = "   " }, "title", domain.CodeRequired},
		{"short title", func(in *domain.JobDescriptionInput) { in.Title = " Dev  " }, "title", domain.CodeTooShort},
		{"long title", func(in *domain.JobDescriptionInput) { in.Title = strings.Repeat("a", 256) }, "title", domain.CodeTooLong},
		{"control in title", func(in *domain.JobDescriptionInput) { in.Title = "Frontend\nIntern" }, "title", domain.CodeInvalid},
		{"blank keyword", func(in *domain.JobDescriptionInput) { in.Keywords = []string{"Go", "  "} }, "keywords", domain.CodeRequired},
		{"long keyword", func(in *domain.JobDescriptionInput) { in.Keywords = []string{strings.Repeat("k", 51)} }, "keywords", domain.CodeTooLong},
		{"too many keywords", func(in *domain.JobDescriptionInput) { in.Keywords = many }, "keywords", domain.CodeMaxItems},
		{"control in keyword", func(in *domain.JobDescriptionInput) { in.Keywords = []string{"Go\tlang"} }, "keywords", domain.CodeInvalid},
		{"long company", func(in *domain.JobDescriptionInput) { in.CompanyName = strings.Repeat("c", 256) }, "company_name", domain.CodeTooLong},
		{"control in company", func(in *domain.JobDescriptionInput) { in.CompanyName = "PT\x00Maju" }, "company_name", domain.CodeInvalid},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := input()
			c.edit(&in)
			f := &fakeLLM{answer: goodAnswer}
			_, err := jobdesc.New(jobdesc.Deps{LLM: f}).Generate(t.Context(), employer, in, domain.LangID)
			var fe *domain.FieldError
			if !errors.As(err, &fe) || fe.Field != c.field || fe.Code != c.code {
				t.Fatalf("err %v, want %s:%s", err, c.field, c.code)
			}
			if len(f.prompts) != 0 {
				t.Fatal("the LLM was called for an invalid input")
			}
		})
	}
	// The boundaries themselves are accepted.
	in := input()
	in.Title, in.Keywords, in.CompanyName = strings.Repeat("a", 255), []string{strings.Repeat("k", 50)}, strings.Repeat("c", 255)
	if _, err := jobdesc.New(jobdesc.Deps{LLM: &fakeLLM{answer: goodAnswer}}).Generate(t.Context(), employer, in, domain.LangID); err != nil {
		t.Fatalf("boundary input: %v", err)
	}
	in.Title, in.Keywords = "Intern", many[:20]
	if _, err := jobdesc.New(jobdesc.Deps{LLM: &fakeLLM{answer: goodAnswer}}).Generate(t.Context(), employer, in, domain.LangID); err != nil {
		t.Fatalf("20 keywords: %v", err)
	}
}

// TC-AI-641: the prompt carries the normalized title, the de-duplicated
// keywords and the optional fields, in the requested language; the draft is
// the trimmed answer.
func TestTC_AI_641_GeneratesDraft(t *testing.T) {
	f := &fakeLLM{answer: goodAnswer}
	d, err := jobdesc.New(jobdesc.Deps{LLM: f}).Generate(t.Context(), employer, input(), domain.LangEN)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.prompts) != 1 {
		t.Fatalf("prompts %d", len(f.prompts))
	}
	p := f.prompts[0]
	if p.Name != domain.PromptJobDescription || p.Check == nil || len(p.Schema) == 0 {
		t.Fatalf("prompt %+v", p)
	}
	if !strings.Contains(p.System, "English") {
		t.Fatalf("system prompt does not name the language: %s", p.System)
	}
	var in map[string]any
	if err := json.Unmarshal([]byte(p.User), &in); err != nil {
		t.Fatal(err)
	}
	if in["title"] != "Frontend Intern" || in["company_name"] != "PT Maju" || in["employment_type"] != "internship" ||
		in["experience_level"] != "internship" || in["language"] != "en" {
		t.Fatalf("prompt input %v", in)
	}
	kw, _ := in["keywords"].([]any)
	if len(kw) != 3 || kw[0] != "Svelte" || kw[1] != "TypeScript" || kw[2] != "Tailwind" {
		t.Fatalf("keywords %v", kw)
	}
	if d.Language != domain.LangEN {
		t.Fatalf("language %q", d.Language)
	}
	if d.Description != "Kami mencari Frontend Intern yang bersemangat untuk membangun antarmuka web.\n\n- Membangun komponen Svelte" {
		t.Fatalf("description %q", d.Description)
	}
	if d.Requirements != "- Paham Svelte\n- Paham TypeScript" {
		t.Fatalf("requirements %q", d.Requirements)
	}
}

// TC-AI-641: the answer check keeps the draft within the job limits
// (description 50–20000 characters, requirements 1–10000).
func TestTC_AI_641_AnswerCheck(t *testing.T) {
	in, err := domain.NormalizeJobDescriptionInput(input())
	if err != nil {
		t.Fatal(err)
	}
	p, err := jobdesc.Prompt(in, domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	ans := func(desc, req string) json.RawMessage {
		b, _ := json.Marshal(map[string]string{"description": desc, "requirements": req})
		return b
	}
	for _, c := range []struct {
		desc, req string
		ok        bool
	}{
		{strings.Repeat("d", 50), "- x", true},
		{"  " + strings.Repeat("d", 49) + "  ", "- x", false},
		{strings.Repeat("d", 20000), strings.Repeat("r", 10000), true},
		{strings.Repeat("d", 20001), "- x", false},
		{strings.Repeat("d", 60), "  \n ", false},
		{strings.Repeat("d", 60), strings.Repeat("r", 10001), false},
		// The editor counts UTF-16 units: 10001 emoji are 20002 units.
		{strings.Repeat("😀", 10000), "- x", true},
		{strings.Repeat("😀", 10001), "- x", false},
		// Control characters are dropped before counting.
		{strings.Repeat("d", 49) + "\u000b\u0000", "- x", false},
		// A byte order mark is trimmed like the editor trims it.
		{"\uFEFF" + strings.Repeat("d", 49), "- x", false},
	} {
		if err := p.Check(ans(c.desc, c.req)); (err == nil) != c.ok {
			t.Fatalf("desc %d req %d: err %v, want ok=%v", len(c.desc), len(c.req), err, c.ok)
		}
	}
}

// TC-AI-641: control characters the job service refuses (all but line
// breaks and tabs) never reach the draft, so it always saves (FR-310).
func TestTC_AI_641_DraftDropsControlCharacters(t *testing.T) {
	f := &fakeLLM{answer: `{"description":"Kami mencari\u000b Frontend Intern\u001b yang bersemangat untuk membangun web.\r\n\tDetail\u0085","requirements":"- Paham\u0000 Svelte"}`}
	d, err := jobdesc.New(jobdesc.Deps{LLM: f}).Generate(t.Context(), employer, input(), domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	if d.Description != "Kami mencari Frontend Intern yang bersemangat untuk membangun web.\n\tDetail" || d.Requirements != "- Paham Svelte" {
		t.Fatalf("draft %q / %q", d.Description, d.Requirements)
	}
}

// TC-AI-641: LLM failures keep their meaning (503 for a busy provider, 502
// for a failed one).
func TestTC_AI_641_LLMErrors(t *testing.T) {
	for _, want := range []error{domain.ErrLLMUnavailable, domain.ErrLLMFailed} {
		_, err := jobdesc.New(jobdesc.Deps{LLM: &fakeLLM{err: want}}).Generate(t.Context(), employer, input(), domain.LangID)
		if !errors.Is(err, want) {
			t.Fatalf("err %v, want %v", err, want)
		}
	}
	// An answer that is not the expected object is a provider failure.
	_, err := jobdesc.New(jobdesc.Deps{LLM: &fakeLLM{answer: `[]`}}).Generate(t.Context(), employer, input(), domain.LangID)
	if !errors.Is(err, domain.ErrLLMFailed) {
		t.Fatalf("err %v, want ErrLLMFailed", err)
	}
}
