//go:build integration

package httptransport_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// TC-AI-638: the public seeker profile shows the skills verified by a
// passed AI assessment as skill badges (FR-638, ADR-0026 §8): assessment
// id, skill, score and verification time, newest first. Unverified skills,
// and a verified skill without an assessment reference, have no badge.
func TestTC_AI_638_PublicProfileSkillBadges(t *testing.T) {
	s := newStackEnv(t)
	ctx := t.Context()
	seekerID, seeker := s.user(t, domain.RoleSeeker, "Budi")
	_, employer := s.user(t, domain.RoleEmployer, "HR")

	ids := map[string]uuid.UUID{}
	for _, name := range []string{"Go", "SQL", "Docker", "Linux"} {
		id := uuid.Must(uuid.NewV7())
		ids[name] = id
		if _, err := s.pool.Exec(ctx, `INSERT INTO user_profile.skills (id, name, category) VALUES ($1, $2, 'technical')`, id, name); err != nil {
			t.Fatal(err)
		}
		want(t, s.do(t, http.MethodPost, "/api/v1/users/profile/skills", seeker, map[string]any{"skill_id": id.String(), "level": "advanced"}), 201, "")
	}

	path := "/api/v1/users/" + seekerID.String()
	r := s.do(t, http.MethodGet, path, employer, nil)
	want(t, r, 200, "")
	if b, ok := r.Body["data"].(map[string]any)["skill_badges"].([]any); !ok || len(b) != 0 {
		t.Fatalf("badges before any assessment = %v", r.Body["data"])
	}

	goAssessment, sqlAssessment := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	for _, v := range []profile.SkillVerification{
		{UserID: seekerID, SkillID: ids["Go"], AssessmentID: goAssessment, Score: 80, IdempotencyKey: "assessment:" + goAssessment.String()},
		{UserID: seekerID, SkillID: ids["SQL"], AssessmentID: sqlAssessment, Score: 95, IdempotencyKey: "assessment:" + sqlAssessment.String()},
	} {
		if _, err := s.svc.MarkUserSkillVerified(ctx, v); err != nil {
			t.Fatal(err)
		}
	}
	// Verified without an assessment reference: no badge.
	if _, err := s.pool.Exec(ctx, `UPDATE user_profile.user_skills SET verified = true, verified_at = now() WHERE skill_id = $1`, ids["Linux"]); err != nil {
		t.Fatal(err)
	}

	r = s.do(t, http.MethodGet, path, employer, nil)
	want(t, r, 200, "")
	badges, ok := r.Body["data"].(map[string]any)["skill_badges"].([]any)
	if !ok || len(badges) != 2 {
		t.Fatalf("badges = %v", r.Body["data"])
	}
	type wantBadge struct {
		assessment, skill uuid.UUID
		name              string
		score             float64
	}
	for i, w := range []wantBadge{
		{sqlAssessment, ids["SQL"], "SQL", 95},
		{goAssessment, ids["Go"], "Go", 80},
	} {
		b := badges[i].(map[string]any)
		sk := b["skill"].(map[string]any)
		if b["assessment_id"] != w.assessment.String() || b["score"] != w.score || sk["id"] != w.skill.String() ||
			sk["name"] != w.name || sk["category"] != "technical" {
			t.Fatalf("badge %d = %v", i, b)
		}
		if _, err := time.Parse(time.RFC3339, b["issued_at"].(string)); err != nil {
			t.Fatalf("issued_at = %v", b["issued_at"])
		}
	}
}
