// Package grpctransport is the gRPC transport of Auth: AdminUserService,
// which only Admin may call (API.md §13.2, TDD §4.2, ADR-0029).
package grpctransport

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	authv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/auth/v1"
	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// Allowlist maps each provided RPC to its allowed callers (TDD §4.2).
var Allowlist = grpcx.Allowlist{
	authv1.AdminUserService_GetAllUsers_FullMethodName:   {"admin"},
	authv1.AdminUserService_GetUser_FullMethodName:       {"admin"},
	authv1.AdminUserService_SuspendUser_FullMethodName:   {"admin"},
	authv1.AdminUserService_BanUser_FullMethodName:       {"admin"},
	authv1.AdminUserService_RestoreUser_FullMethodName:   {"admin"},
	authv1.AdminUserService_DeleteUser_FullMethodName:    {"admin"},
	authv1.AdminUserService_GetDailyStats_FullMethodName: {"admin"},
}

// AdminUserServer implements authv1.AdminUserServiceServer.
type AdminUserServer struct {
	authv1.UnimplementedAdminUserServiceServer
	svc *admin.Service
}

// NewAdminUserServer builds the AdminUserService server.
func NewAdminUserServer(svc *admin.Service) *AdminUserServer {
	return &AdminUserServer{svc: svc}
}

// toStatus maps the use-case errors: a malformed input is InvalidArgument,
// a non-admin actor PermissionDenied, an unknown or deleted target NotFound
// and a forbidden state change FailedPrecondition (Admin answers 409
// INVALID_STATE).
func toStatus(err error) error {
	switch {
	case errors.Is(err, admin.ErrInvalidArgument):
		return grpcx.ToStatus(grpcx.ErrInvalidArgument)
	case errors.Is(err, admin.ErrPermissionDenied):
		return grpcx.ToStatus(grpcx.ErrPermissionDenied)
	case errors.Is(err, domain.ErrNotFound):
		return grpcx.ToStatus(grpcx.ErrNotFound)
	case errors.Is(err, admin.ErrInvalidState):
		return status.Error(codes.FailedPrecondition, "action not allowed in the account's state")
	}
	return grpcx.ToStatus(err)
}

func parseID(s string) (uuid.UUID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil, grpcx.ToStatus(grpcx.ErrInvalidArgument)
	}
	return id, nil
}

// ids parses the actor and the target account.
func ids(actor, user string) (uuid.UUID, uuid.UUID, error) {
	a, err := parseID(actor)
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	u, err := parseID(user)
	return a, u, err
}

func toProto(u domain.User) *authv1.User {
	m := &authv1.User{}
	m.SetId(u.ID.String())
	m.SetEmail(u.Email)
	m.SetRole(string(u.Role))
	m.SetStatus(string(u.Status))
	m.SetEmailVerified(u.EmailVerified)
	m.SetCreatedAt(timestamppb.New(u.CreatedAt))
	if u.LastLoginAt != nil {
		m.SetLastLoginAt(timestamppb.New(*u.LastLoginAt))
	}
	if u.DeletedAt != nil {
		m.SetDeletedAt(timestamppb.New(*u.DeletedAt))
	}
	if u.SuspendedUntil != nil {
		m.SetSuspendedUntil(timestamppb.New(*u.SuspendedUntil))
	}
	if u.StatusReason != nil {
		m.SetStatusReason(*u.StatusReason)
	}
	return m
}

// GetAllUsers lists accounts for the admin user table (FR-702).
func (s *AdminUserServer) GetAllUsers(ctx context.Context, req *authv1.GetAllUsersRequest) (*authv1.GetAllUsersResponse, error) {
	actor, err := parseID(req.GetAdminUserId())
	if err != nil {
		return nil, err
	}
	p, err := s.svc.ListUsers(ctx, actor, admin.ListInput{
		Role: req.GetRole(), Status: req.GetStatus(), Query: req.GetQuery(), Sort: req.GetSort(),
		PageToken: req.GetPage().GetPageToken(), PageSize: req.GetPage().GetPageSize(),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	users := make([]*authv1.User, len(p.Users))
	for i, u := range p.Users {
		users[i] = toProto(u)
	}
	page := &commonv1.PageResponse{}
	page.SetNextPageToken(p.NextPageToken)
	res := &authv1.GetAllUsersResponse{}
	res.SetUsers(users)
	res.SetPage(page)
	res.SetTotal(p.Total)
	return res, nil
}

// GetUser returns one account, soft-deleted ones included (FR-703).
func (s *AdminUserServer) GetUser(ctx context.Context, req *authv1.GetUserRequest) (*authv1.GetUserResponse, error) {
	actor, id, err := ids(req.GetAdminUserId(), req.GetUserId())
	if err != nil {
		return nil, err
	}
	u, err := s.svc.GetUser(ctx, actor, id)
	if err != nil {
		return nil, toStatus(err)
	}
	return authv1.GetUserResponse_builder{User: toProto(u)}.Build(), nil
}

// SuspendUser suspends an account and revokes its sessions (FR-704).
func (s *AdminUserServer) SuspendUser(ctx context.Context, req *authv1.SuspendUserRequest) (*authv1.SuspendUserResponse, error) {
	actor, id, err := ids(req.GetAdminUserId(), req.GetUserId())
	if err != nil {
		return nil, err
	}
	u, err := s.svc.SuspendUser(ctx, actor, id, req.GetReason(), int(req.GetDurationDays()))
	if err != nil {
		return nil, toStatus(err)
	}
	return authv1.SuspendUserResponse_builder{User: toProto(u)}.Build(), nil
}

// BanUser bans an account and revokes its sessions (FR-705).
func (s *AdminUserServer) BanUser(ctx context.Context, req *authv1.BanUserRequest) (*authv1.BanUserResponse, error) {
	actor, id, err := ids(req.GetAdminUserId(), req.GetUserId())
	if err != nil {
		return nil, err
	}
	u, err := s.svc.BanUser(ctx, actor, id, req.GetReason())
	if err != nil {
		return nil, toStatus(err)
	}
	return authv1.BanUserResponse_builder{User: toProto(u)}.Build(), nil
}

// RestoreUser lifts a suspension or a ban (FR-706).
func (s *AdminUserServer) RestoreUser(ctx context.Context, req *authv1.RestoreUserRequest) (*authv1.RestoreUserResponse, error) {
	actor, id, err := ids(req.GetAdminUserId(), req.GetUserId())
	if err != nil {
		return nil, err
	}
	u, err := s.svc.RestoreUser(ctx, actor, id)
	if err != nil {
		return nil, toStatus(err)
	}
	return authv1.RestoreUserResponse_builder{User: toProto(u)}.Build(), nil
}

// DeleteUser soft-deletes an account (FR-707).
func (s *AdminUserServer) DeleteUser(ctx context.Context, req *authv1.DeleteUserRequest) (*authv1.DeleteUserResponse, error) {
	actor, id, err := ids(req.GetAdminUserId(), req.GetUserId())
	if err != nil {
		return nil, err
	}
	u, err := s.svc.DeleteUser(ctx, actor, id)
	if err != nil {
		return nil, toStatus(err)
	}
	return authv1.DeleteUserResponse_builder{User: toProto(u)}.Build(), nil
}

func roleCounts(list []admin.RoleCount) []*authv1.RoleCount {
	out := make([]*authv1.RoleCount, len(list))
	for i, rc := range list {
		out[i] = authv1.RoleCount_builder{Role: proto.String(string(rc.Role)), Count: proto.Int64(rc.Count)}.Build()
	}
	return out
}

// GetDailyStats returns the live user totals and the counters of one UTC
// day (FR-701, ADR-0029 §8).
func (s *AdminUserServer) GetDailyStats(ctx context.Context, req *authv1.GetDailyStatsRequest) (*authv1.GetDailyStatsResponse, error) {
	actor, err := parseID(req.GetAdminUserId())
	if err != nil {
		return nil, err
	}
	st, err := s.svc.DailyStats(ctx, actor, req.GetDate())
	if err != nil {
		return nil, toStatus(err)
	}
	return authv1.GetDailyStatsResponse_builder{
		TotalUsers:     proto.Int64(st.TotalUsers),
		UsersByRole:    roleCounts(st.UsersByRole),
		NewUsersByRole: roleCounts(st.NewUsersByRole),
		SuspendedUsers: proto.Int64(st.Suspended),
		BannedUsers:    proto.Int64(st.Banned),
	}.Build(), nil
}
