package grpctransport

// MarkUserSkillVerified for AI (API.md §13.2, FR-635, ADR-0026 §7).

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// MarkUserSkillVerified records a passed assessment on a profile skill
// idempotently. A skill that is not on the profile is NotFound; a reused
// idempotency key or assessment is AlreadyExists.
func (s *Server) MarkUserSkillVerified(ctx context.Context, req *userv1.MarkUserSkillVerifiedRequest) (*userv1.MarkUserSkillVerifiedResponse, error) {
	user, err := parseID(req.GetUserId())
	if err != nil {
		return nil, err
	}
	skill, err := parseID(req.GetSkillId())
	if err != nil {
		return nil, err
	}
	assessment, err := parseID(req.GetAssessmentId())
	if err != nil {
		return nil, err
	}
	res, err := s.svc.MarkUserSkillVerified(ctx, profile.SkillVerification{
		UserID: user, SkillID: skill, AssessmentID: assessment, Score: int(req.GetScore()), IdempotencyKey: req.GetIdempotencyKey(),
	})
	var ve *domain.ValidationError
	switch {
	case errors.As(err, &ve):
		return nil, grpcx.ToStatus(grpcx.ErrInvalidArgument)
	case errors.Is(err, domain.ErrNotFound):
		return nil, grpcx.ToStatus(grpcx.ErrNotFound)
	case errors.Is(err, domain.ErrVerificationConflict):
		return nil, status.Error(codes.AlreadyExists, "verification already recorded")
	case err != nil:
		return nil, grpcx.ToStatus(err)
	}
	out := &userv1.MarkUserSkillVerifiedResponse{}
	out.SetVerified(res.Verified)
	out.SetVerifiedAt(timestamppb.New(res.VerifiedAt))
	return out, nil
}
