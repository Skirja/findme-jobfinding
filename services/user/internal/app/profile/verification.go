package profile

// MarkUserSkillVerified: AI records a passed skill assessment on the
// seeker's profile skill (FR-635, ERD §5.6, ADR-0026 §7).

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// VerificationRecord is one row of the MarkUserSkillVerified ledger.
type VerificationRecord struct {
	UserSkillID    uuid.UUID
	AssessmentID   uuid.UUID
	IdempotencyKey string
	RequestHash    string
	Score          int
	Verified       bool
	CreatedAt      time.Time
}

// VerificationTx holds the skill verification queries (S14).
type VerificationTx interface {
	// VerificationRequest reads the ledger row of an idempotency key;
	// domain.ErrNotFound when there is none.
	VerificationRequest(ctx context.Context, key string) (VerificationRecord, error)
	// AssessmentRecorded reports whether the assessment has a ledger row.
	AssessmentRecorded(ctx context.Context, assessmentID uuid.UUID) (bool, error)
	// LockUserSkillBySkill reads the id of the profile's user skill for a
	// master skill FOR UPDATE; domain.ErrNotFound when it is not on the
	// profile.
	LockUserSkillBySkill(ctx context.Context, profileID, skillID uuid.UUID) (uuid.UUID, error)
	// InsertVerificationRequest fails with domain.ErrVerificationConflict
	// when the key or the assessment is already recorded.
	InsertVerificationRequest(ctx context.Context, r VerificationRecord) error
	// VerifyUserSkill stores the verification state of a user skill.
	VerifyUserSkill(ctx context.Context, id, assessmentID uuid.UUID, score int, key string, at time.Time) error
}

// SkillVerification is one MarkUserSkillVerified request.
type SkillVerification struct {
	UserID         uuid.UUID
	SkillID        uuid.UUID
	AssessmentID   uuid.UUID
	Score          int
	IdempotencyKey string
}

// VerificationResult is the recorded outcome of a request.
type VerificationResult struct {
	Verified   bool
	VerifiedAt time.Time
}

func (v SkillVerification) validate() error {
	switch {
	case v.UserID == uuid.Nil:
		return domain.Invalid("user_id", domain.CodeRequired)
	case v.SkillID == uuid.Nil:
		return domain.Invalid("skill_id", domain.CodeRequired)
	case v.AssessmentID == uuid.Nil:
		return domain.Invalid("assessment_id", domain.CodeRequired)
	case !domain.ValidVerificationScore(v.Score):
		return domain.Invalid("score", domain.CodeOutOfRange)
	case v.IdempotencyKey == "":
		return domain.Invalid("idempotency_key", domain.CodeRequired)
	case len(v.IdempotencyKey) > domain.MaxIdempotencyKeyLen:
		return domain.Invalid("idempotency_key", domain.CodeInvalidValue)
	}
	return nil
}

// MarkUserSkillVerified verifies a skill on the user's profile with a
// passed assessment. In one transaction it records the ledger row, sets the
// verification on the user skill, bumps the profile version and publishes
// findme.user.skill_profile_updated.v1. A replay with the same key and
// payload returns the stored result and changes nothing; the same key with
// another payload, or the same assessment under another key, is
// domain.ErrVerificationConflict. An unknown user, or a skill that is not on
// the profile, is domain.ErrNotFound.
func (s *Service) MarkUserSkillVerified(ctx context.Context, v SkillVerification) (VerificationResult, error) {
	if err := v.validate(); err != nil {
		return VerificationResult{}, err
	}
	hash := domain.VerificationRequestHash(v.UserID, v.SkillID, v.AssessmentID, v.Score)
	var out VerificationResult
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		// The profile lock serializes requests of one user, so a concurrent
		// replay waits and then reads the stored row.
		p, err := tx.LockProfile(ctx, v.UserID)
		if err != nil {
			return err
		}
		rec, err := tx.VerificationRequest(ctx, v.IdempotencyKey)
		switch {
		case err == nil:
			if rec.RequestHash != hash {
				return domain.ErrVerificationConflict
			}
			out = VerificationResult{Verified: rec.Verified, VerifiedAt: rec.CreatedAt}
			return nil
		case !isNotFound(err):
			return err
		}
		userSkillID, err := tx.LockUserSkillBySkill(ctx, p.ID, v.SkillID)
		if err != nil {
			return err
		}
		recorded, err := tx.AssessmentRecorded(ctx, v.AssessmentID)
		if err != nil {
			return err
		}
		if recorded {
			return domain.ErrVerificationConflict
		}
		// Postgres keeps microseconds: a replay returns the same time.
		now := s.now().Truncate(time.Microsecond)
		if err := tx.InsertVerificationRequest(ctx, VerificationRecord{
			UserSkillID: userSkillID, AssessmentID: v.AssessmentID, IdempotencyKey: v.IdempotencyKey,
			RequestHash: hash, Score: v.Score, Verified: true, CreatedAt: now,
		}); err != nil {
			return err
		}
		if err := tx.VerifyUserSkill(ctx, userSkillID, v.AssessmentID, v.Score, v.IdempotencyKey, now); err != nil {
			return err
		}
		out = VerificationResult{Verified: true, VerifiedAt: now}
		return s.skillProfileUpdated(ctx, tx, &p)
	})
	return out, err
}

// SkillBadge is a profile skill verified by a passed AI assessment, shown
// on the public profile (FR-638, ADR-0026 §8).
type SkillBadge struct {
	AssessmentID uuid.UUID
	SkillID      uuid.UUID
	Name         string
	Category     string
	Score        int
	IssuedAt     time.Time
}

// skillBadges returns the badges of the verified skills, newest first. A
// skill verified without an assessment reference has no badge.
func skillBadges(skills []domain.UserSkill) []SkillBadge {
	out := []SkillBadge{}
	for _, sk := range skills {
		if !sk.Verified || sk.VerifiedAt == nil || sk.VerificationReferenceID == nil || sk.VerificationScore == nil {
			continue
		}
		out = append(out, SkillBadge{
			AssessmentID: *sk.VerificationReferenceID, SkillID: sk.SkillID, Name: sk.Name, Category: sk.Category,
			Score: int(*sk.VerificationScore), IssuedAt: *sk.VerifiedAt,
		})
	}
	slices.SortStableFunc(out, func(a, b SkillBadge) int { return b.IssuedAt.Compare(a.IssuedAt) })
	return out
}
