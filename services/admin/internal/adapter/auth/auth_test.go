package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	authv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/auth/v1"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/auth"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

type fakeAuth struct {
	authv1.AdminUserServiceClient
	list    *authv1.GetAllUsersRequest
	suspend *authv1.SuspendUserRequest
	user    *authv1.User
	err     error
}

func (f *fakeAuth) GetAllUsers(_ context.Context, in *authv1.GetAllUsersRequest, _ ...grpc.CallOption) (*authv1.GetAllUsersResponse, error) {
	f.list = in
	if f.err != nil {
		return nil, f.err
	}
	return authv1.GetAllUsersResponse_builder{Users: []*authv1.User{f.user}, Total: proto.Int64(57)}.Build(), nil
}

func (f *fakeAuth) SuspendUser(_ context.Context, in *authv1.SuspendUserRequest, _ ...grpc.CallOption) (*authv1.SuspendUserResponse, error) {
	f.suspend = in
	if f.err != nil {
		return nil, f.err
	}
	return authv1.SuspendUserResponse_builder{User: f.user}.Build(), nil
}

func (f *fakeAuth) GetDailyStats(_ context.Context, _ *authv1.GetDailyStatsRequest, _ ...grpc.CallOption) (*authv1.GetDailyStatsResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return authv1.GetDailyStatsResponse_builder{
		TotalUsers: proto.Int64(12),
		UsersByRole: []*authv1.RoleCount{
			authv1.RoleCount_builder{Role: proto.String("seeker"), Count: proto.Int64(8)}.Build(),
			authv1.RoleCount_builder{Role: proto.String("employer"), Count: proto.Int64(3)}.Build(),
			authv1.RoleCount_builder{Role: proto.String("admin"), Count: proto.Int64(1)}.Build(),
		},
	}.Build(), nil
}

func TestTC_ADMIN_702_AuthClient(t *testing.T) {
	admin, id := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	until := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	f := &fakeAuth{user: authv1.User_builder{
		Id: proto.String(id.String()), Email: proto.String("u@example.com"), Role: proto.String("seeker"),
		Status: proto.String("suspended"), EmailVerified: proto.Bool(true), CreatedAt: timestamppb.New(until.AddDate(0, -1, 0)),
		SuspendedUntil: timestamppb.New(until), StatusReason: proto.String("spam"),
	}.Build()}
	c := auth.Client{Users: f}
	got, total, err := c.List(context.Background(), admin, domain.UserFilter{Role: "seeker", Query: "acme", Sort: "email:asc"}, 60, 30)
	if err != nil || total != 57 || len(got) != 1 {
		t.Fatalf("got %+v total %d err %v", got, total, err)
	}
	if f.list.GetAdminUserId() != admin.String() || f.list.GetRole() != "seeker" || f.list.GetQuery() != "acme" ||
		f.list.GetSort() != "email:asc" || f.list.HasStatus() || f.list.GetPage().GetPageToken() != "60" || f.list.GetPage().GetPageSize() != 30 {
		t.Fatalf("request = %v", f.list)
	}
	u := got[0]
	if u.ID != id || u.Status != "suspended" || u.SuspendedUntil == nil || !u.SuspendedUntil.Equal(until) ||
		u.LastLoginAt != nil || u.DeletedAt != nil || u.StatusReason == nil || *u.StatusReason != "spam" || !u.EmailVerified {
		t.Fatalf("user = %+v", u)
	}

	if _, err := c.Suspend(context.Background(), admin, id, "spam", 7); err != nil {
		t.Fatal(err)
	}
	if f.suspend.GetAdminUserId() != admin.String() || f.suspend.GetUserId() != id.String() || f.suspend.GetReason() != "spam" || f.suspend.GetDurationDays() != 7 {
		t.Fatalf("suspend = %v", f.suspend)
	}

	s, err := c.Stats(context.Background(), admin, "2026-11-13")
	if err != nil || s.TotalUsers != 12 || s.ByRole["seeker"] != 8 || s.ByRole["employer"] != 3 || s.ByRole["campus"] != 0 {
		t.Fatalf("stats = %+v err = %v", s, err)
	}

	f.err = status.Error(codes.FailedPrecondition, "banned")
	if _, err := c.Suspend(context.Background(), admin, id, "spam", 7); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("err = %v", err)
	}
	f.err = status.Error(codes.PermissionDenied, "not an admin")
	if _, _, err := c.List(context.Background(), admin, domain.UserFilter{}, 0, 20); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("err = %v", err)
	}
}
