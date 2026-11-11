//go:build integration

package eventstransport_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/config"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
	eventstransport "github.com/Skirja/findme-jobfinding/services/ai/internal/transport/events"
	"github.com/Skirja/findme-jobfinding/services/ai/migrations"
)

func setup(t *testing.T) (*pgxpool.Pool, *postgres.Store) {
	t.Helper()
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	if err := service.Migrate(context.Background(), dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool, postgres.NewStore(pool)
}

func analysis(user uuid.UUID, at time.Time) domain.ResumeAnalysis {
	id, _ := uuid.NewV7()
	return domain.ResumeAnalysis{
		ID: id, UserID: user, ResumeID: uuid.New(), ResumeFileName: "cv.pdf", ResumeChecksum: strings.Repeat("ab", 32),
		ATSScore: 50, Breakdown: domain.ScoreBreakdown{Keywords: 20, Sections: 20, Format: 5, Length: 5},
		Suggestions: []domain.Suggestion{}, KeywordsFound: []string{"Go"}, KeywordsMissing: []string{}, FormatIssues: []string{},
		Language: domain.LangID, RawResponse: `{"x":1}`, AnalyzedAt: at,
	}
}

func path(user uuid.UUID, at time.Time) domain.CareerPath {
	id, _ := uuid.NewV7()
	return domain.CareerPath{
		ID: id, UserID: user, TargetRole: "Data Analyst", CurrentSkills: []domain.CurrentSkill{}, GapSkills: []domain.GapSkill{},
		SuggestedPath: []domain.PathStep{}, Resources: []domain.Resource{}, Language: domain.LangEN, RawResponse: `{"y":2}`, GeneratedAt: at,
	}
}

func count(t *testing.T, pool *pgxpool.Pool, user uuid.UUID) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM ai.resume_analyses WHERE user_id = $1)
		+ (SELECT count(*) FROM ai.career_paths WHERE user_id = $1)`, user).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TC-AI-616, TC-AI-625: deleting an account erases its analyses and career
// paths (findme.user.deleted.v1, ADR-0024 §13), and only its own.
func TestTC_AI_616_UserDeletedErasesHistory(t *testing.T) {
	pool, store := setup(t)
	gone, kept := uuid.New(), uuid.New()
	now := time.Now().UTC()
	for _, u := range []uuid.UUID{gone, kept} {
		if err := store.SaveAnalysis(t.Context(), analysis(u, now), outbox.Event{
			Subject: "findme.resume.analysis_completed.v1", AggregateType: "resume_analysis", AggregateID: u, Data: map[string]any{},
		}); err != nil {
			t.Fatal(err)
		}
		if err := store.SaveCareerPath(t.Context(), path(u, now)); err != nil {
			t.Fatal(err)
		}
	}
	h := eventstransport.UserDeletedHandler(store)
	payload, _ := json.Marshal(map[string]any{"user_id": gone})
	err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		return h(t.Context(), tx, natsx.Event{ID: uuid.New(), Data: payload})
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := count(t, pool, gone); n != 0 {
		t.Fatalf("rows left for the deleted user: %d", n)
	}
	if n := count(t, pool, kept); n != 2 {
		t.Fatalf("rows of the other user: %d", n)
	}
	err = pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		return h(t.Context(), tx, natsx.Event{ID: uuid.New(), Data: []byte(`{"user_id":"nope"}`)})
	})
	if !errors.Is(err, natsx.ErrPermanent) {
		t.Fatalf("malformed event: %v", err)
	}
}

// ERD §15: raw LLM answers are cleared after 90 days; the results stay.
func TestRawResponseRetention(t *testing.T) {
	pool, store := setup(t)
	u := uuid.New()
	old := time.Now().UTC().Add(-91 * 24 * time.Hour)
	recent := time.Now().UTC().Add(-time.Hour)
	ev := outbox.Event{Subject: "findme.resume.analysis_completed.v1", AggregateType: "resume_analysis", AggregateID: u, Data: map[string]any{}}
	for _, at := range []time.Time{old, recent} {
		if err := store.SaveAnalysis(t.Context(), analysis(u, at), ev); err != nil {
			t.Fatal(err)
		}
		if err := store.SaveCareerPath(t.Context(), path(u, at)); err != nil {
			t.Fatal(err)
		}
	}
	n, err := store.PurgeRawResponses(t.Context(), time.Now().Add(-90*24*time.Hour))
	if err != nil || n != 2 {
		t.Fatalf("purged %d %v", n, err)
	}
	var withRaw, total int
	if err := pool.QueryRow(t.Context(), `SELECT count(ai_raw_response), count(*) FROM
		(SELECT ai_raw_response FROM ai.resume_analyses UNION ALL SELECT ai_raw_response FROM ai.career_paths) x`).Scan(&withRaw, &total); err != nil {
		t.Fatal(err)
	}
	if withRaw != 2 || total != 4 {
		t.Fatalf("raw %d of %d", withRaw, total)
	}
}
