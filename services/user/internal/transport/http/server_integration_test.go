//go:build integration

package httptransport_test

import (
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/user/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile/profiletest"
	"github.com/Skirja/findme-jobfinding/services/user/internal/config"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/user/migrations"
)

type stackEnv struct {
	*httpEnv
	pool    *pgxpool.Pool
	store   *postgres.Store
	svc     *profile.Service
	objects *profiletest.Objects
	// campuses is the Job campus directory (S10).
	campuses *profiletest.Campuses
}

func newStackEnv(t *testing.T) *stackEnv {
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
	s := &stackEnv{pool: pool, store: postgres.NewStore(pool), objects: profiletest.NewObjects(), campuses: profiletest.NewCampuses()}
	s.svc = profile.New(profile.DefaultConfig(), profile.Deps{
		Store: s.store, Objects: s.objects, Tickets: profiletest.NewTickets(), Parser: &profiletest.Parser{},
		Campuses: s.campuses, Clock: time.Now, Kick: func() {},
	})
	s.httpEnv = newHTTPEnv(t, s.svc)
	return s
}

func (s *stackEnv) user(t *testing.T, role domain.Role, name string) (uuid.UUID, string) {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	if err := s.store.InTx(t.Context(), func(ctx context.Context, tx profile.Tx) error {
		return s.svc.OnUserRegistered(ctx, tx, profile.Registration{UserID: id, FullName: name, Role: role})
	}); err != nil {
		t.Fatal(err)
	}
	return id, s.token(t, id.String(), string(role))
}

func (r response) code() string {
	e, _ := r.Body["error"].(map[string]any)
	s, _ := e["code"].(string)
	return s
}

// completedItems checks the FR-203 items invariant of a profile body (the
// weights sum to 100, the completed weights to profile_completeness) and
// returns the completed keys in order.
func completedItems(t *testing.T, data map[string]any) []string {
	t.Helper()
	items, _ := data["profile_completeness_items"].([]any)
	total, done := 0.0, 0.0
	var keys []string
	for _, raw := range items {
		it, _ := raw.(map[string]any)
		w, _ := it["weight"].(float64)
		total += w
		if it["completed"] == true {
			done += w
			k, _ := it["key"].(string)
			keys = append(keys, k)
		}
	}
	if len(items) != 10 || total != 100 || done != data["profile_completeness"] {
		t.Fatalf("profile_completeness_items = %v (completeness %v)", data["profile_completeness_items"], data["profile_completeness"])
	}
	return keys
}

func want(t *testing.T, r response, status int, code string) {
	t.Helper()
	if r.Status != status || (code != "" && r.code() != code) {
		t.Fatalf("status = %d code = %q, want %d %q (%v)", r.Status, r.code(), status, code, r.Body)
	}
}

// TC-USER-201, TC-USER-212, TC-USER-204, TC-USER-207, TC-USER-202,
// TC-USER-213: status codes and error codes of the User API over the real
// store: 200/201, 403 ROLE_NOT_ALLOWED, 404 NOT_FOUND / PROFILE_NOT_FOUND,
// 409 DUPLICATE_RESOURCE, 422 VALIDATION_FAILED / INVALID_FILE /
// UPLOAD_NOT_FOUND / LIMIT_REACHED and 429 with Retry-After.
func TestTC_USER_HTTPErrorMapping(t *testing.T) {
	s := newStackEnv(t)
	seekerID, seeker := s.user(t, domain.RoleSeeker, "Budi")
	_, other := s.user(t, domain.RoleSeeker, "Siti")
	employerID, employer := s.user(t, domain.RoleEmployer, "HR")
	admin := s.token(t, uuid.Must(uuid.NewV7()).String(), "admin")

	r := s.do(t, http.MethodGet, "/api/v1/users/profile", seeker, nil)
	want(t, r, 200, "")
	data := r.Body["data"].(map[string]any)
	if data["full_name"] != "Budi" || data["language"] != "id" || data["profile_completeness"] != float64(10) {
		t.Fatalf("profile = %v", data)
	}
	// TC-USER-203: the items behind the score; the conformance wrapper
	// checks their shape against the contract.
	if got := completedItems(t, data); len(got) != 1 || got[0] != "full_name" {
		t.Fatalf("completed items = %v", got)
	}
	want(t, s.do(t, http.MethodGet, "/api/v1/users/profile", s.token(t, uuid.Must(uuid.NewV7()).String(), "seeker"), nil), 404, "PROFILE_NOT_FOUND")
	want(t, s.do(t, http.MethodGet, "/api/v1/users/profile", admin, nil), 403, "ROLE_NOT_ALLOWED")

	r = s.do(t, http.MethodPatch, "/api/v1/users/profile", seeker, map[string]any{
		"phone": "+628123456789", "headline": "CS", "bio": nil, "language": "en",
		"preferences": map[string]any{"salary_min": 10, "salary_max": 5},
	})
	want(t, r, 422, "VALIDATION_FAILED")
	if r.fieldCodes()["preferences.salary_max"] != "salary_range" {
		t.Fatalf("errors = %v", r.Body["errors"])
	}
	r = s.do(t, http.MethodPatch, "/api/v1/users/profile", seeker, map[string]any{"phone": "+628123456789", "headline": "CS", "language": "en"})
	want(t, r, 200, "")
	if d := r.Body["data"].(map[string]any); d["language"] != "en" || d["phone"] != "+628123456789" || d["bio"] != nil {
		t.Fatalf("patched = %v", d)
	} else if got := completedItems(t, d); len(got) != 3 || got[0] != "full_name" || got[1] != "headline" || got[2] != "phone" {
		t.Fatalf("completed items after patch = %v", got)
	}

	// Authorized seeker read (FR-212).
	path := "/api/v1/users/" + seekerID.String()
	want(t, s.do(t, http.MethodGet, path, other, nil), 403, "ROLE_NOT_ALLOWED")
	r = s.do(t, http.MethodGet, path, employer, nil)
	want(t, r, 200, "")
	d := r.Body["data"].(map[string]any)
	for _, k := range []string{"phone", "email", "social_links", "resumes"} {
		if _, ok := d[k]; ok {
			t.Fatalf("public profile leaks %s: %v", k, d)
		}
	}
	want(t, s.do(t, http.MethodGet, "/api/v1/users/"+employerID.String(), admin, nil), 404, "NOT_FOUND")

	// Educations: create, IDOR, seeker only.
	edu := map[string]any{"institution": "UI", "degree": "S1", "start_date": "2023-08-01", "is_current": true}
	r = s.do(t, http.MethodPost, "/api/v1/users/profile/educations", seeker, edu)
	want(t, r, 201, "")
	eduID := r.Body["data"].(map[string]any)["id"].(string)
	want(t, s.do(t, http.MethodPost, "/api/v1/users/profile/educations", employer, edu), 403, "ROLE_NOT_ALLOWED")
	want(t, s.do(t, http.MethodPatch, "/api/v1/users/profile/educations/"+eduID, other, map[string]any{"institution": "x"}), 404, "NOT_FOUND")
	want(t, s.do(t, http.MethodDelete, "/api/v1/users/profile/educations/"+eduID, other, nil), 404, "NOT_FOUND")
	r = s.do(t, http.MethodPatch, "/api/v1/users/profile/educations/"+eduID, seeker, map[string]any{"is_current": false})
	want(t, r, 422, "VALIDATION_FAILED")
	if r.fieldCodes()["end_date"] != "required" {
		t.Fatalf("errors = %v", r.Body["errors"])
	}
	r = s.do(t, http.MethodPatch, "/api/v1/users/profile/educations/"+eduID, seeker, map[string]any{"gpa": "3.50", "description": nil})
	want(t, r, 200, "")
	want(t, s.do(t, http.MethodDelete, "/api/v1/users/profile/educations/"+eduID, seeker, nil), 200, "")

	// Skills: duplicate is 409, unknown skill is 422.
	var skillID string
	if err := s.pool.QueryRow(t.Context(), `INSERT INTO user_profile.skills (name, category) VALUES ('Go', 'technical') RETURNING id::text`).Scan(&skillID); err != nil {
		t.Fatal(err)
	}
	r = s.do(t, http.MethodGet, "/api/v1/users/skills?q=go", employer, nil)
	want(t, r, 200, "")
	if meta := r.Body["meta"].(map[string]any); meta["total"] != float64(1) || meta["page"] != float64(1) {
		t.Fatalf("meta = %v", meta)
	}
	want(t, s.do(t, http.MethodPost, "/api/v1/users/profile/skills", seeker, map[string]any{"skill_id": skillID, "level": "advanced"}), 201, "")
	want(t, s.do(t, http.MethodPost, "/api/v1/users/profile/skills", seeker, map[string]any{"skill_id": skillID, "level": "expert"}), 409, "DUPLICATE_RESOURCE")
	want(t, s.do(t, http.MethodPost, "/api/v1/users/profile/skills", seeker,
		map[string]any{"skill_id": uuid.Must(uuid.NewV7()).String(), "level": "expert"}), 422, "VALIDATION_FAILED")

	// Uploads: wrong type is INVALID_FILE; a foreign key is UPLOAD_NOT_FOUND.
	want(t, s.do(t, http.MethodPost, "/api/v1/users/profile/avatar/uploads", seeker,
		map[string]any{"content_type": "image/gif", "content_length": 10, "file_name": "a.gif"}), 422, "INVALID_FILE")
	r = s.do(t, http.MethodPost, "/api/v1/users/profile/resumes/uploads", seeker,
		map[string]any{"content_type": "application/pdf", "content_length": 15, "file_name": "cv.pdf"})
	want(t, r, 201, "")
	ticket := r.Body["data"].(map[string]any)
	key := ticket["object_key"].(string)
	if ticket["method"] != "PUT" || ticket["url"] == "" {
		t.Fatalf("ticket = %v", ticket)
	}
	s.objects.Put(key, []byte("%PDF-1.7\nresume"))
	want(t, s.do(t, http.MethodPost, "/api/v1/users/profile/resumes", other, map[string]any{"object_key": key}), 422, "UPLOAD_NOT_FOUND")
	r = s.do(t, http.MethodPost, "/api/v1/users/profile/resumes", seeker, map[string]any{"object_key": key})
	want(t, r, 201, "")
	res := r.Body["data"].(map[string]any)
	if res["parse_status"] != "pending" || res["is_primary"] != true || res["file_name"] != "cv.pdf" || res["parsed_data"] != nil {
		t.Fatalf("resume = %v", res)
	}
	resumeID := res["id"].(string)
	want(t, s.do(t, http.MethodPost, "/api/v1/users/profile/resumes/"+resumeID+"/parse", seeker, nil), 409, "PARSE_NOT_RETRYABLE")
	want(t, s.do(t, http.MethodPatch, "/api/v1/users/profile/resumes/"+resumeID+"/primary", other, nil), 404, "NOT_FOUND")

	// Presign is limited to 20 per minute per user.
	body := map[string]any{"content_type": "application/pdf", "content_length": 15, "file_name": "cv.pdf"}
	for range 19 {
		want(t, s.do(t, http.MethodPost, "/api/v1/users/profile/resumes/uploads", seeker, body), 201, "")
	}
	r = s.do(t, http.MethodPost, "/api/v1/users/profile/resumes/uploads", seeker, body)
	want(t, r, 429, "RATE_LIMITED")
	if r.Header.Get("Retry-After") == "" {
		t.Fatal("429 without Retry-After")
	}
}
