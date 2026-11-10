package postgres

import (
	"context"
	"time"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
)

// SitemapJobs implements jobs.SearchStore.
func (j *JobStore) SitemapJobs(ctx context.Context, today time.Time, limit int) ([]jobs.SitemapEntry, error) {
	var rows []sqlc.SitemapJobsRow
	if err := j.read(ctx, func(q *sqlc.Queries) error {
		var err error
		rows, err = q.SitemapJobs(ctx, sqlc.SitemapJobsParams{Today: today, PageLimit: toInt32(limit)})
		return err
	}); err != nil {
		return nil, err
	}
	out := make([]jobs.SitemapEntry, len(rows))
	for i, r := range rows {
		out[i] = jobs.SitemapEntry{Slug: r.Slug, LastMod: r.UpdatedAt}
	}
	return out, nil
}

// SitemapOrganizations implements jobs.SearchStore.
func (j *JobStore) SitemapOrganizations(ctx context.Context, limit int) ([]jobs.SitemapEntry, error) {
	var rows []sqlc.SitemapOrganizationsRow
	if err := j.read(ctx, func(q *sqlc.Queries) error {
		var err error
		rows, err = q.SitemapOrganizations(ctx, toInt32(limit))
		return err
	}); err != nil {
		return nil, err
	}
	out := make([]jobs.SitemapEntry, len(rows))
	for i, r := range rows {
		out[i] = jobs.SitemapEntry{Slug: r.Slug, LastMod: r.UpdatedAt}
	}
	return out, nil
}
