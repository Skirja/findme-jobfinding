// Package auth is the client of Auth AdminUserService (API.md §13.2,
// FR-701–FR-707): Admin passes the acting admin as admin_user_id.
package auth

import (
	"context"
	"strconv"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	authv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/auth/v1"
	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/rpcerr"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// deadline is the gRPC deadline of one call (TDD §4.2).
const deadline = 2 * time.Second

// Client implements moderation.Users.
type Client struct {
	Users authv1.AdminUserServiceClient
}

var _ moderation.Users = Client{}

// List implements moderation.Users.
func (c Client) List(ctx context.Context, adminID uuid.UUID, f domain.UserFilter, offset int64, limit int32) ([]domain.User, int64, error) {
	req := authv1.GetAllUsersRequest_builder{
		AdminUserId: proto.String(adminID.String()), Role: set(f.Role), Status: set(f.Status),
		Query: set(f.Query), Sort: set(f.Sort),
		Page: commonv1.PageRequest_builder{PageSize: proto.Int32(limit), PageToken: proto.String(strconv.FormatInt(offset, 10))}.Build(),
	}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Users.GetAllUsers(cctx, req)
	if err != nil {
		return nil, 0, rpcerr.Map(err)
	}
	out := make([]domain.User, 0, len(res.GetUsers()))
	for _, u := range res.GetUsers() {
		d, err := user(u)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	return out, res.GetTotal(), nil
}

// Get implements moderation.Users.
func (c Client) Get(ctx context.Context, adminID, userID uuid.UUID) (domain.User, error) {
	req := authv1.GetUserRequest_builder{AdminUserId: proto.String(adminID.String()), UserId: proto.String(userID.String())}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Users.GetUser(cctx, req)
	if err != nil {
		return domain.User{}, rpcerr.Map(err)
	}
	return user(res.GetUser())
}

// Suspend implements moderation.Users.
func (c Client) Suspend(ctx context.Context, adminID, userID uuid.UUID, reason string, days int32) (domain.User, error) {
	req := authv1.SuspendUserRequest_builder{
		AdminUserId: proto.String(adminID.String()), UserId: proto.String(userID.String()), Reason: proto.String(reason), DurationDays: proto.Int32(days),
	}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Users.SuspendUser(cctx, req)
	if err != nil {
		return domain.User{}, rpcerr.Map(err)
	}
	return user(res.GetUser())
}

// Ban implements moderation.Users.
func (c Client) Ban(ctx context.Context, adminID, userID uuid.UUID, reason string) (domain.User, error) {
	req := authv1.BanUserRequest_builder{AdminUserId: proto.String(adminID.String()), UserId: proto.String(userID.String()), Reason: proto.String(reason)}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Users.BanUser(cctx, req)
	if err != nil {
		return domain.User{}, rpcerr.Map(err)
	}
	return user(res.GetUser())
}

// Restore implements moderation.Users.
func (c Client) Restore(ctx context.Context, adminID, userID uuid.UUID) (domain.User, error) {
	req := authv1.RestoreUserRequest_builder{AdminUserId: proto.String(adminID.String()), UserId: proto.String(userID.String())}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Users.RestoreUser(cctx, req)
	if err != nil {
		return domain.User{}, rpcerr.Map(err)
	}
	return user(res.GetUser())
}

// Delete implements moderation.Users.
func (c Client) Delete(ctx context.Context, adminID, userID uuid.UUID) (domain.User, error) {
	req := authv1.DeleteUserRequest_builder{AdminUserId: proto.String(adminID.String()), UserId: proto.String(userID.String())}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Users.DeleteUser(cctx, req)
	if err != nil {
		return domain.User{}, rpcerr.Map(err)
	}
	return user(res.GetUser())
}

// Stats implements moderation.Users.
func (c Client) Stats(ctx context.Context, adminID uuid.UUID, date string) (domain.UserStats, error) {
	req := authv1.GetDailyStatsRequest_builder{AdminUserId: proto.String(adminID.String()), Date: proto.String(date)}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Users.GetDailyStats(cctx, req)
	if err != nil {
		return domain.UserStats{}, rpcerr.Map(err)
	}
	s := domain.UserStats{TotalUsers: res.GetTotalUsers(), ByRole: map[string]int64{}, NewByRole: map[string]int64{}}
	for _, r := range res.GetUsersByRole() {
		s.ByRole[r.GetRole()] += r.GetCount()
	}
	for _, r := range res.GetNewUsersByRole() {
		s.NewByRole[r.GetRole()] += r.GetCount()
	}
	return s, nil
}

func user(u *authv1.User) (domain.User, error) {
	id, err := uuid.Parse(u.GetId())
	if err != nil {
		return domain.User{}, rpcerr.BadResponse("user id")
	}
	out := domain.User{
		ID: id, Email: u.GetEmail(), Role: u.GetRole(), Status: u.GetStatus(), EmailVerified: u.GetEmailVerified(),
		LastLoginAt: ts(u.GetLastLoginAt()), DeletedAt: ts(u.GetDeletedAt()), SuspendedUntil: ts(u.GetSuspendedUntil()),
	}
	if c := ts(u.GetCreatedAt()); c != nil {
		out.CreatedAt = *c
	}
	if r := u.GetStatusReason(); r != "" {
		out.StatusReason = &r
	}
	return out, nil
}

// set leaves an empty filter unset ("any").
func set(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ts converts an optional timestamp; unset is nil.
func ts(t *timestamppb.Timestamp) *time.Time {
	if t == nil {
		return nil
	}
	v := t.AsTime().UTC()
	return &v
}
