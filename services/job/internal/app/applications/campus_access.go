package applications

import (
	"context"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// CampusAccess reports whether a campus verified a seeker's student
// affiliation, so a verified student can apply to that campus's
// campus_only jobs (FR-802, ADR-0022). It fails with domain.ErrUnavailable
// when User cannot be reached.
type CampusAccess interface {
	CampusAccess(ctx context.Context, userID, audience uuid.UUID) (bool, error)
}

// checkCampus fails with domain.ErrNotFound unless audience verified
// userID; a User outage is domain.ErrUnavailable.
func (s *Service) checkCampus(ctx context.Context, userID, audience uuid.UUID) error {
	if s.d.Campus == nil {
		return domain.ErrNotFound
	}
	ok, err := s.d.Campus.CampusAccess(ctx, userID, audience)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrNotFound
	}
	return nil
}
