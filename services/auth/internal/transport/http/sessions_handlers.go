package httptransport

import (
	"context"
	"math"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/transport/http/gen"
)

// ListSessions implements GET /auth/sessions (FR-119).
func (s *Server) ListSessions(ctx context.Context, _ gen.ListSessionsRequestObject) (gen.ListSessionsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.svc.ListSessions(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]gen.Session, len(list))
	for i, v := range list {
		out[i] = gen.Session{
			Id: v.ID, Current: v.Current, IpAddress: v.IPAddress, UserAgent: v.UserAgent,
			CreatedAt: v.CreatedAt, LastUsedAt: v.LastUsedAt, ExpiresAt: v.ExpiresAt,
		}
	}
	return gen.ListSessions200JSONResponse{Success: true, Data: out}, nil
}

// RevokeSession implements DELETE /auth/sessions/{session_id} (FR-119).
func (s *Server) RevokeSession(ctx context.Context, req gen.RevokeSessionRequestObject) (gen.RevokeSessionResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.svc.RevokeSession(ctx, a, req.SessionId); err != nil {
		return nil, mapErr(err)
	}
	return gen.RevokeSession200JSONResponse(ok("Session revoked")), nil
}

// RevokeAllSessions implements POST /auth/sessions/revoke-all (FR-120).
func (s *Server) RevokeAllSessions(ctx context.Context, _ gen.RevokeAllSessionsRequestObject) (gen.RevokeAllSessionsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	n, err := s.svc.RevokeOtherSessions(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	var resp gen.RevokeAllSessions200JSONResponse
	resp.Success = true
	resp.Message = "Other sessions signed out"
	resp.Data.Revoked = math.MaxInt32
	if n >= 0 && n < math.MaxInt32 {
		resp.Data.Revoked = int32(n)
	}
	return resp, nil
}
