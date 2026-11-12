package rpcerr_test

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/rpcerr"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// TestTC_ADMIN_702_GRPCErrorMapping covers the mapping of the provider
// status codes (API.md §13.1) to the Admin domain errors.
func TestTC_ADMIN_702_GRPCErrorMapping(t *testing.T) {
	cases := []struct {
		err  error
		want error
	}{
		{status.Error(codes.InvalidArgument, "bad"), domain.ErrInvalidArgument},
		{status.Error(codes.NotFound, "nope"), domain.ErrNotFound},
		{status.Error(codes.FailedPrecondition, "state"), domain.ErrInvalidState},
		{status.Error(codes.PermissionDenied, "no"), domain.ErrForbidden},
		{status.Error(codes.Unavailable, "down"), domain.ErrUnavailable},
		{status.Error(codes.DeadlineExceeded, "slow"), domain.ErrUnavailable},
		{status.Error(codes.Unauthenticated, "token"), domain.ErrUnavailable},
		{status.Error(codes.Internal, "boom"), domain.ErrUnavailable},
		{context.DeadlineExceeded, domain.ErrUnavailable},
		{errors.New("plain"), domain.ErrUnavailable},
	}
	for _, c := range cases {
		if got := rpcerr.Map(c.err); !errors.Is(got, c.want) {
			t.Errorf("Map(%v) = %v, want %v", c.err, got, c.want)
		}
	}
	if rpcerr.Map(nil) != nil {
		t.Fatal("Map(nil) must be nil")
	}
}
