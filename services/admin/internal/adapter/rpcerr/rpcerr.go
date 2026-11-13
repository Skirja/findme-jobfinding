// Package rpcerr maps the gRPC status of an Auth or Job call to the domain
// errors of the Admin service (API.md §13.1, ADR-0029).
package rpcerr

import (
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Map turns a gRPC error into a domain error; nil stays nil. Codes the
// admin RPCs do not document (Unavailable, DeadlineExceeded, a refused
// service token, Internal) mean the owning service cannot answer.
func Map(err error) error {
	if err == nil {
		return nil
	}
	code := status.Code(err)
	switch code {
	case codes.InvalidArgument:
		return domain.ErrInvalidArgument
	case codes.NotFound:
		return domain.ErrNotFound
	case codes.FailedPrecondition:
		return domain.ErrInvalidState
	case codes.PermissionDenied:
		return domain.ErrForbidden
	}
	return fmt.Errorf("%w: grpc %s", domain.ErrUnavailable, code)
}

// BadResponse is a reply the provider should never send (an unparseable
// id); it is treated as the provider being unusable.
func BadResponse(what string) error {
	return fmt.Errorf("%w: bad %s in response", domain.ErrUnavailable, what)
}
