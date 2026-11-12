package httptransport

import (
	"context"
	"errors"

	"github.com/Skirja/findme-jobfinding/services/job/internal/transport/http/gen"
)

var errTalentPending = errors.New("talent pool not implemented")

// SearchTalentPool implements gen.StrictServerInterface.
func (s *Server) SearchTalentPool(context.Context, gen.SearchTalentPoolRequestObject) (gen.SearchTalentPoolResponseObject, error) {
	return nil, errTalentPending
}

// InviteCandidate implements gen.StrictServerInterface.
func (s *Server) InviteCandidate(context.Context, gen.InviteCandidateRequestObject) (gen.InviteCandidateResponseObject, error) {
	return nil, errTalentPending
}

// ListMyCandidateInvitations implements gen.StrictServerInterface.
func (s *Server) ListMyCandidateInvitations(context.Context, gen.ListMyCandidateInvitationsRequestObject) (gen.ListMyCandidateInvitationsResponseObject, error) {
	return nil, errTalentPending
}

// RespondToCandidateInvitation implements gen.StrictServerInterface.
func (s *Server) RespondToCandidateInvitation(context.Context, gen.RespondToCandidateInvitationRequestObject) (gen.RespondToCandidateInvitationResponseObject, error) {
	return nil, errTalentPending
}
