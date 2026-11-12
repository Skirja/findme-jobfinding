//go:build integration

package grpctransport_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
	grpctransport "github.com/Skirja/findme-jobfinding/services/user/internal/transport/grpc"
)

func markReq(user, skill, assessment uuid.UUID, score int32, key string) *userv1.MarkUserSkillVerifiedRequest {
	r := &userv1.MarkUserSkillVerifiedRequest{}
	r.SetUserId(user.String())
	r.SetSkillId(skill.String())
	r.SetAssessmentId(assessment.String())
	r.SetScore(score)
	r.SetIdempotencyKey(key)
	return r
}

type skillEvent struct {
	UserID           uuid.UUID   `json:"user_id"`
	ProfileVersion   int64       `json:"profile_version"`
	SkillIDs         []uuid.UUID `json:"skill_ids"`
	VerifiedSkillIDs []uuid.UUID `json:"verified_skill_ids"`
}

// skillEvents counts the skill_profile_updated events of a user and decodes
// the newest one.
func (e *env) skillEvents(t *testing.T, user uuid.UUID) (int, skillEvent, []byte) {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(t.Context(), `SELECT count(*) FROM user_profile.outbox_events
		WHERE aggregate_id = $1 AND subject = 'findme.user.skill_profile_updated.v1'`, user).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		return 0, skillEvent{}, nil
	}
	var raw []byte
	if err := e.pool.QueryRow(t.Context(), `SELECT payload FROM user_profile.outbox_events
		WHERE aggregate_id = $1 AND subject = 'findme.user.skill_profile_updated.v1'
		ORDER BY created_at DESC, id DESC LIMIT 1`, user).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var env struct {
		Data skillEvent `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatal(err)
	}
	return n, env.Data, raw
}

func (e *env) profileVersion(t *testing.T, user uuid.UUID) int64 {
	t.Helper()
	var v int64
	if err := e.pool.QueryRow(t.Context(), `SELECT profile_version FROM user_profile.profiles WHERE user_id = $1`, user).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

// TC-USER-635: MarkUserSkillVerified (FR-635, ADR-0026 §7) verifies a skill
// on the user's profile in one transaction with the ledger row, a profile
// version bump and findme.user.skill_profile_updated.v1; a replay with the
// same key and payload returns the stored result without a second
// mutation; a reused key or assessment is AlreadyExists; a skill that is
// not on the profile is NotFound; only AI may call it. Removing the skill
// drops its verification and its ledger row.
func TestTC_USER_635_MarkUserSkillVerified(t *testing.T) {
	e := newEnv(t)
	srv := grpctransport.NewServer(e.svc)
	ctx := t.Context()
	seeker := uuid.Must(uuid.NewV7())
	if err := e.deliver(t, `{"user_id":"`+seeker.String()+`","email":"x@example.com","full_name":"Budi","role":"seeker"}`); err != nil {
		t.Fatal(err)
	}
	goID, sqlID := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	if _, err := e.pool.Exec(ctx, `INSERT INTO user_profile.skills (id, name, category) VALUES ($1, 'Go', 'technical'), ($2, 'SQL', 'technical')`, goID, sqlID); err != nil {
		t.Fatal(err)
	}
	actor := profile.Actor{UserID: seeker, Role: domain.RoleSeeker}
	us, err := e.svc.AddUserSkill(ctx, actor, goID, "beginner")
	if err != nil {
		t.Fatal(err)
	}
	version := e.profileVersion(t, seeker)
	events, _, _ := e.skillEvents(t, seeker)

	assessment := uuid.Must(uuid.NewV7())
	key := "assessment:" + assessment.String()

	// A skill that is not on the profile, or an unknown user, is NotFound
	// and changes nothing.
	if _, err := srv.MarkUserSkillVerified(ctx, markReq(seeker, sqlID, assessment, 80, key)); status.Code(err) != codes.NotFound {
		t.Fatalf("skill not on profile: %v", err)
	}
	if _, err := srv.MarkUserSkillVerified(ctx, markReq(uuid.Must(uuid.NewV7()), goID, assessment, 80, key)); status.Code(err) != codes.NotFound {
		t.Fatalf("unknown user: %v", err)
	}
	// Malformed requests are InvalidArgument.
	for name, r := range map[string]*userv1.MarkUserSkillVerifiedRequest{
		"score above 100": markReq(seeker, goID, assessment, 101, key),
		"negative score":  markReq(seeker, goID, assessment, -1, key),
		"empty key":       markReq(seeker, goID, assessment, 80, ""),
		"long key":        markReq(seeker, goID, assessment, 80, string(make([]byte, 256))),
		"nil assessment":  markReq(seeker, goID, uuid.Nil, 80, key),
	} {
		if _, err := srv.MarkUserSkillVerified(ctx, r); status.Code(err) != codes.InvalidArgument {
			t.Fatalf("%s: %v", name, err)
		}
	}
	bad := markReq(seeker, goID, assessment, 80, key)
	bad.SetSkillId("not-a-uuid")
	if _, err := srv.MarkUserSkillVerified(ctx, bad); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad skill id: %v", err)
	}
	if v := e.profileVersion(t, seeker); v != version {
		t.Fatalf("rejected requests bumped the version: %d -> %d", version, v)
	}

	// First call: verified, one event, version bumped.
	res, err := srv.MarkUserSkillVerified(ctx, markReq(seeker, goID, assessment, 80, key))
	if err != nil || !res.GetVerified() || !res.HasVerifiedAt() {
		t.Fatalf("mark = %v %v", res, err)
	}
	verifiedAt := res.GetVerifiedAt().AsTime()
	if v := e.profileVersion(t, seeker); v != version+1 {
		t.Fatalf("profile_version = %d, want %d", v, version+1)
	}
	n, ev, raw := e.skillEvents(t, seeker)
	if n != events+1 || ev.ProfileVersion != version+1 || !slices.Equal(ev.VerifiedSkillIDs, []uuid.UUID{goID}) || !slices.Equal(ev.SkillIDs, []uuid.UUID{goID}) {
		t.Fatalf("event %d = %+v", n, ev)
	}
	eventschema.RequireValidEvent(t, raw)
	var (
		verified bool
		ref      *uuid.UUID
		score    *int16
		storedK  *string
	)
	if err := e.pool.QueryRow(ctx, `SELECT verified, verification_reference_id, verification_score, verification_idempotency_key
		FROM user_profile.user_skills WHERE id = $1`, us.ID).Scan(&verified, &ref, &score, &storedK); err != nil {
		t.Fatal(err)
	}
	if !verified || ref == nil || *ref != assessment || score == nil || *score != 80 || storedK == nil || *storedK != key {
		t.Fatalf("user skill = %v %v %v %v", verified, ref, score, storedK)
	}

	// Replay with the same key and payload: the stored result, no mutation.
	again, err := srv.MarkUserSkillVerified(ctx, markReq(seeker, goID, assessment, 80, key))
	if err != nil || !again.GetVerified() || !again.GetVerifiedAt().AsTime().Equal(verifiedAt) {
		t.Fatalf("replay = %v %v", again, err)
	}
	if v := e.profileVersion(t, seeker); v != version+1 {
		t.Fatalf("replay bumped the version to %d", v)
	}
	if n2, _, _ := e.skillEvents(t, seeker); n2 != n {
		t.Fatalf("replay emitted an event: %d -> %d", n, n2)
	}

	// Same key with another payload, or the same assessment with another
	// key: AlreadyExists.
	if _, err := srv.MarkUserSkillVerified(ctx, markReq(seeker, goID, assessment, 90, key)); status.Code(err) != codes.AlreadyExists {
		t.Fatalf("key reuse: %v", err)
	}
	if _, err := srv.MarkUserSkillVerified(ctx, markReq(seeker, goID, assessment, 80, "assessment:other")); status.Code(err) != codes.AlreadyExists {
		t.Fatalf("assessment reuse: %v", err)
	}
	var ledger int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM user_profile.skill_verification_requests WHERE user_skill_id = $1`, us.ID).Scan(&ledger); err != nil || ledger != 1 {
		t.Fatalf("ledger rows = %d %v", ledger, err)
	}

	// Removing the skill drops its verification; re-adding starts
	// unverified.
	if err := e.svc.DeleteUserSkill(ctx, actor, us.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM user_profile.skill_verification_requests`).Scan(&ledger); err != nil || ledger != 0 {
		t.Fatalf("ledger rows after delete = %d %v", ledger, err)
	}
	readded, err := e.svc.AddUserSkill(ctx, actor, goID, "beginner")
	if err != nil || readded.Verified {
		t.Fatalf("re-added = %+v %v", readded, err)
	}
	list, err := e.svc.ListUserSkills(ctx, actor)
	if err != nil || len(list) != 1 || list[0].Verified || list[0].VerifiedAt != nil {
		t.Fatalf("skills = %+v %v", list, err)
	}

	if got := grpctransport.Allowlist[userv1.ProfileService_MarkUserSkillVerified_FullMethodName]; len(got) != 1 || got[0] != "ai" {
		t.Fatalf("allowlist = %v", got)
	}
}
