//go:build integration

package httptransport_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs/jobstest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/talent"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/talent/talenttest"
	httptransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/http"
)

type talentEnv struct {
	*jobsEnv
	talent  *talent.Service
	store   *postgres.TalentStore
	um      *talenttest.User
	plans   *talenttest.Plans
	version int64
}

func newTalentEnv(t *testing.T) *talentEnv {
	t.Helper()
	e := &talentEnv{um: talenttest.NewUser(), plans: talenttest.NewPlans()}
	e.jobsEnv = newJobsEnvWith(t, func(_ *jobsEnv, s *stackEnv, o *httptransport.Options) {
		cfg := talent.DefaultConfig()
		cfg.PlanTTL = 0 // plan changes in the tests apply at once
		e.store = postgres.NewTalentStore(s.pool)
		e.talent = talent.New(cfg, talent.Deps{
			Store: e.store, Profiles: e.um, Plans: e.plans, Campus: e.um, Media: talenttest.Media{}, Clock: time.Now,
		})
		o.Talent = e.talent
	})
	return e
}

// employer creates a company with the talent pool feature, one published
// job, and returns the organization, the job and the owner's token.
func (e *talentEnv) employer(t *testing.T, name string, talentPool bool) (uuid.UUID, string, string) {
	t.Helper()
	orgID, tok := e.company(t, name)
	e.ents.SetPlan(orgID, jobstest.Plan{Name: "Pro", Posts: 20})
	e.plans.Set(orgID, talentPool)
	return orgID, e.publish(t, tok, nil), tok
}

func (e *talentEnv) publish(t *testing.T, tok string, extra map[string]any) string {
	t.Helper()
	id := e.create(t, tok, extra)["id"].(string)
	want(t, e.do(t, http.MethodPost, "/api/v1/jobs/"+id+"/publish", tok, nil), 200, "")
	return id
}

// candidate is a seeker in the projection, as the consumer stores
// findme.user.talent_profile_updated.v1, with a profile at User.
type candidate struct {
	name, headline, city string
	types, levels        []string
	discoverable         bool
	ats                  *int
	skills               []uuid.UUID
	badges               []uuid.UUID
}

func (e *talentEnv) apply(t *testing.T, id uuid.UUID, p talent.Profile) bool {
	t.Helper()
	e.version++
	p.UserID = id
	if p.Version == 0 {
		p.Version = e.version
	}
	var changed bool
	err := e.store.InTx(t.Context(), func(ctx context.Context, tx talent.Tx) error {
		var err error
		changed, err = e.talent.ApplyProfileIn(ctx, tx, uuid.Must(uuid.NewV7()), p)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return changed
}

func (e *talentEnv) candidate(t *testing.T, c candidate) (uuid.UUID, string) {
	t.Helper()
	id, tok := e.user(t, "seeker")
	h, city := c.headline, c.city
	e.apply(t, id, talent.Profile{
		Discoverable: c.discoverable, FullName: c.name, Headline: &h, City: &city, EmploymentTypes: c.types, ExperienceLevels: c.levels,
	})
	skills := []string{}
	for _, s := range c.skills {
		skills = append(skills, `"`+s.String()+`"`)
	}
	badges := []string{}
	for _, b := range c.badges {
		badges = append(badges, fmt.Sprintf(`{"id":"%s","skill_id":"%s","score":90,"issued_at":"2026-11-12T08:00:00Z"}`, uuid.Must(uuid.NewV7()), b))
	}
	if _, err := e.pool.Exec(t.Context(), `UPDATE applicant_search_projection
		SET ats_score = $2, skill_ids = $3::jsonb, skill_badges = $4::jsonb WHERE user_id = $1`,
		id, c.ats, "["+strings.Join(skills, ",")+"]", "["+strings.Join(badges, ",")+"]"); err != nil {
		t.Fatal(err)
	}
	avatar := "user/avatars/" + id.String()
	e.um.SetProfile(id, talent.CandidateProfile{
		FullName: c.name, Headline: &h, City: &city, AvatarKey: &avatar, Completeness: 80,
		Skills: []talent.Skill{{ID: e.svelte, Name: "Svelte", Level: "advanced", Verified: true}},
	})
	return id, tok
}

func ats(v int) *int { return &v }

func ids(r response) []string {
	var out []string
	for _, it := range list(r) {
		out = append(out, it["user_id"].(string))
	}
	return out
}

func sameIDs(got []string, want ...uuid.UUID) bool {
	if len(got) != len(want) {
		return false
	}
	for i, w := range want {
		if got[i] != w.String() {
			return false
		}
	}
	return true
}

// TC-JOB-363: only an employer whose company plan has the talent pool may
// search or invite; other roles, callers without an organization, plans
// without the feature and a Payment outage are refused.
func TestTC_JOB_363_TalentPoolGate(t *testing.T) {
	e := newTalentEnv(t)
	_, jobID, entitled := e.employer(t, "Pro Corp", true)
	orgID, starterJob, starter := e.employer(t, "Starter Corp", false)
	cand, seekerTok := e.candidate(t, candidate{name: "Budi", city: "Jakarta", discoverable: true})
	_, campusTok := e.campus(t, "Kampus")
	_, adminTok := e.user(t, "admin")
	_, orphan := e.user(t, "employer")

	want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool", "", nil), 401, "UNAUTHORIZED")
	want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool", seekerTok, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool", campusTok, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool", adminTok, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool", orphan, nil), 404, "ORGANIZATION_NOT_FOUND")
	want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool", starter, nil), 403, "FORBIDDEN")
	invite := map[string]any{"job_id": starterJob}
	want(t, e.do(t, http.MethodPost, "/api/v1/talent-pool/"+cand.String()+"/invite", starter, invite), 403, "FORBIDDEN")
	want(t, e.do(t, http.MethodPost, "/api/v1/talent-pool/"+cand.String()+"/invite", "", invite), 401, "UNAUTHORIZED")
	want(t, e.do(t, http.MethodPost, "/api/v1/talent-pool/"+cand.String()+"/invite", seekerTok, invite), 403, "ROLE_NOT_ALLOWED")

	r := e.do(t, http.MethodGet, "/api/v1/talent-pool", entitled, nil)
	want(t, r, 200, "")
	if !sameIDs(ids(r), cand) {
		t.Fatalf("entitled search = %v", ids(r))
	}
	want(t, e.do(t, http.MethodPost, "/api/v1/talent-pool/"+cand.String()+"/invite", entitled, map[string]any{"job_id": jobID}), 201, "")

	// A plan bought a moment ago unlocks at once; an expired plan locks.
	e.plans.Set(orgID, true)
	want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool", starter, nil), 200, "")
	e.plans.Set(orgID, false)
	want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool", starter, nil), 403, "FORBIDDEN")

	e.plans.SetDown(true)
	want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool", entitled, nil), 503, "SERVICE_UNAVAILABLE")
}

// TC-JOB-361: the talent pool lists only seekers who opted in, filtered by
// skill, badge, ATS score, city and preferences before pagination, sorted
// by ATS score; the display data comes from User.
func TestTC_JOB_361_TalentSearch(t *testing.T) {
	e := newTalentEnv(t)
	_, _, tok := e.employer(t, "Pro Corp", true)
	budi, _ := e.candidate(t, candidate{
		name: "Budi Santoso", headline: "Mahasiswa Ilmu Komputer", city: "Jakarta", types: []string{"internship"},
		levels: []string{"internship"}, discoverable: true, ats: ats(85), skills: []uuid.UUID{e.svelte}, badges: []uuid.UUID{e.svelte},
	})
	siti, _ := e.candidate(t, candidate{
		name: "Siti Rahma", headline: "Data analyst 100%", city: "Bandung", types: []string{"full_time"},
		levels: []string{"entry_level"}, discoverable: true, ats: ats(60), skills: []uuid.UUID{e.ts},
	})
	andi, _ := e.candidate(t, candidate{name: "Andi", city: "Jakarta", types: []string{"internship"}, discoverable: true})
	hidden, _ := e.candidate(t, candidate{name: "Budi Tersembunyi", city: "Jakarta", discoverable: false, ats: ats(99)})
	left, _ := e.candidate(t, candidate{name: "Budi Keluar", city: "Jakarta", discoverable: true, ats: ats(95)})
	e.apply(t, left, talent.Profile{Discoverable: false})

	search := func(q string) response {
		t.Helper()
		r := e.do(t, http.MethodGet, "/api/v1/talent-pool"+q, tok, nil)
		want(t, r, 200, "")
		return r
	}
	// Only opted-in seekers, ATS score first (nulls last).
	r := search("")
	if !sameIDs(ids(r), budi, siti, andi) {
		t.Fatalf("all = %v (hidden %s, left %s)", ids(r), hidden, left)
	}
	meta := r.Body["meta"].(map[string]any)
	if meta["total"] != float64(3) || meta["page"] != float64(1) || meta["per_page"] != float64(20) {
		t.Fatalf("meta = %v", meta)
	}
	first := list(r)[0]
	skills := first["skills"].([]any)
	sk := skills[0].(map[string]any)
	if first["full_name"] != "Budi Santoso" || first["headline"] != "Mahasiswa Ilmu Komputer" || first["location_city"] != "Jakarta" ||
		first["ats_score"] != float64(85) || first["profile_completeness"] != float64(80) ||
		first["avatar_url"] != "signed:user/avatars/"+budi.String() || len(skills) != 1 || sk["name"] != "Svelte" ||
		sk["level"] != "advanced" || sk["verified"] != true || sk["skill_id"] != e.svelte.String() {
		t.Fatalf("candidate = %v", first)
	}
	if list(r)[2]["ats_score"] != nil {
		t.Fatalf("andi = %v", list(r)[2])
	}

	cases := map[string][]uuid.UUID{
		"?q=budi":                                        {budi},
		"?q=" + url.QueryEscape("ilmu komputer"):         {budi},
		"?q=" + url.QueryEscape("100%"):                  {siti},
		"?q=" + url.QueryEscape("%"):                     {siti},
		"?q=" + url.QueryEscape("_"):                     {},
		"?skill_id=" + e.svelte.String():                 {budi},
		"?badge_skill_id=" + e.svelte.String():           {budi},
		"?badge_skill_id=" + e.ts.String():               {},
		"?min_ats_score=70":                              {budi},
		"?min_ats_score=60":                              {budi, siti},
		"?location_city=jakarta":                         {budi, andi},
		"?location_city=" + url.QueryEscape(" Bandung "): {siti},
		"?employment_type=internship":                    {budi, andi},
		"?experience_level=entry_level":                  {siti},
		"?employment_type=internship&min_ats_score=50":   {budi},
	}
	for q, wantIDs := range cases {
		if got := ids(search(q)); !sameIDs(got, wantIDs...) {
			t.Fatalf("%s = %v, want %v", q, got, wantIDs)
		}
	}

	// Pagination keeps the order and the total.
	r = search("?per_page=1&page=2")
	if !sameIDs(ids(r), siti) || r.Body["meta"].(map[string]any)["total"] != float64(3) {
		t.Fatalf("page 2 = %v %v", ids(r), r.Body["meta"])
	}
	for _, bad := range []string{"?per_page=51", "?min_ats_score=101", "?employment_type=temporary", "?experience_level=senior"} {
		want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool"+bad, tok, nil), 422, "VALIDATION_FAILED")
	}
	want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool?skill_id=nope", tok, nil), 422, "VALIDATION_FAILED")

	// An older event changes nothing; a newer one moves the candidate.
	if e.apply(t, siti, talent.Profile{Version: 1, Discoverable: true, FullName: "Old", EmploymentTypes: []string{}, ExperienceLevels: []string{}}) {
		t.Fatal("an older version was applied")
	}
	jkt := "Jakarta"
	e.apply(t, siti, talent.Profile{Discoverable: true, FullName: "Siti Rahma", City: &jkt, EmploymentTypes: []string{"full_time"}, ExperienceLevels: []string{"entry_level"}})
	if got := ids(search("?location_city=Jakarta")); !sameIDs(got, budi, siti, andi) {
		t.Fatalf("after move = %v", got)
	}

	// A candidate whose profile is gone at User is left out of the page.
	e.um.RemoveProfile(andi)
	if got := ids(search("")); !sameIDs(got, budi, siti) {
		t.Fatalf("profile change = %v", got)
	}
	e.um.SetDown(true)
	want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool", tok, nil), 503, "SERVICE_UNAVAILABLE")
}

// TC-JOB-362: an entitled employer invites a talent pool candidate to an
// open job of the company, once per candidate and job; the seeker lists
// the invitations and accepts or declines them.
func TestTC_JOB_362_InviteCandidate(t *testing.T) {
	e := newTalentEnv(t)
	orgID, jobID, tok := e.employer(t, "Pro Corp", true)
	_, otherJob, other := e.employer(t, "Other Corp", true)
	budi, budiTok := e.candidate(t, candidate{name: "Budi", city: "Jakarta", discoverable: true})
	siti, sitiTok := e.candidate(t, candidate{name: "Siti", city: "Bandung", discoverable: true})
	hidden, _ := e.candidate(t, candidate{name: "Hidden", city: "Jakarta", discoverable: false})
	path := func(u uuid.UUID) string { return "/api/v1/talent-pool/" + u.String() + "/invite" }

	r := e.do(t, http.MethodPost, path(budi), tok, map[string]any{"job_id": jobID, "message": "  Kami tertarik dengan profilmu.  "})
	want(t, r, 201, "")
	inv := r.data()
	if inv["status"] != "sent" || inv["job_id"] != jobID || inv["user_id"] != budi.String() || inv["message"] != "Kami tertarik dengan profilmu." {
		t.Fatalf("invitation = %v", inv)
	}
	created, _ := time.Parse(time.RFC3339Nano, inv["created_at"].(string))
	expires, _ := time.Parse(time.RFC3339Nano, inv["expires_at"].(string))
	if d := expires.Sub(created); d != 30*24*time.Hour {
		t.Fatalf("expires after %s", d)
	}
	// Idempotent per candidate and job: the same invitation, unchanged.
	r = e.do(t, http.MethodPost, path(budi), tok, map[string]any{"job_id": jobID, "message": "Lain"})
	want(t, r, 200, "")
	if r.data()["id"] != inv["id"] || r.data()["message"] != "Kami tertarik dengan profilmu." {
		t.Fatalf("repeat = %v", r.data())
	}
	var n int
	if err := e.pool.QueryRow(t.Context(), `SELECT count(*) FROM candidate_invitations WHERE organization_id = $1 AND user_id = $2`, orgID, budi).Scan(&n); err != nil || n != 1 {
		t.Fatalf("rows = %d %v", n, err)
	}
	// Another company may invite the same candidate to its own job.
	want(t, e.do(t, http.MethodPost, path(budi), other, map[string]any{"job_id": otherJob}), 201, "")

	// The candidate must be in the pool.
	want(t, e.do(t, http.MethodPost, path(hidden), tok, map[string]any{"job_id": jobID}), 404, "NOT_FOUND")
	want(t, e.do(t, http.MethodPost, path(uuid.Must(uuid.NewV7())), tok, map[string]any{"job_id": jobID}), 404, "NOT_FOUND")
	// The job must be the company's own and open.
	r = e.do(t, http.MethodPost, path(siti), tok, map[string]any{"job_id": otherJob})
	want(t, r, 422, "VALIDATION_FAILED")
	if r.fieldCodes()["job_id"] != "not_found" {
		t.Fatalf("other job = %v", r.Body)
	}
	draft := e.create(t, tok, nil)["id"].(string)
	r = e.do(t, http.MethodPost, path(siti), tok, map[string]any{"job_id": draft})
	want(t, r, 422, "VALIDATION_FAILED")
	if r.fieldCodes()["job_id"] != "not_open" {
		t.Fatalf("draft job = %v", r.Body)
	}
	r = e.do(t, http.MethodPost, path(siti), tok, map[string]any{"job_id": jobID, "message": strings.Repeat("a", 1001)})
	want(t, r, 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPost, path(siti), tok, map[string]any{}), 422, "VALIDATION_FAILED")
	want(t, e.do(t, http.MethodPost, path(siti), tok, map[string]any{"job_id": "x"}), 422, "VALIDATION_FAILED")

	// A campus-only job reaches the campus's verified students only.
	campusID, _ := e.campus(t, "Universitas Demo")
	campusJob := e.publish(t, tok, map[string]any{"title": "Magang Khusus Kampus", "visibility": "campus_only", "audience_organization_id": campusID})
	r = e.do(t, http.MethodPost, path(siti), tok, map[string]any{"job_id": campusJob})
	want(t, r, 422, "VALIDATION_FAILED")
	if r.fieldCodes()["job_id"] != "not_eligible" {
		t.Fatalf("campus job = %v", r.Body)
	}
	e.um.Verify(siti, campusID)
	want(t, e.do(t, http.MethodPost, path(siti), tok, map[string]any{"job_id": campusJob}), 201, "")
	e.um.SetDown(true)
	want(t, e.do(t, http.MethodPost, path(budi), tok, map[string]any{"job_id": campusJob}), 503, "SERVICE_UNAVAILABLE")
	e.um.SetDown(false)

	// The seeker's invitations: newest first, with the job and organization.
	r = e.do(t, http.MethodGet, "/api/v1/talent-pool/invitations", budiTok, nil)
	want(t, r, 200, "")
	items := list(r)
	if len(items) != 2 || r.Body["meta"].(map[string]any)["total"] != float64(2) {
		t.Fatalf("budi invitations = %v", r.Body)
	}
	mine := items[1]
	job := mine["job"].(map[string]any)
	org := mine["organization"].(map[string]any)
	if mine["id"] != inv["id"] || mine["status"] != "sent" || mine["applied"] != false || job["id"] != jobID || job["title"] != "Frontend Intern" ||
		job["status"] != "active" || job["slug"] == "" || org["id"] != orgID.String() || org["name"] != "Pro Corp" || org["logo_url"] != nil ||
		mine["message"] != "Kami tertarik dengan profilmu." {
		t.Fatalf("invitation item = %v", mine)
	}
	want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool/invitations", "", nil), 401, "UNAUTHORIZED")
	want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool/invitations", tok, nil), 403, "ROLE_NOT_ALLOWED")
	want(t, e.do(t, http.MethodGet, "/api/v1/talent-pool/invitations?per_page=51", budiTok, nil), 422, "VALIDATION_FAILED")

	// Applying shows on the invitation.
	if _, err := e.pool.Exec(t.Context(), `INSERT INTO applications (job_id, user_id, status, resume_id, resume_object_key,
		resume_file_name, resume_content_type, resume_checksum_sha256, resume_url)
		VALUES ($1, $2, 'submitted', $3, 'job/applications/x', 'cv.pdf', 'application/pdf', repeat('0', 64), '/x')`,
		jobID, budi, uuid.Must(uuid.NewV7())); err != nil {
		t.Fatal(err)
	}
	r = e.do(t, http.MethodGet, "/api/v1/talent-pool/invitations", budiTok, nil)
	if list(r)[1]["applied"] != true {
		t.Fatalf("applied = %v", list(r)[1])
	}

	// Respond: only the invited seeker, only once.
	respond := func(tok, id, status string) response {
		t.Helper()
		return e.do(t, http.MethodPatch, "/api/v1/talent-pool/invitations/"+id, tok, map[string]any{"status": status})
	}
	id := inv["id"].(string)
	want(t, respond(sitiTok, id, "accepted"), 404, "NOT_FOUND")
	want(t, respond(tok, id, "accepted"), 403, "ROLE_NOT_ALLOWED")
	want(t, respond(budiTok, id, "sent"), 422, "VALIDATION_FAILED")
	want(t, respond(budiTok, uuid.Must(uuid.NewV7()).String(), "accepted"), 404, "NOT_FOUND")
	r = respond(budiTok, id, "accepted")
	want(t, r, 200, "")
	if r.data()["status"] != "accepted" || r.data()["job"].(map[string]any)["id"] != jobID {
		t.Fatalf("accepted = %v", r.data())
	}
	want(t, respond(budiTok, id, "declined"), 409, "INVALID_STATE")

	// A sent invitation past its expiry is expired and can no longer be
	// answered.
	r = e.do(t, http.MethodGet, "/api/v1/talent-pool/invitations", sitiTok, nil)
	sitiInv := list(r)[0]["id"].(string)
	if _, err := e.pool.Exec(t.Context(), `UPDATE candidate_invitations SET expires_at = now() - interval '1 minute' WHERE id = $1`, sitiInv); err != nil {
		t.Fatal(err)
	}
	r = e.do(t, http.MethodGet, "/api/v1/talent-pool/invitations", sitiTok, nil)
	if list(r)[0]["status"] != "expired" {
		t.Fatalf("expired = %v", list(r)[0])
	}
	want(t, respond(sitiTok, sitiInv, "declined"), 409, "INVALID_STATE")
	// Inviting again renews an expired invitation: the same invitation,
	// sent again with the new message and a new expiry (ADR-0028).
	r = e.do(t, http.MethodPost, path(siti), tok, map[string]any{"job_id": campusJob, "message": "Kesempatan kedua"})
	want(t, r, 201, "")
	if r.data()["id"] != sitiInv || r.data()["status"] != "sent" || r.data()["message"] != "Kesempatan kedua" {
		t.Fatalf("renewal of expired = %v", r.data())
	}
	r = e.do(t, http.MethodGet, "/api/v1/talent-pool/invitations", sitiTok, nil)
	if list(r)[0]["status"] != "sent" {
		t.Fatalf("renewed = %v", list(r)[0])
	}
	// A declined invitation is not renewed: the repeat answers with it.
	want(t, respond(sitiTok, sitiInv, "declined"), 200, "")
	r = e.do(t, http.MethodPost, path(siti), tok, map[string]any{"job_id": campusJob})
	want(t, r, 200, "")
	if r.data()["status"] != "declined" {
		t.Fatalf("repeat of declined = %v", r.data())
	}
	// A repeat answers with the stored invitation even after the candidate
	// left the pool.
	e.apply(t, siti, talent.Profile{Discoverable: false})
	r = e.do(t, http.MethodPost, path(siti), tok, map[string]any{"job_id": campusJob})
	want(t, r, 200, "")
	if r.data()["id"] != sitiInv {
		t.Fatalf("repeat after opt-out = %v", r.data())
	}
	want(t, e.do(t, http.MethodPost, path(siti), tok, map[string]any{"job_id": jobID}), 404, "NOT_FOUND")

	// A deleted job's invitation disappears from the seeker's list.
	want(t, e.do(t, http.MethodDelete, "/api/v1/jobs/"+jobID, tok, nil), 200, "")
	r = e.do(t, http.MethodGet, "/api/v1/talent-pool/invitations", budiTok, nil)
	if len(list(r)) != 1 {
		t.Fatalf("after job delete = %v", list(r))
	}
	// So does the invitation of a job rejected by moderation: its page is
	// not public, so it cannot be answered either.
	otherInv := list(r)[0]["id"].(string)
	moderate := func(status string) {
		t.Helper()
		if _, err := e.pool.Exec(t.Context(), `UPDATE jobs SET moderation_status = $2 WHERE id = $1`, otherJob, status); err != nil {
			t.Fatal(err)
		}
	}
	moderate("rejected")
	r = e.do(t, http.MethodGet, "/api/v1/talent-pool/invitations", budiTok, nil)
	if len(list(r)) != 0 || r.Body["meta"].(map[string]any)["total"] != float64(0) {
		t.Fatalf("after rejection = %v", r.Body)
	}
	want(t, respond(budiTok, otherInv, "accepted"), 404, "NOT_FOUND")
	moderate("approved")
	r = e.do(t, http.MethodGet, "/api/v1/talent-pool/invitations", budiTok, nil)
	if len(list(r)) != 1 {
		t.Fatalf("after approval = %v", list(r))
	}
	// An active job past its deadline takes no applications: its status
	// reads expired before the expiry sweep runs.
	if _, err := e.pool.Exec(t.Context(), `UPDATE jobs SET application_deadline = current_date - 2 WHERE id = $1`, otherJob); err != nil {
		t.Fatal(err)
	}
	r = e.do(t, http.MethodGet, "/api/v1/talent-pool/invitations", budiTok, nil)
	if got := list(r)[0]["job"].(map[string]any)["status"]; got != "expired" {
		t.Fatalf("past-deadline job status = %v", got)
	}

	// A deleted account leaves the pool and its invitations are erased.
	if err := e.store.InTx(t.Context(), func(ctx context.Context, tx talent.Tx) error {
		return e.talent.ForgetUserIn(ctx, tx, budi)
	}); err != nil {
		t.Fatal(err)
	}
	if err := e.pool.QueryRow(t.Context(), `SELECT count(*) FROM candidate_invitations WHERE user_id = $1`, budi).Scan(&n); err != nil || n != 0 {
		t.Fatalf("invitations after delete = %d %v", n, err)
	}
	r = e.do(t, http.MethodGet, "/api/v1/talent-pool", tok, nil)
	for _, got := range ids(r) {
		if got == budi.String() {
			t.Fatal("deleted user still searchable")
		}
	}
	// A talent event still in flight from before the deletion does not put
	// the user back.
	if e.apply(t, budi, talent.Profile{Version: 1 << 40, Discoverable: true, FullName: "Budi", EmploymentTypes: []string{}, ExperienceLevels: []string{}}) {
		t.Fatal("a late talent event was applied after the deletion")
	}
	want(t, e.do(t, http.MethodPost, path(budi), tok, map[string]any{"job_id": campusJob}), 404, "NOT_FOUND")
	// Nor do late skill, analysis or badge events (ERD §12.3: the deleted
	// user leaves every search).
	apps := applications.New(applications.DefaultConfig(), applications.Deps{Store: postgres.NewApplicationStore(e.pool)})
	late := time.Now().Add(time.Hour)
	if changed, err := apps.ApplySkillProfile(t.Context(), uuid.Must(uuid.NewV7()), applications.SkillProfile{UserID: budi, Version: 1 << 40, SkillIDs: []uuid.UUID{e.ts}}); err != nil || changed {
		t.Fatalf("late skill profile = %v %v", changed, err)
	}
	if changed, err := apps.ApplyResumeAnalysis(t.Context(), uuid.Must(uuid.NewV7()), applications.ResumeAnalysis{UserID: budi, ResumeID: uuid.Must(uuid.NewV7()), AtsScore: 90, AnalyzedAt: late}); err != nil || changed {
		t.Fatalf("late analysis = %v %v", changed, err)
	}
	if _, err := apps.ApplySkillBadge(t.Context(), uuid.Must(uuid.NewV7()), applications.IssuedBadge{UserID: budi, SkillID: e.ts, BadgeID: uuid.Must(uuid.NewV7()), Score: 90, IssuedAt: late}); err != nil {
		t.Fatal(err)
	}
	var skills, badges string
	var ats *int32
	if err := e.pool.QueryRow(t.Context(), `SELECT skill_ids::text, skill_badges::text, ats_score FROM applicant_search_projection WHERE user_id = $1`, budi).Scan(&skills, &badges, &ats); err != nil {
		t.Fatal(err)
	}
	if skills != "[]" || badges != "[]" || ats != nil {
		t.Fatalf("tombstone refilled: skills %s badges %s ats %v", skills, badges, ats)
	}
}
