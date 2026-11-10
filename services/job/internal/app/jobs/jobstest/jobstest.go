// Package jobstest holds in-memory fakes of the job app ports that are not
// the database: the Payment entitlements and the User skill directory.
package jobstest

import (
	"context"
	"sync"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Plan is the entitlement state of one organization.
type Plan struct {
	Name      string
	Unlimited bool
	// Posts are the subscription posts left; Credits the purchased ones.
	Posts, Credits      int32
	Featured, Sponsored bool
	Analytics           bool
}

type reservation struct {
	gen        int32
	state      string
	fromCredit bool
}

// Entitlements is an in-memory jobs.Entitlements port with Payment's
// semantics: a held post per job, subscription posts before credits,
// commit and release by generation.
type Entitlements struct {
	mu    sync.Mutex
	plans map[uuid.UUID]*Plan
	res   map[uuid.UUID]*reservation
	// Down makes every call fail with domain.ErrUnavailable.
	Down bool
	// FailCommits makes the next n commits fail as unavailable.
	FailCommits                       int
	reserves, commits, releases, gets int
}

// NewEntitlements creates a fake with no plans.
func NewEntitlements() *Entitlements {
	return &Entitlements{plans: map[uuid.UUID]*Plan{}, res: map[uuid.UUID]*reservation{}}
}

// SetPlan sets the plan of an organization.
func (e *Entitlements) SetPlan(org uuid.UUID, p Plan) {
	e.mu.Lock()
	defer e.mu.Unlock()
	cp := p
	e.plans[org] = &cp
}

// SetDown switches the fake between reachable and unavailable.
func (e *Entitlements) SetDown(down bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Down = down
}

// Counts returns how many reserves, commits, releases and gets ran.
func (e *Entitlements) Counts() (reserves, commits, releases, gets int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.reserves, e.commits, e.releases, e.gets
}

// State is the reservation state of a job: "", reserved, committed or
// released.
func (e *Entitlements) State(job uuid.UUID) string {
	e.mu.Lock()
	defer e.mu.Unlock()
	if r, ok := e.res[job]; ok {
		return r.state
	}
	return ""
}

// Remaining returns the posts and credits left of an organization.
func (e *Entitlements) Remaining(org uuid.UUID) (posts, credits int32) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if p, ok := e.plans[org]; ok {
		return p.Posts, p.Credits
	}
	return 0, 0
}

// Reserve implements jobs.Entitlements.
func (e *Entitlements) Reserve(_ context.Context, org, job uuid.UUID, _ string) (int32, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.Down {
		return 0, domain.ErrUnavailable
	}
	e.reserves++
	if r, ok := e.res[job]; ok && r.state != "released" {
		return r.gen, nil
	}
	p, ok := e.plans[org]
	if !ok {
		return 0, domain.ErrEntitlementRequired
	}
	gen := int32(1)
	if r, ok := e.res[job]; ok {
		gen = r.gen + 1
	}
	r := &reservation{gen: gen, state: "reserved"}
	switch {
	case p.Unlimited:
	case p.Posts > 0:
		p.Posts--
	case p.Credits > 0:
		p.Credits--
		r.fromCredit = true
	default:
		return 0, domain.ErrEntitlementRequired
	}
	e.res[job] = r
	return gen, nil
}

// Commit implements jobs.Entitlements.
func (e *Entitlements) Commit(_ context.Context, _, job uuid.UUID, gen int32, _ string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.Down || e.FailCommits > 0 {
		if e.FailCommits > 0 {
			e.FailCommits--
		}
		return domain.ErrUnavailable
	}
	e.commits++
	r, ok := e.res[job]
	if !ok || r.gen != gen || r.state == "released" {
		return domain.ErrConflict
	}
	r.state = "committed"
	return nil
}

// Release implements jobs.Entitlements.
func (e *Entitlements) Release(_ context.Context, org, job uuid.UUID, gen int32, _ string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.Down {
		return domain.ErrUnavailable
	}
	e.releases++
	r, ok := e.res[job]
	if !ok || r.gen != gen || r.state == "committed" {
		return domain.ErrConflict
	}
	if r.state == "reserved" {
		if p, ok := e.plans[org]; ok && !p.Unlimited {
			if r.fromCredit {
				p.Credits++
			} else {
				p.Posts++
			}
		}
	}
	r.state = "released"
	return nil
}

// Get implements jobs.Entitlements.
func (e *Entitlements) Get(_ context.Context, org uuid.UUID) (jobs.Entitlements, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.Down {
		return jobs.Entitlements{}, domain.ErrUnavailable
	}
	e.gets++
	p, ok := e.plans[org]
	if !ok {
		return jobs.Entitlements{}, nil
	}
	name := p.Name
	return jobs.Entitlements{
		PlanName: &name, Unlimited: p.Unlimited, SubscriptionPosts: p.Posts, Credits: p.Credits,
		Featured: p.Featured, Sponsored: p.Sponsored, Analytics: p.Analytics,
	}, nil
}

// Skills is an in-memory jobs.Skills directory.
type Skills struct {
	mu    sync.Mutex
	names map[uuid.UUID]string
	down  bool
}

// NewSkills creates a directory with the given skills.
func NewSkills(names map[uuid.UUID]string) *Skills {
	cp := make(map[uuid.UUID]string, len(names))
	for k, v := range names {
		cp[k] = v
	}
	return &Skills{names: cp}
}

// SetDown switches the directory between reachable and unavailable.
func (s *Skills) SetDown(down bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.down = down
}

// Forget removes a skill from the directory, as if it left the master list.
func (s *Skills) Forget(id uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.names, id)
}

// Resolve implements jobs.Skills.
func (s *Skills) Resolve(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.down {
		return nil, domain.ErrUnavailable
	}
	out := map[uuid.UUID]string{}
	for _, id := range ids {
		if n, ok := s.names[id]; ok {
			out[id] = n
		}
	}
	return out, nil
}
