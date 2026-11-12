package httptransport

import (
	"context"
	"errors"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/transport/http/gen"
)

// errNotImplemented is returned by the S17 admin operations until their
// handlers land later in the slice (contract-first, AGENTS.md §3).
var errNotImplemented = errors.New("not implemented")

// AdminGetDashboard implements gen.StrictServerInterface.
func (s *Server) AdminGetDashboard(context.Context, gen.AdminGetDashboardRequestObject) (gen.AdminGetDashboardResponseObject, error) {
	return nil, errNotImplemented
}

// AdminListUsers implements gen.StrictServerInterface.
func (s *Server) AdminListUsers(context.Context, gen.AdminListUsersRequestObject) (gen.AdminListUsersResponseObject, error) {
	return nil, errNotImplemented
}

// AdminGetUser implements gen.StrictServerInterface.
func (s *Server) AdminGetUser(context.Context, gen.AdminGetUserRequestObject) (gen.AdminGetUserResponseObject, error) {
	return nil, errNotImplemented
}

// AdminDeleteUser implements gen.StrictServerInterface.
func (s *Server) AdminDeleteUser(context.Context, gen.AdminDeleteUserRequestObject) (gen.AdminDeleteUserResponseObject, error) {
	return nil, errNotImplemented
}

// AdminSuspendUser implements gen.StrictServerInterface.
func (s *Server) AdminSuspendUser(context.Context, gen.AdminSuspendUserRequestObject) (gen.AdminSuspendUserResponseObject, error) {
	return nil, errNotImplemented
}

// AdminBanUser implements gen.StrictServerInterface.
func (s *Server) AdminBanUser(context.Context, gen.AdminBanUserRequestObject) (gen.AdminBanUserResponseObject, error) {
	return nil, errNotImplemented
}

// AdminRestoreUser implements gen.StrictServerInterface.
func (s *Server) AdminRestoreUser(context.Context, gen.AdminRestoreUserRequestObject) (gen.AdminRestoreUserResponseObject, error) {
	return nil, errNotImplemented
}

// AdminListPendingOrganizations implements gen.StrictServerInterface.
func (s *Server) AdminListPendingOrganizations(context.Context, gen.AdminListPendingOrganizationsRequestObject) (gen.AdminListPendingOrganizationsResponseObject, error) {
	return nil, errNotImplemented
}

// AdminVerifyOrganization implements gen.StrictServerInterface.
func (s *Server) AdminVerifyOrganization(context.Context, gen.AdminVerifyOrganizationRequestObject) (gen.AdminVerifyOrganizationResponseObject, error) {
	return nil, errNotImplemented
}

// AdminRejectOrganization implements gen.StrictServerInterface.
func (s *Server) AdminRejectOrganization(context.Context, gen.AdminRejectOrganizationRequestObject) (gen.AdminRejectOrganizationResponseObject, error) {
	return nil, errNotImplemented
}

// AdminListJobs implements gen.StrictServerInterface.
func (s *Server) AdminListJobs(context.Context, gen.AdminListJobsRequestObject) (gen.AdminListJobsResponseObject, error) {
	return nil, errNotImplemented
}

// AdminApproveJob implements gen.StrictServerInterface.
func (s *Server) AdminApproveJob(context.Context, gen.AdminApproveJobRequestObject) (gen.AdminApproveJobResponseObject, error) {
	return nil, errNotImplemented
}

// AdminRemoveJob implements gen.StrictServerInterface.
func (s *Server) AdminRemoveJob(context.Context, gen.AdminRemoveJobRequestObject) (gen.AdminRemoveJobResponseObject, error) {
	return nil, errNotImplemented
}

// AdminListModerationLogs implements gen.StrictServerInterface.
func (s *Server) AdminListModerationLogs(context.Context, gen.AdminListModerationLogsRequestObject) (gen.AdminListModerationLogsResponseObject, error) {
	return nil, errNotImplemented
}
