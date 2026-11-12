//go:build integration

package eventstransport_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
	eventstransport "github.com/Skirja/findme-jobfinding/services/ai/internal/transport/events"
)

func rec(user uuid.UUID, score float64, at time.Time) domain.Recommendation {
	return domain.Recommendation{
		ID: uuid.Must(uuid.NewV7()), UserID: user, JobID: uuid.New(), Score: score,
		Reasons:       []domain.Reason{{Kind: domain.ReasonSkills, Values: []string{"Go"}}},
		MatchedSkills: []string{"Go"}, GapSkills: []string{"SQL"},
		Job: domain.JobSnapshot{
			Slug: "go-intern", Title: "Go Intern", EmploymentType: "internship", ExperienceLevel: "internship",
			Organization: domain.JobOrganization{ID: uuid.New(), Type: "company", Name: "Acme"},
		},
		GeneratedAt: at,
	}
}

func saveRun(t *testing.T, store *postgres.Store, user uuid.UUID, at time.Time, recs ...domain.Recommendation) {
	t.Helper()
	run := domain.RecommendationRun{UserID: user, ProfileHash: "h", GeneratedAt: at}
	if err := store.Replace(t.Context(), run, recs, nil); err != nil {
		t.Fatal(err)
	}
}

func runOf(t *testing.T, store *postgres.Store, user uuid.UUID) domain.RecommendationRun {
	t.Helper()
	r, ok, err := store.Run(t.Context(), user)
	if err != nil || !ok {
		t.Fatalf("run %v %v", ok, err)
	}
	return r
}

func applyPosted(t *testing.T, pool *pgxpool.Pool, h natsx.Handler, payload map[string]any) error {
	t.Helper()
	b, _ := json.Marshal(payload)
	return pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		return h(t.Context(), tx, natsx.Event{ID: uuid.New(), Data: b})
	})
}

// TC-AI-606: findme.job.posted.v1 of a public job invalidates the lists
// generated before it; campus-only jobs and older posts do not.
func TestTC_AI_606_JobPostedInvalidates(t *testing.T) {
	pool, store := setup(t)
	before, after := uuid.New(), uuid.New()
	posted := time.Now().UTC().Truncate(time.Microsecond)
	saveRun(t, store, before, posted.Add(-time.Hour))
	saveRun(t, store, after, posted.Add(time.Minute))
	h := eventstransport.JobPostedHandler(store)

	if err := applyPosted(t, pool, h, map[string]any{
		"job_id": uuid.New(), "organization_id": uuid.New(), "visibility": "campus_only",
		"audience_organization_id": uuid.New(), "posted_at": posted,
	}); err != nil {
		t.Fatal(err)
	}
	if runOf(t, store, before).Invalidated {
		t.Fatal("a campus-only job of another campus must not invalidate")
	}
	if err := applyPosted(t, pool, h, map[string]any{
		"job_id": uuid.New(), "organization_id": uuid.New(), "visibility": "public",
		"audience_organization_id": nil, "posted_at": posted,
	}); err != nil {
		t.Fatal(err)
	}
	if !runOf(t, store, before).Invalidated {
		t.Fatal("an older list must be invalidated")
	}
	if runOf(t, store, after).Invalidated {
		t.Fatal("a list generated after the post must stay valid")
	}
	err := applyPosted(t, pool, h, map[string]any{"job_id": "x"})
	if !errors.Is(err, natsx.ErrPermanent) {
		t.Fatalf("malformed event: %v", err)
	}
}

// TC-AI-605, TC-AI-606: the store replaces the non-dismissed rows, keeps the
// dismissed ones, and serves them best first.
func TestTC_AI_605_StoreReplaceKeepsDismissed(t *testing.T) {
	_, store := setup(t)
	u := uuid.New()
	at := time.Now().UTC().Truncate(time.Microsecond)
	a, b := rec(u, 80.5, at), rec(u, 60.25, at)
	saveRun(t, store, u, at, b, a)
	got, err := store.List(t.Context(), u)
	if err != nil || len(got) != 2 || got[0].ID != a.ID || got[0].Score != 80.5 || got[1].Score != 60.25 {
		t.Fatalf("list %v %+v", err, got)
	}
	if got[0].Job.Organization.Name != "Acme" || got[0].Reasons[0].Kind != domain.ReasonSkills || got[0].GapSkills[0] != "SQL" {
		t.Fatalf("round trip %+v", got[0])
	}
	if err := store.Dismiss(t.Context(), uuid.New(), a.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other user: %v", err)
	}
	if err := store.Dismiss(t.Context(), u, a.ID); err != nil {
		t.Fatal(err)
	}
	c := rec(u, 70, at.Add(time.Hour))
	saveRun(t, store, u, at.Add(time.Hour), c)
	got, _ = store.List(t.Context(), u)
	if len(got) != 1 || got[0].ID != c.ID {
		t.Fatalf("after replace %+v", got)
	}
	dismissed, err := store.DismissedJobIDs(t.Context(), u)
	if err != nil || len(dismissed) != 1 || dismissed[0] != a.JobID {
		t.Fatalf("dismissed %v %v", dismissed, err)
	}
	if err := store.Replace(t.Context(), domain.RecommendationRun{UserID: u, ProfileHash: "h", GeneratedAt: at}, nil, []uuid.UUID{a.JobID}); err != nil {
		t.Fatal(err)
	}
	if d, _ := store.DismissedJobIDs(t.Context(), u); len(d) != 0 {
		t.Fatalf("dropped dismissed rows remain: %v", d)
	}
	if err := store.Delete(t.Context(), u, []uuid.UUID{c.ID}); err != nil {
		t.Fatal(err)
	}
}

// ERD §15.3 (ADR-0025 §10): non-dismissed recommendations and runs older
// than 90 days are deleted; account erasure removes everything of the user.
func TestRecommendationRetentionAndErasure(t *testing.T) {
	pool, store := setup(t)
	oldUser, newUser := uuid.New(), uuid.New()
	old := time.Now().UTC().Add(-91 * 24 * time.Hour)
	keptDismissed := rec(oldUser, 70, old)
	saveRun(t, store, oldUser, old, rec(oldUser, 60, old), keptDismissed)
	if err := store.Dismiss(t.Context(), oldUser, keptDismissed.ID); err != nil {
		t.Fatal(err)
	}
	saveRun(t, store, newUser, time.Now().UTC(), rec(newUser, 50, time.Now().UTC()))
	n, err := store.PurgeRecommendations(t.Context(), time.Now().Add(-90*24*time.Hour))
	if err != nil || n != 2 {
		t.Fatalf("purged %d %v", n, err)
	}
	if _, ok, _ := store.Run(t.Context(), oldUser); ok {
		t.Fatal("old run kept")
	}
	if d, _ := store.DismissedJobIDs(t.Context(), oldUser); len(d) != 1 {
		t.Fatal("dismissed row must survive retention")
	}

	payload, _ := json.Marshal(map[string]any{"user_id": newUser})
	if err := pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
		return eventstransport.UserDeletedHandler(store)(t.Context(), tx, natsx.Event{ID: uuid.New(), Data: payload})
	}); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM ai.job_recommendations WHERE user_id = $1)
		+ (SELECT count(*) FROM ai.recommendation_runs WHERE user_id = $1)`, newUser).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Fatalf("rows left after erasure: %d", left)
	}
}

// TC-AI-606: a job posted while a regeneration runs keeps the run stale: the
// regeneration started before the post, so it may have missed the job.
func TestTC_AI_606_InvalidationSurvivesConcurrentRegeneration(t *testing.T) {
	pool, store := setup(t)
	u := uuid.New()
	t0 := time.Now().UTC().Truncate(time.Microsecond).Add(-time.Hour)
	saveRun(t, store, u, t0)
	posted := t0.Add(30 * time.Minute)
	if err := applyPosted(t, pool, eventstransport.JobPostedHandler(store), map[string]any{
		"job_id": uuid.New(), "organization_id": uuid.New(), "visibility": "public",
		"audience_organization_id": nil, "posted_at": posted,
	}); err != nil {
		t.Fatal(err)
	}
	// A regeneration that started before the post commits after it.
	saveRun(t, store, u, posted.Add(-time.Minute))
	if !runOf(t, store, u).Invalidated {
		t.Fatal("a regeneration started before the post cleared the invalidation")
	}
	// One that started after the post clears it.
	saveRun(t, store, u, posted.Add(time.Minute))
	if runOf(t, store, u).Invalidated {
		t.Fatal("a regeneration started after the post must clear the invalidation")
	}
}

// TC-AI-605: a job that stays in the list keeps its row id across a
// replace; a dismissed row is not overwritten.
func TestTC_AI_605_ReplaceKeepsIDs(t *testing.T) {
	_, store := setup(t)
	u := uuid.New()
	at := time.Now().UTC().Truncate(time.Microsecond)
	a, b := rec(u, 80, at), rec(u, 60, at)
	saveRun(t, store, u, at, a, b)
	if err := store.Dismiss(t.Context(), u, b.ID); err != nil {
		t.Fatal(err)
	}
	a2, b2 := a, b
	a2.ID, a2.Score = uuid.Must(uuid.NewV7()), 75
	b2.ID, b2.Score = uuid.Must(uuid.NewV7()), 99
	saveRun(t, store, u, at.Add(time.Hour), a2, b2)
	got, err := store.List(t.Context(), u)
	if err != nil || len(got) != 1 || got[0].ID != a.ID || got[0].Score != 75 {
		t.Fatalf("list %v %+v", err, got)
	}
	if d, _ := store.DismissedJobIDs(t.Context(), u); len(d) != 1 || d[0] != b.JobID {
		t.Fatalf("dismissed row changed: %v", d)
	}
}

// ADR-0025 §10: the store pages through old dismissed rows by id and
// deletes only dismissed rows.
func TestOldDismissedPagingAndDelete(t *testing.T) {
	_, store := setup(t)
	u := uuid.New()
	old := time.Now().UTC().Add(-100 * 24 * time.Hour).Truncate(time.Microsecond)
	a, b, c := rec(u, 70, old), rec(u, 60, old), rec(u, 50, old)
	saveRun(t, store, u, old, a, b, c)
	for _, r := range []domain.Recommendation{a, b} {
		if err := store.Dismiss(t.Context(), u, r.ID); err != nil {
			t.Fatal(err)
		}
	}
	before := time.Now().Add(-90 * 24 * time.Hour)
	first, err := store.OldDismissed(t.Context(), before, uuid.Nil, 1)
	if err != nil || len(first) != 1 {
		t.Fatalf("page 1 %v %v", first, err)
	}
	second, _ := store.OldDismissed(t.Context(), before, first[0].ID, 10)
	if len(second) != 1 || second[0].ID == first[0].ID {
		t.Fatalf("page 2 %v", second)
	}
	if err := store.DeleteDismissed(t.Context(), []uuid.UUID{first[0].ID, c.ID}); err != nil {
		t.Fatal(err)
	}
	if d, _ := store.DismissedJobIDs(t.Context(), u); len(d) != 1 {
		t.Fatalf("dismissed left %v", d)
	}
	if l, _ := store.List(t.Context(), u); len(l) != 1 || l[0].ID != c.ID {
		t.Fatalf("a non-dismissed row was deleted: %v", l)
	}
}

// TC-AI-606 (ADR-0025 §12): a campus-only posting invalidates only the lists
// of the students its campus verified.
func TestTC_AI_606_CampusPostingInvalidatesItsStudents(t *testing.T) {
	pool, store := setup(t)
	campus := uuid.New()
	student, other := uuid.New(), uuid.New()
	at := time.Now().UTC().Truncate(time.Microsecond).Add(-time.Hour)
	if err := store.Replace(t.Context(), domain.RecommendationRun{UserID: student, ProfileHash: "h", GeneratedAt: at, CampusIDs: []uuid.UUID{campus}}, nil, nil); err != nil {
		t.Fatal(err)
	}
	saveRun(t, store, other, at)
	if r := runOf(t, store, student); len(r.CampusIDs) != 1 || r.CampusIDs[0] != campus {
		t.Fatalf("campuses not stored: %v", r.CampusIDs)
	}
	if err := applyPosted(t, pool, eventstransport.JobPostedHandler(store), map[string]any{
		"job_id": uuid.New(), "organization_id": uuid.New(), "visibility": "campus_only",
		"audience_organization_id": campus, "posted_at": at.Add(time.Minute),
	}); err != nil {
		t.Fatal(err)
	}
	if !runOf(t, store, student).Invalidated {
		t.Fatal("the campus's student was not invalidated")
	}
	if runOf(t, store, other).Invalidated {
		t.Fatal("a seeker of no campus was invalidated")
	}
}
