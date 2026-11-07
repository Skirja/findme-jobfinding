// Package httptransport is the REST transport of the service. Handlers implement the
// strict server interface that oapi-codegen generates from the OpenAPI
// contract (ADR-0005), so a new operation in the contract fails to compile
// until it is implemented here.
package httptransport

import "github.com/Skirja/findme-jobfinding/services/notification/internal/transport/http/gen"

// Server implements gen.StrictServerInterface.
type Server struct{}

var _ gen.StrictServerInterface = (*Server)(nil)
