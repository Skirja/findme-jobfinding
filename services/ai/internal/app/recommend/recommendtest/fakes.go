// Package recommendtest holds in-memory fakes of the recommendation ports
// (User profiles, Job reads, skill names, logos) for unit and transport
// tests.
package recommendtest

import (
	"context"
	"slices"
	"sync"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Profiles serves one profile per user; a missing user has no profile.
type Profiles struct {
	mu  sync.Mutex
	p   map[uuid.UUID]recommend.Profile
	err error
}

// NewProfiles builds an empty Profiles.
func NewProfiles() *Profiles { return &Profiles{p: map[uuid.UUID]recommend.Profile{}} }

// Set stores a user's profile.
func (f *Profiles) Set(u uuid.UUID, p recommend.Profile) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.p[u] = p
}

// Fail makes every read return err (nil restores).
func (f *Profiles) Fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// Profile implements recommend.Profiles.
func (f *Profiles) Profile(_ context.Context, u uuid.UUID) (recommend.Profile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return recommend.Profile{}, f.err
	}
	return f.p[u], nil
}

// Jobs is an in-memory Job service.
type Jobs struct {
	mu      sync.Mutex
	jobs    []recommend.Job
	closed  map[uuid.UUID]bool
	applied map[uuid.UUID]map[uuid.UUID]bool
	orgs    map[uuid.UUID]domain.JobOrganization
	err     error
	scans   int
}

// NewJobs builds a Job service with the given active jobs.
func NewJobs(jobs ...recommend.Job) *Jobs {
	return &Jobs{
		jobs: jobs, closed: map[uuid.UUID]bool{}, applied: map[uuid.UUID]map[uuid.UUID]bool{},
		orgs: map[uuid.UUID]domain.JobOrganization{},
	}
}

// AddJob publishes another active job.
func (f *Jobs) AddJob(j recommend.Job) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.jobs = append(f.jobs, j)
}

// SetOrg stores an organization.
func (f *Jobs) SetOrg(o domain.JobOrganization) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.orgs[o.ID] = o
}

// Close closes a job.
func (f *Jobs) Close(id uuid.UUID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed[id] = true
}

// Apply records an application of the user to the job.
func (f *Jobs) Apply(u, job uuid.UUID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.applied[u] == nil {
		f.applied[u] = map[uuid.UUID]bool{}
	}
	f.applied[u][job] = true
}

// Fail makes every read return err (nil restores).
func (f *Jobs) Fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// Scans counts the ActiveJobs calls.
func (f *Jobs) Scans() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.scans
}

// ActiveJobs implements recommend.Jobs.
func (f *Jobs) ActiveJobs(_ context.Context, limit int, campuses []uuid.UUID) ([]recommend.Job, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	f.scans++
	var out []recommend.Job
	for _, j := range f.jobs {
		if j.Visibility == "campus_only" && !slices.Contains(campuses, j.AudienceOrgID) {
			continue
		}
		if !f.closed[j.ID] && len(out) < limit {
			out = append(out, j)
		}
	}
	return out, nil
}

// AppliedJobIDs implements recommend.Jobs.
func (f *Jobs) AppliedJobIDs(_ context.Context, u uuid.UUID) (map[uuid.UUID]bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	out := map[uuid.UUID]bool{}
	for k := range f.applied[u] {
		out[k] = true
	}
	return out, nil
}

// LiveJobs implements recommend.Jobs.
func (f *Jobs) LiveJobs(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]recommend.LiveJob, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	out := map[uuid.UUID]recommend.LiveJob{}
	for _, j := range f.jobs {
		if !slices.Contains(ids, j.ID) {
			continue
		}
		st := recommend.JobStatusActive
		if f.closed[j.ID] {
			st = "closed"
		}
		out[j.ID] = recommend.LiveJob{Title: j.Title, Slug: j.Slug, Status: st}
	}
	return out, nil
}

// Organizations implements recommend.Jobs.
func (f *Jobs) Organizations(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]domain.JobOrganization, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	out := map[uuid.UUID]domain.JobOrganization{}
	for _, id := range ids {
		if o, ok := f.orgs[id]; ok {
			out[id] = o
		}
	}
	return out, nil
}

// Skills names skills from a fixed map.
type Skills map[uuid.UUID]string

// Names implements recommend.Skills.
func (s Skills) Names(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := map[uuid.UUID]string{}
	for _, id := range ids {
		if n, ok := s[id]; ok {
			out[id] = n
		}
	}
	return out, nil
}

// Logos presigns to a fixed host.
type Logos struct{}

// URL implements recommend.Logos.
func (Logos) URL(_ context.Context, key string) (string, error) { return "https://s3.test/" + key, nil }
