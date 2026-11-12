package user

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/assessment"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// verifyDeadline bounds MarkUserSkillVerified (ADR-0026 §6).
const verifyDeadline = 5 * time.Second

// AssessmentUsers implements assessment.Profiles, assessment.Skills and
// assessment.Verifier over the same client (ADR-0026 §1, §6).
type AssessmentUsers struct{ Client Client }

var (
	_ assessment.Profiles = AssessmentUsers{}
	_ assessment.Skills   = AssessmentUsers{}
	_ assessment.Verifier = AssessmentUsers{}
)

// ProfileSkills implements assessment.Profiles with the verified flag of
// each skill. A profile that does not exist yet (NotFound) has no skills.
func (a AssessmentUsers) ProfileSkills(ctx context.Context, userID uuid.UUID) ([]domain.SkillInfo, error) {
	req := &userv1.GetUserProfileRequest{}
	req.SetUserId(userID.String())
	cctx, cancel := context.WithTimeout(ctx, deadline)
	res, err := a.Client.Profile.GetUserProfile(cctx, req)
	cancel()
	switch status.Code(err) {
	case codes.OK:
	case codes.NotFound:
		return nil, nil
	default:
		return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	out := make([]domain.SkillInfo, 0, len(res.GetSkills()))
	for _, s := range res.GetSkills() {
		if id, err := uuid.Parse(s.GetSkillId()); err == nil {
			out = append(out, domain.SkillInfo{ID: id, Name: s.GetName(), Category: s.GetCategory(), Verified: s.GetVerified()})
		}
	}
	return out, nil
}

// Lookup implements assessment.Skills with GetSkills, in batches of at
// most 100 ids.
func (a AssessmentUsers) Lookup(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]domain.SkillInfo, error) {
	out := make(map[uuid.UUID]domain.SkillInfo, len(ids))
	for start := 0; start < len(ids); start += skillBatch {
		batch := ids[start:min(start+skillBatch, len(ids))]
		raw := make([]string, len(batch))
		for i, id := range batch {
			raw[i] = id.String()
		}
		req := &userv1.GetSkillsRequest{}
		req.SetSkillIds(raw)
		cctx, cancel := context.WithTimeout(ctx, deadline)
		res, err := a.Client.Profile.GetSkills(cctx, req)
		cancel()
		if err != nil {
			return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
		}
		for _, s := range res.GetSkills() {
			if id, err := uuid.Parse(s.GetSkillId()); err == nil {
				out[id] = domain.SkillInfo{ID: id, Name: s.GetName(), Category: s.GetCategory()}
			}
		}
	}
	return out, nil
}

// MarkSkillVerified implements assessment.Verifier with the idempotent
// MarkUserSkillVerified. A skill that is not on the profile (NotFound) is
// domain.ErrNotFound; a transient failure is domain.ErrUnavailable (the
// badge stays pending and is retried); any other code is a permanent
// refusal, domain.ErrVerificationRejected.
func (a AssessmentUsers) MarkSkillVerified(ctx context.Context, v assessment.Verification) error {
	req := &userv1.MarkUserSkillVerifiedRequest{}
	req.SetUserId(v.UserID.String())
	req.SetSkillId(v.SkillID.String())
	req.SetAssessmentId(v.AssessmentID.String())
	req.SetScore(int32(min(max(v.Score, 0), 100)))
	req.SetIdempotencyKey(v.IdempotencyKey)
	cctx, cancel := context.WithTimeout(ctx, verifyDeadline)
	_, err := a.Client.Profile.MarkUserSkillVerified(cctx, req)
	cancel()
	switch status.Code(err) {
	case codes.OK:
		return nil
	case codes.NotFound:
		return domain.ErrNotFound
	case codes.Unavailable, codes.DeadlineExceeded, codes.ResourceExhausted, codes.Aborted, codes.Internal,
		codes.Unknown, codes.Canceled:
		return fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	return fmt.Errorf("%w: %w", domain.ErrVerificationRejected, err)
}
