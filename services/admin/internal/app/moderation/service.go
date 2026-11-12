package moderation

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

var errNotImplemented = errors.New("not implemented")

// Deps wires the Service.
type Deps struct {
	Users         Users
	Organizations Organizations
	Jobs          Jobs
	Logs          Logs
	Now           func() time.Time
	Logger        *slog.Logger
}

// Service runs the admin use cases.
type Service struct{ d Deps }

// New builds a Service.
func New(d Deps) *Service { return &Service{d: d} }

// Dashboard implements FR-701.
func (s *Service) Dashboard(context.Context, domain.Actor) (domain.Dashboard, error) {
	return domain.Dashboard{}, errNotImplemented
}

// ListUsers implements FR-702.
func (s *Service) ListUsers(context.Context, domain.Actor, domain.UserFilter, domain.PageRequest) (domain.Page[domain.User], error) {
	return domain.Page[domain.User]{}, errNotImplemented
}

// GetUser implements FR-703.
func (s *Service) GetUser(context.Context, domain.Actor, uuid.UUID) (domain.User, error) {
	return domain.User{}, errNotImplemented
}

// SuspendUser implements FR-704.
func (s *Service) SuspendUser(context.Context, domain.Actor, uuid.UUID, string, int32) (domain.User, error) {
	return domain.User{}, errNotImplemented
}

// BanUser implements FR-705.
func (s *Service) BanUser(context.Context, domain.Actor, uuid.UUID, string) (domain.User, error) {
	return domain.User{}, errNotImplemented
}

// RestoreUser implements FR-706.
func (s *Service) RestoreUser(context.Context, domain.Actor, uuid.UUID) (domain.User, error) {
	return domain.User{}, errNotImplemented
}

// DeleteUser implements FR-707.
func (s *Service) DeleteUser(context.Context, domain.Actor, uuid.UUID) (domain.User, error) {
	return domain.User{}, errNotImplemented
}

// ListPendingOrganizations implements FR-708.
func (s *Service) ListPendingOrganizations(context.Context, domain.Actor, string, domain.PageRequest) (domain.Page[domain.Organization], error) {
	return domain.Page[domain.Organization]{}, errNotImplemented
}

// VerifyOrganization implements FR-709.
func (s *Service) VerifyOrganization(context.Context, domain.Actor, uuid.UUID, *string) (domain.Organization, error) {
	return domain.Organization{}, errNotImplemented
}

// RejectOrganization implements FR-710.
func (s *Service) RejectOrganization(context.Context, domain.Actor, uuid.UUID, string) (domain.Organization, error) {
	return domain.Organization{}, errNotImplemented
}

// ListJobs implements FR-711.
func (s *Service) ListJobs(context.Context, domain.Actor, string, *uuid.UUID, domain.PageRequest) (domain.Page[domain.Job], error) {
	return domain.Page[domain.Job]{}, errNotImplemented
}

// ApproveJob implements FR-712.
func (s *Service) ApproveJob(context.Context, domain.Actor, uuid.UUID) (domain.Job, error) {
	return domain.Job{}, errNotImplemented
}

// RemoveJob implements FR-713.
func (s *Service) RemoveJob(context.Context, domain.Actor, uuid.UUID, domain.JobAction, string, bool) (domain.Job, error) {
	return domain.Job{}, errNotImplemented
}

// ListLogs implements FR-721.
func (s *Service) ListLogs(context.Context, domain.Actor, domain.LogFilter, domain.PageRequest) (domain.Page[domain.LogEntry], error) {
	return domain.Page[domain.LogEntry]{}, errNotImplemented
}
