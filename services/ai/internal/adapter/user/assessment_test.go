package user_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/user"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/assessment"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// fakeProfiles answers GetUserProfile and MarkUserSkillVerified.
type fakeProfiles struct {
	userv1.ProfileServiceClient
	skills    []*userv1.UserSkill
	err       error
	verify    *userv1.MarkUserSkillVerifiedRequest
	remaining time.Duration
}

func (f *fakeProfiles) GetUserProfile(_ context.Context, _ *userv1.GetUserProfileRequest, _ ...grpc.CallOption) (*userv1.GetUserProfileResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	res := &userv1.GetUserProfileResponse{}
	res.SetSkills(f.skills)
	return res, nil
}

func (f *fakeProfiles) MarkUserSkillVerified(ctx context.Context, req *userv1.MarkUserSkillVerifiedRequest, _ ...grpc.CallOption) (*userv1.MarkUserSkillVerifiedResponse, error) {
	f.verify = req
	if d, ok := ctx.Deadline(); ok {
		f.remaining = time.Until(d)
	}
	if f.err != nil {
		return nil, f.err
	}
	res := &userv1.MarkUserSkillVerifiedResponse{}
	res.SetVerified(true)
	return res, nil
}

func userSkill(id, name string, verified bool) *userv1.UserSkill {
	s := &userv1.UserSkill{}
	s.SetSkillId(id)
	s.SetName(name)
	s.SetCategory("technical")
	s.SetVerified(verified)
	return s
}

// TC-AI-635: the profile skills carry User's verified flag, so a passed
// assessment whose skill lost its verification can be verified again.
func TestTC_AI_635_ProfileSkillsVerifiedFlag(t *testing.T) {
	goID, sqlID := uuid.New(), uuid.New()
	f := &fakeProfiles{skills: []*userv1.UserSkill{
		userSkill(goID.String(), "Go", true), userSkill(sqlID.String(), "SQL", false), userSkill("not-a-uuid", "Bad", true),
	}}
	a := user.AssessmentUsers{Client: user.Client{Profile: f}}
	got, err := a.ProfileSkills(t.Context(), uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.SkillInfo{
		{ID: goID, Name: "Go", Category: "technical", Verified: true},
		{ID: sqlID, Name: "SQL", Category: "technical", Verified: false},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("skills %+v", got)
	}
	f.err = status.Error(codes.NotFound, "no profile")
	if got, err := a.ProfileSkills(t.Context(), uuid.New()); err != nil || len(got) != 0 {
		t.Fatalf("no profile %v %v", got, err)
	}
	f.err = status.Error(codes.Unavailable, "down")
	if _, err := a.ProfileSkills(t.Context(), uuid.New()); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("down %v", err)
	}
}

// TC-AI-635: only transient gRPC codes keep a verification retryable
// (domain.ErrUnavailable); NotFound is a missing skill and every other code
// is a permanent refusal (domain.ErrVerificationRejected).
func TestTC_AI_635_VerifyErrorCodes(t *testing.T) {
	transient := []codes.Code{
		codes.Unavailable, codes.DeadlineExceeded, codes.ResourceExhausted, codes.Aborted, codes.Internal, codes.Unknown, codes.Canceled,
	}
	permanent := []codes.Code{
		codes.AlreadyExists, codes.InvalidArgument, codes.PermissionDenied, codes.Unauthenticated, codes.FailedPrecondition,
		codes.OutOfRange, codes.Unimplemented,
	}
	v := assessment.Verification{
		UserID: uuid.New(), SkillID: uuid.New(), AssessmentID: uuid.New(), Score: 140, IdempotencyKey: "assessment:x",
	}
	f := &fakeProfiles{}
	a := user.AssessmentUsers{Client: user.Client{Profile: f}}
	if err := a.MarkSkillVerified(t.Context(), v); err != nil {
		t.Fatal(err)
	}
	r := f.verify
	if r.GetUserId() != v.UserID.String() || r.GetSkillId() != v.SkillID.String() || r.GetAssessmentId() != v.AssessmentID.String() ||
		r.GetScore() != 100 || r.GetIdempotencyKey() != "assessment:x" {
		t.Fatalf("request %v", r)
	}
	if f.remaining <= 0 || f.remaining > 5*time.Second {
		t.Fatalf("deadline %v, want at most 5 s", f.remaining)
	}
	f.err = status.Error(codes.NotFound, "skill not on profile")
	if err := a.MarkSkillVerified(t.Context(), v); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("NotFound: %v", err)
	}
	for _, c := range transient {
		f.err = status.Error(c, "x")
		err := a.MarkSkillVerified(t.Context(), v)
		if !errors.Is(err, domain.ErrUnavailable) || errors.Is(err, domain.ErrVerificationRejected) {
			t.Fatalf("%s: %v, want retryable", c, err)
		}
	}
	for _, c := range permanent {
		f.err = status.Error(c, "x")
		err := a.MarkSkillVerified(t.Context(), v)
		if !errors.Is(err, domain.ErrVerificationRejected) || errors.Is(err, domain.ErrUnavailable) {
			t.Fatalf("%s: %v, want rejected", c, err)
		}
	}
}
