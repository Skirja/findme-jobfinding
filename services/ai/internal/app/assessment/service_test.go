package assessment_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/llm"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/assessment"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/assessment/assessmenttest"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) Add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// countingLLM wraps the stub generator, counts the calls and can fail.
type countingLLM struct {
	gen   *llm.Generator
	err   error
	raw   json.RawMessage
	calls int
	last  domain.Prompt
}

func (f *countingLLM) Generate(ctx context.Context, p domain.Prompt) (json.RawMessage, error) {
	f.calls++
	f.last = p
	if f.err != nil {
		return nil, f.err
	}
	if f.raw != nil {
		return f.raw, nil
	}
	return f.gen.Generate(ctx, p)
}

type env struct {
	svc   *assessment.Service
	users *assessmenttest.Users
	store *assessmenttest.Store
	llm   *countingLLM
	clock *clock
}

var (
	skGo     = domain.SkillInfo{ID: uuid.MustParse("00000000-0000-7000-8000-000000000a01"), Name: "Go", Category: "technical"}
	skExcel  = domain.SkillInfo{ID: uuid.MustParse("00000000-0000-7000-8000-000000000a02"), Name: "excel", Category: "tool"}
	skPublic = domain.SkillInfo{ID: uuid.MustParse("00000000-0000-7000-8000-000000000a03"), Name: "Public Speaking", Category: "soft"}
)

func newEnv() *env { return newEnvWith(llm.Stub{}, nil) }

// newEnvWith builds an env whose generator asks provider; logger nil is
// the default logger.
func newEnvWith(provider llm.Provider, logger *slog.Logger) *env {
	e := &env{
		users: assessmenttest.NewUsers(), store: assessmenttest.NewStore(),
		llm:   &countingLLM{gen: &llm.Generator{Provider: provider, Cache: llm.NewMemoryCache(), ID: "stub", TTL: time.Hour}},
		clock: &clock{t: time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC)},
	}
	e.svc = assessment.New(assessment.DefaultConfig(), assessment.Deps{
		Profiles: e.users, Skills: e.users, Verifier: e.users, LLM: e.llm, Store: e.store, Clock: e.clock.Now, Logger: logger,
	})
	return e
}

func seeker() domain.Actor { return domain.Actor{UserID: uuid.New(), Role: domain.RoleSeeker} }

// prepare lists the seeker's assessments and returns the one of skill.
func (e *env) prepare(t *testing.T, a domain.Actor, skill domain.SkillInfo) assessment.View {
	t.Helper()
	views, err := e.svc.List(t.Context(), a, &skill.ID)
	if err != nil || len(views) != 1 {
		t.Fatalf("list %v %v", views, err)
	}
	return views[0]
}

// answers answers the stub questions of attempt with `correct` right
// answers (the first ones) and the rest wrong.
func answers(attempt, correct int) map[string]int {
	out := map[string]int{}
	for n := 1; n <= domain.AssessmentQuestionCount; n++ {
		right := llm.StubCorrectIndex(attempt, n)
		if n <= correct {
			out["q"+strconv.Itoa(n)] = right
		} else {
			out["q"+strconv.Itoa(n)] = (right + 1) % domain.AssessmentOptionCount
		}
	}
	return out
}

// TC-AI-631: one assessment per profile skill, ordered by skill name, with
// a stable id; skill_id narrows the list; only seekers.
func TestTC_AI_631_ListAssessments(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skPublic, skGo, skExcel)
	views, err := e.svc.List(t.Context(), s, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(views) != 3 || views[0].Skill.Name != "excel" || views[1].Skill.Name != "Go" || views[2].Skill.Name != "Public Speaking" {
		t.Fatalf("order %+v", views)
	}
	for _, v := range views {
		if v.Title != v.Skill.Name || v.MaxAttempts != 3 || v.AttemptsUsed != 0 || v.Passed || v.BestScore != nil || v.ActiveExpiresAt != nil {
			t.Fatalf("new assessment %+v", v)
		}
	}
	again, err := e.svc.List(t.Context(), s, nil)
	if err != nil || again[1].ID != views[1].ID {
		t.Fatalf("ids are not stable: %v %v", again, err)
	}
	if one := e.prepare(t, s, skGo); one.ID != views[1].ID || one.Skill != skGo {
		t.Fatalf("filtered %+v", one)
	}
	missing := uuid.New()
	if v, err := e.svc.List(t.Context(), s, &missing); err != nil || len(v) != 0 {
		t.Fatalf("skill not on the profile: %v %v", v, err)
	}
	if v, err := e.svc.List(t.Context(), seeker(), nil); err != nil || v == nil || len(v) != 0 {
		t.Fatalf("no profile: %v %v", v, err)
	}
	// A skill removed from the profile leaves the list.
	e.users.RemoveSkill(s.UserID, skExcel.ID)
	if v, _ := e.svc.List(t.Context(), s, nil); len(v) != 2 {
		t.Fatalf("after removal %+v", v)
	}
	for _, role := range []string{"employer", "campus", "admin"} {
		if _, err := e.svc.List(t.Context(), domain.Actor{UserID: s.UserID, Role: role}, nil); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("%s: %v", role, err)
		}
	}
	e.users.Fail(domain.ErrUnavailable)
	if _, err := e.svc.List(t.Context(), s, nil); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("User down: %v", err)
	}
}

// TC-AI-631, TC-AI-632, TC-AI-634: every listed assessment carries the
// session length in seconds, the question count and the pass score of the
// configured settings, so the seeker sees them before starting (U4).
func TestTC_AI_632_ListedMetadata(t *testing.T) {
	e := newEnv()
	e.svc = assessment.New(assessment.Config{TimeLimitMinutes: 20, PassScore: 80}, assessment.Deps{
		Profiles: e.users, Skills: e.users, Verifier: e.users, LLM: e.llm, Store: e.store, Clock: e.clock.Now,
	})
	s := seeker()
	e.users.SetSkills(s.UserID, skGo, skExcel)
	views, err := e.svc.List(t.Context(), s, nil)
	if err != nil || len(views) != 2 {
		t.Fatalf("list %v %v", views, err)
	}
	for _, v := range views {
		if v.DurationSeconds != 20*60 || v.QuestionCount != domain.AssessmentQuestionCount || v.PassScore != 80 {
			t.Fatalf("metadata %+v", v)
		}
	}
	// The listed duration is the length of the session a start opens.
	sess, err := e.svc.Start(t.Context(), s, views[0].ID, domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	if got := int(sess.ExpiresAt.Sub(sess.StartedAt).Seconds()); got != views[0].DurationSeconds || len(sess.Questions) != views[0].QuestionCount {
		t.Fatalf("session %ds %d questions, listed %+v", got, len(sess.Questions), views[0])
	}
}

// TC-AI-632: a start generates 10 questions of 4 options in the requested
// language and opens a timed session; a start while it is open returns the
// same session without using an attempt.
func TestTC_AI_632_StartSession(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	v := e.prepare(t, s, skGo)
	sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangEN)
	if err != nil {
		t.Fatal(err)
	}
	if len(sess.Questions) != 10 || sess.AttemptsUsed != 1 || sess.MaxAttempts != 3 || sess.TimeLimitMinutes != 15 ||
		!sess.ExpiresAt.Equal(e.clock.Now().Add(15*time.Minute)) || !sess.StartedAt.Equal(e.clock.Now()) {
		t.Fatalf("session %+v", sess)
	}
	for i, q := range sess.Questions {
		if q.ID != "q"+strconv.Itoa(i+1) || q.Type != "multiple_choice" || len(q.Options) != 4 || !strings.Contains(q.Question, "Go") ||
			!strings.HasPrefix(q.Question, "Attempt 1") {
			t.Fatalf("question %d %+v", i, q)
		}
	}
	if e.llm.last.Name != domain.PromptAssessmentQuestions || !strings.Contains(e.llm.last.User, `"attempt":1`) {
		t.Fatalf("prompt %+v", e.llm.last)
	}

	e.clock.Add(5 * time.Minute)
	again, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
	if err != nil || again.SessionID != sess.SessionID || again.AttemptsUsed != 1 || e.llm.calls != 1 {
		t.Fatalf("reload %+v %v (llm calls %d)", again, err, e.llm.calls)
	}
	if l := e.prepare(t, s, skGo); l.ActiveExpiresAt == nil || !l.ActiveExpiresAt.Equal(sess.ExpiresAt) || l.AttemptsUsed != 1 {
		t.Fatalf("list during the session %+v", l)
	}

	// After the time limit the session is no longer open: a start opens a
	// new one with other questions and uses the next attempt.
	e.clock.Add(11 * time.Minute)
	if l := e.prepare(t, s, skGo); l.ActiveExpiresAt != nil {
		t.Fatalf("expired session still active %+v", l)
	}
	next, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
	if err != nil || next.SessionID == sess.SessionID || next.AttemptsUsed != 2 || !strings.HasPrefix(next.Questions[0].Question, "Percobaan 2") {
		t.Fatalf("second attempt %+v %v", next, err)
	}
}

// TC-AI-632: refusals of a start; an LLM failure uses no attempt.
func TestTC_AI_632_StartRefusals(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	v := e.prepare(t, s, skGo)
	if _, err := e.svc.Start(t.Context(), seeker(), v.ID, domain.LangID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other seeker: %v", err)
	}
	if _, err := e.svc.Start(t.Context(), s, uuid.New(), domain.LangID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, err := e.svc.Start(t.Context(), domain.Actor{UserID: s.UserID, Role: "employer"}, v.ID, domain.LangID); !errors.Is(err, domain.ErrRoleNotAllowed) {
		t.Fatalf("employer: %v", err)
	}
	for _, fail := range []error{domain.ErrLLMUnavailable, domain.ErrLLMFailed} {
		e.llm.err = fail
		if _, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID); !errors.Is(err, fail) {
			t.Fatalf("llm %v: %v", fail, err)
		}
	}
	e.llm.err = nil
	// Malformed generations: too few questions, 3 options, an index out of
	// range, duplicate options.
	q := func(opts string, correct int) string {
		return `{"question":"Q?","options":` + opts + `,"correct_index":` + strconv.Itoa(correct) + `}`
	}
	good := q(`["a","b","c","d"]`, 1)
	for _, bad := range []string{q(`["a","b","c"]`, 0), q(`["a","b","c","d"]`, 4), q(`["a","b","a","d"]`, 0), q(`["a","b","c","d"]`, -1)} {
		e.llm.raw = json.RawMessage(`{"questions":[` + strings.Repeat(good+",", 9) + bad + `]}`)
		if _, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID); !errors.Is(err, domain.ErrLLMFailed) {
			t.Fatalf("malformed %s: %v", bad, err)
		}
	}
	if a := e.store.Assessment(v.ID); a.AttemptsUsed != 0 || a.SessionID != nil {
		t.Fatalf("a failed generation used an attempt: %+v", a)
	}
	// Extra valid questions are cut to 10.
	e.llm.raw = json.RawMessage(`{"questions":[` + strings.Repeat(good+",", 11) + good + `]}`)
	if sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID); err != nil || len(sess.Questions) != 10 || sess.Questions[9].ID != "q10" {
		t.Fatalf("12 questions: %+v %v", sess, err)
	}
}

// TC-AI-633: score = round(100 × correct / 10); an unanswered question is
// wrong; a score at the pass threshold passes.
func TestTC_AI_633_Grading(t *testing.T) {
	for _, tc := range []struct {
		correct, answered int
		score             int
		passed            bool
	}{
		{10, 10, 100, true},
		{7, 10, 70, true},
		{6, 10, 60, false},
		{7, 7, 70, true},
		{3, 5, 30, false},
		{0, 0, 0, false},
	} {
		e := newEnv()
		s := seeker()
		e.users.SetSkills(s.UserID, skGo)
		v := e.prepare(t, s, skGo)
		sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
		if err != nil {
			t.Fatal(err)
		}
		ans := answers(1, tc.correct)
		for n := tc.answered + 1; n <= 10; n++ {
			delete(ans, "q"+strconv.Itoa(n))
		}
		r, err := e.svc.Submit(t.Context(), s, v.ID, sess.SessionID, ans)
		if err != nil {
			t.Fatal(err)
		}
		if r.Score != tc.score || r.Passed != tc.passed || r.CorrectCount != tc.correct || r.QuestionCount != 10 || r.PassScore != 70 ||
			r.BadgeIssued != tc.passed || (r.Badge != nil) != tc.passed || r.AttemptsUsed != 1 || r.MaxAttempts != 3 {
			t.Fatalf("%+v: result %+v", tc, r)
		}
		a := e.store.Assessment(v.ID)
		if a.SessionID != nil || a.Score == nil || *a.Score != tc.score || a.BestScore == nil || *a.BestScore != tc.score || a.Passed != tc.passed {
			t.Fatalf("%+v: stored %+v", tc, a)
		}
	}
}

// TC-AI-633: an unknown question id or an out-of-range option index is a
// field error, and the session stays open.
func TestTC_AI_633_InvalidAnswers(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	v := e.prepare(t, s, skGo)
	sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		ans   map[string]int
		field string
	}{
		{map[string]int{"q11": 0}, "answers.q11"},
		{map[string]int{"q1": 4}, "answers.q1"},
		{map[string]int{"q2": -1}, "answers.q2"},
		{map[string]int{"x": 1}, "answers.x"},
	} {
		_, err := e.svc.Submit(t.Context(), s, v.ID, sess.SessionID, tc.ans)
		var fe *domain.FieldError
		if !errors.As(err, &fe) || fe.Field != tc.field || fe.Code != domain.CodeInvalid {
			t.Fatalf("%v: %v", tc.ans, err)
		}
	}
	if a := e.store.Assessment(v.ID); a.SessionID == nil || *a.SessionID != sess.SessionID {
		t.Fatalf("a rejected submission closed the session: %+v", a)
	}
	if _, err := e.svc.Submit(t.Context(), s, v.ID, uuid.New(), answers(1, 10)); !errors.Is(err, domain.ErrSessionNotActive) {
		t.Fatalf("other session id: %v", err)
	}
	if _, err := e.svc.Submit(t.Context(), seeker(), v.ID, sess.SessionID, answers(1, 10)); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other seeker: %v", err)
	}
	if _, err := e.svc.Submit(t.Context(), domain.Actor{UserID: s.UserID, Role: "campus"}, v.ID, sess.SessionID, answers(1, 10)); !errors.Is(err, domain.ErrRoleNotAllowed) {
		t.Fatalf("campus: %v", err)
	}
}

// TC-AI-634: a pass issues exactly one badge with its event; the session
// and the assessment cannot be used again.
func TestTC_AI_634_BadgeIssuedOnce(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	v := e.prepare(t, s, skGo)
	sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.svc.Submit(t.Context(), s, v.ID, sess.SessionID, answers(1, 8))
	if err != nil {
		t.Fatal(err)
	}
	if !r.Passed || r.Score != 80 || !r.BadgeIssued || r.Badge == nil || r.Badge.Skill != skGo || r.Badge.Score != 80 ||
		r.Badge.AssessmentID != v.ID || !r.Badge.IssuedAt.Equal(e.clock.Now()) {
		t.Fatalf("result %+v badge %+v", r, r.Badge)
	}
	if _, err := e.svc.Submit(t.Context(), s, v.ID, sess.SessionID, answers(1, 10)); !errors.Is(err, domain.ErrSessionNotActive) {
		t.Fatalf("second submit: %v", err)
	}
	if _, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID); !errors.Is(err, domain.ErrAssessmentPassed) {
		t.Fatalf("start after pass: %v", err)
	}
	if b := e.store.Badges(); len(b) != 1 || b[0].ID != r.Badge.ID {
		t.Fatalf("badges %+v", b)
	}
	if l := e.prepare(t, s, skGo); !l.Passed || l.BestScore == nil || *l.BestScore != 80 || l.AttemptsUsed != 1 {
		t.Fatalf("list after pass %+v", l)
	}
	if len(e.store.Events) != 1 {
		t.Fatalf("events %d", len(e.store.Events))
	}
	ev := e.store.Events[0]
	if ev.Subject != assessment.SubjectBadgeIssued || ev.AggregateID != r.Badge.ID {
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
	if data["user_id"] != s.UserID.String() || data["skill_id"] != skGo.ID.String() || data["badge_id"] != r.Badge.ID.String() ||
		data["score"] != float64(80) {
		t.Fatalf("event data %v", data)
	}
}

// TC-AI-634: a failed attempt keeps the best score and issues no badge.
func TestTC_AI_634_FailNoBadge(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	v := e.prepare(t, s, skGo)
	for attempt, correct := range []int{6, 4} {
		sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.svc.Submit(t.Context(), s, v.ID, sess.SessionID, answers(attempt+1, correct)); err != nil {
			t.Fatal(err)
		}
	}
	l := e.prepare(t, s, skGo)
	if l.Passed || l.BestScore == nil || *l.BestScore != 60 || l.AttemptsUsed != 2 || len(e.store.Badges()) != 0 || len(e.store.Events) != 0 {
		t.Fatalf("after two failures %+v", l)
	}
	if len(e.users.VerifyCalls()) != 0 {
		t.Fatal("a failed attempt asked User to verify")
	}
}

// TC-AI-635: after a pass User verifies the skill with the key
// assessment:<id>; NotFound is skill_missing and an outage stays pending
// until the retry settles it.
func TestTC_AI_635_Verification(t *testing.T) {
	pass := func(e *env, s domain.Actor) assessment.Result {
		v := e.prepare(t, s, skGo)
		sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
		if err != nil {
			t.Fatal(err)
		}
		r, err := e.svc.Submit(t.Context(), s, v.ID, sess.SessionID, answers(1, 9))
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	r := pass(e, s)
	calls := e.users.VerifyCalls()
	if !r.SkillVerified || r.Badge.Verification != domain.VerificationVerified || len(calls) != 1 {
		t.Fatalf("verified %+v calls %+v", r, calls)
	}
	if c := calls[0]; c.UserID != s.UserID || c.SkillID != skGo.ID || c.AssessmentID != r.AssessmentID || c.Score != 90 ||
		c.IdempotencyKey != "assessment:"+r.AssessmentID.String() {
		t.Fatalf("call %+v", c)
	}
	if b := e.store.Badges(); b[0].Verification != domain.VerificationVerified {
		t.Fatalf("stored %+v", b)
	}

	// Removed meanwhile: final skill_missing.
	e = newEnv()
	s = seeker()
	e.users.SetSkills(s.UserID, skGo)
	v := e.prepare(t, s, skGo)
	sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	e.users.RemoveSkill(s.UserID, skGo.ID)
	r, err = e.svc.Submit(t.Context(), s, v.ID, sess.SessionID, answers(1, 10))
	if err != nil || r.SkillVerified || !r.BadgeIssued || r.Badge.Verification != domain.VerificationSkillMissing {
		t.Fatalf("skill missing %+v %v", r, err)
	}
	if n, err := e.svc.RetryVerifications(t.Context()); err != nil || n != 0 || len(e.users.VerifyCalls()) != 1 {
		t.Fatalf("skill_missing is retried: %d %v", n, err)
	}

	// User down: pending, then the retry verifies with the same key.
	e = newEnv()
	s = seeker()
	e.users.SetSkills(s.UserID, skGo)
	e.users.FailVerify(domain.ErrUnavailable)
	r = pass(e, s)
	if r.SkillVerified || !r.BadgeIssued || r.Badge.Verification != domain.VerificationPending {
		t.Fatalf("pending %+v", r)
	}
	if n, err := e.svc.RetryVerifications(t.Context()); err != nil || n != 0 {
		t.Fatalf("retry while down %d %v", n, err)
	}
	e.users.FailVerify(nil)
	if n, err := e.svc.RetryVerifications(t.Context()); err != nil || n != 1 {
		t.Fatalf("retry %d %v", n, err)
	}
	calls = e.users.VerifyCalls()
	if len(calls) != 3 || calls[2].IdempotencyKey != calls[0].IdempotencyKey {
		t.Fatalf("calls %+v", calls)
	}
	badges, err := e.svc.Badges(t.Context(), s)
	if err != nil || len(badges) != 1 || badges[0].Verification != domain.VerificationVerified {
		t.Fatalf("badges %+v %v", badges, err)
	}
	if n, _ := e.svc.RetryVerifications(t.Context()); n != 0 || len(e.users.VerifyCalls()) != 3 {
		t.Fatal("a verified badge is retried")
	}
}

// TC-AI-636: at most 3 attempts; a passed assessment cannot start again.
func TestTC_AI_636_MaxAttempts(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	v := e.prepare(t, s, skGo)
	for attempt := 1; attempt <= 3; attempt++ {
		sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
		if err != nil || sess.AttemptsUsed != attempt {
			t.Fatalf("attempt %d: %+v %v", attempt, sess, err)
		}
		r, err := e.svc.Submit(t.Context(), s, v.ID, sess.SessionID, answers(attempt, 5))
		if err != nil || r.AttemptsUsed != attempt {
			t.Fatalf("submit %d: %+v %v", attempt, r, err)
		}
	}
	calls := e.llm.calls
	if _, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID); !errors.Is(err, domain.ErrMaxAttempts) {
		t.Fatalf("fourth start: %v", err)
	}
	if e.llm.calls != calls {
		t.Fatal("a refused start called the LLM")
	}
	if a := e.store.Assessment(v.ID); a.AttemptsUsed != 3 {
		t.Fatalf("attempts %d", a.AttemptsUsed)
	}
}

// TC-AI-636: a submission after the time limit plus 30 s is refused and
// closes the session without a score (the attempt stays used); within the
// grace it is graded.
func TestTC_AI_636_TimeLimit(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	v := e.prepare(t, s, skGo)
	sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	e.clock.Add(15*time.Minute + 31*time.Second)
	if _, err := e.svc.Submit(t.Context(), s, v.ID, sess.SessionID, answers(1, 10)); !errors.Is(err, domain.ErrTimeExpired) {
		t.Fatalf("late submit: %v", err)
	}
	a := e.store.Assessment(v.ID)
	if a.SessionID != nil || a.Score != nil || a.AttemptsUsed != 1 || a.CompletedAt == nil || len(e.store.Badges()) != 0 {
		t.Fatalf("after expiry %+v", a)
	}
	if _, err := e.svc.Submit(t.Context(), s, v.ID, sess.SessionID, answers(1, 10)); !errors.Is(err, domain.ErrSessionNotActive) {
		t.Fatalf("submit after expiry: %v", err)
	}

	next, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
	if err != nil || next.AttemptsUsed != 2 {
		t.Fatalf("next %+v %v", next, err)
	}
	e.clock.Add(15*time.Minute + 29*time.Second)
	r, err := e.svc.Submit(t.Context(), s, v.ID, next.SessionID, answers(2, 10))
	if err != nil || r.Score != 100 || !r.Passed {
		t.Fatalf("submit within the grace %+v %v", r, err)
	}
}

// TC-AI-637: the badges list is the caller's, newest first, with skill
// names; another seeker sees none.
func TestTC_AI_637_ListBadges(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skGo, skExcel)
	for _, sk := range []domain.SkillInfo{skGo, skExcel} {
		v := e.prepare(t, s, sk)
		sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.svc.Submit(t.Context(), s, v.ID, sess.SessionID, answers(1, 10)); err != nil {
			t.Fatal(err)
		}
		e.clock.Add(time.Hour)
	}
	badges, err := e.svc.Badges(t.Context(), s)
	if err != nil || len(badges) != 2 || badges[0].Skill != skExcel || badges[1].Skill != skGo || badges[0].Score != 100 {
		t.Fatalf("badges %+v %v", badges, err)
	}
	if b, err := e.svc.Badges(t.Context(), seeker()); err != nil || b == nil || len(b) != 0 {
		t.Fatalf("other seeker %v %v", b, err)
	}
	if _, err := e.svc.Badges(t.Context(), domain.Actor{UserID: s.UserID, Role: "admin"}); !errors.Is(err, domain.ErrRoleNotAllowed) {
		t.Fatalf("admin: %v", err)
	}
	e.users.Fail(domain.ErrUnavailable)
	if _, err := e.svc.Badges(t.Context(), s); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("User down: %v", err)
	}
}
