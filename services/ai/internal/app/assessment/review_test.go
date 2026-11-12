package assessment_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/llm"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/assessment"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// scriptedProvider returns its answers in order, then answers as the stub;
// it records every prompt and retry note.
type scriptedProvider struct {
	mu      sync.Mutex
	answers []string
	prompts []domain.Prompt
	notes   []string
}

func (p *scriptedProvider) Complete(ctx context.Context, pr domain.Prompt, note string) (string, error) {
	p.mu.Lock()
	p.prompts = append(p.prompts, pr)
	p.notes = append(p.notes, note)
	ans := ""
	if len(p.answers) > 0 {
		ans, p.answers = p.answers[0], p.answers[1:]
	}
	p.mu.Unlock()
	if ans != "" {
		return ans, nil
	}
	return llm.Stub{}.Complete(ctx, pr, note)
}

func (p *scriptedProvider) calls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.prompts)
}

func (p *scriptedProvider) prompt(i int) domain.Prompt {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.prompts[i]
}

func (p *scriptedProvider) note(i int) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.notes[i]
}

// questionSet is a schema-valid answer of nine good questions and the
// given tenth one.
func questionSet(tenth string) string {
	var qs []string
	for n := 1; n <= 9; n++ {
		qs = append(qs, `{"question":"Q`+strconv.Itoa(n)+`?","options":["a","b","c","d"],"correct_index":1}`)
	}
	return `{"questions":[` + strings.Join(append(qs, tenth), ",") + `]}`
}

// threeOptions has 3 options: schema-valid, rejected by the check.
var threeOptions = questionSet(`{"question":"Q10?","options":["a","b","c"],"correct_index":0}`)

// TC-AI-632: a schema-valid question set that the question validation
// rejects (here 3 options) is retried once with a note naming the problem.
func TestTC_AI_632_InvalidQuestionSetRetried(t *testing.T) {
	p := &scriptedProvider{answers: []string{threeOptions}}
	e := newEnvWith(p, nil)
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	v := e.prepare(t, s, skGo)
	sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangEN)
	if err != nil || len(sess.Questions) != 10 || !strings.HasPrefix(sess.Questions[0].Question, "Attempt 1") {
		t.Fatalf("start %+v %v", sess, err)
	}
	if p.calls() != 2 || p.note(0) != "" || !strings.Contains(p.note(1), "question 10") || !strings.Contains(p.note(1), "3 options") {
		t.Fatalf("calls %d notes %q / %q", p.calls(), p.note(0), p.note(1))
	}
}

// TC-AI-632: a question set still invalid after the retry is a 502 that
// uses no attempt and is not cached: the next start generates again
// instead of failing for the 24 h cache lifetime.
func TestTC_AI_632_InvalidQuestionSetNotCached(t *testing.T) {
	outOfRange := questionSet(`{"question":"Q10?","options":["a","b","c","d"],"correct_index":4}`)
	p := &scriptedProvider{answers: []string{threeOptions, outOfRange}}
	e := newEnvWith(p, nil)
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	v := e.prepare(t, s, skGo)
	if _, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID); !errors.Is(err, domain.ErrLLMFailed) || p.calls() != 2 {
		t.Fatalf("start %v calls %d", err, p.calls())
	}
	if a := e.store.Assessment(v.ID); a.AttemptsUsed != 0 || a.SessionID != nil {
		t.Fatalf("a failed generation used an attempt: %+v", a)
	}
	sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
	if err != nil || p.calls() != 3 || sess.AttemptsUsed != 1 || len(sess.Questions) != 10 {
		t.Fatalf("second start %+v %v calls %d", sess, err, p.calls())
	}
	r, err := e.svc.Submit(t.Context(), s, v.ID, sess.SessionID, answers(1, 10))
	if err != nil || r.Score != 100 {
		t.Fatalf("stub answer key %+v %v", r, err)
	}
}

// TC-AI-632: the prompt carries the assessment id, so two seekers of the
// same skill and attempt get separate generations (cache keys and answer
// keys), while the same assessment and attempt hits the cache again.
func TestTC_AI_632_QuestionsPerAssessment(t *testing.T) {
	p := &scriptedProvider{}
	e := newEnvWith(p, nil)
	a, b := seeker(), seeker()
	var ids []uuid.UUID
	for _, s := range []domain.Actor{a, b} {
		e.users.SetSkills(s.UserID, skGo)
		v := e.prepare(t, s, skGo)
		ids = append(ids, v.ID)
		if _, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID); err != nil {
			t.Fatal(err)
		}
	}
	if p.calls() != 2 {
		t.Fatalf("two seekers share one generation: %d provider calls", p.calls())
	}
	first, second := p.prompt(0), p.prompt(1)
	if first.User == second.User {
		t.Fatalf("same prompt for two assessments: %s", first.User)
	}
	for i, pr := range []domain.Prompt{first, second} {
		var in map[string]any
		if err := json.Unmarshal([]byte(pr.User), &in); err != nil {
			t.Fatal(err)
		}
		if in["assessment_id"] != ids[i].String() || in["skill"] != "Go" || in["attempt"] != float64(1) || pr.Check == nil {
			t.Fatalf("prompt %d input %v", i, in)
		}
	}
	// A retry of the same assessment and attempt reuses the cached answer.
	if _, err := e.llm.gen.Generate(t.Context(), first); err != nil || p.calls() != 2 {
		t.Fatalf("same attempt not cached: %v calls %d", err, p.calls())
	}
}

// TC-AI-632: remaining_seconds is the time left until expires_at at the
// server time of the response, rounded up: the full time limit on a fresh
// start, less on a resumed session.
func TestTC_AI_632_RemainingSeconds(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	v := e.prepare(t, s, skGo)
	sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
	if err != nil || sess.RemainingSeconds != 15*60 {
		t.Fatalf("fresh start %d %v", sess.RemainingSeconds, err)
	}
	e.clock.Add(5 * time.Minute)
	resumed, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
	if err != nil || resumed.SessionID != sess.SessionID || resumed.RemainingSeconds != 10*60 || !resumed.ExpiresAt.Equal(sess.ExpiresAt) {
		t.Fatalf("resumed %+v %v", resumed, err)
	}
	e.clock.Add(9*time.Minute + 59*time.Second + 500*time.Millisecond)
	last, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
	if err != nil || last.SessionID != sess.SessionID || last.RemainingSeconds != 1 {
		t.Fatalf("half a second left %+v %v", last, err)
	}
}

// pass starts and passes the seeker's Go assessment.
func (e *env) pass(t *testing.T, s domain.Actor) assessment.Result {
	t.Helper()
	v := e.prepare(t, s, skGo)
	sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.svc.Submit(t.Context(), s, v.ID, sess.SessionID, answers(1, 10))
	if err != nil || !r.Passed {
		t.Fatalf("pass %+v %v", r, err)
	}
	return r
}

// errorRecords counts the error-level log records written to buf.
func errorRecords(t *testing.T, buf *bytes.Buffer) int {
	t.Helper()
	n := 0
	for line := range strings.SplitSeq(strings.TrimSpace(buf.String()), "\n") {
		if line == "" {
			continue
		}
		var rec map[string]any
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		if rec["level"] == "ERROR" {
			n++
		}
	}
	return n
}

// TC-AI-635: a permanent refusal by User (domain.ErrVerificationRejected)
// is the final status failed, logged at error level once and never
// retried; skill_verified stays false.
func TestTC_AI_635_RejectedVerificationFinal(t *testing.T) {
	var buf bytes.Buffer
	var mu sync.Mutex
	e := newEnvWith(llm.Stub{}, slog.New(slog.NewJSONHandler(&lockedWriter{mu: &mu, w: &buf}, nil)))
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	e.users.FailVerify(fmt.Errorf("%w: rpc error: code = AlreadyExists", domain.ErrVerificationRejected))
	r := e.pass(t, s)
	if r.SkillVerified || !r.BadgeIssued || r.Badge.Verification != domain.VerificationFailed {
		t.Fatalf("result %+v badge %+v", r, r.Badge)
	}
	if b := e.store.Badges(); len(b) != 1 || b[0].Verification != domain.VerificationFailed {
		t.Fatalf("stored %+v", b)
	}
	if n, err := e.svc.RetryVerifications(t.Context()); err != nil || n != 0 || len(e.users.VerifyCalls()) != 1 {
		t.Fatalf("a failed badge is retried: %d %v calls %d", n, err, len(e.users.VerifyCalls()))
	}
	// A failed badge is final: listing does not ask User again either.
	if l := e.prepare(t, s, skGo); !l.Passed || len(e.users.VerifyCalls()) != 1 {
		t.Fatalf("listed %+v calls %d", l, len(e.users.VerifyCalls()))
	}
	mu.Lock()
	defer mu.Unlock()
	if n := errorRecords(t, &buf); n != 1 {
		t.Fatalf("error records %d, want 1: %s", n, buf.String())
	}
	if e.users.SkillVerified(s.UserID, skGo.ID) {
		t.Fatal("a rejected verification verified the skill")
	}
}

type lockedWriter struct {
	mu *sync.Mutex
	w  *bytes.Buffer
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

// TC-AI-635: after a pass the seeker removes and re-adds the skill, which
// clears its verification in User; the next listing hands the badge back to
// the verification worker (pending) without calling User, the worker
// verifies it again with the same key, and later listings do nothing.
func TestTC_AI_635_ReverifyAfterSkillReAdded(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	r := e.pass(t, s)
	if !r.SkillVerified || !e.users.SkillVerified(s.UserID, skGo.ID) || len(e.users.VerifyCalls()) != 1 {
		t.Fatalf("first verification %+v", r)
	}
	e.prepare(t, s, skGo)
	if n := len(e.users.VerifyCalls()); n != 1 {
		t.Fatalf("a verified skill is verified again: %d calls", n)
	}
	e.users.RemoveSkill(s.UserID, skGo.ID)
	if v, err := e.svc.List(t.Context(), s, nil); err != nil || len(v) != 0 || len(e.users.VerifyCalls()) != 1 {
		t.Fatalf("removed skill listed %v %v", v, err)
	}
	e.users.AddSkill(s.UserID, skGo)
	l := e.prepare(t, s, skGo)
	if !l.Passed || l.ID != r.AssessmentID || len(e.users.VerifyCalls()) != 1 {
		t.Fatalf("listing called User: %+v calls %d", l, len(e.users.VerifyCalls()))
	}
	if b := e.store.Badges(); b[0].Verification != domain.VerificationPending {
		t.Fatalf("badge not handed to the worker %+v", b[0])
	}
	if n, err := e.svc.RetryVerifications(t.Context()); err != nil || n != 1 {
		t.Fatalf("retry %d %v", n, err)
	}
	calls := e.users.VerifyCalls()
	if len(calls) != 2 || calls[1].IdempotencyKey != "assessment:"+r.AssessmentID.String() ||
		calls[1].IdempotencyKey != calls[0].IdempotencyKey || calls[1].Score != 100 || calls[1].SkillID != skGo.ID {
		t.Fatalf("calls %+v", calls)
	}
	if !e.users.SkillVerified(s.UserID, skGo.ID) {
		t.Fatal("the re-added skill is not verified again")
	}
	if b := e.store.Badges(); b[0].Verification != domain.VerificationVerified {
		t.Fatalf("badge %+v", b[0])
	}
	e.prepare(t, s, skGo)
	if n, err := e.svc.RetryVerifications(t.Context()); err != nil || n != 0 || len(e.users.VerifyCalls()) != 2 {
		t.Fatalf("verified again after it settled: %d %v calls %d", n, err, len(e.users.VerifyCalls()))
	}
}

// TC-AI-635: a badge that ended as skill_missing (the skill was removed
// before the grade) is verified once the skill is back on the profile.
func TestTC_AI_635_ReverifySkillMissing(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	v := e.prepare(t, s, skGo)
	sess, err := e.svc.Start(t.Context(), s, v.ID, domain.LangID)
	if err != nil {
		t.Fatal(err)
	}
	e.users.RemoveSkill(s.UserID, skGo.ID)
	r, err := e.svc.Submit(t.Context(), s, v.ID, sess.SessionID, answers(1, 10))
	if err != nil || r.Badge.Verification != domain.VerificationSkillMissing {
		t.Fatalf("skill missing %+v %v", r, err)
	}
	e.users.AddSkill(s.UserID, skGo)
	e.prepare(t, s, skGo)
	if b := e.store.Badges(); b[0].Verification != domain.VerificationPending || len(e.users.VerifyCalls()) != 1 {
		t.Fatalf("badge %+v calls %d", b[0], len(e.users.VerifyCalls()))
	}
	if n, err := e.svc.RetryVerifications(t.Context()); err != nil || n != 1 {
		t.Fatalf("retry %d %v", n, err)
	}
	if calls := e.users.VerifyCalls(); len(calls) != 2 || calls[1].IdempotencyKey != "assessment:"+v.ID.String() {
		t.Fatalf("calls %+v", calls)
	}
	if b := e.store.Badges(); b[0].Verification != domain.VerificationVerified || !e.users.SkillVerified(s.UserID, skGo.ID) {
		t.Fatalf("badge %+v", b[0])
	}
}

// TC-AI-635: a failing badge read only logs and the list is still
// returned; a transient failure of the worker keeps the badge pending until
// a later run settles it, and listing never calls User.
func TestTC_AI_635_ReverifyFailuresKeepListing(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skGo, skExcel)
	r := e.pass(t, s)
	e.users.RemoveSkill(s.UserID, skGo.ID)
	e.users.AddSkill(s.UserID, skGo)

	e.store.FailBadgeRead = errors.New("db down")
	views, err := e.svc.List(t.Context(), s, nil)
	if err != nil || len(views) != 2 || len(e.users.VerifyCalls()) != 1 {
		t.Fatalf("badge read failure %v %v calls %d", views, err, len(e.users.VerifyCalls()))
	}
	if b := e.store.Badges(); b[0].Verification != domain.VerificationVerified {
		t.Fatalf("badge changed without a read %+v", b[0])
	}
	e.store.FailBadgeRead = nil

	views, err = e.svc.List(t.Context(), s, nil)
	if err != nil || len(views) != 2 || len(e.users.VerifyCalls()) != 1 {
		t.Fatalf("list %v %v calls %d", views, err, len(e.users.VerifyCalls()))
	}
	if b := e.store.Badges(); b[0].Verification != domain.VerificationPending {
		t.Fatalf("badge not pending %+v", b[0])
	}
	e.users.FailVerify(domain.ErrUnavailable)
	if n, err := e.svc.RetryVerifications(t.Context()); err != nil || n != 0 || len(e.users.VerifyCalls()) != 2 {
		t.Fatalf("User down retry %d %v calls %d", n, err, len(e.users.VerifyCalls()))
	}
	if b := e.store.Badges(); b[0].Verification != domain.VerificationPending {
		t.Fatalf("badge not kept pending %+v", b[0])
	}
	// Pending belongs to the worker: listing does not call User.
	if _, err := e.svc.List(t.Context(), s, nil); err != nil || len(e.users.VerifyCalls()) != 2 {
		t.Fatalf("pending re-verified on list: %v calls %d", err, len(e.users.VerifyCalls()))
	}
	e.users.FailVerify(nil)
	if n, err := e.svc.RetryVerifications(t.Context()); err != nil || n != 1 {
		t.Fatalf("retry %d %v", n, err)
	}
	calls := e.users.VerifyCalls()
	if len(calls) != 3 || calls[2].IdempotencyKey != "assessment:"+r.AssessmentID.String() || !e.users.SkillVerified(s.UserID, skGo.ID) {
		t.Fatalf("calls %+v", calls)
	}
}

// TC-AI-635: a cancelled list request still hands the badge to the worker.
func TestTC_AI_635_ReverifyOutlivesCancel(t *testing.T) {
	e := newEnv()
	s := seeker()
	e.users.SetSkills(s.UserID, skGo)
	e.pass(t, s)
	e.users.RemoveSkill(s.UserID, skGo.ID)
	e.users.AddSkill(s.UserID, skGo)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := e.svc.List(ctx, s, &skGo.ID); err != nil {
		t.Fatal(err)
	}
	if b := e.store.Badges(); b[0].Verification != domain.VerificationPending {
		t.Fatalf("badge %+v", b[0])
	}
}
