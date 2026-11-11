package jobs

// Public job search and the public job detail (SRS FR-311–FR-318, API.md
// §6.3–6.4, ADR-0014, slice S7). Public jobs are searchable by everyone;
// campus_only jobs join for students verified by their campus (S10,
// ADR-0022).

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// SearchSort is the order of the search results (FR-313).
type SearchSort string

// Search orders. Sponsored, then featured jobs come first in each
// (FR-307, FR-308).
const (
	SortPosted    SearchSort = "posted_at:desc"
	SortSalary    SearchSort = "salary:desc"
	SortRelevance SearchSort = "relevance"
)

// Search limits (FR-314, OpenAPI search.yaml).
const (
	DefaultPerPage = 20
	MaxPerPage     = 100
	MaxQueryLen    = 200
	// MaxSimilar caps the similar jobs of a detail (FR-315).
	MaxSimilar = 4
)

// SearchQuery is a search request. Nil pointers and empty lists do not
// filter.
type SearchQuery struct {
	Q                  string
	EmploymentTypes    []domain.EmploymentType
	ExperienceLevels   []domain.ExperienceLevel
	City, Province     *string
	IsRemote           *bool
	SalaryMin          *int64
	SalaryMax          *int64
	CategoryID         *uuid.UUID
	OrganizationID     *uuid.UUID
	ExperienceYearsMax *int32
	Sort               SearchSort
	Page, PerPage      int
	// Campuses are the campuses whose campus_only jobs join the results:
	// the ones that verified the caller (S10). Set by Search.
	Campuses []uuid.UUID
}

// SearchFilter is a validated query for the store: Today is the current
// Asia/Jakarta date (jobs past their deadline are left out).
type SearchFilter struct {
	SearchQuery
	Today         time.Time
	Limit, Offset int
}

// OrgCard is the organization shown with a job.
type OrgCard struct {
	ID           uuid.UUID
	Type         domain.OrgType
	Name, Slug   string
	LogoKey      *string
	Verification domain.VerificationStatus
}

// Hit is a public job with its organization.
type Hit struct {
	Job domain.Job
	Org OrgCard
}

// PublicJob is a public job with what its detail shows next to it.
type PublicJob struct {
	Hit
	Category *domain.Category
}

// Similar is a short entry of the similar jobs (FR-315).
type Similar struct {
	ID             uuid.UUID
	Slug, Title    string
	OrgName        string
	EmploymentType domain.EmploymentType
	City           *string
	IsRemote       bool
	PostedAt       time.Time
}

// SearchStore holds the public reads of the job schema. They are single
// statements and need no transaction.
type SearchStore interface {
	// SearchJobs returns a page and the number of all matches; the total
	// is 0 when the page is empty.
	SearchJobs(ctx context.Context, f SearchFilter) ([]Hit, int64, error)
	CountJobs(ctx context.Context, f SearchFilter) (int64, error)
	// PublicJob is an active, closed or expired job (public or
	// campus_only) of a live organization that is not rejected; anything
	// else is domain.ErrNotFound.
	PublicJob(ctx context.Context, slug string) (PublicJob, error)
	SimilarJobs(ctx context.Context, j domain.Job, today time.Time, limit int) ([]Similar, error)
	// AddView counts one view and returns the new count.
	AddView(ctx context.Context, id uuid.UUID) (int32, error)
	SitemapJobs(ctx context.Context, today time.Time, limit int) ([]SitemapEntry, error)
	SitemapOrganizations(ctx context.Context, limit int) ([]SitemapEntry, error)
}

// ViewDedup remembers who viewed a job on a day (Valkey, ADR-0011):
// FirstView is true only for the first view of viewer on day; Forget drops
// that mark again, so a view that could not be stored counts next time.
type ViewDedup interface {
	FirstView(ctx context.Context, jobID uuid.UUID, viewer string, day time.Time) (bool, error)
	Forget(ctx context.Context, jobID uuid.UUID, viewer string, day time.Time) error
}

// LogoSigner signs a short-lived download URL of an organization logo.
type LogoSigner interface {
	LogoURL(ctx context.Context, key string) (string, error)
}

// HitView is a search result with its signed logo URL.
type HitView struct {
	Hit
	LogoURL *string
}

// SearchPage is a page of results and the total count.
type SearchPage struct {
	Items []HitView
	Total int64
}

// Search lists the searchable jobs for caller (nil when anonymous):
// public jobs and the campus_only jobs of the campuses that verified the
// caller (FR-311–FR-314, FR-318, FR-802).
func (s *Service) Search(ctx context.Context, caller *Actor, q SearchQuery) (SearchPage, error) {
	q.Q = strings.TrimSpace(q.Q)
	if utf8.RuneCountInString(q.Q) > MaxQueryLen {
		return SearchPage{}, domain.Invalid("q", domain.CodeOutOfRange)
	}
	if q.SalaryMin != nil && q.SalaryMax != nil && *q.SalaryMin > *q.SalaryMax {
		return SearchPage{}, domain.Invalid("salary_min", domain.CodeOutOfRange)
	}
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PerPage < 1 {
		q.PerPage = DefaultPerPage
	}
	q.PerPage = min(q.PerPage, MaxPerPage)
	if q.Sort == "" || (q.Sort == SortRelevance && q.Q == "") {
		q.Sort = SortPosted
	}
	q.Campuses = s.campusesOf(ctx, caller)
	f := SearchFilter{
		SearchQuery: q, Today: domain.JobToday(s.now()),
		Limit: q.PerPage, Offset: (q.Page - 1) * q.PerPage,
	}
	hits, total, err := s.d.Search.SearchJobs(ctx, f)
	if err != nil {
		return SearchPage{}, err
	}
	if len(hits) == 0 && f.Offset > 0 {
		// A page past the end still reports how many matches there are.
		if total, err = s.d.Search.CountJobs(ctx, f); err != nil {
			return SearchPage{}, err
		}
	}
	out := SearchPage{Total: total, Items: make([]HitView, 0, len(hits))}
	logos := s.logoURLs(ctx, hits)
	for _, h := range hits {
		v := HitView{Hit: h}
		if h.Org.LogoKey != nil {
			if u, ok := logos[*h.Org.LogoKey]; ok {
				v.LogoURL = &u
			}
		}
		out.Items = append(out.Items, v)
	}
	return out, nil
}

// logoURLs signs each distinct logo once. A logo that cannot be signed is
// left out (the card shows initials) instead of failing the read.
func (s *Service) logoURLs(ctx context.Context, hits []Hit) map[string]string {
	out := map[string]string{}
	for _, h := range hits {
		k := h.Org.LogoKey
		if k == nil {
			continue
		}
		if _, done := out[*k]; done {
			continue
		}
		u, err := s.d.Logos.LogoURL(ctx, *k)
		if err != nil {
			s.d.Logger.WarnContext(ctx, "sign logo failed", "organization_id", h.Org.ID, "error", err)
			continue
		}
		out[*k] = u
	}
	return out
}

// PublicView is the public job detail (FR-315, FR-316).
type PublicView struct {
	View
	Org     OrgCard
	LogoURL *string
	Similar []Similar
}

// Viewer identifies who reads a job for the per-day view count: the user
// of a valid token, else the client IP. Empty counts no view.
type Viewer string

// UserViewer is a signed-in viewer.
func UserViewer(id uuid.UUID) Viewer { return Viewer("user:" + id.String()) }

// IPViewer is an anonymous viewer.
func IPViewer(ip string) Viewer {
	if ip == "" {
		return ""
	}
	return Viewer("ip:" + ip)
}

// PublicJob reads a job by slug for caller (nil when anonymous) (FR-315).
// A campus_only job is served only to a student its campus verified
// (FR-802); anyone else gets domain.ErrNotFound. A read of an active job
// counts one view per viewer per day (FR-316); the count is best effort and
// never fails the read.
func (s *Service) PublicJob(ctx context.Context, slug string, viewer Viewer, caller *Actor) (PublicView, error) {
	p, err := s.d.Search.PublicJob(ctx, slug)
	if err != nil {
		return PublicView{}, err
	}
	if p.Job.Visibility == domain.VisibilityCampusOnly {
		if err := s.checkCampusJob(ctx, caller, p.Job.AudienceOrgID); err != nil {
			return PublicView{}, err
		}
	}
	now := s.now()
	today := domain.JobToday(now)
	if p.Job.Status == domain.JobActive && viewer != "" {
		p.Job.ViewCount = s.countView(ctx, p.Job, string(viewer), today)
	}
	// Similar jobs are secondary: a failed read leaves the list empty.
	similar, err := s.d.Search.SimilarJobs(ctx, p.Job, today, MaxSimilar)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "similar jobs failed", "job_id", p.Job.ID, "error", err)
		similar = nil
	}
	v, err := s.view(ctx, p.Job, p.Category)
	if err != nil {
		return PublicView{}, err
	}
	out := PublicView{View: v, Org: p.Org, Similar: similar}
	if logos := s.logoURLs(ctx, []Hit{p.Hit}); p.Org.LogoKey != nil {
		if u, ok := logos[*p.Org.LogoKey]; ok {
			out.LogoURL = &u
		}
	}
	return out, nil
}

// countView adds the view when it is the viewer's first of the day and
// returns the count to show.
func (s *Service) countView(ctx context.Context, j domain.Job, viewer string, day time.Time) int32 {
	first, err := s.d.Views.FirstView(ctx, j.ID, viewer, day)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "view dedup failed", "job_id", j.ID, "error", err)
		return j.ViewCount
	}
	if !first {
		return j.ViewCount
	}
	n, err := s.d.Search.AddView(ctx, j.ID)
	if errors.Is(err, domain.ErrNotFound) {
		return j.ViewCount
	}
	if err != nil {
		s.d.Logger.WarnContext(ctx, "count view failed", "job_id", j.ID, "error", err)
		if err := s.d.Views.Forget(ctx, j.ID, viewer, day); err != nil {
			s.d.Logger.WarnContext(ctx, "view dedup forget failed", "job_id", j.ID, "error", err)
		}
		return j.ViewCount
	}
	return n
}
