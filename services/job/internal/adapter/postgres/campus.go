package postgres

// Campus directory and statistics (campus.sql; S10, ADR-0022).

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/campus"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// CampusStore implements campus.Store.
type CampusStore struct{ s *Store }

var _ campus.Store = (*CampusStore)(nil)

// NewCampusStore builds a CampusStore over pool.
func NewCampusStore(pool *pgxpool.Pool) *CampusStore { return &CampusStore{s: NewStore(pool)} }

func (c *CampusStore) read(ctx context.Context, fn func(q *sqlc.Queries) error) error {
	return c.s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error { return fn(sqlc.New(tx)) })
}

// campusLike makes LIKE wildcards in a search term literal.
var campusLike = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// MemberOrganization implements campus.Store.
func (c *CampusStore) MemberOrganization(ctx context.Context, userID uuid.UUID) (uuid.UUID, domain.OrgType, error) {
	var row sqlc.CampusMemberOrganizationRow
	err := c.read(ctx, func(q *sqlc.Queries) error {
		var err error
		row, err = q.CampusMemberOrganization(ctx, userID)
		return err
	})
	if err != nil {
		return uuid.Nil, "", notFound(err)
	}
	return row.ID, domain.OrgType(row.Type), nil
}

// Campuses implements campus.Store.
func (c *CampusStore) Campuses(ctx context.Context, q string, limit, offset int) ([]campus.Summary, int64, error) {
	pattern := campusLike.Replace(q)
	var (
		rows  []sqlc.ListCampusesRow
		total int64
	)
	err := c.read(ctx, func(qs *sqlc.Queries) error {
		var err error
		rows, err = qs.ListCampuses(ctx, sqlc.ListCampusesParams{Q: q, Pattern: pattern, PageLimit: toInt32(limit), PageOffset: toInt32(offset)})
		if err != nil {
			return err
		}
		if len(rows) == 0 && offset > 0 {
			total, err = qs.CountCampuses(ctx, sqlc.CountCampusesParams{Q: q, Pattern: pattern})
		}
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]campus.Summary, len(rows))
	for i, r := range rows {
		total = r.Total
		out[i] = campus.Summary{
			ID: r.ID, Name: r.Name, Slug: r.Slug, LogoKey: r.LogoUrl, Verification: domain.VerificationStatus(r.VerificationStatus),
		}
	}
	return out, total, nil
}

// ApplicationCounts implements campus.Store.
func (c *CampusStore) ApplicationCounts(ctx context.Context, users []uuid.UUID, r campus.Range) (campus.Counts, error) {
	out := campus.Counts{ByStatus: map[domain.ApplicationStatus]int64{}}
	if len(users) == 0 {
		return out, nil
	}
	err := c.read(ctx, func(q *sqlc.Queries) error {
		rows, err := q.CampusApplicationsByStatus(ctx, sqlc.CampusApplicationsByStatusParams{UserIds: users, AppliedFrom: r.From, AppliedTo: r.To})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out.ByStatus[domain.ApplicationStatus(row.Status)] = row.N
		}
		n, err := q.CampusStudentApplicationCounts(ctx, sqlc.CampusStudentApplicationCountsParams{UserIds: users, AppliedFrom: r.From, AppliedTo: r.To})
		out.Applying, out.InternshipTotal, out.InternshipActive = n.Applying, n.InternshipTotal, n.InternshipActive
		return err
	})
	return out, err
}

// CampusOnlyJobsActive implements campus.Store.
func (c *CampusStore) CampusOnlyJobsActive(ctx context.Context, id uuid.UUID, today time.Time) (int64, error) {
	var n int64
	err := c.read(ctx, func(q *sqlc.Queries) error {
		var err error
		n, err = q.CampusOnlyJobsActive(ctx, sqlc.CampusOnlyJobsActiveParams{CampusID: id, Today: today})
		return err
	})
	return n, err
}
