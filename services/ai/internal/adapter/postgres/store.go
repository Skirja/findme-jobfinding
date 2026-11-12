package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/career"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/resume"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Store implements resume.Store and career.Store over the ai schema
// (ERD §9.1–9.2).
type Store struct {
	q      *sqlc.Queries
	tx     pgtx.Runner
	outbox *outbox.Writer
}

var (
	_ resume.Store = (*Store)(nil)
	_ career.Store = (*Store)(nil)
)

// NewStore builds a Store over pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{q: sqlc.New(pool), tx: pgtx.Pool{DB: pool}, outbox: outbox.NewWriter("ai", NewEventStore(pool))}
}

func toJSON(v any) ([]byte, error) { return json.Marshal(v) }

func fromJSON[T any](b []byte) T {
	var v T
	if len(b) > 0 {
		_ = json.Unmarshal(b, &v)
	}
	return v
}

// nonNil returns an empty slice for nil, so the API never answers null
// for a list.
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func toInt32(n int) int32 {
	return int32(min(max(n, math.MinInt32), math.MaxInt32))
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

func optUUID(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func optText(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// SaveAnalysis implements resume.Store: the analysis and its outbox event
// in one transaction.
func (s *Store) SaveAnalysis(ctx context.Context, a domain.ResumeAnalysis, ev outbox.Event) error {
	cols := make([][]byte, 0, 5)
	for _, v := range []any{a.Breakdown, nonNil(a.Suggestions), nonNil(a.KeywordsFound), nonNil(a.KeywordsMissing), nonNil(a.FormatIssues)} {
		b, err := toJSON(v)
		if err != nil {
			return err
		}
		cols = append(cols, b)
	}
	return s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		if err := sqlc.New(tx).InsertResumeAnalysis(ctx, sqlc.InsertResumeAnalysisParams{
			ID: a.ID, UserID: a.UserID, ResumeID: optUUID(&a.ResumeID), ResumeFileName: a.ResumeFileName,
			ResumeChecksumSha256: a.ResumeChecksum, AtsScore: toInt32(a.ATSScore), ScoreBreakdown: cols[0],
			Suggestions: cols[1], KeywordsFound: cols[2], KeywordsMissing: cols[3], FormatIssues: cols[4],
			Language: string(a.Language), AiRawResponse: optText(a.RawResponse), AnalyzedAt: a.AnalyzedAt,
		}); err != nil {
			return err
		}
		_, err := s.outbox.Add(ctx, tx, ev)
		return err
	})
}

func analysisOf(id, user uuid.UUID, resumeID pgtype.UUID, fileName, checksum string, score int32,
	breakdown, suggestions, found, missing, issues []byte, lang string, at time.Time,
) domain.ResumeAnalysis {
	a := domain.ResumeAnalysis{
		ID: id, UserID: user, ResumeFileName: fileName, ResumeChecksum: checksum, ATSScore: int(score),
		Breakdown:       fromJSON[domain.ScoreBreakdown](breakdown),
		Suggestions:     nonNil(fromJSON[[]domain.Suggestion](suggestions)),
		KeywordsFound:   nonNil(fromJSON[[]string](found)),
		KeywordsMissing: nonNil(fromJSON[[]string](missing)),
		FormatIssues:    nonNil(fromJSON[[]string](issues)),
		Language:        domain.Language(lang), AnalyzedAt: at.UTC(),
	}
	if resumeID.Valid {
		a.ResumeID = resumeID.Bytes
	}
	return a
}

// ListAnalyses implements resume.Store.
func (s *Store) ListAnalyses(ctx context.Context, user uuid.UUID, resumeID *uuid.UUID, limit, offset int) ([]domain.ResumeAnalysis, int64, error) {
	total, err := s.q.CountResumeAnalyses(ctx, sqlc.CountResumeAnalysesParams{UserID: user, ResumeID: optUUID(resumeID)})
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.q.ListResumeAnalyses(ctx, sqlc.ListResumeAnalysesParams{
		UserID: user, ResumeID: optUUID(resumeID), Lim: toInt32(limit), Off: toInt32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.ResumeAnalysis, len(rows))
	for i, r := range rows {
		out[i] = analysisOf(r.ID, r.UserID, r.ResumeID, r.ResumeFileName, r.ResumeChecksumSha256, r.AtsScore,
			r.ScoreBreakdown, r.Suggestions, r.KeywordsFound, r.KeywordsMissing, r.FormatIssues, r.Language, r.AnalyzedAt)
	}
	return out, total, nil
}

// GetAnalysis implements resume.Store.
func (s *Store) GetAnalysis(ctx context.Context, user, id uuid.UUID) (domain.ResumeAnalysis, error) {
	r, err := s.q.GetResumeAnalysis(ctx, sqlc.GetResumeAnalysisParams{ID: id, UserID: user})
	if err != nil {
		return domain.ResumeAnalysis{}, notFound(err)
	}
	return analysisOf(r.ID, r.UserID, r.ResumeID, r.ResumeFileName, r.ResumeChecksumSha256, r.AtsScore,
		r.ScoreBreakdown, r.Suggestions, r.KeywordsFound, r.KeywordsMissing, r.FormatIssues, r.Language, r.AnalyzedAt), nil
}

// SaveCareerPath implements career.Store.
func (s *Store) SaveCareerPath(ctx context.Context, p domain.CareerPath) error {
	cols := make([][]byte, 0, 4)
	for _, v := range []any{nonNil(p.CurrentSkills), nonNil(p.GapSkills), nonNil(p.SuggestedPath), nonNil(p.Resources)} {
		b, err := toJSON(v)
		if err != nil {
			return err
		}
		cols = append(cols, b)
	}
	return s.q.InsertCareerPath(ctx, sqlc.InsertCareerPathParams{
		ID: p.ID, UserID: p.UserID, TargetRole: p.TargetRole, CurrentSkills: cols[0], GapSkills: cols[1],
		SuggestedPath: cols[2], Resources: cols[3], Language: string(p.Language),
		AiRawResponse: optText(p.RawResponse), GeneratedAt: p.GeneratedAt,
	})
}

func pathOf(id, user uuid.UUID, role string, cur, gaps, steps, resources []byte, lang string, at time.Time) domain.CareerPath {
	p := domain.CareerPath{
		ID: id, UserID: user, TargetRole: role,
		CurrentSkills: nonNil(fromJSON[[]domain.CurrentSkill](cur)),
		GapSkills:     nonNil(fromJSON[[]domain.GapSkill](gaps)),
		SuggestedPath: nonNil(fromJSON[[]domain.PathStep](steps)),
		Resources:     nonNil(fromJSON[[]domain.Resource](resources)),
		Language:      domain.Language(lang), GeneratedAt: at.UTC(),
	}
	for i := range p.SuggestedPath {
		p.SuggestedPath[i].Resources = nonNil(p.SuggestedPath[i].Resources)
	}
	return p
}

// ListCareerPaths implements career.Store.
func (s *Store) ListCareerPaths(ctx context.Context, user uuid.UUID, limit, offset int) ([]domain.CareerPath, int64, error) {
	total, err := s.q.CountCareerPaths(ctx, user)
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.q.ListCareerPaths(ctx, sqlc.ListCareerPathsParams{UserID: user, Lim: toInt32(limit), Off: toInt32(offset)})
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.CareerPath, len(rows))
	for i, r := range rows {
		out[i] = pathOf(r.ID, r.UserID, r.TargetRole, r.CurrentSkills, r.GapSkills, r.SuggestedPath, r.Resources, r.Language, r.GeneratedAt)
	}
	return out, total, nil
}

// GetCareerPath implements career.Store.
func (s *Store) GetCareerPath(ctx context.Context, user, id uuid.UUID) (domain.CareerPath, error) {
	r, err := s.q.GetCareerPath(ctx, sqlc.GetCareerPathParams{ID: id, UserID: user})
	if err != nil {
		return domain.CareerPath{}, notFound(err)
	}
	return pathOf(r.ID, r.UserID, r.TargetRole, r.CurrentSkills, r.GapSkills, r.SuggestedPath, r.Resources, r.Language, r.GeneratedAt), nil
}

// DeleteUserData erases a user's analyses, career paths, recommendations,
// assessments and badges inside tx, the transaction of the
// findme.user.deleted.v1 consumer (ADR-0024 §13, ADR-0025 §10, ADR-0026
// §10).
func (s *Store) DeleteUserData(ctx context.Context, tx pgx.Tx, user uuid.UUID) error {
	q := sqlc.New(tx)
	if err := q.DeleteUserResumeAnalyses(ctx, user); err != nil {
		return err
	}
	if err := q.DeleteUserCareerPaths(ctx, user); err != nil {
		return err
	}
	if err := deleteUserAssessments(ctx, q, user); err != nil {
		return err
	}
	return deleteUserRecommendations(ctx, q, user)
}

// PurgeRawResponses clears the raw LLM answers made before before (ERD §15,
// 90 days) and returns how many rows changed.
func (s *Store) PurgeRawResponses(ctx context.Context, before time.Time) (int64, error) {
	a, err := s.q.PurgeResumeRawResponses(ctx, before)
	if err != nil {
		return 0, err
	}
	b, err := s.q.PurgeCareerRawResponses(ctx, before)
	return a + b, err
}
