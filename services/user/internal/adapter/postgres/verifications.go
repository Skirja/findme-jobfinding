package postgres

// Skill verification queries (ERD §5.5, §5.6; S14, ADR-0026 §7).

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/user/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

func (r *txRepo) VerificationRequest(ctx context.Context, key string) (profile.VerificationRecord, error) {
	x, err := r.q.VerificationRequestByKey(ctx, key)
	if err != nil {
		return profile.VerificationRecord{}, notFound(err)
	}
	return profile.VerificationRecord{
		UserSkillID: x.UserSkillID, AssessmentID: x.AssessmentID, IdempotencyKey: x.IdempotencyKey,
		RequestHash: x.RequestHash, Score: int(x.Score), Verified: x.Verified, CreatedAt: x.CreatedAt,
	}, nil
}

func (r *txRepo) AssessmentRecorded(ctx context.Context, assessmentID uuid.UUID) (bool, error) {
	return r.q.VerificationRequestExists(ctx, assessmentID)
}

func (r *txRepo) LockUserSkillBySkill(ctx context.Context, profileID, skillID uuid.UUID) (uuid.UUID, error) {
	id, err := r.q.UserSkillBySkillForUpdate(ctx, sqlc.UserSkillBySkillForUpdateParams{ProfileID: profileID, SkillID: skillID})
	return id, notFound(err)
}

func (r *txRepo) InsertVerificationRequest(ctx context.Context, x profile.VerificationRecord) error {
	err := r.q.InsertVerificationRequest(ctx, sqlc.InsertVerificationRequestParams{
		UserSkillID: x.UserSkillID, AssessmentID: x.AssessmentID, IdempotencyKey: x.IdempotencyKey,
		RequestHash: x.RequestHash, Score: domain.Int16(x.Score), Verified: x.Verified, CreatedAt: x.CreatedAt,
	})
	if isUnique(err) {
		return domain.ErrVerificationConflict
	}
	return err
}

func (r *txRepo) VerifyUserSkill(ctx context.Context, id, assessmentID uuid.UUID, score int, key string, at time.Time) error {
	s := domain.Int16(score)
	err := r.q.VerifyUserSkill(ctx, sqlc.VerifyUserSkillParams{ID: id, VerifiedAt: &at, ReferenceID: &assessmentID, Score: &s, IdempotencyKey: &key})
	if isUnique(err) {
		return domain.ErrVerificationConflict
	}
	return err
}
