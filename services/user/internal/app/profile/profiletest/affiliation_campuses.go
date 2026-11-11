package profiletest

import (
	"context"
	"sync"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// Campuses is an in-memory profile.CampusDirectory: the campus
// organizations Job would know and their members.
type Campuses struct {
	mu      sync.Mutex
	names   map[uuid.UUID]string
	checked map[uuid.UUID]bool
	members map[uuid.UUID]uuid.UUID
	err     error
}

// NewCampuses creates an empty directory.
func NewCampuses() *Campuses {
	return &Campuses{names: map[uuid.UUID]string{}, checked: map[uuid.UUID]bool{}, members: map[uuid.UUID]uuid.UUID{}}
}

// Add registers a campus organization and returns its ID.
func (c *Campuses) Add(name string) uuid.UUID {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := uuid.Must(uuid.NewV7())
	c.names[id] = name
	return id
}

// AddVerified registers a campus organization an admin verified.
func (c *Campuses) AddVerified(name string) uuid.UUID {
	id := c.Add(name)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.checked[id] = true
	return id
}

// Join makes userID a member of campus.
func (c *Campuses) Join(userID, campus uuid.UUID) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.members[userID] = campus
}

// Fail makes every call fail with err (nil restores).
func (c *Campuses) Fail(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.err = err
}

// Campuses implements profile.CampusDirectory.
func (c *Campuses) Campuses(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]profile.CampusInfo, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return nil, c.err
	}
	out := map[uuid.UUID]profile.CampusInfo{}
	for _, id := range ids {
		if n, ok := c.names[id]; ok {
			out[id] = profile.CampusInfo{Name: n, Verified: c.checked[id]}
		}
	}
	return out, nil
}

// MemberCampus implements profile.CampusDirectory.
func (c *Campuses) MemberCampus(_ context.Context, userID uuid.UUID) (profile.Campus, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return profile.Campus{}, c.err
	}
	id, ok := c.members[userID]
	if !ok {
		return profile.Campus{}, domain.ErrOrganizationNotFound
	}
	return profile.Campus{ID: id, Name: c.names[id]}, nil
}
