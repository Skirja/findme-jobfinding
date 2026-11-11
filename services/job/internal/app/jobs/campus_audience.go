package jobs

// Campus-only jobs (SRS FR-802, API.md §6.3–6.4, ADR-0022): a seeker with
// a verified student affiliation sees the campus_only jobs aimed at that
// campus in search and detail; everyone else is served the public jobs only.

import (
	"context"

	"github.com/google/uuid"
)

// CampusAudience asks User about verified student affiliations
// (CheckCampusAudienceAccess). Both methods fail with domain.ErrUnavailable
// when User cannot be reached.
type CampusAudience interface {
	// VerifiedCampuses lists the campus organizations that verified userID.
	VerifiedCampuses(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
	// CampusAccess reports whether audience verified userID.
	CampusAccess(ctx context.Context, userID, audience uuid.UUID) (bool, error)
}
