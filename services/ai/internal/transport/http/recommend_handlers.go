package httptransport

import (
	"context"
	"errors"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/transport/http/gen"
)

var errNotImplemented = errors.New("not implemented")

// ListRecommendations implements FR-601–FR-607.
func (s *Server) ListRecommendations(_ context.Context, _ gen.ListRecommendationsRequestObject) (gen.ListRecommendationsResponseObject, error) {
	return nil, errNotImplemented
}

// DismissRecommendation implements FR-605.
func (s *Server) DismissRecommendation(_ context.Context, _ gen.DismissRecommendationRequestObject) (gen.DismissRecommendationResponseObject, error) {
	return nil, errNotImplemented
}
