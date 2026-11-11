package resume_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/llm"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/resumefile"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/resume"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/resume/resumetest"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

type env struct {
	svc      *resume.Service
	resumes  *resumetest.Resumes
	profiles *resumetest.Profiles
	store    *resumetest.Store
	llm      *failingLLM
}

// failingLLM wraps the stub generator and can fail on demand.
type failingLLM struct {
	gen   *llm.Generator
	err   error
	calls int
}

func (f *failingLLM) Generate(ctx context.Context, p domain.Prompt) (json.RawMessage, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.gen.Generate(ctx, p)
}

func newEnv() *env {
	e := &env{
		resumes: resumetest.NewResumes(), profiles: resumetest.NewProfiles(), store: resumetest.NewStore(),
		llm: &failingLLM{gen: &llm.Generator{Provider: llm.Stub{}, Cache: llm.NewMemoryCache(), ID: "stub", TTL: time.Hour}},
	}
	e.svc = resume.New(resume.DefaultConfig(), resume.Deps{
		Resumes: e.resumes, Files: e.resumes, Extractor: resumefile.Extractor{}, Profiles: e.profiles,
		LLM: e.llm, Store: e.store, Clock: time.Now,
	})
	return e
}

func seeker() domain.Actor { return domain.Actor{UserID: uuid.New(), Role: domain.RoleSeeker} }

func fieldCode(err error) string {
	var fe *domain.FieldError
	if errors.As(err, &fe) {
		return fe.Field + ":" + fe.Code
	}
	return ""
}

// TC-AI-611: the analyzer reads the caller's resume and extracts its text;
// another seeker's resume is not found and other roles are refused.
func TestTC_AI_611_Ownership(t *testing.T) {
	e := newEnv()
	owner, other := seeker(), seeker()
	id := e.resumes.Add(owner.UserID, "cv.pdf", resumetest.PDFType, resumetest.PDF(resumetest.SampleResume))
	if _, err := e.svc.Analyze(t.Context(), other, id, domain.LangID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other seeker: %v", err)
	}
	if _, err := e.svc.Analyze(t.Context(), owner, uuid.New(), domain.LangID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing resume: %v", err)
	}
	for _, role := range []string{"employer", "campus", "admin"} {
		a := domain.Actor{UserID: owner.UserID, Role: role}
		if _, err := e.svc.Analyze(t.Context(), a, id, domain.LangID); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("%s: %v", role, err)
		}
	}
	if e.llm.calls != 0 || len(e.store.Events) != 0 {
		t.Fatalf("refused requests reached the LLM (%d) or the store (%d)", e.llm.calls, len(e.store.Events))
	}
	a, err := e.svc.Analyze(t.Context(), owner, id, domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	if a.UserID != owner.UserID || a.ResumeID != id || a.ResumeFileName != "cv.pdf" || len(a.ResumeChecksum) != 64 {
		t.Fatalf("analysis %+v", a)
	}
}

func TestTC_AI_611_UnreadableAndUnavailable(t *testing.T) {
	e := newEnv()
	s := seeker()
	scan := e.resumes.Add(s.UserID, "scan.pdf", resumetest.PDFType, resumetest.PDF(nil))
	if _, err := e.svc.Analyze(t.Context(), s, scan, domain.LangID); fieldCode(err) != "resume_id:unreadable" {
		t.Fatalf("scan: %v", err)
	}
	fake := e.resumes.Add(s.UserID, "cv.pdf", resumetest.PDFType, []byte("not a pdf at all"))
	if _, err := e.svc.Analyze(t.Context(), s, fake, domain.LangID); fieldCode(err) != "resume_id:unreadable" {
		t.Fatalf("bad magic: %v", err)
	}
	tampered := e.resumes.Add(s.UserID, "cv.pdf", resumetest.PDFType, resumetest.PDF(resumetest.SampleResume))
	e.resumes.Tamper(tampered, resumetest.PDF([]string{"other"}))
	if _, err := e.svc.Analyze(t.Context(), s, tampered, domain.LangID); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("checksum mismatch: %v", err)
	}
	e.resumes.Down = true
	if _, err := e.svc.Analyze(t.Context(), s, tampered, domain.LangID); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("user down: %v", err)
	}
	if len(e.store.Events) != 0 {
		t.Fatal("failed analyses were stored")
	}
}

// TC-AI-612, TC-AI-613, TC-AI-614, TC-AI-615: the stored analysis carries the
// score, suggestions, keywords and format issues, and emits the event.
func TestTC_AI_612_AnalysisResult(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.profiles.Set(s.UserID, resume.ProfileSkill{Name: "Svelte", Level: "intermediate"}, resume.ProfileSkill{Name: "Figma", Level: "beginner"})
	id := e.resumes.Add(s.UserID, "cv.docx", resumetest.DOCXType, resumetest.DOCX(resumetest.SampleResume))
	a, err := e.svc.Analyze(t.Context(), s, id, domain.LangEN)
	if err != nil {
		t.Fatal(err)
	}
	if a.ATSScore != a.Breakdown.Total() || a.ATSScore <= 0 || a.ATSScore > 100 {
		t.Fatalf("score %d breakdown %+v", a.ATSScore, a.Breakdown)
	}
	if len(a.Suggestions) == 0 || len(a.Suggestions) > 12 {
		t.Fatalf("suggestions %d", len(a.Suggestions))
	}
	for i, sg := range a.Suggestions {
		if sg.Severity.Rank() > 2 || sg.Message == "" || sg.Suggestion == "" {
			t.Fatalf("suggestion %+v", sg)
		}
		if i > 0 && sg.Severity.Rank() < a.Suggestions[i-1].Severity.Rank() {
			t.Fatalf("suggestions not sorted by severity: %+v", a.Suggestions)
		}
	}
	has := func(list []string, v string) bool {
		for _, x := range list {
			if x == v {
				return true
			}
		}
		return false
	}
	if !has(a.KeywordsFound, "Svelte") || !has(a.KeywordsMissing, "Figma") {
		t.Fatalf("found %v missing %v (profile skills are part of the reference)", a.KeywordsFound, a.KeywordsMissing)
	}
	if a.FormatIssues == nil || a.Language != domain.LangEN || a.RawResponse == "" {
		t.Fatalf("issues %v language %s raw %q", a.FormatIssues, a.Language, a.RawResponse)
	}
	if len(e.store.Events) != 1 {
		t.Fatalf("events %d", len(e.store.Events))
	}
	ev := e.store.Events[0]
	if ev.Subject != resume.SubjectAnalysisCompleted || ev.AggregateID != a.ID {
		t.Fatalf("event %+v", ev)
	}
	ce, err := outbox.NewWriter("ai", nil).Build(ev)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(ce)
	eventschema.RequireValidEvent(t, raw)
	var data map[string]any
	_ = json.Unmarshal(ce.Data, &data)
	if data["ats_score"] != float64(a.ATSScore) || data["resume_id"] != id.String() {
		t.Fatalf("event data %v", data)
	}
}

func TestTC_AI_612_ProfileDownStillAnalyzes(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.profiles.Down = true
	id := e.resumes.Add(s.UserID, "cv.pdf", resumetest.PDFType, resumetest.PDF(resumetest.SampleResume))
	if _, err := e.svc.Analyze(t.Context(), s, id, domain.LangID); err != nil {
		t.Fatal(err)
	}
}

// TC-AI-617: an LLM failure is returned as is and stores nothing.
func TestTC_AI_617_LLMFailureStoresNothing(t *testing.T) {
	for _, want := range []error{domain.ErrLLMUnavailable, domain.ErrLLMFailed} {
		e := newEnv()
		s := seeker()
		id := e.resumes.Add(s.UserID, "cv.pdf", resumetest.PDFType, resumetest.PDF(resumetest.SampleResume))
		e.llm.err = want
		if _, err := e.svc.Analyze(t.Context(), s, id, domain.LangID); !errors.Is(err, want) {
			t.Fatalf("err %v, want %v", err, want)
		}
		if len(e.store.Events) != 0 {
			t.Fatal("stored after an LLM failure")
		}
	}
}

// TC-AI-616: history is scoped to its owner, newest first, paginated and
// filterable by resume.
func TestTC_AI_616_History(t *testing.T) {
	e := newEnv()
	owner, other := seeker(), seeker()
	r1 := e.resumes.Add(owner.UserID, "a.pdf", resumetest.PDFType, resumetest.PDF(resumetest.SampleResume))
	r2 := e.resumes.Add(owner.UserID, "b.docx", resumetest.DOCXType, resumetest.DOCX(resumetest.SampleResume))
	ro := e.resumes.Add(other.UserID, "o.pdf", resumetest.PDFType, resumetest.PDF(resumetest.SampleResume))
	var ids []uuid.UUID
	for _, r := range []uuid.UUID{r1, r2, r1} {
		a, err := e.svc.Analyze(t.Context(), owner, r, domain.LangID)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, a.ID)
	}
	theirs, err := e.svc.Analyze(t.Context(), other, ro, domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.svc.List(t.Context(), owner, nil, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if p.Total != 3 || len(p.Items) != 2 || p.Items[0].ID != ids[2] || p.Items[1].ID != ids[1] || p.Page != 1 || p.PerPage != 2 {
		t.Fatalf("page 1 %+v", p)
	}
	p, err = e.svc.List(t.Context(), owner, &r1, 1, 10)
	if err != nil || p.Total != 2 {
		t.Fatalf("filtered %+v %v", p, err)
	}
	if _, err := e.svc.Get(t.Context(), owner, theirs.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other's analysis: %v", err)
	}
	if got, err := e.svc.Get(t.Context(), owner, ids[0]); err != nil || got.ID != ids[0] {
		t.Fatalf("own analysis %v %v", got.ID, err)
	}
	employer := domain.Actor{UserID: owner.UserID, Role: "employer"}
	if _, err := e.svc.List(t.Context(), employer, nil, 1, 10); !errors.Is(err, domain.ErrRoleNotAllowed) {
		t.Fatalf("employer list: %v", err)
	}
	if _, err := e.svc.Get(t.Context(), employer, ids[0]); !errors.Is(err, domain.ErrRoleNotAllowed) {
		t.Fatalf("employer get: %v", err)
	}
}
