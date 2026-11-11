package jobs

// Campus-only jobs (SRS FR-802, API.md §6.3–6.4, ADR-0022): a seeker with
// a verified student affiliation sees the campus_only jobs aimed at that
// campus in search and detail; everyone else is served the public jobs only.

import (
	"context"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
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

// campusesOf lists the campuses whose campus_only jobs the caller sees: the
// ones that verified a seeker, none for anyone else. A User outage serves
// the public jobs only, so the search stays up.
func (s *Service) campusesOf(ctx context.Context, caller *Actor) []uuid.UUID {
	if caller == nil || caller.Role != domain.RoleSeeker || s.d.Audience == nil {
		return nil
	}
	ids, err := s.d.Audience.VerifiedCampuses(ctx, caller.UserID)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "campus audience unavailable; public jobs only", "error", err)
		return nil
	}
	return ids
}

// checkCampusJob fails with domain.ErrNotFound unless the caller is a
// seeker verified by the audience campus; a User outage is
// domain.ErrUnavailable.
func (s *Service) checkCampusJob(ctx context.Context, caller *Actor, audience *uuid.UUID) error {
	if caller == nil || caller.Role != domain.RoleSeeker || audience == nil || s.d.Audience == nil {
		return domain.ErrNotFound
	}
	ok, err := s.d.Audience.CampusAccess(ctx, caller.UserID, *audience)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrNotFound
	}
	return nil
}

// audienceChanged reports a change of visibility or audience campus.
func audienceChanged(a, b domain.Job) bool {
	if a.Visibility != b.Visibility {
		return true
	}
	if (a.AudienceOrgID == nil) != (b.AudienceOrgID == nil) {
		return true
	}
	return a.AudienceOrgID != nil && *a.AudienceOrgID != *b.AudienceOrgID
}
