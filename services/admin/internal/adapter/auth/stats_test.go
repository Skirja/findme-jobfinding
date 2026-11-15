package auth_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	authv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/auth/v1"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/auth"
)

type fakeDailyStats struct {
	authv1.AdminUserServiceClient
	req *authv1.GetDailyStatsRequest
}

func (f *fakeDailyStats) GetDailyStats(_ context.Context, in *authv1.GetDailyStatsRequest, _ ...grpc.CallOption) (*authv1.GetDailyStatsResponse, error) {
	f.req = in
	role := func(r string, n int64) *authv1.RoleCount {
		return authv1.RoleCount_builder{Role: proto.String(r), Count: proto.Int64(n)}.Build()
	}
	return authv1.GetDailyStatsResponse_builder{
		TotalUsers:     proto.Int64(4),
		UsersByRole:    []*authv1.RoleCount{role("seeker", 3), role("admin", 1)},
		NewUsersByRole: []*authv1.RoleCount{role("seeker", 2), role("campus", 1)},
	}.Build(), nil
}

// TestTC_ADMIN_722_AuthDailyCounters: the aggregator reads the day's new
// accounts per role (ADR-0030 §4).
func TestTC_ADMIN_722_AuthDailyCounters(t *testing.T) {
	f := &fakeDailyStats{}
	s, err := auth.Client{Users: f}.Stats(context.Background(), uuid.Nil, "2026-11-14")
	if err != nil {
		t.Fatal(err)
	}
	if s.NewByRole["seeker"] != 2 || s.NewByRole["campus"] != 1 || s.ByRole["seeker"] != 3 {
		t.Fatalf("stats = %+v", s)
	}
	if f.req.GetDate() != "2026-11-14" || f.req.GetAdminUserId() != uuid.Nil.String() {
		t.Fatalf("request = %v", f.req)
	}
}
