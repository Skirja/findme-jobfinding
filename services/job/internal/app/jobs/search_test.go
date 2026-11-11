package jobs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs/jobstest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// searchStore is a jobs.SearchStore over one active public job whose view
// counter and similar-jobs read can be made to fail.
type searchStore struct {
	job         domain.Job
	failAdd     bool
	failSimilar bool
}

var errDB = errors.New("db down")

func (s *searchStore) SearchJobs(context.Context, jobs.SearchFilter) ([]jobs.Hit, int64, error) {
	return nil, 0, nil
}

func (s *searchStore) CountJobs(context.Context, jobs.SearchFilter) (int64, error) { return 0, nil }

func (s *searchStore) PublicJob(_ context.Context, slug string) (jobs.PublicJob, error) {
	if slug != s.job.Slug {
		return jobs.PublicJob{}, domain.ErrNotFound
	}
	return jobs.PublicJob{Hit: jobs.Hit{Job: s.job}}, nil
}

func (s *searchStore) SimilarJobs(context.Context, domain.Job, time.Time, int) ([]jobs.Similar, error) {
	if s.failSimilar {
		return nil, errDB
	}
	return []jobs.Similar{{ID: uuid.Must(uuid.NewV7()), Slug: "other", Title: "Other"}}, nil
}

func (s *searchStore) AddView(context.Context, uuid.UUID) (int32, error) {
	if s.failAdd {
		return 0, errDB
	}
	s.job.ViewCount++
	return s.job.ViewCount, nil
}

func (s *searchStore) SitemapJobs(context.Context, time.Time, int) ([]jobs.SitemapEntry, error) {
	return nil, nil
}

func (s *searchStore) SitemapOrganizations(context.Context, int) ([]jobs.SitemapEntry, error) {
	return nil, nil
}

func newSearchService(store *searchStore, views *jobstest.Views) *jobs.Service {
	return jobs.New(jobs.DefaultConfig(), jobs.Deps{
		Search: store, Views: views, Logos: jobstest.Logos{}, Skills: jobstest.NewSkills(nil),
	})
}

func activeJob() domain.Job {
	now := time.Now()
	return domain.Job{
		ID: uuid.Must(uuid.NewV7()), Slug: "frontend-intern-acme", Title: "Frontend Intern",
		Status: domain.JobActive, Visibility: domain.VisibilityPublic, PostedAt: &now,
	}
}

// TC-JOB-316: a view whose count could not be stored is not swallowed by
// the per-day dedup: the marker is released and the next read counts it.
func TestTC_JOB_316_FailedCountReleasesDedup(t *testing.T) {
	store := &searchStore{job: activeJob(), failAdd: true}
	svc := newSearchService(store, jobstest.NewViews())
	viewer := jobs.IPViewer("203.0.113.5")

	v, err := svc.PublicJob(t.Context(), store.job.Slug, viewer, nil)
	if err != nil || v.Job.ViewCount != 0 {
		t.Fatalf("failed count: %v %d", err, v.Job.ViewCount)
	}
	store.failAdd = false
	if v, _ = svc.PublicJob(t.Context(), store.job.Slug, viewer, nil); v.Job.ViewCount != 1 {
		t.Fatalf("retry after a failed count = %d, want 1", v.Job.ViewCount)
	}
	if v, _ = svc.PublicJob(t.Context(), store.job.Slug, viewer, nil); v.Job.ViewCount != 1 {
		t.Fatalf("same viewer again = %d, want 1", v.Job.ViewCount)
	}
}

// TC-JOB-315: similar jobs are secondary; their failure leaves the list
// empty instead of failing the detail.
func TestTC_JOB_315_SimilarFailureKeepsDetail(t *testing.T) {
	store := &searchStore{job: activeJob(), failSimilar: true}
	v, err := newSearchService(store, jobstest.NewViews()).PublicJob(t.Context(), store.job.Slug, "", nil)
	if err != nil || len(v.Similar) != 0 || v.Job.Title != "Frontend Intern" {
		t.Fatalf("detail = %+v, %v", v, err)
	}
	if _, err := newSearchService(store, jobstest.NewViews()).PublicJob(t.Context(), "missing", "", nil); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing slug = %v", err)
	}
}
