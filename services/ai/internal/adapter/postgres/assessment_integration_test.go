//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/assessment"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/config"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/ai/migrations"
)

// passed stores a passed assessment of a new skill with its pending badge
// and returns the assessment id and the badge.
func passed(t *testing.T, store *postgres.Store, user uuid.UUID) (uuid.UUID, domain.Badge) {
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
	if ok, err := store.OpenSession(t.Context(), assessment.Session{
		AssessmentID: a.ID, UserID: user, SessionID: sid, Questions: []domain.Question{}, StartedAt: now,
		ExpiresAt: now.Add(15 * time.Minute), Now: now,
	}); err != nil || !ok {
		t.Fatalf("open %v %v", ok, err)
	}
	b := domain.Badge{
		ID: uuid.Must(uuid.NewV7()), AssessmentID: a.ID, UserID: user, SkillID: skill.ID, Score: 90,
		Verification: domain.VerificationPending, IssuedAt: now,
	}
	if _, ok, err := store.SaveGrade(t.Context(), assessment.Grade{
		AssessmentID: a.ID, UserID: user, SessionID: sid, Score: 90, Passed: true, CompletedAt: now,
	}, &b, &outbox.Event{Subject: assessment.SubjectBadgeIssued, AggregateType: "skill_badge", AggregateID: b.ID, Data: map[string]any{}}); err != nil || !ok {
		t.Fatalf("grade %v %v", ok, err)
	}
	return a.ID, b
}

func badgeStatus(t *testing.T, pool *pgxpool.Pool, id uuid.UUID) string {
	t.Helper()
	var st string
	if err := pool.QueryRow(t.Context(), `SELECT verification_status FROM ai.skill_badges WHERE id = $1`, id).Scan(&st); err != nil {
		t.Fatal(err)
	}
	return st
}

// TC-AI-635: the badge of an assessment is read by its owner only, and the
// final status failed is stored; the migration's Down turns failed badges
// back into pending ones before it restores the old constraint, and Up
// accepts failed again.
func TestTC_AI_635_BadgeStatusFailedMigration(t *testing.T) {
	pg := testkit.StartPostgres(t)
	ctx := context.Background()
	dsn := pg.ServiceURL(config.Name)
	if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	store := postgres.NewStore(pool)
	owner := uuid.New()
	assessmentID, badge := passed(t, store, owner)

	got, err := store.AssessmentBadge(t.Context(), owner, assessmentID)
	if err != nil || got.ID != badge.ID || got.SkillID != badge.SkillID || got.Score != 90 || got.Verification != domain.VerificationPending ||
		!got.IssuedAt.Equal(badge.IssuedAt) || got.UserID != owner || got.AssessmentID != assessmentID {
		t.Fatalf("badge %+v %v", got, err)
	}
	if _, err := store.AssessmentBadge(t.Context(), uuid.New(), assessmentID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other user's badge: %v", err)
	}
	if err := store.UpsertAssessments(t.Context(), owner, []domain.SkillInfo{{ID: uuid.New(), Name: "SQL"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.AssessmentBadge(t.Context(), owner, uuid.New()); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("no badge: %v", err)
	}

	if err := store.SetBadgeVerification(t.Context(), badge.ID, domain.VerificationFailed); err != nil {
		t.Fatal(err)
	}
	if st := badgeStatus(t, pool, badge.ID); st != "failed" {
		t.Fatalf("status %q", st)
	}
	if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, "down", io.Discard); err != nil {
		t.Fatal(err)
	}
	if st := badgeStatus(t, pool, badge.ID); st != "pending" {
		t.Fatalf("after down %q, want pending", st)
	}
	if err := store.SetBadgeVerification(t.Context(), badge.ID, domain.VerificationFailed); err == nil {
		t.Fatal("the old constraint accepts failed")
	}
	if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := store.SetBadgeVerification(t.Context(), badge.ID, domain.VerificationFailed); err != nil {
		t.Fatalf("failed after up again: %v", err)
	}
	if err := store.SetBadgeVerification(t.Context(), badge.ID, "unknown"); err == nil {
		t.Fatal("an unknown status is accepted")
	}
}
