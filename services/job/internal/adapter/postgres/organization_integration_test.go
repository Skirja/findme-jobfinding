//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"io"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization/organizationtest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/config"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/job/migrations"
	"github.com/Skirja/findme-jobfinding/services/job/seeds"
)

var png = []byte("\x89PNG\r\n\x1a\n0000")

type env struct {
	dsn     string
	pool    *pgxpool.Pool
	svc     *organization.Service
	objects *organizationtest.Objects
	tickets *organizationtest.Tickets
	mailer  *organizationtest.Mailer
	now     time.Time
	mu      sync.Mutex
}

func newEnv(t *testing.T, tweak ...func(*organization.Config)) *env {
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
	e := &env{dsn: dsn, pool: pool, objects: organizationtest.NewObjects(), tickets: organizationtest.NewTickets(),
		mailer: &organizationtest.Mailer{}, now: time.Now().UTC()}
	cfg := organization.DefaultConfig()
	cfg.WebOrigin = "https://findme.test"
	cfg.MailRetryDelay = 0
	for _, f := range tweak {
		f(&cfg)
	}
	e.svc = organization.New(cfg, organization.Deps{
		Store: postgres.NewStore(pool), Objects: e.objects, Tickets: e.tickets, Mailer: e.mailer,
		Clock: e.clock, Background: func(f func()) { f() },
	})
	return e
}

func (e *env) clock() time.Time {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.now
}

func (e *env) advance(d time.Duration) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.now = e.now.Add(d)
}

func actor(role domain.Role) organization.Actor {
	return organization.Actor{UserID: uuid.Must(uuid.NewV7()), Role: role}
}

func ptr[T any](v T) *T { return &v }

func mustErr(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want %v", err, want)
	}
}

func validationField(t *testing.T, err error, field, code string) {
	t.Helper()
	var ve *domain.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("want ValidationError, got %v", err)
	}
	for _, f := range ve.Fields {
		if f.Field == field && f.Code == code {
			return
		}
	}
	t.Fatalf("fields = %+v, want %s/%s", ve.Fields, field, code)
}

func (e *env) company(t *testing.T, name string) (organization.Actor, organization.View) {
	t.Helper()
	a := actor(domain.RoleEmployer)
	v, err := e.svc.Create(t.Context(), a, organization.CreateInput{Type: domain.TypeCompany, Name: name, Industry: ptr("IT"), EmployeeCount: ptr[int32](20)})
	if err != nil {
		t.Fatal(err)
	}
	return a, v
}

func (e *env) campus(t *testing.T, name string) (organization.Actor, organization.View) {
	t.Helper()
	a := actor(domain.RoleCampus)
	v, err := e.svc.Create(t.Context(), a, organization.CreateInput{Type: domain.TypeCampus, Name: name})
	if err != nil {
		t.Fatal(err)
	}
	return a, v
}

// upload issues a ticket and puts data at its key, as the browser would.
func (e *env) upload(t *testing.T, a organization.Actor, kind organization.UploadKind, data []byte) string {
	t.Helper()
	tk, err := e.svc.PresignUpload(t.Context(), a, kind, organization.UploadRequest{ContentType: "image/png", ContentLength: int64(len(data)), FileName: "x.png"})
	if err != nil {
		t.Fatal(err)
	}
	e.objects.Put(tk.ObjectKey, data)
	return tk.ObjectKey
}

// invite invites email with role and returns the token from the emailed link.
func (e *env) invite(t *testing.T, a organization.Actor, email string, role domain.MemberRole) string {
	t.Helper()
	if _, err := e.svc.Invite(t.Context(), a, organization.InviteInput{Email: email, Role: role, Locale: "id"}); err != nil {
		t.Fatal(err)
	}
	return tokenOf(t, e.mailer.Last().Link)
}

func tokenOf(t *testing.T, link string) string {
	t.Helper()
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	tok := u.Query().Get("token")
	if tok == "" {
		t.Fatalf("link without token: %s", link)
	}
	return tok
}

// join creates a member of the organization of owner with role.
func (e *env) join(t *testing.T, owner organization.Actor, userRole domain.Role, role domain.MemberRole) organization.Actor {
	t.Helper()
	a := actor(userRole)
	tok := e.invite(t, owner, uuid.NewString()+"@example.com", role)
	if _, err := e.svc.AcceptInvitation(t.Context(), a, tok); err != nil {
		t.Fatal(err)
	}
	return a
}

// TC-ORG-221: create a company or campus organization; the caller becomes
// the owner, the slug is unique and generated from the name.
func TestTC_ORG_221_CreateOrganization(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	a, v := e.company(t, "Tech Startup")
	if v.Org.Slug != "tech-startup" || v.MyRole != domain.MemberOwner || v.Org.Type != domain.TypeCompany ||
		v.Org.OwnerUserID != a.UserID || v.Org.VerificationStatus != domain.StatusUnverified {
		t.Fatalf("created = %+v", v)
	}
	_, v2 := e.company(t, "Tech  Startup!")
	_, v3 := e.campus(t, "tech startup")
	if v2.Org.Slug != "tech-startup-2" || v3.Org.Slug != "tech-startup-3" {
		t.Fatalf("slugs = %s %s", v2.Org.Slug, v3.Org.Slug)
	}
	got, err := e.svc.Mine(ctx, a)
	if err != nil || got.Org.ID != v.Org.ID || *got.Org.Industry != "IT" || *got.Org.EmployeeCount != 20 {
		t.Fatalf("mine = %+v %v", got, err)
	}

	// One organization per user.
	_, err = e.svc.Create(ctx, a, organization.CreateInput{Type: domain.TypeCompany, Name: "Second"})
	mustErr(t, err, domain.ErrDuplicate)

	// The type must match the role; seekers and admins cannot own one.
	_, err = e.svc.Create(ctx, actor(domain.RoleEmployer), organization.CreateInput{Type: domain.TypeCampus, Name: "Kampus"})
	mustErr(t, err, domain.ErrRoleNotAllowed)
	_, err = e.svc.Create(ctx, actor(domain.RoleSeeker), organization.CreateInput{Type: domain.TypeCompany, Name: "Seeker Co"})
	mustErr(t, err, domain.ErrRoleNotAllowed)
	_, err = e.svc.Mine(ctx, actor(domain.RoleAdmin))
	mustErr(t, err, domain.ErrRoleNotAllowed)
	_, err = e.svc.Mine(ctx, actor(domain.RoleEmployer))
	mustErr(t, err, domain.ErrOrganizationNotFound)

	// Campus rejects company-only fields.
	_, err = e.svc.Create(ctx, actor(domain.RoleCampus), organization.CreateInput{Type: domain.TypeCampus, Name: "UI", Industry: ptr("Edu")})
	validationField(t, err, "industry", domain.CodeInvalidValue)
	_, err = e.svc.Create(ctx, actor(domain.RoleCampus), organization.CreateInput{Type: domain.TypeCampus, Name: "UI", EmployeeCount: ptr[int32](3)})
	validationField(t, err, "employee_count", domain.CodeInvalidValue)
}

// TC-ORG-221: partial update by managers; absent fields stay, null clears;
// the slug never changes; recruiters cannot edit.
func TestTC_ORG_221_UpdateOrganization(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	owner, _ := e.company(t, "Tech Startup")
	v, err := e.svc.Update(ctx, owner, organization.UpdateInput{
		Name:        ptr("Tech Startup Indonesia"),
		Description: organization.Set(ptr("We build things")),
		Industry:    organization.Set[string](nil),
		Website:     organization.Set(ptr("https://tech.id")),
	})
	if err != nil {
		t.Fatal(err)
	}
	if v.Org.Name != "Tech Startup Indonesia" || v.Org.Slug != "tech-startup" || v.Org.Industry != nil ||
		*v.Org.Description != "We build things" || *v.Org.EmployeeCount != 20 {
		t.Fatalf("updated = %+v", v.Org)
	}
	_, err = e.svc.Update(ctx, owner, organization.UpdateInput{Website: organization.Set(ptr("javascript:alert(1)"))})
	validationField(t, err, "website", domain.CodeInvalidURL)

	hr := e.join(t, owner, domain.RoleEmployer, domain.MemberHR)
	if _, err := e.svc.Update(ctx, hr, organization.UpdateInput{Name: ptr("By HR")}); err != nil {
		t.Fatal(err)
	}
	rec := e.join(t, owner, domain.RoleEmployer, domain.MemberRecruiter)
	_, err = e.svc.Update(ctx, rec, organization.UpdateInput{Name: ptr("By recruiter")})
	mustErr(t, err, domain.ErrForbidden)
	if got, _ := e.svc.Mine(ctx, rec); got.Org.Name != "By HR" || got.MyRole != domain.MemberRecruiter {
		t.Fatalf("recruiter view = %+v", got)
	}

	campusOwner, _ := e.campus(t, "Universitas Indonesia")
	_, err = e.svc.Update(ctx, campusOwner, organization.UpdateInput{EmployeeCount: organization.Set(ptr[int32](9))})
	validationField(t, err, "employee_count", domain.CodeInvalidValue)
}

// TC-ORG-222: logo upload is presign + confirm; jpg/png/webp, max 2 MB,
// magic bytes checked; a new logo replaces and deletes the old one.
func TestTC_ORG_222_LogoUpload(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	owner, _ := e.company(t, "Tech Startup")

	for _, r := range []organization.UploadRequest{
		{ContentType: "image/gif", ContentLength: 10, FileName: "a.gif"},
		{ContentType: "image/png", ContentLength: 2*1024*1024 + 1, FileName: "big.png"},
	} {
		_, err := e.svc.PresignUpload(ctx, owner, organization.UploadLogo, r)
		mustErr(t, err, domain.ErrInvalidFile)
	}
	if _, err := e.svc.PresignUpload(ctx, owner, organization.UploadLogo, organization.UploadRequest{ContentType: "image/webp", ContentLength: 2 * 1024 * 1024, FileName: "ok.webp"}); err != nil {
		t.Fatalf("2 MB webp: %v", err)
	}

	// Wrong magic bytes: rejected and deleted, ticket consumed.
	bad := e.upload(t, owner, organization.UploadLogo, []byte("GIF89a-not-a-png"))
	_, err := e.svc.ConfirmLogo(ctx, owner, bad)
	mustErr(t, err, domain.ErrInvalidFile)
	if e.objects.Has(bad) {
		t.Fatal("rejected object kept")
	}
	_, err = e.svc.ConfirmLogo(ctx, owner, bad)
	mustErr(t, err, domain.ErrUploadNotFound)

	k1 := e.upload(t, owner, organization.UploadLogo, png)
	// Another user cannot confirm the owner's ticket.
	other, _ := e.company(t, "Other")
	_, err = e.svc.ConfirmLogo(ctx, other, k1)
	mustErr(t, err, domain.ErrUploadNotFound)
	// A photo ticket is not a logo ticket.
	pk := e.upload(t, owner, organization.UploadPhoto, png)
	_, err = e.svc.ConfirmLogo(ctx, owner, pk)
	mustErr(t, err, domain.ErrUploadNotFound)

	v, err := e.svc.ConfirmLogo(ctx, owner, k1)
	if err != nil || v.LogoURL == nil || v.Org.LogoKey == nil {
		t.Fatalf("logo = %+v %v", v, err)
	}
	first := *v.Org.LogoKey
	k2 := e.upload(t, owner, organization.UploadLogo, png)
	v, err = e.svc.ConfirmLogo(ctx, owner, k2)
	if err != nil || *v.Org.LogoKey == first {
		t.Fatalf("replace = %+v %v", v.Org.LogoKey, err)
	}
	if e.objects.Has(first) {
		t.Fatal("old logo not deleted")
	}

	// Recruiters cannot upload.
	rec := e.join(t, owner, domain.RoleEmployer, domain.MemberRecruiter)
	_, err = e.svc.PresignUpload(ctx, rec, organization.UploadLogo, organization.UploadRequest{ContentType: "image/png", ContentLength: 10, FileName: "a.png"})
	mustErr(t, err, domain.ErrForbidden)
}

// TC-ORG-223: up to 10 photos of at most 5 MB each; a photo can be deleted.
func TestTC_ORG_223_Photos(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	owner, _ := e.campus(t, "Universitas Indonesia")
	_, err := e.svc.PresignUpload(ctx, owner, organization.UploadPhoto, organization.UploadRequest{ContentType: "image/jpeg", ContentLength: 5*1024*1024 + 1, FileName: "big.jpg"})
	mustErr(t, err, domain.ErrInvalidFile)

	var v organization.View
	for range 10 {
		v, err = e.svc.ConfirmPhoto(ctx, owner, e.upload(t, owner, organization.UploadPhoto, png))
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(v.Photos) != 10 || len(v.Org.Photos) != 10 {
		t.Fatalf("photos = %d", len(v.Photos))
	}
	_, err = e.svc.PresignUpload(ctx, owner, organization.UploadPhoto, organization.UploadRequest{ContentType: "image/png", ContentLength: 10, FileName: "x.png"})
	mustErr(t, err, domain.ErrLimitReached)

	victim := v.Org.Photos[3]
	if err := e.svc.DeletePhoto(ctx, owner, victim.ID); err != nil {
		t.Fatal(err)
	}
	if e.objects.Has(victim.Key) {
		t.Fatal("photo object not deleted")
	}
	mustErr(t, e.svc.DeletePhoto(ctx, owner, victim.ID), domain.ErrNotFound)
	other, _ := e.campus(t, "ITB")
	mustErr(t, e.svc.DeletePhoto(ctx, other, v.Org.Photos[0].ID), domain.ErrNotFound)

	// The cap is checked again on confirm: two tickets issued at 9 photos.
	k1 := e.upload(t, owner, organization.UploadPhoto, png)
	k2 := e.upload(t, owner, organization.UploadPhoto, png)
	if _, err := e.svc.ConfirmPhoto(ctx, owner, k1); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.ConfirmPhoto(ctx, owner, k2)
	mustErr(t, err, domain.ErrLimitReached)
	if e.objects.Has(k2) {
		t.Fatal("over-cap upload kept")
	}
}

// TC-ORG-224: culture and benefits are company only; academic metadata is
// campus only.
func TestTC_ORG_224_Extensions(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	co, _ := e.company(t, "Tech Startup")
	culture := &domain.Culture{Values: []string{"Ownership", "Kindness"}, Description: ptr("Remote first")}
	v, err := e.svc.UpdateCulture(ctx, co, culture, &[]string{"BPJS", "Laptop"})
	if err != nil || v.Org.Culture == nil || len(v.Org.Culture.Values) != 2 || len(v.Org.Benefits) != 2 {
		t.Fatalf("culture = %+v %v", v.Org, err)
	}
	// Only benefits: culture unchanged.
	v, err = e.svc.UpdateCulture(ctx, co, nil, &[]string{"BPJS"})
	if err != nil || v.Org.Culture == nil || len(v.Org.Benefits) != 1 {
		t.Fatalf("benefits only = %+v %v", v.Org, err)
	}
	_, err = e.svc.UpdateAcademic(ctx, co, domain.AcademicMetadata{Faculties: []string{"FT"}})
	validationField(t, err, "academic_metadata", domain.CodeInvalidValue)

	ca, _ := e.campus(t, "Universitas Indonesia")
	_, err = e.svc.UpdateCulture(ctx, ca, culture, nil)
	validationField(t, err, "culture", domain.CodeInvalidValue)
	acad := domain.AcademicMetadata{Accreditation: ptr("Unggul"), Faculties: []string{"Teknik", "Ekonomi"}, StudyPrograms: []string{"Ilmu Komputer"}, StudentCount: ptr[int32](47000)}
	v, err = e.svc.UpdateAcademic(ctx, ca, acad)
	if err != nil || v.Org.Academic == nil || *v.Org.Academic.StudentCount != 47000 || v.Org.Culture != nil {
		t.Fatalf("academic = %+v %v", v.Org, err)
	}
	staff := e.join(t, ca, domain.RoleCampus, domain.MemberStaff)
	_, err = e.svc.UpdateAcademic(ctx, staff, acad)
	mustErr(t, err, domain.ErrForbidden)
}

// TC-ORG-225, TC-ORG-228: the public profile by slug carries the public
// fields; `verified` is true only when an admin verified the organization.
func TestTC_ORG_225_PublicProfile(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	owner, v := e.company(t, "Tech Startup")
	if _, err := e.svc.ConfirmLogo(ctx, owner, e.upload(t, owner, organization.UploadLogo, png)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ConfirmPhoto(ctx, owner, e.upload(t, owner, organization.UploadPhoto, png)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.UpdateCulture(ctx, owner, &domain.Culture{Values: []string{"Open"}}, &[]string{"BPJS"}); err != nil {
		t.Fatal(err)
	}
	p, err := e.svc.Public(ctx, "tech-startup")
	if err != nil {
		t.Fatal(err)
	}
	if p.Org.ID != v.Org.ID || p.LogoURL == nil || len(p.Photos) != 1 || p.Org.Culture == nil || p.Verified || p.ActiveJobs == nil {
		t.Fatalf("public = %+v", p)
	}
	_, err = e.svc.Public(ctx, "nope")
	mustErr(t, err, domain.ErrNotFound)

	for status, want := range map[string]bool{"unverified": false, "pending": false, "rejected": false, "verified": true} {
		if _, err := e.pool.Exec(ctx, `UPDATE job.organizations SET verification_status = $1 WHERE id = $2`, status, v.Org.ID); err != nil {
			t.Fatal(err)
		}
		p, err := e.svc.Public(ctx, "tech-startup")
		if err != nil || p.Verified != want {
			t.Fatalf("%s: verified = %v %v", status, p.Verified, err)
		}
	}

	// A soft-deleted organization is gone from the public page.
	if _, err := e.pool.Exec(ctx, `UPDATE job.organizations SET deleted_at = now() WHERE id = $1`, v.Org.ID); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.Public(ctx, "tech-startup")
	mustErr(t, err, domain.ErrNotFound)
}

// TC-ORG-228: the owner requests verification; unverified or rejected
// moves to pending, anything else is a conflict.
func TestTC_ORG_228_RequestVerification(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	owner, v := e.company(t, "Tech Startup")
	hr := e.join(t, owner, domain.RoleEmployer, domain.MemberHR)
	_, err := e.svc.RequestVerification(ctx, hr)
	mustErr(t, err, domain.ErrForbidden)

	got, err := e.svc.RequestVerification(ctx, owner)
	if err != nil || got.Org.VerificationStatus != domain.StatusPending {
		t.Fatalf("request = %+v %v", got.Org.VerificationStatus, err)
	}
	_, err = e.svc.RequestVerification(ctx, owner)
	mustErr(t, err, domain.ErrConflict)

	for status, ok := range map[string]bool{"rejected": true, "verified": false} {
		if _, err := e.pool.Exec(ctx, `UPDATE job.organizations SET verification_status = $1 WHERE id = $2`, status, v.Org.ID); err != nil {
			t.Fatal(err)
		}
		_, err := e.svc.RequestVerification(ctx, owner)
		if ok != (err == nil) {
			t.Fatalf("%s: err = %v", status, err)
		}
		if !ok {
			mustErr(t, err, domain.ErrConflict)
		}
	}
}

// TC-ORG-226: managers invite by email; the link is single use, expires
// after 7 days and can be revoked; re-inviting replaces the old link; the
// accepting account must match the organization type and not belong to an
// organization already.
func TestTC_ORG_226_InviteAndAccept(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	owner, org := e.company(t, "Tech Startup")

	// Role must belong to the type; the owner role cannot be invited.
	for _, r := range []domain.MemberRole{domain.MemberStaff, domain.MemberCampusAdmin, domain.MemberOwner} {
		_, err := e.svc.Invite(ctx, owner, organization.InviteInput{Email: "a@b.id", Role: r})
		validationField(t, err, "role", domain.CodeInvalidValue)
	}

	tok := e.invite(t, owner, "HR@Tech.ID", domain.MemberHR)
	m := e.mailer.Last()
	if m.To != "hr@tech.id" || m.OrganizationName != "Tech Startup" || m.IdempotencyKey == "" ||
		m.Link != "https://findme.test/invitations/accept?token="+url.QueryEscape(tok) {
		t.Fatalf("mail = %+v", m)
	}
	if _, err := e.svc.Invite(ctx, owner, organization.InviteInput{Email: "en@tech.id", Role: domain.MemberRecruiter, Locale: "en"}); err != nil {
		t.Fatal(err)
	}
	if l := e.mailer.Last(); l.Locale != "en" || l.Link[:len("https://findme.test/en/invitations/accept?token=")] != "https://findme.test/en/invitations/accept?token=" {
		t.Fatalf("en mail = %+v", l)
	}
	inv, err := e.svc.Invitations(ctx, owner)
	if err != nil || len(inv) != 2 {
		t.Fatalf("invitations = %+v %v", inv, err)
	}

	// Re-invite replaces the old link.
	tok2 := e.invite(t, owner, "hr@tech.id", domain.MemberRecruiter)
	inv, _ = e.svc.Invitations(ctx, owner)
	if len(inv) != 2 {
		t.Fatalf("after re-invite = %+v", inv)
	}
	_, err = e.svc.AcceptInvitation(ctx, actor(domain.RoleEmployer), tok)
	mustErr(t, err, domain.ErrInviteInvalid)

	// Wrong account role.
	_, err = e.svc.AcceptInvitation(ctx, actor(domain.RoleCampus), tok2)
	mustErr(t, err, domain.ErrRoleNotAllowed)
	_, err = e.svc.AcceptInvitation(ctx, actor(domain.RoleSeeker), tok2)
	mustErr(t, err, domain.ErrRoleNotAllowed)
	// Already a member of another organization.
	otherOwner, _ := e.company(t, "Other Co")
	_, err = e.svc.AcceptInvitation(ctx, otherOwner, tok2)
	mustErr(t, err, domain.ErrDuplicate)

	joiner := actor(domain.RoleEmployer)
	v, err := e.svc.AcceptInvitation(ctx, joiner, tok2)
	if err != nil || v.Org.ID != org.Org.ID || v.MyRole != domain.MemberRecruiter {
		t.Fatalf("accept = %+v %v", v, err)
	}
	_, err = e.svc.AcceptInvitation(ctx, actor(domain.RoleEmployer), tok2)
	mustErr(t, err, domain.ErrInviteInvalid)
	_, err = e.svc.AcceptInvitation(ctx, actor(domain.RoleEmployer), "garbage")
	mustErr(t, err, domain.ErrInviteInvalid)

	members, err := e.svc.Members(ctx, joiner)
	if err != nil || len(members) != 2 || members[0].Role != domain.MemberOwner || members[0].Email != nil ||
		members[1].UserID != joiner.UserID || members[1].Email == nil || *members[1].Email != "hr@tech.id" || members[1].JoinedAt == nil {
		t.Fatalf("members = %+v %v", members, err)
	}

	// Recruiters cannot invite or list invitations.
	_, err = e.svc.Invite(ctx, joiner, organization.InviteInput{Email: "x@y.id", Role: domain.MemberHR})
	mustErr(t, err, domain.ErrForbidden)
	_, err = e.svc.Invitations(ctx, joiner)
	mustErr(t, err, domain.ErrForbidden)

	// Expiry after 7 days.
	tok3 := e.invite(t, owner, "late@tech.id", domain.MemberHR)
	e.advance(7*24*time.Hour + time.Second)
	_, err = e.svc.AcceptInvitation(ctx, actor(domain.RoleEmployer), tok3)
	mustErr(t, err, domain.ErrInviteInvalid)
	if inv, _ := e.svc.Invitations(ctx, owner); len(inv) != 0 {
		t.Fatalf("expired still listed = %+v", inv)
	}

	// Revoke.
	tok4 := e.invite(t, owner, "rev@tech.id", domain.MemberHR)
	inv, _ = e.svc.Invitations(ctx, owner)
	if err := e.svc.RevokeInvitation(ctx, owner, inv[0].ID); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.AcceptInvitation(ctx, actor(domain.RoleEmployer), tok4)
	mustErr(t, err, domain.ErrInviteInvalid)
	mustErr(t, e.svc.RevokeInvitation(ctx, owner, inv[0].ID), domain.ErrNotFound)
	mustErr(t, e.svc.RevokeInvitation(ctx, otherOwner, inv[0].ID), domain.ErrNotFound)

	// Campus: campus_admin and staff only, campus accounts only.
	campusOwner, _ := e.campus(t, "Universitas Indonesia")
	_, err = e.svc.Invite(ctx, campusOwner, organization.InviteInput{Email: "a@ui.ac.id", Role: domain.MemberHR})
	validationField(t, err, "role", domain.CodeInvalidValue)
	ctok := e.invite(t, campusOwner, "admin@ui.ac.id", domain.MemberCampusAdmin)
	_, err = e.svc.AcceptInvitation(ctx, actor(domain.RoleEmployer), ctok)
	mustErr(t, err, domain.ErrRoleNotAllowed)
	ca := actor(domain.RoleCampus)
	if _, err := e.svc.AcceptInvitation(ctx, ca, ctok); err != nil {
		t.Fatal(err)
	}
	// A campus_admin manages members.
	if _, err := e.svc.Invite(ctx, ca, organization.InviteInput{Email: "s@ui.ac.id", Role: domain.MemberStaff}); err != nil {
		t.Fatal(err)
	}
}

// TC-ORG-226: a failed email delivery does not undo the invitation; the
// mail is retried.
func TestTC_ORG_226_InviteMailRetried(t *testing.T) {
	e := newEnv(t)
	owner, _ := e.company(t, "Tech Startup")
	e.mailer.FailNext(2)
	e.invite(t, owner, "hr@tech.id", domain.MemberHR)
	if e.mailer.Calls() != 3 {
		t.Fatalf("calls = %d, want 3", e.mailer.Calls())
	}
}

// TC-ORG-227: managers remove members; the owner cannot be removed; a
// member of another organization is not found.
func TestTC_ORG_227_RemoveMember(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	owner, _ := e.company(t, "Tech Startup")
	hr := e.join(t, owner, domain.RoleEmployer, domain.MemberHR)
	rec := e.join(t, owner, domain.RoleEmployer, domain.MemberRecruiter)
	members, _ := e.svc.Members(ctx, owner)
	byUser := map[uuid.UUID]domain.Member{}
	for _, m := range members {
		byUser[m.UserID] = m
	}

	mustErr(t, e.svc.RemoveMember(ctx, rec, byUser[hr.UserID].ID), domain.ErrForbidden)
	mustErr(t, e.svc.RemoveMember(ctx, hr, byUser[owner.UserID].ID), domain.ErrConflict)
	otherOwner, _ := e.company(t, "Other")
	mustErr(t, e.svc.RemoveMember(ctx, otherOwner, byUser[rec.UserID].ID), domain.ErrNotFound)

	if err := e.svc.RemoveMember(ctx, hr, byUser[rec.UserID].ID); err != nil {
		t.Fatal(err)
	}
	_, err := e.svc.Mine(ctx, rec)
	mustErr(t, err, domain.ErrOrganizationNotFound)
	mustErr(t, e.svc.RemoveMember(ctx, hr, byUser[rec.UserID].ID), domain.ErrNotFound)

	// A removed user can create or join another organization.
	if _, err := e.svc.Create(ctx, rec, organization.CreateInput{Type: domain.TypeCompany, Name: "Rec Co"}); err != nil {
		t.Fatal(err)
	}
}

// TC-ORG-221: gRPC reads: summaries for Chat and billing info for Payment.
func TestTC_ORG_221_ServiceReads(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	owner, a := e.company(t, "Tech Startup")
	_, b := e.campus(t, "Universitas Indonesia")
	if _, err := e.svc.ConfirmLogo(ctx, owner, e.upload(t, owner, organization.UploadLogo, png)); err != nil {
		t.Fatal(err)
	}
	got, err := e.svc.Summaries(ctx, []uuid.UUID{a.Org.ID, b.Org.ID, uuid.Must(uuid.NewV7())})
	if err != nil || len(got) != 2 {
		t.Fatalf("summaries = %+v %v", got, err)
	}
	for _, s := range got {
		if s.ID == a.Org.ID && (s.LogoKey == nil || s.Type != domain.TypeCompany) {
			t.Fatalf("summary = %+v", s)
		}
	}
	bi, err := e.svc.BillingInfo(ctx, b.Org.ID)
	if err != nil || bi.OwnerUserID != b.Org.OwnerUserID || bi.Type != domain.TypeCampus {
		t.Fatalf("billing = %+v %v", bi, err)
	}
	_, err = e.svc.BillingInfo(ctx, uuid.Must(uuid.NewV7()))
	mustErr(t, err, domain.ErrNotFound)
}

// TC-ORG-221, TC-JOB-301, TC-JOB-333: the applications migration, the jobs
// migration and then the organization
// migration run down, and all run up again.
func TestTC_ORG_221_MigrationDownUp(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	var n int
	// S20: the company reviews go first.
	if err := service.Migrate(ctx, e.dsn, config.Schema, migrations.FS, "down", io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema = 'job' AND table_name = 'company_reviews'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("company_reviews after down = %d %v", n, err)
	}
	// S17: the job moderation columns go next.
	if err := service.Migrate(ctx, e.dsn, config.Schema, migrations.FS, "down", io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns WHERE table_schema = 'job' AND table_name = 'jobs' AND column_name IN ('moderation_reason', 'moderated_by', 'moderated_at')`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("moderation columns after down = %d %v", n, err)
	}
	// S16: the candidate invitations and the talent columns go next.
	if err := service.Migrate(ctx, e.dsn, config.Schema, migrations.FS, "down", io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema = 'job' AND table_name = 'candidate_invitations'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("candidate_invitations after down = %d %v", n, err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns WHERE table_schema = 'job' AND table_name = 'applicant_search_projection' AND column_name = 'talent_visible'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("talent_visible after down = %d %v", n, err)
	}
	// S14: the AI analysis time of the applicant projection goes next.
	if err := service.Migrate(ctx, e.dsn, config.Schema, migrations.FS, "down", io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns WHERE table_schema = 'job' AND table_name = 'applicant_search_projection' AND column_name = 'ats_analyzed_at'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("ats_analyzed_at after down = %d %v", n, err)
	}
	// S9: saved jobs, saved searches and job alerts go next.
	if err := service.Migrate(ctx, e.dsn, config.Schema, migrations.FS, "down", io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema = 'job' AND table_name IN ('saved_jobs', 'saved_searches', 'job_alerts')`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("saved tables after down = %d %v", n, err)
	}
	// S8: applications and the applicant projection go next.
	if err := service.Migrate(ctx, e.dsn, config.Schema, migrations.FS, "down", io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema = 'job' AND table_name IN ('applications', 'applicant_search_projection')`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("application tables after down = %d %v", n, err)
	}
	if err := service.Migrate(ctx, e.dsn, config.Schema, migrations.FS, "down", io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema = 'job' AND table_name IN ('jobs', 'job_categories')`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("job tables after down = %d %v", n, err)
	}
	if err := service.Migrate(ctx, e.dsn, config.Schema, migrations.FS, "down", io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema = 'job' AND table_name LIKE 'organization%'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("tables after down = %d %v", n, err)
	}
	if err := service.Migrate(ctx, e.dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
}

// TC-ORG-221: the S3 seed loads twice without error or duplicates.
func TestS3SeedIdempotent(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for range 2 {
		if err := service.Seed(ctx, e.dsn, seeds.FS, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	var orgs, verified int
	if err := e.pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE verification_status = 'verified') FROM job.organizations`).Scan(&orgs, &verified); err != nil {
		t.Fatal(err)
	}
	if orgs < 2 || verified < 1 {
		t.Fatalf("seeded orgs = %d verified = %d", orgs, verified)
	}
	p, err := e.svc.Public(ctx, "findme-demo-tech")
	if err != nil || !p.Verified {
		t.Fatalf("seeded public = %+v %v", p, err)
	}
	// S6: one job per lifecycle status; S7 adds six active jobs; S10 adds two
	// active campus_only jobs; S16 adds one active job of another company.
	// Every active public job of the demo company is on its public profile;
	// campus_only jobs never are. S17 adds three active jobs to moderate:
	// two of the demo company (pending and flagged, both still public) and
	// one of a pending company. S20 adds one closed job of the talent
	// company.
	var jobs, active int
	if err := e.pool.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE status = 'active') FROM job.jobs`).Scan(&jobs, &active); err != nil {
		t.Fatal(err)
	}
	if jobs != 16 || active != 13 || len(p.ActiveJobs) != 9 {
		t.Fatalf("seeded jobs = %d active = %d public = %v", jobs, active, p.ActiveJobs)
	}
	// S13: the demo jobs list skills with the User seed's stable ids.
	var goJob string
	if err := e.pool.QueryRow(ctx, `SELECT required_skills::text FROM job.jobs WHERE id = '01990000-0000-7000-8000-000000000716'`).Scan(&goJob); err != nil ||
		!strings.Contains(goJob, "01990000-0000-7000-8000-000000001303") {
		t.Fatalf("Go job skills = %q %v", goJob, err)
	}
	// S8: one shortlisted application, counted on its job, seeded once.
	var apps, counted int
	if err := e.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM job.applications WHERE status = 'shortlisted'),
		(SELECT application_count FROM job.jobs WHERE id = '01990000-0000-7000-8000-000000000711')`).Scan(&apps, &counted); err != nil {
		t.Fatal(err)
	}
	if apps != 1 || counted != 1 {
		t.Fatalf("seeded applications = %d counted = %d", apps, counted)
	}
	// S14: the demo seeker's ATS score and one Go badge, seeded once.
	var score int
	var badges string
	if err := e.pool.QueryRow(ctx, `SELECT ats_score, skill_badges::text FROM job.applicant_search_projection
		WHERE user_id = '01990000-0000-7000-8000-000000000001'`).Scan(&score, &badges); err != nil {
		t.Fatal(err)
	}
	if score != 78 || strings.Count(badges, "01990000-0000-7000-8000-000000001303") != 1 ||
		!strings.Contains(badges, "01900000-0000-7000-8000-000000001402") {
		t.Fatalf("seeded projection = %d %s", score, badges)
	}
	// S16: two seekers in the talent pool, the S14 score kept; the talent
	// company with its owner.
	var visible, kept int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE talent_visible),
		count(*) FILTER (WHERE talent_visible AND ats_score = 78) FROM job.applicant_search_projection`).Scan(&visible, &kept); err != nil {
		t.Fatal(err)
	}
	if visible != 2 || kept != 1 {
		t.Fatalf("seeded talent pool = %d visible, %d with the S14 score", visible, kept)
	}
	var owners int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM job.organization_members
		WHERE organization_id = '01990000-0000-7000-8000-000000001611' AND role = 'owner'`).Scan(&owners); err != nil || owners != 1 {
		t.Fatalf("talent company owners = %d %v", owners, err)
	}
	// S20 (TC-REVIEW-1102, TC-REVIEW-1104): the talent company has one
	// approved, one pending and one rejected review, each backed by an
	// offered application of its author, and the demo seeker is eligible
	// but has not reviewed it yet; seeded once.
	var approved, pending, rejected, backed, offered, demoReviews int
	if err := e.pool.QueryRow(ctx, `SELECT
		count(*) FILTER (WHERE r.status = 'approved'), count(*) FILTER (WHERE r.status = 'pending'),
		count(*) FILTER (WHERE r.status = 'rejected'),
		count(*) FILTER (WHERE a.status = 'offered' AND a.user_id = r.user_id),
		(SELECT count(*) FROM job.applications WHERE user_id = '01990000-0000-7000-8000-000000000001'
		   AND job_id = '01990000-0000-7000-8000-000000002001' AND status = 'offered'),
		count(*) FILTER (WHERE r.user_id = '01990000-0000-7000-8000-000000000001')
		FROM job.company_reviews r LEFT JOIN job.applications a ON a.id = r.application_id
		WHERE r.organization_id = '01990000-0000-7000-8000-000000001611'`).
		Scan(&approved, &pending, &rejected, &backed, &offered, &demoReviews); err != nil {
		t.Fatal(err)
	}
	if approved != 1 || pending != 1 || rejected != 1 || backed != 3 || offered != 1 || demoReviews != 0 {
		t.Fatalf("seeded reviews = %d approved, %d pending, %d rejected, %d backed; demo seeker offered %d reviewed %d",
			approved, pending, rejected, backed, offered, demoReviews)
	}
}

// TC-ORG-226: a permanent delivery error (a rejected request) is not
// retried.
func TestTC_ORG_226_InviteMailPermanentError(t *testing.T) {
	e := newEnv(t)
	owner, _ := e.company(t, "Tech Startup")
	e.mailer.FailPermanently()
	if _, err := e.svc.Invite(t.Context(), owner, organization.InviteInput{Email: "hr@tech.id", Role: domain.MemberHR}); err != nil {
		t.Fatal(err)
	}
	if e.mailer.Calls() != 1 {
		t.Fatalf("calls = %d, want 1", e.mailer.Calls())
	}
}

// TC-ORG-226: an organization holds at most MaxPendingInvitations open
// invitations; re-inviting an address replaces its invitation and does not
// count twice.
func TestTC_ORG_226_PendingInvitationCap(t *testing.T) {
	e := newEnv(t, func(c *organization.Config) { c.MaxPendingInvitations = 2 })
	ctx := t.Context()
	owner, _ := e.company(t, "Tech Startup")
	for _, addr := range []string{"a@tech.id", "b@tech.id", "b@tech.id"} {
		if _, err := e.svc.Invite(ctx, owner, organization.InviteInput{Email: addr, Role: domain.MemberHR}); err != nil {
			t.Fatalf("%s: %v", addr, err)
		}
	}
	_, err := e.svc.Invite(ctx, owner, organization.InviteInput{Email: "c@tech.id", Role: domain.MemberHR})
	mustErr(t, err, domain.ErrLimitReached)
	inv, _ := e.svc.Invitations(ctx, owner)
	if err := e.svc.RevokeInvitation(ctx, owner, inv[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Invite(ctx, owner, organization.InviteInput{Email: "c@tech.id", Role: domain.MemberHR}); err != nil {
		t.Fatal(err)
	}
}

// TC-ORG-226, TC-ORG-221: members of a soft-deleted organization are free
// again: they can create or join another organization.
func TestTC_ORG_226_SoftDeletedOrganizationFreesMembers(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	owner, v := e.company(t, "Tech Startup")
	hr := e.join(t, owner, domain.RoleEmployer, domain.MemberHR)
	rec := e.join(t, owner, domain.RoleEmployer, domain.MemberRecruiter)
	if _, err := e.pool.Exec(ctx, `UPDATE job.organizations SET deleted_at = now() WHERE id = $1`, v.Org.ID); err != nil {
		t.Fatal(err)
	}
	_, err := e.svc.Mine(ctx, hr)
	mustErr(t, err, domain.ErrOrganizationNotFound)
	if _, err := e.svc.Create(ctx, hr, organization.CreateInput{Type: domain.TypeCompany, Name: "HR Co"}); err != nil {
		t.Fatalf("create after soft delete: %v", err)
	}
	newOwner, _ := e.company(t, "Other Co")
	tok := e.invite(t, newOwner, "rec@other.id", domain.MemberRecruiter)
	if _, err := e.svc.AcceptInvitation(ctx, rec, tok); err != nil {
		t.Fatalf("accept after soft delete: %v", err)
	}
}

// TC-ORG-228, TC-ORG-221: a new verification request clears the earlier
// rejection reason; blank optional texts are stored as null.
func TestTC_ORG_228_RequestClearsNoteAndBlanksAreNull(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	owner, v := e.company(t, "Tech Startup")
	if _, err := e.pool.Exec(ctx, `UPDATE job.organizations SET verification_status = 'rejected', verification_note = 'Invalid NPWP' WHERE id = $1`, v.Org.ID); err != nil {
		t.Fatal(err)
	}
	got, err := e.svc.RequestVerification(ctx, owner)
	if err != nil || got.Org.VerificationStatus != domain.StatusPending || got.Org.VerificationNote != nil {
		t.Fatalf("request = %+v %v", got.Org, err)
	}
	got, err = e.svc.Update(ctx, owner, organization.UpdateInput{Description: organization.Set(ptr("   ")), City: organization.Set(ptr(" Bandung "))})
	if err != nil || got.Org.Description != nil || *got.Org.City != "Bandung" {
		t.Fatalf("update = %+v %v", got.Org, err)
	}
	_, err = e.svc.Update(ctx, owner, organization.UpdateInput{Name: ptr("Tech\nStartup")})
	validationField(t, err, "name", domain.CodeInvalidValue)
	stored, _ := e.svc.Mine(ctx, owner)
	if stored.Org.Description != nil {
		t.Fatalf("stored description = %q", *stored.Org.Description)
	}
}

// TC-ORG-221: the slug suffix ignores unrelated slugs sharing the prefix.
func TestTC_ORG_221_SlugSuffixIgnoresLongerSlugs(t *testing.T) {
	e := newEnv(t)
	_, a := e.company(t, "Tech Startup Labs")
	_, b := e.company(t, "Tech Startup")
	_, c := e.company(t, "Tech Startup")
	if a.Org.Slug != "tech-startup-labs" || b.Org.Slug != "tech-startup" || c.Org.Slug != "tech-startup-2" {
		t.Fatalf("slugs = %s %s %s", a.Org.Slug, b.Org.Slug, c.Org.Slug)
	}
}

// TC-ORG-221: the S3 seed never creates an organization without its owner
// member, even when the demo account already belongs to an organization.
func TestS3SeedNeverLeavesOwnerlessOrganization(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	demo := organization.Actor{UserID: uuid.MustParse("01990000-0000-7000-8000-000000000002"), Role: domain.RoleEmployer}
	if _, err := e.svc.Create(ctx, demo, organization.CreateInput{Type: domain.TypeCompany, Name: "Own Co"}); err != nil {
		t.Fatal(err)
	}
	if err := service.Seed(ctx, e.dsn, seeds.FS, io.Discard); err != nil {
		t.Fatal(err)
	}
	var ownerless int
	if err := e.pool.QueryRow(ctx, `
		SELECT count(*) FROM job.organizations o
		WHERE NOT EXISTS (SELECT 1 FROM job.organization_members m WHERE m.organization_id = o.id AND m.role = 'owner')`).Scan(&ownerless); err != nil {
		t.Fatal(err)
	}
	if ownerless != 0 {
		t.Fatalf("ownerless organizations = %d", ownerless)
	}
}
