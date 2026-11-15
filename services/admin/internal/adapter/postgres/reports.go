package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Postgres error codes and the constraints they are mapped from.
const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
	openReportIndex     = "uq_reports_open_per_reporter"
	contentSlugIndex    = "idx_cms_content_slug"
	contentParentFK     = "fk_cms_content_parent"
)

func pgError(err error, code, constraint string) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == code && pe.ConstraintName == constraint
}

// Reports implements moderation.Reports over admin.reports and
// admin.moderation_logs (ERD §10.1, §10.2).
type Reports struct {
	db *pgxpool.Pool
	tx pgtx.Runner
}

var _ moderation.Reports = (*Reports)(nil)

// NewReports builds the store over pool.
func NewReports(pool *pgxpool.Pool) *Reports {
	return &Reports{db: pool, tx: pgtx.Pool{DB: pool}}
}

// Create implements moderation.Reports.
func (s *Reports) Create(ctx context.Context, r domain.NewReport) (domain.Report, error) {
	row, err := sqlc.New(s.db).InsertReport(ctx, sqlc.InsertReportParams{
		ReporterID: r.ReporterID, TargetType: r.TargetType, TargetID: r.TargetID, Reason: r.Reason, Description: r.Description,
	})
	if pgError(err, uniqueViolation, openReportIndex) {
		return domain.Report{}, domain.ErrAlreadyReported
	}
	if err != nil {
		return domain.Report{}, err
	}
	return report(row), nil
}

// Get implements moderation.Reports.
func (s *Reports) Get(ctx context.Context, id uuid.UUID) (domain.Report, error) {
	row, err := sqlc.New(s.db).GetReport(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Report{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Report{}, err
	}
	return report(row), nil
}

// List implements moderation.Reports.
func (s *Reports) List(ctx context.Context, f domain.ReportFilter, offset int64, limit int32) ([]domain.Report, int64, error) {
	q := sqlc.New(s.db)
	status, target := optText(f.Status), optText(f.TargetType)
	total, err := q.CountReports(ctx, sqlc.CountReportsParams{Status: status, TargetType: target})
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.ListReports(ctx, sqlc.ListReportsParams{Status: status, TargetType: target, RowOffset: offset, RowLimit: int64(limit)})
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.Report, len(rows))
	for i, r := range rows {
		out[i] = report(r)
	}
	return out, total, nil
}

// Decide implements moderation.Reports: the conditional update and the log
// rows commit together or not at all.
func (s *Reports) Decide(ctx context.Context, d domain.ReportDecision, logs []domain.NewLog) (domain.Report, error) {
	var out domain.Report
	err := s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlc.New(tx)
		row, err := q.DecideReport(ctx, sqlc.DecideReportParams{
			NewStatus: d.To, AdminID: pgtype.UUID{Bytes: d.AdminID, Valid: true}, Note: d.Note, ID: d.ReportID, FromStatuses: d.From,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			if _, gerr := q.GetReport(ctx, d.ReportID); errors.Is(gerr, pgx.ErrNoRows) {
				return domain.ErrNotFound
			}
			return domain.ErrInvalidState
		}
		if err != nil {
			return err
		}
		logStore := NewModerationLogs(tx)
		for _, l := range logs {
			if err := logStore.Insert(ctx, l); err != nil {
				return err
			}
		}
		out = report(row)
		return nil
	})
	return out, err
}

// CountOpen implements moderation.Reports.
func (s *Reports) CountOpen(ctx context.Context) (int64, error) {
	return sqlc.New(s.db).CountOpenReports(ctx)
}

func report(r sqlc.Report) domain.Report {
	out := domain.Report{
		ID: r.ID, ReporterID: r.ReporterID, TargetType: r.TargetType, TargetID: r.TargetID, Reason: r.Reason,
		Description: r.Description, Status: r.Status, ResolutionNote: r.ResolutionNote, ResolvedAt: r.ResolvedAt,
		CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
	if r.ResolvedBy.Valid {
		id := uuid.UUID(r.ResolvedBy.Bytes)
		out.ResolvedBy = &id
	}
	return out
}
