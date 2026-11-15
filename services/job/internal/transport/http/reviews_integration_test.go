//go:build integration

package httptransport_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs/jobstest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/reviews"
	httptransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/http"
)

type reviewsEnv struct {
	*jobsEnv
	reviews *reviews.Service
}

func newReviewsEnv(t *testing.T) *reviewsEnv {
	t.Helper()
	e := &reviewsEnv{}
	e.jobsEnv = newJobsEnvWith(t, func(_ *jobsEnv, s *stackEnv, o *httptransport.Options) {
		e.reviews = reviews.New(reviews.Deps{Store: postgres.NewReviewStore(s.pool), Clock: time.Now})
		o.Reviews = e.reviews
	})
	return e
}

// companyWithJob creates a company with one published job and returns the
// organization id and the job id.
func (e *reviewsEnv) companyWithJob(t *testing.T, name string) (uuid.UUID, string) {
	t.Helper()
	orgID, tok := e.company(t, name)
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Pro", Posts: 20})
	id := e.create(t, tok, nil)["id"].(string)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", tok, nil), 200, "")
	return orgID, id
}

// application stores an application of user to job with status, as the
// employer pipeline would leave it, and returns its id.
func (e *reviewsEnv) application(t *testing.T, jobID string, user uuid.UUID, status string, appliedAgo time.Duration) uuid.UUID {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	if _, err := e.pool.Exec(t.Context(), `INSERT INTO applications (id, job_id, user_id, status, resume_id, resume_object_key,
		resume_file_name, resume_content_type, resume_checksum_sha256, resume_url, applied_at)
		VALUES ($1::uuid, $2, $3, $4, $5, 'job/applications/' || $1::text, 'cv.pdf', 'application/pdf', repeat('0', 64),
		        '/api/v1/applications/' || $1::text || '/resume', now() - $6::interval)`,
		id, jobID, user, status, uuid.Must(uuid.NewV7()), fmt.Sprintf("%d seconds", int(appliedAgo.Seconds()))); err != nil {
		t.Fatal(err)
	}
	return id
}

// offeredSeeker is a seeker with an offered application to job.
func (e *reviewsEnv) offeredSeeker(t *testing.T, jobID string) (uuid.UUID, string) {
	t.Helper()
	id, tok := e.user(t, "seeker")
	e.application(t, jobID, id, "offered", time.Hour)
	return id, tok
}

func reviewBody(overall int) map[string]any {
	return map[string]any{
		"rating_overall":           overall,
		"rating_culture":           4,
		"rating_compensation":      3,
		"rating_work_life_balance": 5,
		"title":                    "  Magang yang berkesan  ",
		"body":                     "  Mentor sabar, proyek nyata, dan budaya kerja yang suportif.  ",
	}
}

func reviewsPath(org uuid.UUID) string { return "/api/v1/organizations/" + org.String() + "/reviews" }

// setStatus sets a review's status as an admin decision would.
func (e *reviewsEnv) setStatus(t *testing.T, id any, status string) {
	t.Helper()
	if _, err := e.pool.Exec(t.Context(), `UPDATE company_reviews SET status = $2 WHERE id = $1`, id, status); err != nil {
		t.Fatal(err)
	}
}

// TC-REVIEW-1101: a seeker with an offered application at a company
// reviews it once; roles, eligibility, organization type, input and the
// one-review rule are enforced (ADR-0032 §1-§3).
func TestTC_REVIEW_1101_CreateReview(t *testing.T) {
	e := newReviewsEnv(t)
	org, job := e.companyWithJob(t, "Review Corp")
	seekerID, seeker := e.offeredSeeker(t, job)
	// The newest offered application is the evidence; another job of the
	// company was offered later.
	job2 := e.create(t, e.ownerToken(t, org), nil)["id"].(string)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+job2+"/publish", e.ownerToken(t, org), nil), 200, "")
	newest := e.application(t, job2, seekerID, "offered", time.Minute)
	path := reviewsPath(org)

	want(t, e.do(t, http.MethodPost, path, "", reviewBody(4)), 401, "UNAUTHORIZED")
	for _, role := range []string{"employer", "campus", "admin"} {
		_, tok := e.user(t, role)
		want(t, e.do(t, http.MethodPost, path, tok, reviewBody(4)), 403, "ROLE_NOT_ALLOWED")
	}
	// Not offered (still in the pipeline, or rejected), or never applied.
	for _, st := range []string{"submitted", "interview", "rejected"} {
		id, tok := e.user(t, "seeker")
		e.application(t, job, id, st, time.Hour)
		r := e.do(t, http.MethodPost, path, tok, reviewBody(4))
		want(t, r, 403, "FORBIDDEN")
		if r.Body["message"] != "Only people who interned or worked at this company can review it" {
			t.Fatalf("403 message = %v", r.Body["message"])
		}
	}
	_, stranger := e.user(t, "seeker")
	want(t, e.do(t, http.MethodPost, path, stranger, reviewBody(4)), 403, "FORBIDDEN")
	// An offer at another company is no evidence here.
	_, otherJob := e.companyWithJob(t, "Other Corp")
	_, elsewhere := e.offeredSeeker(t, otherJob)
	want(t, e.do(t, http.MethodPost, path, elsewhere, reviewBody(4)), 403, "FORBIDDEN")

	// Unknown, campus and deleted organizations are 404.
	want(t, e.do(t, http.MethodPost, reviewsPath(uuid.Must(uuid.NewV7())), seeker, reviewBody(4)), 404, "NOT_FOUND")
	campusID, _ := e.campus(t, "Kampus Review")
	want(t, e.do(t, http.MethodPost, reviewsPath(campusID), seeker, reviewBody(4)), 404, "NOT_FOUND")
	// A malformed path id fails the OpenAPI format check (422, as for
	// every Job path id).
	want(t, e.do(t, http.MethodPost, "/api/v1/organizations/not-a-uuid/reviews", seeker, reviewBody(4)), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodGet, "/api/v1/organizations/not-a-uuid/reviews", "", nil), 422, "VALIDATION_FAILED")

	// Validation (422).
	bad := []struct {
		name string
		edit func(map[string]any)
	}{
		{"overall 0", func(b map[string]any) { b["rating_overall"] = 0 }},
		{"culture 6", func(b map[string]any) { b["rating_culture"] = 6 }},
		{"missing compensation", func(b map[string]any) { delete(b, "rating_compensation") }},
		{"missing work-life", func(b map[string]any) { delete(b, "rating_work_life_balance") }},
		{"missing body", func(b map[string]any) { delete(b, "body") }},
		{"body short after trim", func(b map[string]any) { b["body"] = "  " + strings.Repeat("a", 19) + "      " }},
		{"body 5001", func(b map[string]any) { b["body"] = strings.Repeat("a", 5001) }},
		{"title 121", func(b map[string]any) { b["title"] = strings.Repeat("t", 121) }},
		{"unknown field", func(b map[string]any) { b["user_id"] = seekerID.String() }},
	}
	for _, c := range bad {
		b := reviewBody(4)
		c.edit(b)
		r := e.do(t, http.MethodPost, path, seeker, b)
		if r.Status != 422 && r.Status != 400 {
			t.Fatalf("%s: status %d (%v), want 422", c.name, r.Status, r.Body)
		}
	}
	r := e.do(t, http.MethodPost, path, seeker, map[string]any{
		"rating_overall": 4, "rating_culture": 4, "rating_compensation": 4, "rating_work_life_balance": 4,
		"body": "  " + strings.Repeat("a", 19) + "      ",
	})
	want(t, r, 422, "VALIDATION_FAILED")
	if r.fieldCodes()["body"] != "too_short" {
		t.Fatalf("short body field codes = %v", r.fieldCodes())
	}

	r = e.do(t, http.MethodPost, path, seeker, reviewBody(4))
	want(t, r, 201, "")
	d := r.data()
	if d["status"] != "pending" || d["organization_id"] != org.String() || d["title"] != "Magang yang berkesan" ||
		d["body"] != "Mentor sabar, proyek nyata, dan budaya kerja yang suportif." || d["rating_overall"] != 4.0 ||
		d["rating_culture"] != 4.0 || d["rating_compensation"] != 3.0 || d["rating_work_life_balance"] != 5.0 {
		t.Fatalf("created review = %v", d)
	}
	if _, ok := d["user_id"]; ok {
		t.Fatal("the response must not carry the author")
	}
	var (
		user   uuid.UUID
		app    *uuid.UUID
		status string
	)
	if err := e.pool.QueryRow(t.Context(), `SELECT user_id, application_id, status FROM company_reviews WHERE id = $1`, d["id"]).
		Scan(&user, &app, &status); err != nil {
		t.Fatal(err)
	}
	if user != seekerID || app == nil || *app != newest || status != "pending" {
		t.Fatalf("stored user %s application %v status %s, want %s %s pending", user, app, status, seekerID, newest)
	}

	// One review per company, whatever its status.
	want(t, e.do(t, http.MethodPost, path, seeker, reviewBody(5)), 409, "DUPLICATE_RESOURCE")
	e.setStatus(t, d["id"], "rejected")
	want(t, e.do(t, http.MethodPost, path, seeker, reviewBody(5)), 409, "DUPLICATE_RESOURCE")

	// A blank title is stored as null; a closed job still counts.
	if _, err := e.pool.Exec(t.Context(), `UPDATE jobs SET status = 'closed', closed_at = now() WHERE id = $1`, job); err != nil {
		t.Fatal(err)
	}
	_, s2 := e.offeredSeeker(t, job)
	b := reviewBody(3)
	b["title"] = "   "
	r = e.do(t, http.MethodPost, path, s2, b)
	want(t, r, 201, "")
	if r.data()["title"] != nil {
		t.Fatalf("blank title = %v", r.data()["title"])
	}
	_, s3 := e.offeredSeeker(t, job)
	b = reviewBody(3)
	delete(b, "title")
	want(t, e.do(t, http.MethodPost, path, s3, b), 201, "")

	// A deleted job is no evidence; a deleted organization is 404.
	_, s4 := e.offeredSeeker(t, job)
	if _, err := e.pool.Exec(t.Context(), `UPDATE jobs SET deleted_at = now() WHERE id = ANY($1::uuid[])`, []string{job, job2}); err != nil {
		t.Fatal(err)
	}
	want(t, e.do(t, http.MethodPost, path, s4, reviewBody(4)), 403, "FORBIDDEN")
	if _, err := e.pool.Exec(t.Context(), `UPDATE organizations SET deleted_at = now() WHERE id = $1`, org); err != nil {
		t.Fatal(err)
	}
	want(t, e.do(t, http.MethodPost, path, s4, reviewBody(4)), 404, "NOT_FOUND")
}

// ownerToken mints a token for the owner of org.
func (e *reviewsEnv) ownerToken(t *testing.T, org uuid.UUID) string {
	t.Helper()
	var owner uuid.UUID
	if err := e.pool.QueryRow(t.Context(), `SELECT owner_user_id FROM organizations WHERE id = $1`, org).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	return e.token(t, owner.String(), "employer")
}

// TC-REVIEW-1101: writing is limited to 10 reviews an hour per user (429
// with Retry-After).
func TestTC_REVIEW_1101_RateLimit(t *testing.T) {
	e := newReviewsEnv(t)
	org, _ := e.companyWithJob(t, "Limit Corp")
	_, tok := e.user(t, "seeker")
	var last response
	for range 11 {
		last = e.do(t, http.MethodPost, reviewsPath(org), tok, reviewBody(4))
	}
	want(t, last, 429, "")
	if last.Header.Get("Retry-After") == "" {
		t.Fatal("429 without Retry-After")
	}
	// Another seeker keeps their own budget.
	_, other := e.user(t, "seeker")
	want(t, e.do(t, http.MethodPost, reviewsPath(org), other, reviewBody(4)), 403, "FORBIDDEN")
}

// TC-REVIEW-1102, TC-REVIEW-1103: anyone reads a company's approved
// reviews, newest first and page-based, with the rating summary over every
// approved review; pending and rejected reviews and the author stay
// hidden; campus, unknown and deleted organizations are 404.
func TestTC_REVIEW_1102_PublicList(t *testing.T) {
	e := newReviewsEnv(t)
	org, job := e.companyWithJob(t, "Listed Corp")
	path := reviewsPath(org)

	r := e.do(t, http.MethodGet, path, "", nil)
	want(t, r, 200, "")
	sum := r.data()["summary"].(map[string]any)
	if sum["count"] != 0.0 || sum["average_overall"] != nil || sum["average_culture"] != nil ||
		sum["average_compensation"] != nil || sum["average_work_life_balance"] != nil {
		t.Fatalf("empty summary = %v", sum)
	}
	if dist := sum["distribution"].(map[string]any); dist["1"] != 0.0 || dist["5"] != 0.0 {
		t.Fatalf("empty distribution = %v", dist)
	}
	if rv := r.data()["reviews"].([]any); len(rv) != 0 {
		t.Fatalf("reviews = %v", rv)
	}

	type written struct {
		id     string
		status string
	}
	var all []written
	ratings := []struct {
		overall, culture, comp, wlb int
		status                      string
	}{
		{5, 4, 3, 5, "approved"},
		{4, 4, 2, 4, "approved"},
		{4, 3, 3, 4, "approved"},
		{1, 1, 1, 1, "pending"},
		{2, 2, 2, 2, "rejected"},
	}
	for _, x := range ratings {
		_, tok := e.offeredSeeker(t, job)
		r := e.do(t, http.MethodPost, path, tok, map[string]any{
			"rating_overall": x.overall, "rating_culture": x.culture, "rating_compensation": x.comp,
			"rating_work_life_balance": x.wlb, "body": "Ulasan jujur tentang pengalaman magang di sini.",
		})
		want(t, r, 201, "")
		id := r.data()["id"].(string)
		if x.status != "pending" {
			e.setStatus(t, id, x.status)
		}
		all = append(all, written{id, x.status})
		time.Sleep(2 * time.Millisecond)
	}

	for _, tok := range []string{"", e.token(t, uuid.NewString(), "seeker"), e.token(t, uuid.NewString(), "employer")} {
		r = e.do(t, http.MethodGet, path, tok, nil)
		want(t, r, 200, "")
	}
	sum = r.data()["summary"].(map[string]any)
	// overall (5+4+4)/3 = 4.33 -> 4.3; culture 11/3 -> 3.7; compensation
	// 8/3 -> 2.7; work-life 13/3 -> 4.3.
	if sum["count"] != 3.0 || sum["average_overall"] != 4.3 || sum["average_culture"] != 3.7 ||
		sum["average_compensation"] != 2.7 || sum["average_work_life_balance"] != 4.3 {
		t.Fatalf("summary = %v", sum)
	}
	dist := sum["distribution"].(map[string]any)
	if dist["1"] != 0.0 || dist["2"] != 0.0 || dist["3"] != 0.0 || dist["4"] != 2.0 || dist["5"] != 1.0 {
		t.Fatalf("distribution = %v", dist)
	}
	rv := r.data()["reviews"].([]any)
	if len(rv) != 3 {
		t.Fatalf("reviews = %v", rv)
	}
	for i, wantID := range []string{all[2].id, all[1].id, all[0].id} {
		row := rv[i].(map[string]any)
		if row["id"] != wantID {
			t.Fatalf("review %d = %v, want %s (newest first)", i, row["id"], wantID)
		}
		for _, hidden := range []string{"user_id", "application_id", "status", "organization_id", "moderated_by"} {
			if _, ok := row[hidden]; ok {
				t.Fatalf("public review exposes %s: %v", hidden, row)
			}
		}
	}
	if m := r.Body["meta"].(map[string]any); m["page"] != 1.0 || m["per_page"] != 10.0 || m["total"] != 3.0 || m["total_pages"] != 1.0 {
		t.Fatalf("meta = %v", m)
	}

	r = e.do(t, http.MethodGet, path+"?per_page=2&page=2", "", nil)
	want(t, r, 200, "")
	rv = r.data()["reviews"].([]any)
	if len(rv) != 1 || rv[0].(map[string]any)["id"] != all[0].id {
		t.Fatalf("page 2 = %v", rv)
	}
	if m := r.Body["meta"].(map[string]any); m["total"] != 3.0 || m["total_pages"] != 2.0 {
		t.Fatalf("page 2 meta = %v", m)
	}
	// The summary covers every approved review, not only the page.
	if r.data()["summary"].(map[string]any)["count"] != 3.0 {
		t.Fatalf("page 2 summary = %v", r.data()["summary"])
	}

	// An approval or rejection changes the list and the summary at once.
	e.setStatus(t, all[0].id, "rejected")
	r = e.do(t, http.MethodGet, path, "", nil)
	if sum := r.data()["summary"].(map[string]any); sum["count"] != 2.0 || sum["average_overall"] != 4.0 {
		t.Fatalf("summary after rejection = %v", sum)
	}

	want(t, e.do(t, http.MethodGet, path+"?per_page=51", "", nil), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodGet, path+"?per_page=0", "", nil), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodGet, reviewsPath(uuid.Must(uuid.NewV7())), "", nil), 404, "NOT_FOUND")
	campusID, _ := e.campus(t, "Kampus Publik")
	want(t, e.do(t, http.MethodGet, reviewsPath(campusID), "", nil), 404, "NOT_FOUND")
	if _, err := e.pool.Exec(t.Context(), `UPDATE organizations SET deleted_at = now() WHERE id = $1`, org); err != nil {
		t.Fatal(err)
	}
	want(t, e.do(t, http.MethodGet, path, "", nil), 404, "NOT_FOUND")
}
