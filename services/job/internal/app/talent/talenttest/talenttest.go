// Package talenttest holds in-memory fakes of the talent ports that are not
// the database: User's candidate profiles and campus checks, Payment's plan
// feature and the media signer.
package talenttest

import (
	"context"
	"sync"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/talent"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// User fakes User GetUserProfile and CheckCampusAudienceAccess.
type User struct {
	mu       sync.Mutex
	profiles map[uuid.UUID]talent.CandidateProfile
	verified map[uuid.UUID]map[uuid.UUID]bool
	down     bool
}

// NewUser creates a fake with no users.
func NewUser() *User {
	return &User{profiles: map[uuid.UUID]talent.CandidateProfile{}, verified: map[uuid.UUID]map[uuid.UUID]bool{}}
}

// SetProfile stores a candidate profile.
func (u *User) SetProfile(id uuid.UUID, p talent.CandidateProfile) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.profiles[id] = p
}

// RemoveProfile forgets a profile, as for a deleted account.
func (u *User) RemoveProfile(id uuid.UUID) {
	u.mu.Lock()
	defer u.mu.Unlock()
	delete(u.profiles, id)
}

// Verify records that a campus verified a student.
func (u *User) Verify(user, campus uuid.UUID) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.verified[user] == nil {
		u.verified[user] = map[uuid.UUID]bool{}
	}
	u.verified[user][campus] = true
}

// SetDown switches the fake between reachable and unavailable.
func (u *User) SetDown(down bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.down = down
}

// Candidates implements talent.Profiles.
func (u *User) Candidates(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]talent.CandidateProfile, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.down {
		return nil, domain.ErrUnavailable
	}
	out := map[uuid.UUID]talent.CandidateProfile{}
	for _, id := range ids {
		if p, ok := u.profiles[id]; ok {
			out[id] = p
		}
	}
	return out, nil
}

// CampusAccess implements talent.CampusAccess.
func (u *User) CampusAccess(_ context.Context, user, audience uuid.UUID) (bool, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.down {
		return false, domain.ErrUnavailable
	}
	return u.verified[user][audience], nil
}

// Plans fakes Payment's talent pool feature per organization.
type Plans struct {
	mu    sync.Mutex
	plans map[uuid.UUID]bool
	down  bool
	calls int
}

// NewPlans creates a fake where no organization has the feature.
func NewPlans() *Plans { return &Plans{plans: map[uuid.UUID]bool{}} }

// Set grants or removes the feature of an organization.
func (p *Plans) Set(org uuid.UUID, talentPool bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.plans[org] = talentPool
}

// SetDown switches the fake between reachable and unavailable.
func (p *Plans) SetDown(down bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.down = down
}

// Calls counts the plan reads.
func (p *Plans) Calls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls
}

// TalentPool implements talent.Plans.
func (p *Plans) TalentPool(_ context.Context, org uuid.UUID) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	if p.down {
		return false, domain.ErrUnavailable
	}
	return p.plans[org], nil
}

// Media signs keys as "signed:<key>".
type Media struct{}

// AvatarURL implements talent.Media.
func (Media) AvatarURL(_ context.Context, key string) (string, error) { return "signed:" + key, nil }

// LogoURL implements talent.Media.
func (Media) LogoURL(_ context.Context, key string) (string, error) { return "signed:" + key, nil }
