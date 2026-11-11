package jobstest

import (
	"context"
	"slices"
	"sync"

	"github.com/google/uuid"
)

// Campus is an in-memory User campus directory: the verified student
// affiliations behind CheckCampusAudienceAccess and ListCampusStudentIDs.
type Campus struct {
	mu       sync.Mutex
	verified map[uuid.UUID][]uuid.UUID
	err      error
}

// NewCampus creates an empty directory.
func NewCampus() *Campus { return &Campus{verified: map[uuid.UUID][]uuid.UUID{}} }

// Verify records that campus verified userID.
func (c *Campus) Verify(userID, campus uuid.UUID) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.verified[userID] = append(c.verified[userID], campus)
}

// Fail makes every call fail with err (nil restores).
func (c *Campus) Fail(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.err = err
}

// VerifiedCampuses implements jobs.CampusAudience.
func (c *Campus) VerifiedCampuses(_ context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return nil, c.err
	}
	return slices.Clone(c.verified[userID]), nil
}

// CampusAccess implements jobs.CampusAudience and the CampusAccess ports.
func (c *Campus) CampusAccess(_ context.Context, userID, audience uuid.UUID) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return false, c.err
	}
	return slices.Contains(c.verified[userID], audience), nil
}

// CampusStudentIDs implements campus.Students.
func (c *Campus) CampusStudentIDs(_ context.Context, campus uuid.UUID) ([]uuid.UUID, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return nil, c.err
	}
	var out []uuid.UUID
	for u, list := range c.verified {
		if slices.Contains(list, campus) {
			out = append(out, u)
		}
	}
	return out, nil
}
