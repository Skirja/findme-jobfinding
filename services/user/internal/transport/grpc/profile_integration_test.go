//go:build integration

package grpctransport_test

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/user/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile/profiletest"
	"github.com/Skirja/findme-jobfinding/services/user/internal/config"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
	eventstransport "github.com/Skirja/findme-jobfinding/services/user/internal/transport/events"
	grpctransport "github.com/Skirja/findme-jobfinding/services/user/internal/transport/grpc"
	"github.com/Skirja/findme-jobfinding/services/user/migrations"
)

type env struct {
	pool    *pgxpool.Pool
	store   *postgres.Store
	svc     *profile.Service
	objects *profiletest.Objects
	tickets *profiletest.Tickets
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	if err := service.Migrate(context.Background(), dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e := &env{pool: pool, store: postgres.NewStore(pool), objects: profiletest.NewObjects(), tickets: profiletest.NewTickets()}
	e.svc = profile.New(profile.DefaultConfig(), profile.Deps{
		Store: e.store, Objects: e.objects, Tickets: e.tickets, Parser: &profiletest.Parser{}, Clock: time.Now, Kick: func() {},
	})
	return e
}

// deliver runs the registered consumer handler in one transaction, the way
// natsx does.
func (e *env) deliver(t *testing.T, data string) error {
	t.Helper()
	h := eventstransport.UserRegisteredHandler(e.svc, e.store)
	return pgx.BeginFunc(t.Context(), e.pool, func(tx pgx.Tx) error {
		return h(t.Context(), tx, natsx.Event{ID: uuid.New(), Type: "findme.user.registered.v1", Data: []byte(data)})
	})
}

// TC-USER-201: the findme.user.registered.v1 consumer creates the profile
// of every non-admin account; a malformed event goes to the DLQ.
func TestTC_USER_201_RegisteredConsumer(t *testing.T) {
	e := newEnv(t)
	id := uuid.Must(uuid.NewV7())
	data := `{"user_id":"` + id.String() + `","email":"budi@example.com","full_name":"Budi","role":"seeker"}`
	if err := e.deliver(t, data); err != nil {
		t.Fatal(err)
	}
	if err := e.deliver(t, data); err != nil {
		t.Fatalf("redelivery: %v", err)
	}
	p, err := e.svc.GetMine(t.Context(), profile.Actor{UserID: id, Role: domain.RoleSeeker})
	if err != nil || p.FullName != "Budi" {
		t.Fatalf("profile = %+v %v", p, err)
	}
	adm := uuid.Must(uuid.NewV7())
	if err := e.deliver(t, `{"user_id":"`+adm.String()+`","email":"a@example.com","full_name":"A","role":"admin"}`); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := e.pool.QueryRow(t.Context(), `SELECT count(*) FROM user_profile.profiles WHERE user_id = $1`, adm).Scan(&n); err != nil || n != 0 {
		t.Fatalf("admin profiles = %d %v", n, err)
	}
	if err := e.deliver(t, `{"user_id":"nope"}`); !errors.Is(err, natsx.ErrPermanent) {
		t.Fatalf("malformed event: %v", err)
	}
}

// TC-USER-209, TC-USER-212: the gRPC reads for Job and AI are owner-checked
// and never reveal whether another user's resume exists.
func TestTC_USER_209_ProfileServiceRPCs(t *testing.T) {
	e := newEnv(t)
	srv := grpctransport.NewServer(e.svc)
	ctx := t.Context()
	a := uuid.Must(uuid.NewV7())
	b := uuid.Must(uuid.NewV7())
	for _, id := range []uuid.UUID{a, b} {
		if err := e.deliver(t, `{"user_id":"`+id.String()+`","email":"x@example.com","full_name":"Budi","role":"seeker"}`); err != nil {
			t.Fatal(err)
		}
	}
	actor := profile.Actor{UserID: a, Role: domain.RoleSeeker}
	tk, err := e.svc.PresignUpload(ctx, actor, profile.UploadResume, profile.UploadRequest{ContentType: "application/pdf", ContentLength: 15, FileName: "cv.pdf"})
	if err != nil {
		t.Fatal(err)
	}
	e.objects.Put(tk.ObjectKey, []byte("%PDF-1.7\nresume"))
	r, err := e.svc.ConfirmResume(ctx, actor, tk.ObjectKey, "cv.pdf", false)
	if err != nil {
		t.Fatal(err)
	}

	pr := &userv1.GetUserProfileRequest{}
	pr.SetUserId(a.String())
	got, err := srv.GetUserProfile(ctx, pr)
	if err != nil || got.GetFullName() != "Budi" || got.GetLanguage() != "id" {
		t.Fatalf("GetUserProfile = %v %v", got, err)
	}

	req := &userv1.GetApplicationResumeRequest{}
	req.SetUserId(a.String())
	req.SetUsePrimary(true)
	res, err := srv.GetApplicationResume(ctx, req)
	if err != nil || res.GetResume().GetResumeId() != r.ID.String() || res.GetResume().GetDownloadUrl() == "" ||
		res.GetResume().GetChecksumSha256() == "" || res.GetResume().GetContentType() != "application/pdf" {
		t.Fatalf("GetApplicationResume = %v %v", res, err)
	}

	steal := &userv1.GetResumeForAnalysisRequest{}
	steal.SetUserId(b.String())
	steal.SetResumeId(r.ID.String())
	if _, err := srv.GetResumeForAnalysis(ctx, steal); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("foreign resume: %v", err)
	}
	bad := &userv1.GetUserProfileRequest{}
	bad.SetUserId("not-a-uuid")
	if _, err := srv.GetUserProfile(ctx, bad); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad id: %v", err)
	}
	missing := &userv1.GetUserProfileRequest{}
	missing.SetUserId(uuid.NewString())
	if _, err := srv.GetUserProfile(ctx, missing); status.Code(err) != codes.NotFound {
		t.Fatalf("missing: %v", err)
	}
	noResume := &userv1.GetApplicationResumeRequest{}
	noResume.SetUserId(b.String())
	noResume.SetUsePrimary(true)
	if _, err := srv.GetApplicationResume(ctx, noResume); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("no primary resume: %v", err)
	}
	if _, err := srv.MarkUserSkillVerified(ctx, &userv1.MarkUserSkillVerifiedRequest{}); status.Code(err) != codes.Unimplemented {
		t.Fatalf("MarkUserSkillVerified (S14): %v", err)
	}
}

// TC-JOB-301: Job resolves the skills of a job posting by id (GetSkills,
// S6); unknown ids are omitted, malformed or too many ids are refused, and
// only Job may call it.
func TestTC_JOB_301_GetSkillsRPC(t *testing.T) {
	e := newEnv(t)
	srv := grpctransport.NewServer(e.svc)
	ctx := t.Context()
	svelte, golang := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	if _, err := e.pool.Exec(ctx, `INSERT INTO skills (id, name, category) VALUES ($1, 'Svelte', 'technical'), ($2, 'Go', 'technical')`, svelte, golang); err != nil {
		t.Fatal(err)
	}
	req := &userv1.GetSkillsRequest{}
	req.SetSkillIds([]string{svelte.String(), uuid.NewString(), golang.String()})
	res, err := srv.GetSkills(ctx, req)
	if err != nil || len(res.GetSkills()) != 2 {
		t.Fatalf("skills = %v %v", res, err)
	}
	names := map[string]string{}
	for _, s := range res.GetSkills() {
		names[s.GetSkillId()] = s.GetName() + "/" + s.GetCategory()
	}
	if names[svelte.String()] != "Svelte/technical" || names[golang.String()] != "Go/technical" {
		t.Fatalf("names = %v", names)
	}
	req.SetSkillIds([]string{"nope"})
	if _, err := srv.GetSkills(ctx, req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("bad id = %v", err)
	}
	many := make([]string, 101)
	for i := range many {
		many[i] = uuid.NewString()
	}
	req.SetSkillIds(many)
	if _, err := srv.GetSkills(ctx, req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("101 ids = %v", err)
	}
	if got := grpctransport.Allowlist[userv1.ProfileService_GetSkills_FullMethodName]; len(got) != 2 || got[0] != "job" || got[1] != "ai" {
		t.Fatalf("allowlist = %v", got)
	}
}

// TC-CHAT-402: GetUserSummaries returns the display data and role of live
// profiles for Chat; unknown users are omitted (ADR-0023).
func TestTC_CHAT_402_GetUserSummariesRPC(t *testing.T) {
	e := newEnv(t)
	srv := grpctransport.NewServer(e.svc)
	ctx := t.Context()
	seeker, employer := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	for _, d := range []string{
		`{"user_id":"` + seeker.String() + `","role":"seeker","full_name":"Sari","email":"sari@example.test","registered_at":"2026-11-11T00:00:00Z"}`,
		`{"user_id":"` + employer.String() + `","role":"employer","full_name":"HR Budi","email":"hr@example.test","registered_at":"2026-11-11T00:00:00Z"}`,
	} {
		if err := e.deliver(t, d); err != nil {
			t.Fatal(err)
		}
	}
	req := &userv1.GetUserSummariesRequest{}
	req.SetUserIds([]string{seeker.String(), uuid.NewString(), employer.String()})
	res, err := srv.GetUserSummaries(ctx, req)
	if err != nil || len(res.GetUsers()) != 2 {
		t.Fatalf("users = %v %v", res, err)
	}
	got := map[string]string{}
	for _, u := range res.GetUsers() {
		got[u.GetUserId()] = u.GetFullName() + "/" + u.GetRole()
	}
	if got[seeker.String()] != "Sari/seeker" || got[employer.String()] != "HR Budi/employer" {
		t.Fatalf("summaries = %v", got)
	}
	many := make([]string, 101)
	for i := range many {
		many[i] = uuid.NewString()
	}
	req.SetUserIds(many)
	if _, err := srv.GetUserSummaries(ctx, req); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("101 ids = %v", err)
	}
	if got := grpctransport.Allowlist[userv1.ProfileService_GetUserSummaries_FullMethodName]; len(got) != 1 || got[0] != "chat" {
		t.Fatalf("allowlist = %v", got)
	}
}
