//go:build integration

package postgres_test

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	authv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/auth/v1"
	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	authadapter "github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/auth"
	jobadapter "github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/job"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/postgres"
	useradapter "github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/user"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// u6Job serves Job GetJobSummaries and GetOrganizationSummaries from maps,
// leaving out unknown ids like Job does. Admin calls both concurrently.
type u6Job struct {
	jobv1.JobServiceClient
	jobv1.OrganizationServiceClient
	jobs  map[string]*jobv1.JobSummary
	orgs  map[string]*jobv1.OrganizationSummary
	calls atomic.Int32
}

func (f *u6Job) GetJobSummaries(_ context.Context, in *jobv1.GetJobSummariesRequest, _ ...grpc.CallOption) (*jobv1.GetJobSummariesResponse, error) {
	f.calls.Add(1)
	var out []*jobv1.JobSummary
	for _, id := range in.GetJobIds() {
		if j, ok := f.jobs[id]; ok {
			out = append(out, j)
		}
	}
	return jobv1.GetJobSummariesResponse_builder{Jobs: out}.Build(), nil
}

func (f *u6Job) GetOrganizationSummaries(_ context.Context, in *jobv1.GetOrganizationSummariesRequest, _ ...grpc.CallOption) (*jobv1.GetOrganizationSummariesResponse, error) {
	f.calls.Add(1)
	var out []*jobv1.OrganizationSummary
	for _, id := range in.GetOrganizationIds() {
		if o, ok := f.orgs[id]; ok {
			out = append(out, o)
		}
	}
	return jobv1.GetOrganizationSummariesResponse_builder{Organizations: out}.Build(), nil
}

// u6Profiles serves User GetUserSummaries; down makes it Unavailable.
type u6Profiles struct {
	userv1.ProfileServiceClient
	users map[string]*userv1.UserSummary
	down  bool
}

func (f *u6Profiles) GetUserSummaries(_ context.Context, in *userv1.GetUserSummariesRequest, _ ...grpc.CallOption) (*userv1.GetUserSummariesResponse, error) {
	if f.down {
		return nil, status.Error(codes.Unavailable, "down")
	}
	var out []*userv1.UserSummary
	for _, id := range in.GetUserIds() {
		if u, ok := f.users[id]; ok {
			out = append(out, u)
		}
	}
	return userv1.GetUserSummariesResponse_builder{Users: out}.Build(), nil
}

// u6Auth serves Auth GetUser and GetAllUsers (role and case-insensitive
// email substring, like Auth) from a list of accounts.
type u6Auth struct {
	authv1.AdminUserServiceClient
	accounts []*authv1.User
}

func (f *u6Auth) GetUser(_ context.Context, in *authv1.GetUserRequest, _ ...grpc.CallOption) (*authv1.GetUserResponse, error) {
	for _, u := range f.accounts {
		if u.GetId() == in.GetUserId() {
			return authv1.GetUserResponse_builder{User: u}.Build(), nil
		}
	}
	return nil, status.Error(codes.NotFound, "no user")
}

func (f *u6Auth) GetAllUsers(_ context.Context, in *authv1.GetAllUsersRequest, _ ...grpc.CallOption) (*authv1.GetAllUsersResponse, error) {
	var out []*authv1.User
	for _, u := range f.accounts {
		if (in.GetRole() == "" || u.GetRole() == in.GetRole()) && strings.Contains(strings.ToLower(u.GetEmail()), strings.ToLower(in.GetQuery())) {
			out = append(out, u)
		}
	}
	return authv1.GetAllUsersResponse_builder{Users: out, Total: proto.Int64(int64(len(out)))}.Build(), nil
}

func account(id uuid.UUID, email, role string) *authv1.User {
	return authv1.User_builder{
		Id: proto.String(id.String()), Email: proto.String(email), Role: proto.String(role), Status: proto.String("active"),
		CreatedAt: timestamppb.New(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)),
	}.Build()
}

func u6Service(t *testing.T, j *u6Job, p *u6Profiles, a *u6Auth) (*moderation.Service, *postgres.Reports, *postgres.ModerationLogs) {
	t.Helper()
	pool := migratedPool(t)
	reports, logs := postgres.NewReports(pool), postgres.NewModerationLogs(pool)
	jobs := jobadapter.Client{Summaries: j, Orgs: j}
	svc := moderation.New(moderation.Deps{
		Users: authadapter.Client{Users: a}, Organizations: jobs, Jobs: jobs, Logs: logs, Reports: reports,
		JobTargets: jobs, UserTargets: useradapter.Client{Profiles: p},
		Now: time.Now, Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	return svc, reports, logs
}

func label(v domain.ReportView) string {
	return strOrNil(v.Target.Label) + "|" + strOrNil(v.Target.Ref) + "|" + v.Target.Resolution
}

func strOrNil(p *string) string {
	if p == nil {
		return "null"
	}
	return *p
}

// TestTC_UX_602_ReportTargetsOverStore (H-11, FR-714): reports stored in
// admin.reports are listed with their targets resolved through the Job and
// User clients; a deleted job is missing, a message generic, and User down
// leaves the user rows unavailable without failing the list.
func TestTC_UX_602_ReportTargetsOverStore(t *testing.T) {
	ctx := context.Background()
	listed, gone, org, seeker := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	j := &u6Job{
		jobs: map[string]*jobv1.JobSummary{listed.String(): jobv1.JobSummary_builder{
			JobId: proto.String(listed.String()), Title: proto.String("Backend Intern"), Slug: proto.String("backend-intern"), Listed: proto.Bool(true),
			Visibility: proto.String("public"),
		}.Build()},
		orgs: map[string]*jobv1.OrganizationSummary{org.String(): jobv1.OrganizationSummary_builder{
			OrganizationId: proto.String(org.String()), Name: proto.String("Acme"), Slug: proto.String("acme"),
		}.Build()},
	}
	p := &u6Profiles{users: map[string]*userv1.UserSummary{seeker.String(): userv1.UserSummary_builder{
		UserId: proto.String(seeker.String()), FullName: proto.String("Sari Dewi"), Role: proto.String("seeker"),
	}.Build()}}
	svc, _, _ := u6Service(t, j, p, &u6Auth{})
	reporter := domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: "employer"}
	want := map[uuid.UUID]string{}
	for _, c := range []struct {
		typ    string
		target uuid.UUID
		want   string
	}{
		{domain.TargetJob, listed, "Backend Intern|/jobs/backend-intern|resolved"},
		{domain.TargetJob, gone, "null|null|missing"},
		{domain.TargetOrganization, org, "Acme|/organizations/acme|resolved"},
		{domain.TargetUser, seeker, "Sari Dewi|/admin/users/" + seeker.String() + "|resolved"},
		{domain.TargetMessage, uuid.Must(uuid.NewV7()), "null|null|generic"},
	} {
		r, err := svc.CreateReport(ctx, reporter, moderation.ReportInput{TargetType: c.typ, TargetID: c.target, Reason: "spam"})
		if err != nil {
			t.Fatal(err)
		}
		want[r.ID] = c.want
	}
	admin := domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleAdmin}
	page, err := svc.ListReports(ctx, admin, domain.ReportFilter{Status: domain.ReportPending}, domain.PageRequest{Page: 1, PerPage: 20})
	if err != nil || len(page.Items) != 5 || page.Meta.Total != 5 {
		t.Fatalf("list = %+v %v", page, err)
	}
	for _, v := range page.Items {
		if got := label(v); got != want[v.ID] {
			t.Fatalf("%s target = %s, want %s", v.TargetType, got, want[v.ID])
		}
	}
	if n := j.calls.Load(); n != 2 {
		t.Fatalf("Job calls = %d, want one per looked-up type", n)
	}

	p.down = true
	page, err = svc.ListReports(ctx, admin, domain.ReportFilter{TargetType: domain.TargetUser}, domain.PageRequest{})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("User down = %+v %v", page, err)
	}
	if got := label(page.Items[0]); got != "null|/admin/users/"+seeker.String()+"|unavailable" {
		t.Fatalf("User down target = %s", got)
	}

	// The decision answer carries the target.
	for id, w := range want {
		if strings.HasPrefix(w, "Backend Intern") {
			v, err := svc.ResolveReport(ctx, admin, id, moderation.ResolveInput{Action: domain.ReportWarn})
			if err != nil || v.Status != domain.ReportResolved || label(v) != w {
				t.Fatalf("resolve = %+v %s %v", v.Report, label(v), err)
			}
		}
	}
}

// TestTC_UX_604_LogsActorEmailOverStore (campus-admin-08, FR-721): log rows
// stored in admin.moderation_logs come back with the masked email of their
// admin, and admin_email narrows the store query to that admin's rows.
func TestTC_UX_604_LogsActorEmailOverStore(t *testing.T) {
	ctx := context.Background()
	me, other := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	a := &u6Auth{accounts: []*authv1.User{
		account(me, "budi@findme.id", "admin"), account(other, "rina@findme.id", "admin"),
		account(uuid.Must(uuid.NewV7()), "rina@findme.id.example", "seeker"),
	}}
	svc, _, logs := u6Service(t, &u6Job{}, &u6Profiles{}, a)
	for i, id := range []uuid.UUID{me, other, other} {
		if err := logs.Insert(ctx, domain.NewLog{AdminID: id, Action: domain.ActionBan, EntityType: domain.EntityUser, EntityID: uuid.Must(uuid.NewV7()),
			OldValue: map[string]any{"status": "active"}, NewValue: map[string]any{"status": "banned"}}); err != nil {
			t.Fatalf("insert %d: %v", i, err)
		}
	}
	admin := domain.Actor{UserID: me, Role: domain.RoleAdmin}
	all, err := svc.ListLogs(ctx, admin, domain.LogFilter{}, domain.PageRequest{})
	if err != nil || all.Meta.Total != 3 {
		t.Fatalf("all = %+v %v", all, err)
	}
	for _, e := range all.Items {
		want := "b***@findme.id"
		if e.AdminID == other {
			want = "r***@findme.id"
		}
		if strOrNil(e.ActorEmail) != want {
			t.Fatalf("%s actor_email = %s, want %s", e.AdminID, strOrNil(e.ActorEmail), want)
		}
	}
	mine, err := svc.ListLogs(ctx, admin, domain.LogFilter{AdminEmail: "RINA@findme.id"}, domain.PageRequest{})
	if err != nil || mine.Meta.Total != 2 || len(mine.Items) != 2 {
		t.Fatalf("filtered = %+v %v", mine, err)
	}
	for _, e := range mine.Items {
		if e.AdminID != other || strOrNil(e.ActorEmail) != "r***@findme.id" {
			t.Fatalf("filtered entry = %+v", e)
		}
	}
	none, err := svc.ListLogs(ctx, admin, domain.LogFilter{AdminEmail: "rina@findme.id.example"}, domain.PageRequest{})
	if err != nil || none.Meta.Total != 0 || len(none.Items) != 0 {
		t.Fatalf("a seeker's email must match no admin: %+v %v", none, err)
	}
}
