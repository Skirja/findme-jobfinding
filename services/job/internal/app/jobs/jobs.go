package jobs

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// View is a job with what the response shows next to it.
type View struct {
	Job      domain.Job
	Category *domain.Category
	// SkillNames holds the resolved names; nil when User could not answer,
	// so names read as null.
	SkillNames map[uuid.UUID]string
}

// CreateInput is a new draft (FR-301). Status, slug, counters and times in
// Job are ignored.
type CreateInput struct {
	Job domain.Job
}

// Opt is a nullable PATCH field (the organization use cases' type): Set
// reports presence, Value is nil for null.
type Opt[T any] = organization.Opt[T]

// Patch is a partial update (FR-302); nil pointers and unset Opts are left
// unchanged.
type Patch struct {
	Title, Description *string
	Requirements       Opt[string]
	EmploymentType     *domain.EmploymentType
	ExperienceLevel    *domain.ExperienceLevel
	City, Province     Opt[string]
	IsRemote           *bool
	SalaryMin          Opt[int64]
	SalaryMax          Opt[int64]
	Currency           *string
	DurationMonths     Opt[int32]
	StartDate          Opt[time.Time]
	Deadline           Opt[time.Time]
	ExperienceYearsMin *int32
	Visibility         *domain.Visibility
	AudienceOrgID      Opt[uuid.UUID]
	CategoryID         Opt[uuid.UUID]
	RequiredSkills     *[]uuid.UUID
	NiceSkills         *[]uuid.UUID
	IsFeatured         *bool
	IsSponsored        *bool
}

func apply[T any](dst **T, o Opt[T]) {
	if o.Set {
		*dst = o.Value
	}
}

func set[T any](dst *T, p *T) {
	if p != nil {
		*dst = *p
	}
}

func (p Patch) applyTo(j *domain.Job) {
	set(&j.Title, p.Title)
	set(&j.Description, p.Description)
	apply(&j.Requirements, p.Requirements)
	set(&j.EmploymentType, p.EmploymentType)
	set(&j.ExperienceLevel, p.ExperienceLevel)
	apply(&j.City, p.City)
	apply(&j.Province, p.Province)
	set(&j.IsRemote, p.IsRemote)
	apply(&j.SalaryMin, p.SalaryMin)
	apply(&j.SalaryMax, p.SalaryMax)
	set(&j.Currency, p.Currency)
	apply(&j.DurationMonths, p.DurationMonths)
	apply(&j.StartDate, p.StartDate)
	apply(&j.Deadline, p.Deadline)
	set(&j.ExperienceYearsMin, p.ExperienceYearsMin)
	set(&j.Visibility, p.Visibility)
	apply(&j.AudienceOrgID, p.AudienceOrgID)
	apply(&j.CategoryID, p.CategoryID)
	set(&j.RequiredSkills, p.RequiredSkills)
	set(&j.NiceSkills, p.NiceSkills)
	set(&j.IsFeatured, p.IsFeatured)
	set(&j.IsSponsored, p.IsSponsored)
}

// checkSkills fails with a field error when an id is not in the master list
// (FR-301). Only ids not already on the job are looked up.
func (s *Service) checkSkills(ctx context.Context, j domain.Job, known []uuid.UUID) error {
	var ids []uuid.UUID
	for _, id := range slices.Concat(j.RequiredSkills, j.NiceSkills) {
		if !slices.Contains(known, id) {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	names, err := s.skillNames(ctx, ids, true)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, ok := names[id]; ok {
			continue
		}
		if slices.Contains(j.RequiredSkills, id) {
			return domain.Invalid("required_skills", domain.CodeInvalidValue)
		}
		return domain.Invalid("nice_to_have_skills", domain.CodeInvalidValue)
	}
	return nil
}

// checkReferences validates what lives in the job schema: the category and
// the audience. A campus organization posts only campus-only jobs for
// itself (FR-517, FR-802); a company may target any live campus.
func checkReferences(ctx context.Context, sc scope, j domain.Job) error {
	if j.CategoryID != nil {
		if _, err := sc.tx.Category(ctx, *j.CategoryID); errors.Is(err, domain.ErrNotFound) {
			return domain.Invalid("category_id", domain.CodeInvalidValue)
		} else if err != nil {
			return err
		}
	}
	if sc.org.Type == domain.TypeCampus {
		if j.Visibility != domain.VisibilityCampusOnly {
			return domain.Invalid("visibility", domain.CodeInvalidValue)
		}
		if *j.AudienceOrgID != sc.org.ID {
			return domain.Invalid("audience_organization_id", domain.CodeInvalidValue)
		}
		return nil
	}
	if j.Visibility != domain.VisibilityCampusOnly {
		return nil
	}
	o, err := sc.tx.Organization(ctx, *j.AudienceOrgID)
	if errors.Is(err, domain.ErrNotFound) || (err == nil && o.Type != domain.TypeCampus) {
		return domain.Invalid("audience_organization_id", domain.CodeInvalidValue)
	}
	return err
}

// checkPremium refuses a featured or sponsored flag the plan does not allow
// (FR-307, FR-308). It runs only when a flag is switched on (or at
// publish), so it reads Payment directly: a plan that just expired never
// lets a new flag through.
func (s *Service) checkPremium(ctx context.Context, orgID uuid.UUID, featured, sponsored bool) error {
	if !featured && !sponsored {
		return nil
	}
	e, err := s.d.Entitlements.Get(ctx, orgID)
	if err != nil {
		return err
	}
	if (featured && !e.Featured) || (sponsored && !e.Sponsored) {
		return domain.ErrForbidden
	}
	return nil
}

// nextSlug returns base or the first free base-<n>.
func nextSlug(base string, taken []string) string {
	used := map[string]bool{}
	for _, t := range taken {
		used[t] = true
	}
	if !used[base] {
		return base
	}
	for n := 2; ; n++ {
		if c := base + "-" + strconv.Itoa(n); !used[c] {
			return c
		}
	}
}

// insert stores a new job with a unique slug, retrying when a concurrent
// insert takes it.
func insert(ctx context.Context, sc scope, j *domain.Job) error {
	base := domain.JobSlugBase(j.Title, sc.org.Slug)
	taken, err := sc.tx.JobSlugsWithPrefix(ctx, base)
	if err != nil {
		return err
	}
	j.Slug = nextSlug(base, taken)
	return sc.tx.InsertJob(ctx, *j)
}

// withSlugRetry runs fn again when a concurrent insert took the slug.
func withSlugRetry(fn func() error) error {
	for range 3 {
		if err := fn(); !errors.Is(err, domain.ErrSlugTaken) {
			return err
		}
	}
	return fmt.Errorf("job slug: %w", domain.ErrSlugTaken)
}

// Create stores a new draft of the caller's organization (FR-301, FR-310).
func (s *Service) Create(ctx context.Context, a Actor, in CreateInput) (View, error) {
	j := in.Job
	domain.NormalizeJob(&j)
	if err := domain.ValidateJob(j); err != nil {
		return View{}, err
	}
	now := s.now()
	if err := domain.ValidateDeadline(j, domain.JobToday(now)); err != nil {
		return View{}, err
	}
	var (
		out domain.Job
		cat *domain.Category
	)
	err := withSlugRetry(func() error {
		return s.within(ctx, a, func(ctx context.Context, sc scope) error {
			if err := checkReferences(ctx, sc, j); err != nil {
				return err
			}
			if err := s.checkSkills(ctx, j, nil); err != nil {
				return err
			}
			if err := s.checkPremium(ctx, sc.org.ID, j.IsFeatured, j.IsSponsored); err != nil {
				return err
			}
			n := j
			n.ID, n.OrganizationID = newID(), sc.org.ID
			n.Status, n.Moderation = domain.JobDraft, domain.ModerationPending
			n.ViewCount, n.ApplicationCount, n.PostedAt, n.ClosedAt = 0, 0, nil, nil
			n.CreatedAt, n.UpdatedAt = now, now
			if err := insert(ctx, sc, &n); err != nil {
				return err
			}
			out = n
			var err error
			cat, err = category(ctx, sc.tx, n)
			return err
		})
	})
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, out, cat)
}

// Update applies a partial update to a draft or active job (FR-302).
func (s *Service) Update(ctx context.Context, a Actor, id uuid.UUID, p Patch) (View, error) {
	var (
		out domain.Job
		cat *domain.Category
	)
	err := s.within(ctx, a, func(ctx context.Context, sc scope) error {
		j, err := sc.tx.LockJob(ctx, sc.org.ID, id)
		if err != nil {
			return err
		}
		if !j.Editable() {
			return domain.ErrConflict
		}
		before := j
		p.applyTo(&j)
		// The audience is fixed once a job is published (FR-802, ADR-0022):
		// saved jobs, applications and alerts were made for it.
		if before.Status != domain.JobDraft && audienceChanged(before, j) {
			return domain.Invalid("visibility", domain.CodeInvalidValue)
		}
		domain.NormalizeJob(&j)
		if err := domain.ValidateJob(j); err != nil {
			return err
		}
		now := s.now()
		if p.Deadline.Set {
			if err := domain.ValidateDeadline(j, domain.JobToday(now)); err != nil {
				return err
			}
		}
		if err := checkReferences(ctx, sc, j); err != nil {
			return err
		}
		if err := s.checkSkills(ctx, j, slices.Concat(before.RequiredSkills, before.NiceSkills)); err != nil {
			return err
		}
		if err := s.checkPremium(ctx, sc.org.ID, j.IsFeatured && !before.IsFeatured, j.IsSponsored && !before.IsSponsored); err != nil {
			return err
		}
		j.UpdatedAt = now
		if err := sc.tx.UpdateJob(ctx, j); err != nil {
			return err
		}
		out = j
		cat, err = category(ctx, sc.tx, j)
		return err
	})
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, out, cat)
}

// Get reads a job for management: a member of the owning organization, or
// an admin (API.md §6.5).
func (s *Service) Get(ctx context.Context, a Actor, id uuid.UUID) (View, error) {
	var (
		j   domain.Job
		cat *domain.Category
	)
	read := func(ctx context.Context, tx Tx, find func() (domain.Job, error)) error {
		var err error
		if j, err = find(); err != nil {
			return err
		}
		cat, err = category(ctx, tx, j)
		return err
	}
	var err error
	if a.Role == domain.RoleAdmin {
		err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
			return read(ctx, tx, func() (domain.Job, error) { return tx.JobByID(ctx, id) })
		})
	} else {
		err = s.within(ctx, a, func(ctx context.Context, sc scope) error {
			return read(ctx, sc.tx, func() (domain.Job, error) { return sc.tx.Job(ctx, sc.org.ID, id) })
		})
	}
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, j, cat)
}

// Delete soft-deletes a job in any status (FR-303).
func (s *Service) Delete(ctx context.Context, a Actor, id uuid.UUID) error {
	return s.within(ctx, a, func(ctx context.Context, sc scope) error {
		ok, err := sc.tx.DeleteJob(ctx, sc.org.ID, id, s.now())
		if err == nil && !ok {
			return domain.ErrNotFound
		}
		return err
	})
}

// Close moves an active job to closed (FR-305).
func (s *Service) Close(ctx context.Context, a Actor, id uuid.UUID) (View, error) {
	var (
		out domain.Job
		cat *domain.Category
	)
	err := s.within(ctx, a, func(ctx context.Context, sc scope) error {
		j, err := sc.tx.LockJob(ctx, sc.org.ID, id)
		if err != nil {
			return err
		}
		if err := j.Close(s.now()); err != nil {
			return err
		}
		if err := sc.tx.UpdateJob(ctx, j); err != nil {
			return err
		}
		out = j
		cat, err = category(ctx, sc.tx, j)
		return err
	})
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, out, cat)
}

// Duplicate copies a job into a new draft (FR-309).
func (s *Service) Duplicate(ctx context.Context, a Actor, id uuid.UUID) (View, error) {
	var (
		out domain.Job
		cat *domain.Category
	)
	err := withSlugRetry(func() error {
		return s.within(ctx, a, func(ctx context.Context, sc scope) error {
			j, err := sc.tx.Job(ctx, sc.org.ID, id)
			if err != nil {
				return err
			}
			d := j.Duplicate(newID(), "", s.now())
			if err := insert(ctx, sc, &d); err != nil {
				return err
			}
			out = d
			cat, err = category(ctx, sc.tx, d)
			return err
		})
	})
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, out, cat)
}

// ListQuery is a my-jobs request (FR-306).
type ListQuery struct {
	Status         *domain.JobStatus
	ByApplications bool
	Page, PerPage  int
}

// JobPage is a page of the caller's organization's jobs.
type JobPage struct {
	Items  []domain.Job
	Total  int64
	Counts map[domain.JobStatus]int64
}

// ListMine lists the jobs of the caller's organization (FR-306).
func (s *Service) ListMine(ctx context.Context, a Actor, q ListQuery) (JobPage, error) {
	var out JobPage
	err := s.within(ctx, a, func(ctx context.Context, sc scope) error {
		counts, err := sc.tx.CountJobs(ctx, sc.org.ID)
		if err != nil {
			return err
		}
		items, err := sc.tx.ListJobs(ctx, sc.org.ID, ListFilter{
			Status: q.Status, ByApplications: q.ByApplications, Limit: q.PerPage, Offset: (q.Page - 1) * q.PerPage,
		})
		if err != nil {
			return err
		}
		out = JobPage{Items: items, Counts: counts}
		if q.Status != nil {
			out.Total = counts[*q.Status]
		} else {
			for _, n := range counts {
				out.Total += n
			}
		}
		return nil
	})
	return out, err
}

// PublishEntitlements returns what the caller's organization can publish
// now (the publish confirmation, FR-304), read from Payment so posts bought
// a moment ago show at once.
func (s *Service) PublishEntitlements(ctx context.Context, a Actor) (Entitlements, error) {
	var orgID uuid.UUID
	if err := s.within(ctx, a, func(_ context.Context, sc scope) error {
		orgID = sc.org.ID
		return nil
	}); err != nil {
		return Entitlements{}, err
	}
	return s.d.Entitlements.Get(ctx, orgID)
}

// CategoryNode is a top-level category and its subcategories.
type CategoryNode struct {
	domain.Category
	Children []domain.Category
}

// Categories returns the category tree by name (FR-317).
func (s *Service) Categories(ctx context.Context) ([]CategoryNode, error) {
	var all []domain.Category
	if err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		all, err = tx.Categories(ctx)
		return err
	}); err != nil {
		return nil, err
	}
	var out []CategoryNode
	idx := map[uuid.UUID]int{}
	for _, c := range all {
		if c.ParentID == nil {
			idx[c.ID] = len(out)
			out = append(out, CategoryNode{Category: c, Children: []domain.Category{}})
		}
	}
	for _, c := range all {
		if c.ParentID != nil {
			if i, ok := idx[*c.ParentID]; ok {
				out[i].Children = append(out[i].Children, c)
			}
		}
	}
	return out, nil
}

// category reads the category of a job inside the caller's transaction;
// nil without one.
func category(ctx context.Context, tx Tx, j domain.Job) (*domain.Category, error) {
	if j.CategoryID == nil {
		return nil, nil
	}
	c, err := tx.Category(ctx, *j.CategoryID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// view adds the skill names to a job and its category. A failed name
// lookup leaves the names unresolved instead of failing the read.
func (s *Service) view(ctx context.Context, j domain.Job, cat *domain.Category) (View, error) {
	v := View{Job: j, Category: cat}
	ids := slices.Concat(j.RequiredSkills, j.NiceSkills)
	if len(ids) == 0 {
		v.SkillNames = map[uuid.UUID]string{}
		return v, nil
	}
	names, err := s.skillNames(ctx, ids, false)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "resolve skill names failed", "job_id", j.ID, "error", err)
		return v, nil
	}
	v.SkillNames = names
	return v, nil
}

// requestKey is a replay identity for an entitlement call (at most 255
// characters).
func requestKey(parts ...string) string { return strings.Join(parts, ":") }
