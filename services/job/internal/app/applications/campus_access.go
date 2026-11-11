package applications

import (
	"context"

	"github.com/google/uuid"
)

// CampusAccess reports whether a campus verified a seeker's student
// affiliation, so a verified student can apply to that campus's
// campus_only jobs (FR-802, ADR-0022). It fails with domain.ErrUnavailable
// when User cannot be reached.
type CampusAccess interface {
	CampusAccess(ctx context.Context, userID, audience uuid.UUID) (bool, error)
}
