package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/assessment"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

var _ assessment.Store = (*Store)(nil)

func optInt(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int32)
	return &n
}

func optUTC(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

func assessmentOf(r sqlc.GetSkillAssessmentRow) domain.Assessment {
	a := domain.Assessment{
		ID: r.ID, UserID: r.UserID, SkillID: r.SkillID, Title: r.Title,
		Questions: nonNil(fromJSON[[]domain.Question](r.Questions)),
		Score:     optInt(r.Score), BestScore: optInt(r.BestScore), Passed: r.Passed,
		MaxAttempts: int(r.MaxAttempts), AttemptsUsed: int(r.AttemptsUsed),
		StartedAt: optUTC(r.StartedAt), ExpiresAt: optUTC(r.ExpiresAt), CompletedAt: optUTC(r.CompletedAt),
	}
	if r.SessionID.Valid {
		id := uuid.UUID(r.SessionID.Bytes)
		a.SessionID = &id
	}
	return a
}

// UpsertAssessments implements assessment.Store.
func (s *Store) UpsertAssessments(ctx context.Context, user uuid.UUID, skills []domain.SkillInfo) error {
	ids := make([]uuid.UUID, len(skills))
	titles := make([]string, len(skills))
	for i, sk := range skills {
		ids[i], titles[i] = sk.ID, sk.Name
	}
	return s.q.UpsertSkillAssessments(ctx, sqlc.UpsertSkillAssessmentsParams{UserID: user, SkillIds: ids, Titles: titles})
}

// ListAssessments implements assessment.Store.
func (s *Store) ListAssessments(ctx context.Context, user uuid.UUID, skillIDs []uuid.UUID) ([]domain.Assessment, error) {
	rows, err := s.q.ListSkillAssessments(ctx, sqlc.ListSkillAssessmentsParams{UserID: user, SkillIds: skillIDs})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Assessment, len(rows))
	for i, r := range rows {
		out[i] = assessmentOf(sqlc.GetSkillAssessmentRow(r))
	}
	return out, nil
}

// GetAssessment implements assessment.Store.
func (s *Store) GetAssessment(ctx context.Context, user, id uuid.UUID) (domain.Assessment, error) {
	r, err := s.q.GetSkillAssessment(ctx, sqlc.GetSkillAssessmentParams{ID: id, UserID: user})
	if err != nil {
		return domain.Assessment{}, notFound(err)
	}
	return assessmentOf(r), nil
}

// OpenSession implements assessment.Store.
func (s *Store) OpenSession(ctx context.Context, sess assessment.Session) (bool, error) {
	q, err := toJSON(sess.Questions)
	if err != nil {
		return false, err
	}
	n, err := s.q.OpenAssessmentSession(ctx, sqlc.OpenAssessmentSessionParams{
		SessionID: optUUID(&sess.SessionID), Questions: q, StartedAt: &sess.StartedAt, ExpiresAt: &sess.ExpiresAt,
		ID: sess.AssessmentID, UserID: sess.UserID, AttemptsUsed: toInt32(sess.AttemptsBefore), Now: &sess.Now,
	})
	return n == 1, err
}

// ExpireSession implements assessment.Store.
func (s *Store) ExpireSession(ctx context.Context, user, id, session uuid.UUID, at time.Time) (bool, error) {
	n, err := s.q.ExpireAssessmentSession(ctx, sqlc.ExpireAssessmentSessionParams{
		CompletedAt: &at, ID: id, UserID: user, SessionID: optUUID(&session),
	})
	return n == 1, err
}

// errNotOpen rolls back a grade whose session is no longer open.
var errNotOpen = errors.New("session not open")

// SaveGrade implements assessment.Store: the grade, the badge and its
// outbox event in one transaction.
func (s *Store) SaveGrade(ctx context.Context, g assessment.Grade, badge *domain.Badge, ev *outbox.Event) (assessment.Attempts, bool, error) {
	var att assessment.Attempts
	err := s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlc.New(tx)
		row, err := q.GradeAssessmentSession(ctx, sqlc.GradeAssessmentSessionParams{
			CompletedAt: &g.CompletedAt, Score: pgtype.Int4{Int32: toInt32(g.Score), Valid: true}, Passed: g.Passed,
			ID: g.AssessmentID, UserID: g.UserID, SessionID: optUUID(&g.SessionID),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return errNotOpen
		}
		if err != nil {
			return err
		}
		att = assessment.Attempts{Used: int(row.AttemptsUsed), Max: int(row.MaxAttempts)}
		if badge == nil {
			return nil
		}
		if err := q.InsertSkillBadge(ctx, sqlc.InsertSkillBadgeParams{
			ID: badge.ID, AssessmentID: badge.AssessmentID, UserID: badge.UserID, SkillID: badge.SkillID,
			Score: toInt32(badge.Score), VerificationStatus: string(badge.Verification), IssuedAt: badge.IssuedAt,
		}); err != nil {
			return err
		}
		if ev == nil {
			return nil
		}
		_, err = s.outbox.Add(ctx, tx, *ev)
		return err
	})
	if errors.Is(err, errNotOpen) {
		return assessment.Attempts{}, false, nil
	}
	if err != nil {
		return assessment.Attempts{}, false, err
	}
	return att, true, nil
}

// SetBadgeVerification implements assessment.Store.
func (s *Store) SetBadgeVerification(ctx context.Context, id uuid.UUID, st domain.VerificationStatus) error {
	return s.q.SetSkillBadgeVerification(ctx, sqlc.SetSkillBadgeVerificationParams{VerificationStatus: string(st), ID: id})
}

// AssessmentBadge implements assessment.Store.
func (s *Store) AssessmentBadge(ctx context.Context, user, assessmentID uuid.UUID) (domain.Badge, error) {
	r, err := s.q.GetAssessmentSkillBadge(ctx, sqlc.GetAssessmentSkillBadgeParams{AssessmentID: assessmentID, UserID: user})
	if err != nil {
		return domain.Badge{}, notFound(err)
	}
	return domain.Badge{
		ID: r.ID, AssessmentID: r.AssessmentID, UserID: r.UserID, SkillID: r.SkillID, Score: int(r.Score),
		Verification: domain.VerificationStatus(r.VerificationStatus), IssuedAt: r.IssuedAt.UTC(),
	}, nil
}

// PendingBadges implements assessment.Store.
func (s *Store) PendingBadges(ctx context.Context, limit int) ([]domain.Badge, error) {
	rows, err := s.q.ListPendingSkillBadges(ctx, toInt32(limit))
	if err != nil {
		return nil, err
	}
	out := make([]domain.Badge, len(rows))
	for i, r := range rows {
		out[i] = domain.Badge{
			ID: r.ID, AssessmentID: r.AssessmentID, UserID: r.UserID, SkillID: r.SkillID, Score: int(r.Score),
			Verification: domain.VerificationStatus(r.VerificationStatus), IssuedAt: r.IssuedAt.UTC(),
		}
	}
	return out, nil
}

// ListBadges implements assessment.Store.
func (s *Store) ListBadges(ctx context.Context, user uuid.UUID) ([]domain.Badge, error) {
	rows, err := s.q.ListSkillBadges(ctx, user)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Badge, len(rows))
	for i, r := range rows {
		out[i] = domain.Badge{
			ID: r.ID, AssessmentID: r.AssessmentID, UserID: r.UserID, SkillID: r.SkillID, Score: int(r.Score),
			Verification: domain.VerificationStatus(r.VerificationStatus), IssuedAt: r.IssuedAt.UTC(), Title: r.Title,
		}
	}
	return out, nil
}

// deleteUserAssessments erases a user's badges and assessments (ADR-0026
// §10).
func deleteUserAssessments(ctx context.Context, q *sqlc.Queries, user uuid.UUID) error {
	if err := q.DeleteUserSkillBadges(ctx, user); err != nil {
		return err
	}
	return q.DeleteUserSkillAssessments(ctx, user)
}
