//go:build integration

package eventstransport_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/assessment"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
	eventstransport "github.com/Skirja/findme-jobfinding/services/ai/internal/transport/events"
)

// passAssessment stores a passed assessment with its badge for user.
func passAssessment(t *testing.T, store *postgres.Store, user uuid.UUID) {
	t.Helper()
	skill := domain.SkillInfo{ID: uuid.New(), Name: "Go"}
	if err := store.UpsertAssessments(t.Context(), user, []domain.SkillInfo{skill}); err != nil {
		t.Fatal(err)
	}
	list, err := store.ListAssessments(t.Context(), user, []uuid.UUID{skill.ID})
	if err != nil || len(list) != 1 {
		t.Fatalf("list %v %v", list, err)
	}
	a := list[0]
	now := time.Now().UTC().Truncate(time.Microsecond)
	sid := uuid.Must(uuid.NewV7())
	ok, err := store.OpenSession(t.Context(), assessment.Session{
		AssessmentID: a.ID, UserID: user, SessionID: sid, Questions: []domain.Question{}, StartedAt: now,
		ExpiresAt: now.Add(15 * time.Minute), Now: now,
	})
	if err != nil || !ok {
		t.Fatalf("open %v %v", ok, err)
	}
	bid := uuid.Must(uuid.NewV7())
	_, ok, err = store.SaveGrade(t.Context(), assessment.Grade{
		AssessmentID: a.ID, UserID: user, SessionID: sid, Score: 90, Passed: true, CompletedAt: now,
	}, &domain.Badge{
		ID: bid, AssessmentID: a.ID, UserID: user, SkillID: skill.ID, Score: 90, Verification: domain.VerificationPending, IssuedAt: now,
	}, &outbox.Event{Subject: assessment.SubjectBadgeIssued, AggregateType: "skill_badge", AggregateID: bid, Data: map[string]any{}})
	if err != nil || !ok {
		t.Fatalf("grade %v %v", ok, err)
	}
}

func assessmentRows(t *testing.T, pool *pgxpool.Pool, user uuid.UUID) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM ai.skill_assessments WHERE user_id = $1)
		+ (SELECT count(*) FROM ai.skill_badges WHERE user_id = $1)`, user).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TC-AI-637: deleting an account erases its assessments and badges
// (findme.user.deleted.v1, ADR-0026 §10), and only its own.
func TestTC_AI_637_UserDeletedErasesAssessments(t *testing.T) {
	pool, store := setup(t)
	gone, kept := uuid.New(), uuid.New()
	for _, u := range []uuid.UUID{gone, kept} {
		passAssessment(t, store, u)
	}
	h := eventstransport.UserDeletedHandler(store)
	payload, _ := json.Marshal(map[string]any{"user_id": gone})
	if err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		return h(t.Context(), tx, natsx.Event{ID: uuid.New(), Data: payload})
	}); err != nil {
		t.Fatal(err)
	}
	if n := assessmentRows(t, pool, gone); n != 0 {
		t.Fatalf("rows left for the deleted user: %d", n)
	}
	if n := assessmentRows(t, pool, kept); n != 2 {
		t.Fatalf("rows of the other user: %d", n)
	}
}

// TC-AI-634: the database keeps one badge per assessment.
func TestTC_AI_634_OneBadgePerAssessment(t *testing.T) {
	pool, store := setup(t)
	user := uuid.New()
	passAssessment(t, store, user)
	_, err := pool.Exec(t.Context(), `INSERT INTO ai.skill_badges (assessment_id, user_id, skill_id, score)
		SELECT assessment_id, user_id, skill_id, score FROM ai.skill_badges WHERE user_id = $1`, user)
	if err == nil {
		t.Fatal("a second badge for the same assessment was stored")
	}
}
