//go:build integration

package postgres_test

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/config"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/user/migrations"
	"github.com/Skirja/findme-jobfinding/services/user/seeds"
)

// TC-USER-635: the S14 seed verifies the demo seeker's Go skill as
// MarkUserSkillVerified would (ADR-0026 §7): a replay of the AI request with
// the seeded key and payload returns the stored result, and the public
// profile shows the badge (FR-638). The seed runs twice without errors.
func TestTC_USER_635_S14Seed(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for range 2 {
		if err := service.Seed(ctx, e.dsn, seeds.FS, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	seeker := uuid.MustParse("01990000-0000-7000-8000-000000000001")
	goID := uuid.MustParse("01990000-0000-7000-8000-000000001303")
	assessment := uuid.MustParse("01900000-0000-7000-8000-000000001401")
	res, err := e.svc.MarkUserSkillVerified(ctx, profile.SkillVerification{
		UserID: seeker, SkillID: goID, AssessmentID: assessment, Score: 85,
		IdempotencyKey: "assessment:" + assessment.String(),
	})
	if err != nil || !res.Verified || !res.VerifiedAt.Equal(time.Date(2026, 11, 12, 8, 0, 0, 0, time.UTC)) {
		t.Fatalf("replay of the seeded request = %+v %v", res, err)
	}
	reader := e.register(t, domain.RoleEmployer, "HR")
	v, err := e.svc.PublicProfile(ctx, reader, seeker)
	if err != nil || len(v.SkillBadges) != 1 {
		t.Fatalf("public profile = %+v %v", v.SkillBadges, err)
	}
	if b := v.SkillBadges[0]; b.AssessmentID != assessment || b.SkillID != goID || b.Name != "Go" || b.Score != 85 {
		t.Fatalf("badge = %+v", b)
	}
}

// The S14 migration has a working Down section: down drops the ledger and
// up recreates it.
func TestSkillVerificationMigrationDownUp(t *testing.T) {
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	exists := func() bool {
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables
			WHERE table_schema = 'user_profile' AND table_name = 'skill_verification_requests'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n == 1
	}
	for _, step := range []struct {
		cmd  string
		want bool
	}{{"up", true}, {"down", false}, {"up", true}} {
		if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, step.cmd, io.Discard); err != nil {
			t.Fatalf("migrate %s: %v", step.cmd, err)
		}
		if got := exists(); got != step.want {
			t.Fatalf("after %s: table exists = %v", step.cmd, got)
		}
	}
}
