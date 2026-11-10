package jobstest

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Views is an in-memory jobs.ViewDedup: one view per job, viewer and day.
// NextDay shifts the days it is asked about, as if a day had passed.
type Views struct {
	mu    sync.Mutex
	seen  map[string]bool
	shift int
	down  bool
}

// NewViews creates an empty dedup set.
func NewViews() *Views { return &Views{seen: map[string]bool{}} }

// NextDay makes every later view fall on the following day.
func (v *Views) NextDay() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.shift++
}

// SetDown makes FirstView fail, as if Valkey were unreachable.
func (v *Views) SetDown(down bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.down = down
}

// FirstView implements jobs.ViewDedup.
func (v *Views) FirstView(_ context.Context, jobID uuid.UUID, viewer string, day time.Time) (bool, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.down {
		return false, errors.New("views unavailable")
	}
	k := v.key(jobID, viewer, day)
	if v.seen[k] {
		return false, nil
	}
	v.seen[k] = true
	return true, nil
}

// Forget implements jobs.ViewDedup.
func (v *Views) Forget(_ context.Context, jobID uuid.UUID, viewer string, day time.Time) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.seen, v.key(jobID, viewer, day))
	return nil
}

func (v *Views) key(jobID uuid.UUID, viewer string, day time.Time) string {
	return jobID.String() + "|" + viewer + "|" + day.AddDate(0, 0, v.shift).Format(time.DateOnly)
}

// Logos signs a logo key as a fixed CDN URL.
type Logos struct{}

// LogoURL implements jobs.LogoSigner.
func (Logos) LogoURL(_ context.Context, key string) (string, error) {
	return "https://cdn.test/" + key, nil
}
