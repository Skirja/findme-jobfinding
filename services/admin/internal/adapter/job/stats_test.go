package job_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"

	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/job"
)

type fakeDailyStats struct {
	jobv1.JobModerationServiceClient
}

func (fakeDailyStats) GetDailyStats(_ context.Context, _ *jobv1.GetDailyStatsRequest, _ ...grpc.CallOption) (*jobv1.GetDailyStatsResponse, error) {
	return jobv1.GetDailyStatsResponse_builder{
		TotalJobs: proto.Int64(9), JobsPosted: proto.Int64(3), ApplicationsSubmitted: proto.Int64(11), OrganizationsCreated: proto.Int64(1),
	}.Build(), nil
}

// TestTC_ADMIN_722_JobDailyCounters: the aggregator reads the day's jobs
// posted, applications submitted and organizations created (ADR-0030 §4).
func TestTC_ADMIN_722_JobDailyCounters(t *testing.T) {
	s, err := job.Client{Jobs: fakeDailyStats{}}.Stats(context.Background(), uuid.Nil, "2026-11-14")
	if err != nil {
		t.Fatal(err)
	}
	if s.TotalJobs != 9 || s.JobsPosted != 3 || s.ApplicationsSubmitted != 11 || s.OrganizationsCreated != 1 {
		t.Fatalf("stats = %+v", s)
	}
}
