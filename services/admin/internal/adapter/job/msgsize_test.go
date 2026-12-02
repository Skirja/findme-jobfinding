package job_test

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/job"
)

// Job limits in runes (services/job domain: MaxJobTitle, MaxJobDescription, MaxRequirements)
// and the largest page GET /admin/jobs accepts (per_page ≤ 100).
const (
	maxTitle        = 255
	maxDescription  = 20000
	maxRequirements = 10000
	maxPage         = 100
)

// fullPage answers GetAllJobs with the largest page Job can send: 100 jobs whose title,
// description and requirements are at their rune limits, written in 4-byte characters.
type fullPage struct {
	jobv1.UnimplementedJobModerationServiceServer
}

func (fullPage) GetAllJobs(context.Context, *jobv1.GetAllJobsRequest) (*jobv1.GetAllJobsResponse, error) {
	org := uuid.Must(uuid.NewV7()).String()
	jobs := make([]*jobv1.AdminJob, 0, maxPage)
	for range maxPage {
		jobs = append(jobs, jobv1.AdminJob_builder{
			JobId: proto.String(uuid.Must(uuid.NewV7()).String()), OrganizationId: proto.String(org),
			OrganizationName: proto.String("Acme"), OrganizationSlug: proto.String("acme"),
			Title: proto.String(strings.Repeat("😀", maxTitle)), Slug: proto.String("intern"),
			Description:  proto.String(strings.Repeat("😀", maxDescription)),
			Requirements: proto.String(strings.Repeat("😀", maxRequirements)),
			Status:       proto.String("active"), ModerationStatus: proto.String("pending"),
			EmploymentType: proto.String("internship"), CreatedAt: timestamppb.Now(),
		}.Build())
	}
	return jobv1.GetAllJobsResponse_builder{Jobs: jobs, Total: proto.Int64(maxPage)}.Build(), nil
}

// TC-ADMIN-711 (U6, H-12): since the moderation rows carry the job content, the largest page
// Job may answer (about 12 MB here) is over gRPC's default 4 MB receive limit. The Job client
// of Admin must accept it, or GET /admin/jobs?per_page=100 answers 503 for the whole queue.
func TestTC_ADMIN_711_FullModerationPageFitsTheJobClient(t *testing.T) {
	var lc net.ListenConfig
	lis, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer()
	jobv1.RegisterJobModerationServiceServer(srv, fullPage{})
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := job.Dial(lis.Addr().String(), "test-token")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	// Client.List applies the 2 s per-call deadline of TDD §4.2. Building, sending and
	// decoding this ~12 MB page can exceed it on a loaded runner, while the guarantee under
	// test is the receive limit of Dial (the request and mapping of Client.List are covered
	// by job_test.go and u6_test.go). Read the page through the generated client over the
	// same connection, so a slow runner cannot turn a size check into a deadline failure.
	page := commonv1.PageRequest_builder{PageSize: proto.Int32(maxPage), PageToken: proto.String("0")}.Build()
	actor := commonv1.ActorContext_builder{
		UserId: proto.String(uuid.Must(uuid.NewV7()).String()),
		Role:   proto.String("admin"),
	}.Build()
	res, err := jobv1.NewJobModerationServiceClient(conn).GetAllJobs(ctx, jobv1.GetAllJobsRequest_builder{
		Actor: actor,
		Page:  page,
	}.Build())
	if err != nil {
		t.Fatalf("a full moderation page must load, got %v", err)
	}
	got, total := res.GetJobs(), res.GetTotal()
	if total != maxPage || len(got) != maxPage {
		t.Fatalf("got %d jobs, total %d", len(got), total)
	}
	if n := len([]rune(got[0].GetDescription())); n != maxDescription {
		t.Fatalf("description has %d runes, want %d", n, maxDescription)
	}
}
