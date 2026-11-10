//go:build integration

package httptransport_test

import (
	"context"
	"io"
	"net/http"
	"net/url"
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
	httptransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/job/migrations"
)

type stackEnv struct {
	*httpEnv
	pool    *pgxpool.Pool
	objects *organizationtest.Objects
	mailer  *organizationtest.Mailer
}

func newStackEnv(t *testing.T, opts ...func(*stackEnv, *httptransport.Options)) *stackEnv {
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
	s := &stackEnv{pool: pool, objects: organizationtest.NewObjects(), mailer: &organizationtest.Mailer{}}
	cfg := organization.DefaultConfig()
	cfg.WebOrigin = "https://findme.test"
	cfg.MailRetryDelay = 0
	svc := organization.New(cfg, organization.Deps{
		Store: postgres.NewStore(pool), Objects: s.objects, Tickets: organizationtest.NewTickets(), Mailer: s.mailer,
		Clock: time.Now, Background: func(f func()) { f() },
	})
	s.httpEnv = newHTTPEnv(t, svc, func(o *httptransport.Options) {
		for _, f := range opts {
			f(s, o)
		}
	})
	return s
}

func (s *stackEnv) user(t *testing.T, role string) (uuid.UUID, string) {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	return id, s.token(t, id.String(), role)
}

func (r response) code() string {
	e, _ := r.Body["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

func (r response) data() map[string]any {
	d, _ := r.Body["data"].(map[string]any)
	return d
}

func want(t *testing.T, r response, status int, code string) {
	t.Helper()
	if r.Status != status || (code != "" && r.code() != code) {
		t.Fatalf("status = %d code = %q, want %d %q (%v)", r.Status, r.code(), status, code, r.Body)
	}
}

func (s *stackEnv) lastToken(t *testing.T) string {
	t.Helper()
	u, err := url.Parse(s.mailer.Last().Link)
	if err != nil {
		t.Fatal(err)
	}
	return u.Query().Get("token")
}

// TC-ORG-221..TC-ORG-228: status and error codes of the organization API
// over the real store, including cross-organization access (IDOR) and the
// rate limit.
func TestTC_ORG_HTTPErrorMapping(t *testing.T) {
	s := newStackEnv(t)
	_, owner := s.user(t, "employer")
	_, seeker := s.user(t, "seeker")
	_, admin := s.user(t, "admin")
	_, stranger := s.user(t, "employer")

	want(t, s.do(t, http.MethodGet, "/api/v1/organizations/me", owner, nil), 404, "ORGANIZATION_NOT_FOUND")
	want(t, s.do(t, http.MethodGet, "/api/v1/organizations/me", seeker, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, s.do(t, http.MethodGet, "/api/v1/organizations/me", admin, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, s.do(t, http.MethodPost, "/api/v1/organizations/me", owner, map[string]any{"type": "campus", "name": "Kampus"}), 403, "ROLE_NOT_ALLOWED")

	r := s.do(t, http.MethodPost, "/api/v1/organizations/me", owner, map[string]any{
		"type": "company", "name": "Tech Startup", "industry": "IT", "website": "https://tech.id", "employee_count": 25,
	})
	want(t, r, 201, "")
	d := r.data()
	if d["slug"] != "tech-startup" || d["my_role"] != "owner" || d["verification_status"] != "unverified" ||
		d["culture"] != nil || d["academic_metadata"] != nil || d["logo_url"] != nil {
		t.Fatalf("created = %v", d)
	}
	if b, ok := d["benefits"].([]any); !ok || len(b) != 0 {
		t.Fatalf("benefits = %v", d["benefits"])
	}
	want(t, s.do(t, http.MethodPost, "/api/v1/organizations/me", owner, map[string]any{"type": "company", "name": "Again"}), 409, "DUPLICATE_RESOURCE")

	r = s.do(t, http.MethodPatch, "/api/v1/organizations/me", owner, map[string]any{"description": "Hello", "industry": nil})
	want(t, r, 200, "")
	if r.data()["industry"] != nil || r.data()["description"] != "Hello" || r.data()["website"] != "https://tech.id" {
		t.Fatalf("patched = %v", r.data())
	}
	r = s.do(t, http.MethodPatch, "/api/v1/organizations/me/academic", owner, map[string]any{"accreditation": nil, "faculties": []string{}, "study_programs": []string{}, "student_count": nil})
	want(t, r, 422, "VALIDATION_FAILED")
	if r.fieldCodes()["academic_metadata"] != "invalid_value" {
		t.Fatalf("errors = %v", r.Body["errors"])
	}
	want(t, s.do(t, http.MethodPatch, "/api/v1/organizations/me/culture", owner, map[string]any{"culture": map[string]any{"values": []string{"Open"}, "description": nil}, "benefits": []string{"BPJS"}}), 200, "")

	// Uploads.
	want(t, s.do(t, http.MethodPost, "/api/v1/organizations/me/logo/uploads", owner, map[string]any{"content_type": "image/gif", "content_length": 10, "file_name": "a.gif"}), 422, "INVALID_FILE")
	r = s.do(t, http.MethodPost, "/api/v1/organizations/me/logo/uploads", owner, map[string]any{"content_type": "image/png", "content_length": 12, "file_name": "a.png"})
	want(t, r, 201, "")
	key, _ := r.data()["object_key"].(string)
	if r.data()["method"] != "PUT" || key == "" {
		t.Fatalf("ticket = %v", r.data())
	}
	want(t, s.do(t, http.MethodPost, "/api/v1/organizations/me/logo", stranger, map[string]any{"object_key": key}), 404, "ORGANIZATION_NOT_FOUND")
	want(t, s.do(t, http.MethodPost, "/api/v1/organizations/me/logo", owner, map[string]any{"object_key": "job/logo/nope"}), 422, "UPLOAD_NOT_FOUND")
	s.objects.Put(key, []byte("\x89PNG\r\n\x1a\n0000"))
	r = s.do(t, http.MethodPost, "/api/v1/organizations/me/logo", owner, map[string]any{"object_key": key})
	want(t, r, 200, "")
	if u, _ := r.data()["logo_url"].(string); u == "" {
		t.Fatalf("logo = %v", r.data())
	}
	want(t, s.do(t, http.MethodDelete, "/api/v1/organizations/me/photos/"+uuid.NewString(), owner, nil), 404, "NOT_FOUND")

	// Invitations and members.
	want(t, s.do(t, http.MethodPost, "/api/v1/organizations/me/members", owner, map[string]any{"email": "a@ui.ac.id", "role": "staff"}), 422, "VALIDATION_FAILED")
	r = s.do(t, http.MethodPost, "/api/v1/organizations/me/members", owner, map[string]any{"email": "Rec@Tech.ID", "role": "recruiter"})
	want(t, r, 201, "")
	if r.data()["email"] != "rec@tech.id" || r.data()["role"] != "recruiter" {
		t.Fatalf("invitation = %v", r.data())
	}
	tok := s.lastToken(t)
	want(t, s.do(t, http.MethodPost, "/api/v1/organizations/invitations/accept", seeker, map[string]any{"token": tok}), 403, "ROLE_NOT_ALLOWED")
	want(t, s.do(t, http.MethodPost, "/api/v1/organizations/invitations/accept", owner, map[string]any{"token": tok}), 409, "DUPLICATE_RESOURCE")
	recID, rec := s.user(t, "employer")
	r = s.do(t, http.MethodPost, "/api/v1/organizations/invitations/accept", rec, map[string]any{"token": tok})
	want(t, r, 200, "")
	if r.data()["my_role"] != "recruiter" {
		t.Fatalf("joined = %v", r.data())
	}
	want(t, s.do(t, http.MethodPost, "/api/v1/organizations/invitations/accept", stranger, map[string]any{"token": tok}), 422, "INVITE_INVALID")

	// Recruiters read but do not manage.
	want(t, s.do(t, http.MethodGet, "/api/v1/organizations/me", rec, nil), 200, "")
	want(t, s.do(t, http.MethodPatch, "/api/v1/organizations/me", rec, map[string]any{"name": "Hijack"}), 403, "FORBIDDEN")
	want(t, s.do(t, http.MethodGet, "/api/v1/organizations/me/invitations", rec, nil), 403, "FORBIDDEN")
	want(t, s.do(t, http.MethodPost, "/api/v1/organizations/me/verification-request", rec, nil), 403, "FORBIDDEN")

	r = s.do(t, http.MethodGet, "/api/v1/organizations/me/members", rec, nil)
	want(t, r, 200, "")
	members, _ := r.Body["data"].([]any)
	if len(members) != 2 {
		t.Fatalf("members = %v", members)
	}
	var ownerMember, recMember string
	for _, m := range members {
		mm := m.(map[string]any)
		switch mm["user_id"] {
		case recID.String():
			recMember = mm["id"].(string)
		default:
			ownerMember = mm["id"].(string)
		}
	}
	want(t, s.do(t, http.MethodDelete, "/api/v1/organizations/me/members/"+ownerMember, owner, nil), 409, "INVALID_STATE")

	// Another organization cannot touch this one's members (IDOR).
	_, other := s.user(t, "employer")
	want(t, s.do(t, http.MethodPost, "/api/v1/organizations/me", other, map[string]any{"type": "company", "name": "Other Co"}), 201, "")
	want(t, s.do(t, http.MethodDelete, "/api/v1/organizations/me/members/"+recMember, other, nil), 404, "NOT_FOUND")
	want(t, s.do(t, http.MethodDelete, "/api/v1/organizations/me/members/"+recMember, owner, nil), 200, "")
	want(t, s.do(t, http.MethodGet, "/api/v1/organizations/me", rec, nil), 404, "ORGANIZATION_NOT_FOUND")

	// Verification request.
	r = s.do(t, http.MethodPost, "/api/v1/organizations/me/verification-request", owner, nil)
	want(t, r, 200, "")
	if r.data()["verification_status"] != "pending" {
		t.Fatalf("status = %v", r.data())
	}
	want(t, s.do(t, http.MethodPost, "/api/v1/organizations/me/verification-request", owner, nil), 409, "INVALID_STATE")

	// Public profile, anonymous.
	r = s.do(t, http.MethodGet, "/api/v1/organizations/by-slug/tech-startup", "", nil)
	want(t, r, 200, "")
	pub := r.data()
	for _, k := range []string{"verification_status", "verification_note", "my_role", "owner_user_id"} {
		if _, ok := pub[k]; ok {
			t.Fatalf("public leaks %s: %v", k, pub)
		}
	}
	if pub["verified"] != false || pub["logo_url"] == nil {
		t.Fatalf("public = %v", pub)
	}
	if jobs, ok := pub["active_jobs"].([]any); !ok || len(jobs) != 0 {
		t.Fatalf("active_jobs = %v", pub["active_jobs"])
	}
	want(t, s.do(t, http.MethodGet, "/api/v1/organizations/by-slug/no-such-org", "", nil), 404, "NOT_FOUND")

	// Rate limit: invitations are 10 per minute per user. The owner has
	// made 2 invite requests above, so 8 more pass and the 11th is refused.
	var last response
	for i := range 9 {
		last = s.do(t, http.MethodPost, "/api/v1/organizations/me/members", owner, map[string]any{"email": uuid.NewString() + "@tech.id", "role": "hr"})
		if i < 8 && last.Status != 201 {
			t.Fatalf("invite %d = %d %v", i, last.Status, last.Body)
		}
	}
	want(t, last, 429, "")
	if last.Header.Get("Retry-After") == "" {
		t.Fatal("429 without Retry-After")
	}
}
