//go:build integration

package grpctransport_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	authv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/auth/v1"
	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/postgres"
	authredis "github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/redis"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth/authtest"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/config"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
	grpctransport "github.com/Skirja/findme-jobfinding/services/auth/internal/transport/grpc"
	"github.com/Skirja/findme-jobfinding/services/auth/migrations"
	"github.com/Skirja/findme-jobfinding/services/auth/seeds"
)

type env struct {
	dsn     string
	pool    *pgxpool.Pool
	marks   authjwt.RedisRevocations
	auth    *auth.Service
	admin   domain.User
	clients map[string]authv1.AdminUserServiceClient
}

func newEnv(t *testing.T) *env {
	t.Helper()
	ctx := context.Background()
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	opts, err := goredis.ParseURL(testkit.StartValkey(t))
	if err != nil {
		t.Fatal(err)
	}
	rdb := goredis.NewClient(opts)
	t.Cleanup(func() { _ = rdb.Close() })

	e := &env{dsn: dsn, pool: pool, marks: authjwt.RedisRevocations{Client: rdb}}
	cfg := auth.DefaultConfig("https://findme.test", "2026-11-01")
	cfg.MailRetryDelay = 0
	store := postgres.NewStore(pool)
	e.auth = auth.New(cfg, auth.Deps{
		Store: store, Hasher: authtest.PlainHasher{}, Signer: authtest.FakeSigner{}, Mailer: &authtest.FakeMailer{},
		Revoker: authredis.Revoker{Marks: e.marks, AccessTTL: cfg.AccessTTL}, States: authtest.NewMemStates(time.Now),
		Clock: time.Now, Background: func(f func()) { f() },
	})
	e.admin, err = e.auth.CreateAdmin(ctx, "admin@findme.test", "SecurePass123!")
	if err != nil {
		t.Fatal(err)
	}
	svc := admin.New(admin.Deps{Store: store, Sessions: e.auth, Clock: time.Now})

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	srv := grpcx.NewServer(grpcx.ServerConfig{
		CallerTokens: map[string]string{"admin-token": "admin", "job-token": "job"},
		Allowlist:    grpctransport.Allowlist,
		Logger:       logger,
	})
	authv1.RegisterAdminUserServiceServer(srv, grpctransport.NewAdminUserServer(svc))
	lis := bufconn.Listen(1 << 20)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	e.clients = map[string]authv1.AdminUserServiceClient{}
	for caller, tok := range map[string]string{"admin": "admin-token", "job": "job-token", "none": "", "bad": "wrong-token"} {
		var conn *grpc.ClientConn
		dialer := grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) })
		if tok == "" {
			conn, err = grpc.NewClient("passthrough:///bufnet", dialer, grpc.WithTransportCredentials(insecure.NewCredentials()))
		} else {
			conn, err = grpcx.Dial("passthrough:///bufnet", tok, dialer, grpc.WithTransportCredentials(insecure.NewCredentials()))
		}
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		e.clients[caller] = authv1.NewAdminUserServiceClient(conn)
	}
	return e
}

func (e *env) register(t *testing.T, email string, role domain.Role) (domain.User, auth.Session) {
	t.Helper()
	s, err := e.auth.Register(t.Context(), auth.RegisterInput{
		Email: email, Password: "SecurePass123!", Role: role, FullName: "Budi",
		AgeConfirmed: true, TermsAccepted: true, IP: "203.0.113.7", UserAgent: "ua",
	})
	if err != nil {
		t.Fatal(err)
	}
	return s.User, s
}

func (e *env) login(t *testing.T, email string) (auth.Session, error) {
	t.Helper()
	return e.auth.Login(t.Context(), auth.LoginInput{Email: email, Password: "SecurePass123!", IP: "203.0.113.7", UserAgent: "ua"})
}

func (e *env) sidRevoked(t *testing.T, s auth.Session) bool {
	t.Helper()
	_, sid, _ := authtest.ParseFakeJWT(t, s.AccessToken)
	ok, err := e.marks.IsRevoked(t.Context(), sid)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

func (e *env) userReq(id uuid.UUID) *authv1.GetUserRequest {
	r := &authv1.GetUserRequest{}
	r.SetAdminUserId(e.admin.ID.String())
	r.SetUserId(id.String())
	return r
}

func (e *env) suspend(id uuid.UUID, reason string, days int32) *authv1.SuspendUserRequest {
	r := &authv1.SuspendUserRequest{}
	r.SetAdminUserId(e.admin.ID.String())
	r.SetUserId(id.String())
	r.SetReason(reason)
	r.SetDurationDays(days)
	return r
}

func (e *env) ban(id uuid.UUID, reason string) *authv1.BanUserRequest {
	r := &authv1.BanUserRequest{}
	r.SetAdminUserId(e.admin.ID.String())
	r.SetUserId(id.String())
	r.SetReason(reason)
	return r
}

func (e *env) restore(id uuid.UUID) *authv1.RestoreUserRequest {
	r := &authv1.RestoreUserRequest{}
	r.SetAdminUserId(e.admin.ID.String())
	r.SetUserId(id.String())
	return r
}

func (e *env) del(id uuid.UUID) *authv1.DeleteUserRequest {
	r := &authv1.DeleteUserRequest{}
	r.SetAdminUserId(e.admin.ID.String())
	r.SetUserId(id.String())
	return r
}

func wantCode(t *testing.T, name string, err error, c codes.Code) {
	t.Helper()
	if status.Code(err) != c {
		t.Fatalf("%s: code = %v (%v), want %v", name, status.Code(err), err, c)
	}
}

// TC-ADMIN-702: only Admin may call AdminUserService; a missing or unknown
// token is Unauthenticated and a non-admin actor is PermissionDenied.
func TestTC_ADMIN_702_AllowlistAndActor(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	seeker, _ := e.register(t, "seeker@findme.test", domain.RoleSeeker)
	req := e.userReq(seeker.ID)

	_, err := e.clients["none"].GetUser(ctx, req)
	wantCode(t, "no token", err, codes.Unauthenticated)
	_, err = e.clients["bad"].GetUser(ctx, req)
	wantCode(t, "bad token", err, codes.Unauthenticated)
	_, err = e.clients["job"].GetUser(ctx, req)
	wantCode(t, "job caller", err, codes.PermissionDenied)
	_, err = e.clients["job"].GetDailyStats(ctx, &authv1.GetDailyStatsRequest{})
	wantCode(t, "job stats", err, codes.PermissionDenied)

	notAdmin := e.userReq(seeker.ID)
	notAdmin.SetAdminUserId(seeker.ID.String())
	_, err = e.clients["admin"].GetUser(ctx, notAdmin)
	wantCode(t, "seeker actor", err, codes.PermissionDenied)
	notAdmin.SetAdminUserId("not-a-uuid")
	_, err = e.clients["admin"].GetUser(ctx, notAdmin)
	wantCode(t, "malformed actor", err, codes.InvalidArgument)
	bad := e.userReq(seeker.ID)
	bad.SetUserId("nope")
	_, err = e.clients["admin"].GetUser(ctx, bad)
	wantCode(t, "malformed user", err, codes.InvalidArgument)
}

// TC-ADMIN-702: filters, search, sort, offset pages and the total over the
// real SQL.
func TestTC_ADMIN_702_ListUsers(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	var ids []uuid.UUID
	for _, c := range []struct {
		email string
		role  domain.Role
	}{
		{"a_one@findme.test", domain.RoleSeeker}, {"b%two@findme.test", domain.RoleSeeker}, {"cthree@findme.test", domain.RoleEmployer},
		{"dfour@findme.test", domain.RoleCampus}, {"efive@findme.test", domain.RoleSeeker},
	} {
		u, _ := e.register(t, c.email, c.role)
		ids = append(ids, u.ID)
	}
	if _, err := e.clients["admin"].SuspendUser(ctx, e.suspend(ids[1], "spam", 3)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.clients["admin"].BanUser(ctx, e.ban(ids[2], "fraud")); err != nil {
		t.Fatal(err)
	}
	if _, err := e.clients["admin"].DeleteUser(ctx, e.del(ids[4])); err != nil {
		t.Fatal(err)
	}

	list := func(mod func(r *authv1.GetAllUsersRequest)) *authv1.GetAllUsersResponse {
		t.Helper()
		r := &authv1.GetAllUsersRequest{}
		r.SetAdminUserId(e.admin.ID.String())
		mod(r)
		res, err := e.clients["admin"].GetAllUsers(ctx, r)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	emails := func(res *authv1.GetAllUsersResponse) []string {
		var out []string
		for _, u := range res.GetUsers() {
			out = append(out, u.GetEmail())
		}
		return out
	}
	same := func(name string, got []string, want ...string) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s = %v, want %v", name, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s = %v, want %v", name, got, want)
			}
		}
	}

	// Live accounts only, admin included; newest first.
	all := list(func(*authv1.GetAllUsersRequest) {})
	if all.GetTotal() != 5 || len(all.GetUsers()) != 5 || all.GetPage().GetNextPageToken() != "" {
		t.Fatalf("all = %v", all)
	}
	same("email:asc", emails(list(func(r *authv1.GetAllUsersRequest) { r.SetSort("email:asc") })),
		"a_one@findme.test", "admin@findme.test", "b%two@findme.test", "cthree@findme.test", "dfour@findme.test")
	same("role seeker", emails(list(func(r *authv1.GetAllUsersRequest) { r.SetRole("seeker"); r.SetSort("created_at:asc") })),
		"a_one@findme.test", "b%two@findme.test")
	same("suspended", emails(list(func(r *authv1.GetAllUsersRequest) { r.SetStatus("suspended") })), "b%two@findme.test")
	same("banned", emails(list(func(r *authv1.GetAllUsersRequest) { r.SetStatus("banned") })), "cthree@findme.test")
	same("deleted", emails(list(func(r *authv1.GetAllUsersRequest) { r.SetStatus("deleted") })), "efive@findme.test")
	// LIKE wildcards are literal; the search is case-insensitive.
	same("query %", emails(list(func(r *authv1.GetAllUsersRequest) { r.SetQuery("B%T") })), "b%two@findme.test")
	same("query _", emails(list(func(r *authv1.GetAllUsersRequest) { r.SetQuery("a_o") })), "a_one@findme.test")

	// Offset pages with the total.
	p := &commonv1.PageRequest{}
	p.SetPageSize(2)
	first := list(func(r *authv1.GetAllUsersRequest) { r.SetSort("email:asc"); r.SetPage(p) })
	if first.GetTotal() != 5 || len(first.GetUsers()) != 2 || first.GetPage().GetNextPageToken() != "2" {
		t.Fatalf("page 1 = %v", first)
	}
	p.SetPageToken("4")
	last := list(func(r *authv1.GetAllUsersRequest) { r.SetSort("email:asc"); r.SetPage(p) })
	same("page 3", emails(last), "dfour@findme.test")
	if last.GetPage().GetNextPageToken() != "" || last.GetTotal() != 5 {
		t.Fatalf("page 3 = %v", last)
	}

	r := &authv1.GetAllUsersRequest{}
	r.SetAdminUserId(e.admin.ID.String())
	r.SetSort("name:asc")
	_, err := e.clients["admin"].GetAllUsers(ctx, r)
	wantCode(t, "bad sort", err, codes.InvalidArgument)
}

// TC-ADMIN-703: the detail carries the moderation fields and reads deleted
// accounts; an unknown account is NotFound.
func TestTC_ADMIN_703_GetUser(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	seeker, _ := e.register(t, "seeker@findme.test", domain.RoleSeeker)
	res, err := e.clients["admin"].GetUser(ctx, e.userReq(seeker.ID))
	if err != nil {
		t.Fatal(err)
	}
	u := res.GetUser()
	if u.GetId() != seeker.ID.String() || u.GetEmail() != "seeker@findme.test" || u.GetRole() != "seeker" || u.GetStatus() != "active" ||
		u.GetEmailVerified() || !u.HasCreatedAt() || u.HasLastLoginAt() || u.HasDeletedAt() || u.HasSuspendedUntil() || u.GetStatusReason() != "" {
		t.Fatalf("user = %v", u)
	}
	_, err = e.clients["admin"].GetUser(ctx, e.userReq(uuid.Must(uuid.NewV7())))
	wantCode(t, "unknown", err, codes.NotFound)
}

// TC-ADMIN-704: a suspension revokes every session at once (the access
// token's sid is revoked in Valkey), blocks login, and lapses lazily.
func TestTC_ADMIN_704_SuspendRevokesSessions(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	seeker, s1 := e.register(t, "seeker@findme.test", domain.RoleSeeker)
	s2, err := e.login(t, "seeker@findme.test")
	if err != nil {
		t.Fatal(err)
	}
	res, err := e.clients["admin"].SuspendUser(ctx, e.suspend(seeker.ID, "Spam", 7))
	if err != nil {
		t.Fatal(err)
	}
	u := res.GetUser()
	if u.GetStatus() != "suspended" || u.GetStatusReason() != "Spam" || !u.HasSuspendedUntil() ||
		u.GetSuspendedUntil().AsTime().Sub(time.Now().Add(7*24*time.Hour)).Abs() > time.Minute {
		t.Fatalf("suspended = %v", u)
	}
	if !e.sidRevoked(t, s1) || !e.sidRevoked(t, s2) {
		t.Fatal("sessions not marked revoked")
	}
	var active int
	if err := e.pool.QueryRow(ctx, "SELECT count(*) FROM auth.sessions WHERE user_id = $1 AND revoked_at IS NULL", seeker.ID).Scan(&active); err != nil || active != 0 {
		t.Fatalf("active session rows = %d %v", active, err)
	}
	var reasons int
	if err := e.pool.QueryRow(ctx, "SELECT count(*) FROM auth.outbox_events WHERE subject = 'findme.auth.session_revoked.v1' AND payload->'data'->>'reason' = 'suspended'").Scan(&reasons); err != nil || reasons != 2 {
		t.Fatalf("session_revoked suspended events = %d %v", reasons, err)
	}
	if _, err := e.login(t, "seeker@findme.test"); !errors.Is(err, domain.ErrAccountUnavailable) {
		t.Fatalf("login while suspended: %v", err)
	}

	_, err = e.clients["admin"].SuspendUser(ctx, e.suspend(seeker.ID, "", 7))
	wantCode(t, "empty reason", err, codes.InvalidArgument)
	_, err = e.clients["admin"].SuspendUser(ctx, e.suspend(seeker.ID, "x", 366))
	wantCode(t, "366 days", err, codes.InvalidArgument)
	_, err = e.clients["admin"].SuspendUser(ctx, e.suspend(e.admin.ID, "x", 1))
	wantCode(t, "self", err, codes.FailedPrecondition)
	_, err = e.clients["admin"].SuspendUser(ctx, e.suspend(uuid.Must(uuid.NewV7()), "x", 1))
	wantCode(t, "unknown", err, codes.NotFound)

	// Lazy expiry: once the end has passed, login works and the row is active.
	if _, err := e.pool.Exec(ctx, "UPDATE auth.users SET suspended_until = now() - interval '1 minute' WHERE id = $1", seeker.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.login(t, "seeker@findme.test"); err != nil {
		t.Fatalf("login after the suspension: %v", err)
	}
	var st string
	var until *time.Time
	if err := e.pool.QueryRow(ctx, "SELECT status, suspended_until FROM auth.users WHERE id = $1", seeker.ID).Scan(&st, &until); err != nil || st != "active" || until != nil {
		t.Fatalf("row = %s %v %v", st, until, err)
	}
}

// TC-ADMIN-704: a lapsed suspension also ends at refresh.
func TestTC_ADMIN_704_RefreshEndsLapsedSuspension(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	seeker, s := e.register(t, "seeker@findme.test", domain.RoleSeeker)
	// Mark the account suspended directly, as if the end had just passed
	// while the session stayed alive.
	if _, err := e.pool.Exec(ctx, "UPDATE auth.users SET status = 'suspended', status_reason = 'x', suspended_until = now() - interval '1 second' WHERE id = $1", seeker.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.auth.Refresh(ctx, auth.RefreshInput{Token: s.RefreshToken}); err != nil {
		t.Fatalf("refresh after the suspension: %v", err)
	}
	var st string
	if err := e.pool.QueryRow(ctx, "SELECT status FROM auth.users WHERE id = $1", seeker.ID).Scan(&st); err != nil || st != "active" {
		t.Fatalf("status = %s %v", st, err)
	}
}

// TC-ADMIN-705/706: ban, the banned state rules and restore.
func TestTC_ADMIN_705_706_BanAndRestore(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	emp, s := e.register(t, "employer@findme.test", domain.RoleEmployer)

	_, err := e.clients["admin"].RestoreUser(ctx, e.restore(emp.ID))
	wantCode(t, "restore active", err, codes.FailedPrecondition)
	res, err := e.clients["admin"].BanUser(ctx, e.ban(emp.ID, "Penipuan"))
	if err != nil || res.GetUser().GetStatus() != "banned" || res.GetUser().GetStatusReason() != "Penipuan" || res.GetUser().HasSuspendedUntil() {
		t.Fatalf("ban = %v %v", res, err)
	}
	if !e.sidRevoked(t, s) {
		t.Fatal("session not marked revoked")
	}
	_, err = e.clients["admin"].BanUser(ctx, e.ban(emp.ID, "again"))
	wantCode(t, "ban twice", err, codes.FailedPrecondition)
	_, err = e.clients["admin"].SuspendUser(ctx, e.suspend(emp.ID, "x", 1))
	wantCode(t, "suspend banned", err, codes.FailedPrecondition)
	if _, err := e.login(t, "employer@findme.test"); !errors.Is(err, domain.ErrAccountUnavailable) {
		t.Fatalf("login while banned: %v", err)
	}

	rres, err := e.clients["admin"].RestoreUser(ctx, e.restore(emp.ID))
	if err != nil || rres.GetUser().GetStatus() != "active" || rres.GetUser().GetStatusReason() != "" {
		t.Fatalf("restore = %v %v", rres, err)
	}
	if _, err := e.login(t, "employer@findme.test"); err != nil {
		t.Fatalf("login after restore: %v", err)
	}
	other, err := e.auth.CreateAdmin(ctx, "other@findme.test", "SecurePass123!")
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.clients["admin"].BanUser(ctx, e.ban(other.ID, "x"))
	wantCode(t, "ban admin", err, codes.FailedPrecondition)
}

// TC-ADMIN-707: delete soft-deletes, revokes the sessions and writes a valid
// findme.user.deleted.v1 to the outbox; mutations of a deleted account are
// NotFound.
func TestTC_ADMIN_707_Delete(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	campus, s := e.register(t, "campus@findme.test", domain.RoleCampus)
	res, err := e.clients["admin"].DeleteUser(ctx, e.del(campus.ID))
	if err != nil || !res.GetUser().HasDeletedAt() {
		t.Fatalf("delete = %v %v", res, err)
	}
	if !e.sidRevoked(t, s) {
		t.Fatal("session not marked revoked")
	}
	var raw []byte
	if err := e.pool.QueryRow(ctx, "SELECT payload FROM auth.outbox_events WHERE subject = 'findme.user.deleted.v1'").Scan(&raw); err != nil {
		t.Fatal(err)
	}
	eventschema.RequireValidEvent(t, raw)
	var ce struct {
		Data map[string]string `json:"data"`
	}
	if err := json.Unmarshal(raw, &ce); err != nil {
		t.Fatal(err)
	}
	if ce.Data["user_id"] != campus.ID.String() || ce.Data["role"] != "campus" || ce.Data["deleted_by"] != "admin" {
		t.Fatalf("event data = %v", ce.Data)
	}
	// Every queued event matches its schema.
	rows, err := e.pool.Query(ctx, "SELECT payload FROM auth.outbox_events")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var p []byte
		if err := rows.Scan(&p); err != nil {
			t.Fatal(err)
		}
		eventschema.RequireValidEvent(t, p)
	}

	if g, err := e.clients["admin"].GetUser(ctx, e.userReq(campus.ID)); err != nil || !g.GetUser().HasDeletedAt() {
		t.Fatalf("get deleted = %v %v", g, err)
	}
	_, err = e.clients["admin"].DeleteUser(ctx, e.del(campus.ID))
	wantCode(t, "delete twice", err, codes.NotFound)
	_, err = e.clients["admin"].RestoreUser(ctx, e.restore(campus.ID))
	wantCode(t, "restore deleted", err, codes.NotFound)
	_, err = e.clients["admin"].BanUser(ctx, e.ban(campus.ID, "x"))
	wantCode(t, "ban deleted", err, codes.NotFound)
	_, err = e.clients["admin"].DeleteUser(ctx, e.del(e.admin.ID))
	wantCode(t, "delete self", err, codes.FailedPrecondition)
}

// TC-ADMIN-701: GetDailyStats counts live accounts per role, the day's new
// accounts and the suspended and banned ones.
func TestTC_ADMIN_701_DailyStats(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	s1, _ := e.register(t, "s1@findme.test", domain.RoleSeeker)
	s2, _ := e.register(t, "s2@findme.test", domain.RoleSeeker)
	emp, _ := e.register(t, "e1@findme.test", domain.RoleEmployer)
	gone, _ := e.register(t, "c1@findme.test", domain.RoleCampus)
	if _, err := e.clients["admin"].SuspendUser(ctx, e.suspend(s1.ID, "x", 2)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.clients["admin"].BanUser(ctx, e.ban(emp.ID, "x")); err != nil {
		t.Fatal(err)
	}
	if _, err := e.clients["admin"].DeleteUser(ctx, e.del(gone.ID)); err != nil {
		t.Fatal(err)
	}
	// A seeker created yesterday counts in the totals only.
	if _, err := e.pool.Exec(ctx, "UPDATE auth.users SET created_at = created_at - interval '1 day' WHERE id = $1", s2.ID); err != nil {
		t.Fatal(err)
	}

	r := &authv1.GetDailyStatsRequest{}
	r.SetAdminUserId(e.admin.ID.String())
	r.SetDate(time.Now().UTC().Format(time.DateOnly))
	res, err := e.clients["admin"].GetDailyStats(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	counts := func(list []*authv1.RoleCount) map[string]int64 {
		m := map[string]int64{}
		for _, rc := range list {
			m[rc.GetRole()] = rc.GetCount()
		}
		return m
	}
	live := counts(res.GetUsersByRole())
	if res.GetTotalUsers() != 4 || live["seeker"] != 2 || live["employer"] != 1 || live["campus"] != 0 || live["admin"] != 1 || len(res.GetUsersByRole()) != 4 {
		t.Fatalf("totals = %v", res)
	}
	day := counts(res.GetNewUsersByRole())
	if day["seeker"] != 1 || day["employer"] != 1 || day["campus"] != 1 || day["admin"] != 1 {
		t.Fatalf("new users = %v", res.GetNewUsersByRole())
	}
	if res.GetSuspendedUsers() != 1 || res.GetBannedUsers() != 1 {
		t.Fatalf("moderated = %v", res)
	}
	// TC-ADMIN-722: the Admin aggregator's scheduled run sends the nil UUID
	// (ADR-0030 §4); a non-admin account is still refused.
	sched := &authv1.GetDailyStatsRequest{}
	sched.SetAdminUserId(uuid.Nil.String())
	sched.SetDate(r.GetDate())
	if res, err := e.clients["admin"].GetDailyStats(ctx, sched); err != nil || res.GetTotalUsers() != 4 {
		t.Fatalf("scheduled run = %v, %v", res, err)
	}
	sched.SetAdminUserId(s2.ID.String())
	_, err = e.clients["admin"].GetDailyStats(ctx, sched)
	wantCode(t, "seeker actor", err, codes.PermissionDenied)
	r.SetDate("13/11/2026")
	_, err = e.clients["admin"].GetDailyStats(ctx, r)
	wantCode(t, "bad date", err, codes.InvalidArgument)
}

// The S17 seed adds one suspended and one banned demo account; running it
// twice changes nothing.
func TestS17SeedModeratedAccounts(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	for range 2 {
		if err := service.Seed(ctx, e.dsn, seeds.FS, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	for st, email := range map[string]string{"suspended": "suspended@findme.local", "banned": "banned@findme.local"} {
		r := &authv1.GetAllUsersRequest{}
		r.SetAdminUserId(e.admin.ID.String())
		r.SetStatus(st)
		res, err := e.clients["admin"].GetAllUsers(ctx, r)
		if err != nil || res.GetTotal() != 1 || res.GetUsers()[0].GetEmail() != email || res.GetUsers()[0].GetStatusReason() == "" {
			t.Fatalf("%s = %v %v", st, res, err)
		}
	}
}
