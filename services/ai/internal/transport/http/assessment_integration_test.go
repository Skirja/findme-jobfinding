//go:build integration

package httptransport_test

import (
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/llm"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

const assessments = "/api/v1/ai/assessments"

var (
	skillGo     = domain.SkillInfo{ID: uuid.MustParse("00000000-0000-7000-8000-000000000b01"), Name: "Go", Category: "technical"}
	skillDesign = domain.SkillInfo{ID: uuid.MustParse("00000000-0000-7000-8000-000000000b02"), Name: "Canva", Category: "tool"}
)

// stubAnswers answers the stub questions of attempt with `correct` right
// answers and the rest wrong.
func stubAnswers(attempt, correct int) map[string]int {
	out := map[string]int{}
	for n := 1; n <= domain.AssessmentQuestionCount; n++ {
		right := llm.StubCorrectIndex(attempt, n)
		if n > correct {
			right = (right + 1) % domain.AssessmentOptionCount
		}
		out["q"+strconv.Itoa(n)] = right
	}
	return out
}

// assessmentOf lists the seeker's assessment of skill.
func (e *env) assessmentOf(t *testing.T, tok string, skill domain.SkillInfo) map[string]any {
	t.Helper()
	r := e.do(t, "GET", assessments+"?skill_id="+skill.ID.String(), tok, nil)
	if r.Code != 200 || len(list(r)) != 1 {
		t.Fatalf("list %d %v", r.Code, r.Body)
	}
	return list(r)[0].(map[string]any)
}

func (e *env) start(t *testing.T, tok, id string, hdr ...string) result {
	t.Helper()
	return e.do(t, "POST", assessments+"/"+id+"/start", tok, nil, hdr...)
}

func (e *env) submit(t *testing.T, tok, id string, session any, answers map[string]int) result {
	t.Helper()
	return e.do(t, "POST", assessments+"/"+id+"/submit", tok, map[string]any{"session_id": session, "answers": answers})
}

// TC-AI-631: the list has one assessment per profile skill, ordered by
// skill name, with the contract fields; access control.
func TestTC_AI_631_ListAssessmentsAPI(t *testing.T) {
	e := newEnv(t)
	owner := uuid.New()
	e.users.SetSkills(owner, skillGo, skillDesign)
	tok := e.token(t, owner, "seeker")
	r := e.do(t, "GET", assessments, tok, nil)
	if r.Code != 200 || len(list(r)) != 2 {
		t.Fatalf("list %d %v", r.Code, r.Body)
	}
	first := list(r)[0].(map[string]any)
	skill := first["skill"].(map[string]any)
	if skill["name"] != "Canva" || skill["category"] != "tool" || skill["id"] != skillDesign.ID.String() || first["title"] != "Canva" ||
		first["max_attempts"] != float64(3) || first["attempts_used"] != float64(0) || first["passed"] != false {
		t.Fatalf("assessment %v", first)
	}
	// U4: the metadata shown before a start (default settings).
	if first["duration_seconds"] != float64(15*60) || first["question_count"] != float64(domain.AssessmentQuestionCount) || first["pass_score"] != float64(70) {
		t.Fatalf("metadata %v", first)
	}
	for _, k := range []string{"best_score", "active_session_expires_at", "active_session_remaining_seconds"} {
		if v, ok := first[k]; !ok || v != nil {
			t.Fatalf("%s must be null: %v", k, first)
		}
	}
	var n int
	if err := e.pool.QueryRow(t.Context(), `SELECT count(*) FROM ai.skill_assessments WHERE user_id = $1`, owner).Scan(&n); err != nil || n != 2 {
		t.Fatalf("rows %d %v", n, err)
	}
	if again := e.do(t, "GET", assessments, tok, nil); list(again)[0].(map[string]any)["id"] != first["id"] {
		t.Fatal("ids are not stable")
	}
	if one := e.assessmentOf(t, tok, skillGo); one["title"] != "Go" {
		t.Fatalf("filtered %v", one)
	}
	if r := e.do(t, "GET", assessments+"?skill_id="+uuid.NewString(), tok, nil); r.Code != 200 || len(list(r)) != 0 {
		t.Fatalf("unknown skill %d %v", r.Code, r.Body)
	}
	if r := e.do(t, "GET", assessments+"?skill_id=nope", tok, nil); r.Code != 400 && r.Code != 422 {
		t.Fatalf("malformed skill_id %d %v", r.Code, r.Body)
	}
	want(t, e.do(t, "GET", assessments, "", nil), 401, "UNAUTHORIZED")
	want(t, e.do(t, "GET", "/api/v1/ai/badges", "", nil), 401, "UNAUTHORIZED")
	for _, role := range []string{"employer", "campus", "admin"} {
		rt := e.token(t, owner, role)
		want(t, e.do(t, "GET", assessments, rt, nil), 403, "ROLE_NOT_ALLOWED")
		want(t, e.do(t, "GET", "/api/v1/ai/badges", rt, nil), 403, "ROLE_NOT_ALLOWED")
		want(t, e.start(t, rt, first["id"].(string)), 403, "ROLE_NOT_ALLOWED")
		want(t, e.submit(t, rt, first["id"].(string), uuid.New(), map[string]int{}), 403, "ROLE_NOT_ALLOWED")
	}
	e.users.Fail(domain.ErrUnavailable)
	r = e.do(t, "GET", assessments, tok, nil)
	want(t, r, 503, "SERVICE_UNAVAILABLE")
	if r.Header.Get("Retry-After") == "" {
		t.Fatal("503 without Retry-After")
	}
}

// TC-AI-632–TC-AI-635, TC-AI-637: start (no correct answers in the
// response, a reload keeps the session), a refused submission, a passing
// submission that stores one badge, its event and the verification, then
// the badges list.
func TestTC_AI_634_AssessmentFlow(t *testing.T) {
	e := newEnv(t)
	owner, other := uuid.New(), uuid.New()
	e.users.SetSkills(owner, skillGo)
	tok, otherTok := e.token(t, owner, "seeker"), e.token(t, other, "seeker")
	id := e.assessmentOf(t, tok, skillGo)["id"].(string)

	want(t, e.start(t, otherTok, id), 404, "NOT_FOUND")
	want(t, e.start(t, tok, uuid.NewString()), 404, "NOT_FOUND")
	r := e.start(t, tok, id, "Accept-Language", "en")
	if r.Code != 200 {
		t.Fatalf("start %d %v", r.Code, r.Body)
	}
	sess := data(r)
	qs, _ := sess["questions"].([]any)
	if len(qs) != 10 || sess["assessment_id"] != id || sess["time_limit_minutes"] != float64(15) || sess["attempts_used"] != float64(1) ||
		sess["max_attempts"] != float64(3) {
		t.Fatalf("session %v", sess)
	}
	for _, q := range qs {
		qm := q.(map[string]any)
		if _, leak := qm["correct_index"]; leak || qm["type"] != "multiple_choice" || len(qm["options"].([]any)) != 4 {
			t.Fatalf("question %v", qm)
		}
	}
	started, _ := time.Parse(time.RFC3339, sess["started_at"].(string))
	expires, _ := time.Parse(time.RFC3339, sess["expires_at"].(string))
	if expires.Sub(started) != 15*time.Minute {
		t.Fatalf("expires %v started %v", expires, started)
	}
	reload := e.start(t, tok, id)
	if reload.Code != 200 || data(reload)["session_id"] != sess["session_id"] || data(reload)["attempts_used"] != float64(1) {
		t.Fatalf("reload %d %v", reload.Code, reload.Body)
	}
	if a := e.assessmentOf(t, tok, skillGo); a["active_session_expires_at"] == nil || a["attempts_used"] != float64(1) {
		t.Fatalf("listed during the session %v", a)
	} else if left, ok := a["active_session_remaining_seconds"].(float64); !ok || left <= 0 || left > 900 {
		t.Fatalf("remaining seconds while open %v", a)
	}

	bad := e.submit(t, tok, id, sess["session_id"], map[string]int{"q11": 0})
	want(t, bad, 422, "VALIDATION_FAILED")
	if firstField(bad) != "answers.q11:invalid" {
		t.Fatalf("errors %v", bad.Body["errors"])
	}
	want(t, e.submit(t, tok, id, sess["session_id"], map[string]int{"q1": 4}), 422, "VALIDATION_FAILED")
	want(t, e.submit(t, tok, id, sess["session_id"], map[string]int{"q1": -1}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, "POST", assessments+"/"+id+"/submit", tok, map[string]any{"answers": map[string]int{}}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, "POST", assessments+"/"+id+"/submit", tok, `{"session_id":`), 400, "INVALID_REQUEST")
	want(t, e.submit(t, tok, id, uuid.New(), stubAnswers(1, 10)), 409, "SESSION_NOT_ACTIVE")
	want(t, e.submit(t, otherTok, id, sess["session_id"], stubAnswers(1, 10)), 404, "NOT_FOUND")

	res := e.submit(t, tok, id, sess["session_id"], stubAnswers(1, 7))
	if res.Code != 200 {
		t.Fatalf("submit %d %v", res.Code, res.Body)
	}
	out := data(res)
	badge, _ := out["badge"].(map[string]any)
	if out["score"] != float64(70) || out["passed"] != true || out["pass_score"] != float64(70) || out["correct_count"] != float64(7) ||
		out["question_count"] != float64(10) || out["badge_issued"] != true || out["skill_verified"] != true || badge == nil ||
		badge["assessment_id"] != id || badge["score"] != float64(70) || badge["skill_verified"] != true {
		t.Fatalf("result %v", out)
	}
	if s := badge["skill"].(map[string]any); s["name"] != "Go" || s["category"] != "technical" {
		t.Fatalf("badge skill %v", s)
	}
	var (
		badges, events int
		status         string
		best           *int
	)
	if err := e.pool.QueryRow(t.Context(), `SELECT count(*), max(verification_status) FROM ai.skill_badges WHERE assessment_id = $1`, id).Scan(&badges, &status); err != nil ||
		badges != 1 || status != "verified" {
		t.Fatalf("badges %d %q %v", badges, status, err)
	}
	if err := e.pool.QueryRow(t.Context(), `SELECT count(*) FROM ai.outbox_events WHERE subject = 'findme.skill.badge_issued.v1' AND aggregate_id = $1`,
		badge["id"]).Scan(&events); err != nil || events != 1 {
		t.Fatalf("outbox %d %v", events, err)
	}
	if err := e.pool.QueryRow(t.Context(), `SELECT best_score FROM ai.skill_assessments WHERE id = $1`, id).Scan(&best); err != nil || best == nil || *best != 70 {
		t.Fatalf("best score %v %v", best, err)
	}
	if calls := e.users.VerifyCalls(); len(calls) != 1 || calls[0].IdempotencyKey != "assessment:"+id || calls[0].Score != 70 {
		t.Fatalf("verification %+v", calls)
	}

	want(t, e.submit(t, tok, id, sess["session_id"], stubAnswers(1, 10)), 409, "SESSION_NOT_ACTIVE")
	want(t, e.start(t, tok, id), 409, "ASSESSMENT_ALREADY_PASSED")
	if a := e.assessmentOf(t, tok, skillGo); a["passed"] != true || a["best_score"] != float64(70) || a["active_session_expires_at"] != nil {
		t.Fatalf("listed after the pass %v", a)
	}

	l := e.do(t, "GET", "/api/v1/ai/badges", tok, nil)
	if l.Code != 200 || len(list(l)) != 1 || list(l)[0].(map[string]any)["id"] != badge["id"] {
		t.Fatalf("badges %d %v", l.Code, l.Body)
	}
	if l := e.do(t, "GET", "/api/v1/ai/badges", otherTok, nil); l.Code != 200 || len(list(l)) != 0 {
		t.Fatalf("other's badges %v", l.Body)
	}
	e.users.Fail(domain.ErrUnavailable)
	want(t, e.do(t, "GET", "/api/v1/ai/badges", tok, nil), 503, "SERVICE_UNAVAILABLE")
}

// TC-AI-636: three attempts at most, a late submission closes the session
// without a score, and an LLM failure uses no attempt.
func TestTC_AI_636_AttemptsAndTimeLimit(t *testing.T) {
	e := newEnv(t)
	owner := uuid.New()
	e.users.SetSkills(owner, skillGo)
	tok := e.token(t, owner, "seeker")
	id := e.assessmentOf(t, tok, skillGo)["id"].(string)

	for _, fail := range []struct {
		err    error
		status int
		code   string
	}{{domain.ErrLLMUnavailable, 503, "SERVICE_UNAVAILABLE"}, {domain.ErrLLMFailed, 502, "AI_SERVICE_ERROR"}} {
		e.llm.set(fail.err)
		want(t, e.start(t, tok, id), fail.status, fail.code)
	}
	e.llm.set(nil)
	if a := e.assessmentOf(t, tok, skillGo); a["attempts_used"] != float64(0) {
		t.Fatalf("a failed generation used an attempt: %v", a)
	}

	// Attempt 1: too late.
	s1 := data(e.start(t, tok, id))
	if _, err := e.pool.Exec(t.Context(), `UPDATE ai.skill_assessments SET expires_at = now() - interval '31 seconds' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	want(t, e.submit(t, tok, id, s1["session_id"], stubAnswers(1, 10)), 409, "ASSESSMENT_TIME_EXPIRED")
	var (
		session *uuid.UUID
		score   *int
		used    int
	)
	if err := e.pool.QueryRow(t.Context(), `SELECT session_id, score, attempts_used FROM ai.skill_assessments WHERE id = $1`, id).Scan(&session, &score, &used); err != nil ||
		session != nil || score != nil || used != 1 {
		t.Fatalf("after expiry session %v score %v used %d %v", session, score, used, err)
	}
	want(t, e.submit(t, tok, id, s1["session_id"], stubAnswers(1, 10)), 409, "SESSION_NOT_ACTIVE")

	// Attempts 2 and 3: within the grace, failed.
	for attempt := 2; attempt <= 3; attempt++ {
		s := data(e.start(t, tok, id))
		if s["attempts_used"] != float64(attempt) {
			t.Fatalf("attempt %d session %v", attempt, s)
		}
		if _, err := e.pool.Exec(t.Context(), `UPDATE ai.skill_assessments SET expires_at = now() - interval '20 seconds' WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
		r := e.submit(t, tok, id, s["session_id"], stubAnswers(attempt, 6))
		if r.Code != 200 || data(r)["passed"] != false || data(r)["badge"] != nil || data(r)["badge_issued"] != false ||
			data(r)["attempts_used"] != float64(attempt) {
			t.Fatalf("attempt %d submit %d %v", attempt, r.Code, r.Body)
		}
	}
	want(t, e.start(t, tok, id), 409, "MAX_ATTEMPTS_REACHED")
	if a := e.assessmentOf(t, tok, skillGo); a["attempts_used"] != float64(3) || a["best_score"] != float64(60) || a["passed"] != false {
		t.Fatalf("after three attempts %v", a)
	}
}

// TC-AI-635: when User cannot verify, the badge stays pending and the
// retry verifies it; a skill removed meanwhile is skill_missing.
func TestTC_AI_635_VerificationRetry(t *testing.T) {
	e := newEnv(t)
	owner := uuid.New()
	e.users.SetSkills(owner, skillGo, skillDesign)
	tok := e.token(t, owner, "seeker")

	e.users.FailVerify(domain.ErrUnavailable)
	goID := e.assessmentOf(t, tok, skillGo)["id"].(string)
	s := data(e.start(t, tok, goID))
	r := e.submit(t, tok, goID, s["session_id"], stubAnswers(1, 10))
	if r.Code != 200 || data(r)["badge_issued"] != true || data(r)["skill_verified"] != false {
		t.Fatalf("pending submit %d %v", r.Code, r.Body)
	}
	e.users.FailVerify(nil)

	designID := e.assessmentOf(t, tok, skillDesign)["id"].(string)
	s = data(e.start(t, tok, designID))
	e.users.RemoveSkill(owner, skillDesign.ID)
	r = e.submit(t, tok, designID, s["session_id"], stubAnswers(1, 10))
	if r.Code != 200 || data(r)["badge_issued"] != true || data(r)["skill_verified"] != false {
		t.Fatalf("missing skill submit %d %v", r.Code, r.Body)
	}

	n, err := e.assess.RetryVerifications(t.Context())
	if err != nil || n != 1 {
		t.Fatalf("retry %d %v", n, err)
	}
	statuses := map[string]string{}
	rows, err := e.pool.Query(t.Context(), `SELECT assessment_id::text, verification_status FROM ai.skill_badges WHERE user_id = $1`, owner)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var a, st string
		if err := rows.Scan(&a, &st); err != nil {
			t.Fatal(err)
		}
		statuses[a] = st
	}
	rows.Close()
	if statuses[goID] != "verified" || statuses[designID] != "skill_missing" {
		t.Fatalf("statuses %v", statuses)
	}
	l := e.do(t, "GET", "/api/v1/ai/badges", tok, nil)
	if l.Code != http.StatusOK || len(list(l)) != 2 {
		t.Fatalf("badges %v", l.Body)
	}
	for _, b := range list(l) {
		bm := b.(map[string]any)
		if (bm["assessment_id"] == goID) != (bm["skill_verified"] == true) {
			t.Fatalf("badge %v", bm)
		}
	}
	if n, _ := e.assess.RetryVerifications(t.Context()); n != 0 {
		t.Fatalf("settled badges retried: %d", n)
	}
}

// The assessment endpoints are rate limited per user (ADR-0026 §11).
func TestTC_AI_636_StartRateLimited(t *testing.T) {
	e := newEnv(t)
	owner := uuid.New()
	e.users.SetSkills(owner, skillGo)
	tok := e.token(t, owner, "seeker")
	id := e.assessmentOf(t, tok, skillGo)["id"].(string)
	for i := range 10 {
		if r := e.start(t, tok, id); r.Code != 200 {
			t.Fatalf("start %d: %d %v", i, r.Code, r.Body)
		}
	}
	r := e.start(t, tok, id)
	want(t, r, 429, "RATE_LIMITED")
	if r.Header.Get("Retry-After") == "" {
		t.Fatal("no Retry-After")
	}
}

// TC-AI-632: remaining_seconds is the time left measured by the server: the
// full time limit on a fresh start, less on a resumed session.
func TestTC_AI_632_RemainingSecondsAPI(t *testing.T) {
	e := newEnv(t)
	owner := uuid.New()
	e.users.SetSkills(owner, skillGo)
	tok := e.token(t, owner, "seeker")
	id := e.assessmentOf(t, tok, skillGo)["id"].(string)
	r := e.start(t, tok, id)
	if r.Code != 200 || data(r)["remaining_seconds"] != float64(15*60) {
		t.Fatalf("fresh start %d %v", r.Code, r.Body)
	}
	expires := time.Now().Add(2 * time.Minute)
	if _, err := e.pool.Exec(t.Context(), `UPDATE ai.skill_assessments SET expires_at = $2 WHERE id = $1`, id, expires); err != nil {
		t.Fatal(err)
	}
	reload := e.start(t, tok, id)
	left, ok := data(reload)["remaining_seconds"].(float64)
	if reload.Code != 200 || data(reload)["session_id"] != data(r)["session_id"] || !ok || left > 120 || left < 110 {
		t.Fatalf("resumed %d %v", reload.Code, reload.Body)
	}
}

// TC-AI-635: a seeker who removes and re-adds a verified skill gets it
// verified again on the next listing (same key); a permanent refusal by
// User is stored as the final status failed and never retried.
func TestTC_AI_635_ReverifyAndRejectionAPI(t *testing.T) {
	e := newEnv(t)
	owner := uuid.New()
	e.users.SetSkills(owner, skillGo, skillDesign)
	tok := e.token(t, owner, "seeker")
	status := func(assessmentID string) string {
		t.Helper()
		var st string
		if err := e.pool.QueryRow(t.Context(), `SELECT verification_status FROM ai.skill_badges WHERE assessment_id = $1`, assessmentID).Scan(&st); err != nil {
			t.Fatal(err)
		}
		return st
	}

	goID := e.assessmentOf(t, tok, skillGo)["id"].(string)
	s := data(e.start(t, tok, goID))
	if r := e.submit(t, tok, goID, s["session_id"], stubAnswers(1, 10)); r.Code != 200 || data(r)["skill_verified"] != true {
		t.Fatalf("pass %d %v", r.Code, r.Body)
	}
	e.users.RemoveSkill(owner, skillGo.ID)
	e.users.AddSkill(owner, skillGo)
	if a := e.assessmentOf(t, tok, skillGo); a["passed"] != true || a["id"] != goID {
		t.Fatalf("listed %v", a)
	}
	if st := status(goID); st != "pending" || len(e.users.VerifyCalls()) != 1 {
		t.Fatalf("listing must hand the badge to the worker: status %q calls %d", st, len(e.users.VerifyCalls()))
	}
	if n, err := e.assess.RetryVerifications(t.Context()); err != nil || n != 1 {
		t.Fatalf("retry %d %v", n, err)
	}
	calls := e.users.VerifyCalls()
	if len(calls) != 2 || calls[1].IdempotencyKey != "assessment:"+goID || !e.users.SkillVerified(owner, skillGo.ID) || status(goID) != "verified" {
		t.Fatalf("re-verification %+v status %q", calls, status(goID))
	}
	e.assessmentOf(t, tok, skillGo)
	if n, err := e.assess.RetryVerifications(t.Context()); err != nil || n != 0 || len(e.users.VerifyCalls()) != 2 {
		t.Fatalf("verified again after it settled: %d %v calls %d", n, err, len(e.users.VerifyCalls()))
	}

	e.users.FailVerify(fmt.Errorf("%w: AlreadyExists", domain.ErrVerificationRejected))
	designID := e.assessmentOf(t, tok, skillDesign)["id"].(string)
	s = data(e.start(t, tok, designID))
	r := e.submit(t, tok, designID, s["session_id"], stubAnswers(1, 10))
	if r.Code != 200 || data(r)["badge_issued"] != true || data(r)["skill_verified"] != false {
		t.Fatalf("rejected submit %d %v", r.Code, r.Body)
	}
	if st := status(designID); st != "failed" {
		t.Fatalf("status %q, want failed", st)
	}
	if n, err := e.assess.RetryVerifications(t.Context()); err != nil || n != 0 || len(e.users.VerifyCalls()) != 3 {
		t.Fatalf("a failed badge is retried: %d %v", n, err)
	}
	e.assessmentOf(t, tok, skillDesign)
	if n := len(e.users.VerifyCalls()); n != 3 {
		t.Fatalf("a failed badge is verified again on listing: %d calls", n)
	}
}
