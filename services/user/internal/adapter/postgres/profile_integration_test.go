//go:build integration

package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/user/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile/profiletest"
	"github.com/Skirja/findme-jobfinding/services/user/internal/config"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/user/migrations"
	"github.com/Skirja/findme-jobfinding/services/user/seeds"
)

type env struct {
	dsn     string
	pool    *pgxpool.Pool
	store   *postgres.Store
	svc     *profile.Service
	objects *profiletest.Objects
	tickets *profiletest.Tickets
	parser  *profiletest.Parser
	// campuses is the Job campus directory (S10).
	campuses *profiletest.Campuses
	kicks    int
}

func newEnv(t *testing.T, tweak ...func(*profile.Config)) *env {
	t.Helper()
	pg := testkit.StartPostgres(t)
	pgDSN := pg.ServiceURL(config.Name)
	if err := service.Migrate(context.Background(), pgDSN, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(context.Background(), pgDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e := &env{dsn: pgDSN, pool: pool, store: postgres.NewStore(pool), objects: profiletest.NewObjects(),
		tickets: profiletest.NewTickets(), parser: &profiletest.Parser{}, campuses: profiletest.NewCampuses()}
	cfg := profile.DefaultConfig()
	for _, f := range tweak {
		f(&cfg)
	}
	e.svc = profile.New(cfg, profile.Deps{
		Store: e.store, Objects: e.objects, Tickets: e.tickets, Parser: e.parser, Campuses: e.campuses,
		Clock: time.Now, Kick: func() { e.kicks++ },
	})
	return e
}

func actor(id uuid.UUID, role domain.Role) profile.Actor {
	return profile.Actor{UserID: id, Role: role}
}

// register creates the profile the way the findme.user.registered.v1
// consumer does.
func (e *env) register(t *testing.T, role domain.Role, name string) profile.Actor {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	err := e.store.InTx(t.Context(), func(ctx context.Context, tx profile.Tx) error {
		return e.svc.OnUserRegistered(ctx, tx, profile.Registration{UserID: id, FullName: name, Role: role})
	})
	if err != nil {
		t.Fatal(err)
	}
	return actor(id, role)
}

// skill inserts a master skill once and returns its ID.
func (e *env) skill(t *testing.T, name, category string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := e.pool.QueryRow(t.Context(), `
		INSERT INTO user_profile.skills (name, category) VALUES ($1, $2)
		ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id`, name, category).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (e *env) events(t *testing.T, userID uuid.UUID) []json.RawMessage {
	t.Helper()
	rows, err := e.pool.Query(t.Context(), `
		SELECT payload->'data' FROM user_profile.outbox_events
		WHERE subject = 'findme.user.skill_profile_updated.v1' AND aggregate_id = $1 ORDER BY created_at, id`, userID)
	if err != nil {
		t.Fatal(err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	if err != nil {
		t.Fatal(err)
	}
	return out
}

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

func ptr[T any](v T) *T { return &v }

// completedKeys checks the items invariant of a view (FR-203: the weights
// sum to 100 and the completed weights to the score) and returns the keys
// of the completed items.
func completedKeys(t *testing.T, v profile.View) []domain.CompletenessKey {
	t.Helper()
	total, done := 0, 0
	var keys []domain.CompletenessKey
	for _, it := range v.CompletenessItems {
		total += it.Weight
		if it.Completed {
			done += it.Weight
			keys = append(keys, it.Key)
		}
	}
	if len(v.CompletenessItems) != 10 || total != 100 || done != v.Completeness {
		t.Fatalf("items %+v: %d items, weights %d, completed %d, completeness %d", v.CompletenessItems, len(v.CompletenessItems), total, done, v.Completeness)
	}
	return keys
}

func day(s string) time.Time {
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return d
}

// TC-USER-201, TC-USER-213, TC-USER-214: the registered consumer creates
// the profile once; the owner reads it and patches it (null clears a
// field; preferences and language are stored).
func TestTC_USER_201_ProfileLifecycle(t *testing.T) {
	e := newEnv(t)
	a := e.register(t, domain.RoleSeeker, "Budi Santoso")
	// A redelivered registration is a no-op.
	if err := e.store.InTx(t.Context(), func(ctx context.Context, tx profile.Tx) error {
		return e.svc.OnUserRegistered(ctx, tx, profile.Registration{UserID: a.UserID, FullName: "Other", Role: domain.RoleSeeker})
	}); err != nil {
		t.Fatal(err)
	}
	p, err := e.svc.GetMine(t.Context(), a)
	if err != nil {
		t.Fatal(err)
	}
	if p.FullName != "Budi Santoso" || p.Language != "id" || p.Completeness != 10 || p.AvatarURL != nil {
		t.Fatalf("new profile = %+v", p)
	}

	p, err = e.svc.UpdateMine(t.Context(), a, func(f *domain.ProfileFields) {
		f.Bio, f.Headline, f.Language = ptr("Hello"), ptr("CS Student"), "en"
		f.Preferences = domain.Preferences{EmploymentType: []string{"internship"}, SalaryMin: ptr(int64(5_000_000)),
			SalaryMax: ptr(int64(10_000_000)), Remote: ptr(true), Industries: []string{"technology"}}
		f.SocialLinks = domain.SocialLinks{GitHub: ptr("github.com/budi")}
	})
	if err != nil {
		t.Fatal(err)
	}
	if p.Language != "en" || p.Completeness != 30 || *p.Preferences.SalaryMax != 10_000_000 || *p.SocialLinks.GitHub != "github.com/budi" {
		t.Fatalf("updated = %+v", p)
	}
	// TC-USER-203: the update answers the items of the new score.
	if got := completedKeys(t, p); !slices.Equal(got, []domain.CompletenessKey{"full_name", "headline", "bio"}) {
		t.Fatalf("completed after update = %v", got)
	}
	p, err = e.svc.UpdateMine(t.Context(), a, func(f *domain.ProfileFields) { f.Bio = nil })
	if err != nil {
		t.Fatal(err)
	}
	if p.Bio != nil || p.Completeness != 20 || p.Headline == nil {
		t.Fatalf("after clearing bio = %+v", p)
	}

	_, err = e.svc.UpdateMine(t.Context(), a, func(f *domain.ProfileFields) {
		f.Preferences.SalaryMin, f.Preferences.SalaryMax = ptr(int64(9)), ptr(int64(1))
	})
	validationField(t, err, "preferences.salary_max", "salary_range")

	// Employer and campus accounts have a profile for the language preference.
	emp := e.register(t, domain.RoleEmployer, "HR")
	if _, err := e.svc.UpdateMine(t.Context(), emp, func(f *domain.ProfileFields) { f.Language = "en" }); err != nil {
		t.Fatalf("employer language: %v", err)
	}
	// Admins get no profile.
	adm := e.register(t, domain.RoleAdmin, "Admin")
	_, err = e.svc.GetMine(t.Context(), adm)
	mustErr(t, err, domain.ErrRoleNotAllowed)
	// The event may not have arrived yet.
	_, err = e.svc.GetMine(t.Context(), actor(uuid.Must(uuid.NewV7()), domain.RoleSeeker))
	mustErr(t, err, domain.ErrProfileNotFound)
}

func (e *env) presignAndUpload(t *testing.T, a profile.Actor, kind profile.UploadKind, ct string, data []byte) string {
	t.Helper()
	tk, err := e.svc.PresignUpload(t.Context(), a, kind, profile.UploadRequest{ContentType: ct, ContentLength: int64(len(data)), FileName: "file"})
	if err != nil {
		t.Fatal(err)
	}
	e.objects.Put(tk.ObjectKey, data)
	return tk.ObjectKey
}

var (
	pngBytes  = []byte("\x89PNG\r\n\x1a\nrest")
	pdfBytes  = []byte("%PDF-1.7\nresume")
	mp4Bytes  = []byte("\x00\x00\x00\x18ftypisom-rest")
	htmlBytes = []byte("<html><script>alert(1)</script>")
)

// TC-USER-202: avatar upload by presign + confirm: type and size are
// checked before signing; the stored bytes are checked on confirm; a key
// issued to another user is refused.
func TestTC_USER_202_AvatarUpload(t *testing.T) {
	e := newEnv(t)
	a := e.register(t, domain.RoleSeeker, "Budi")
	b := e.register(t, domain.RoleSeeker, "Siti")

	_, err := e.svc.PresignUpload(t.Context(), a, profile.UploadAvatar, profile.UploadRequest{ContentType: "image/gif", ContentLength: 10, FileName: "a.gif"})
	mustErr(t, err, domain.ErrInvalidFile)
	_, err = e.svc.PresignUpload(t.Context(), a, profile.UploadAvatar, profile.UploadRequest{ContentType: "image/png", ContentLength: 2<<20 + 1, FileName: "a.png"})
	mustErr(t, err, domain.ErrInvalidFile)

	key := e.presignAndUpload(t, a, profile.UploadAvatar, "image/png", pngBytes)
	_, err = e.svc.ConfirmAvatar(t.Context(), b, key)
	mustErr(t, err, domain.ErrUploadNotFound)

	key = e.presignAndUpload(t, a, profile.UploadAvatar, "image/png", pngBytes)
	res, err := e.svc.ConfirmAvatar(t.Context(), a, key)
	if err != nil {
		t.Fatal(err)
	}
	if res.URL == "" || res.Completeness != 20 {
		t.Fatalf("confirm = %+v", res)
	}
	// A ticket is single use.
	_, err = e.svc.ConfirmAvatar(t.Context(), a, key)
	mustErr(t, err, domain.ErrUploadNotFound)

	// Spoofed bytes: rejected and the object is deleted.
	spoof := e.presignAndUpload(t, a, profile.UploadAvatar, "image/png", htmlBytes)
	_, err = e.svc.ConfirmAvatar(t.Context(), a, spoof)
	mustErr(t, err, domain.ErrInvalidFile)
	if e.objects.Has(spoof) {
		t.Fatal("a rejected upload must be deleted")
	}
	// The confirmed avatar was moved off its staging key.
	first, err := e.svc.GetMine(t.Context(), a)
	if err != nil || first.AvatarKey == nil || strings.HasPrefix(*first.AvatarKey, profile.StagingPrefix) ||
		!e.objects.Has(*first.AvatarKey) || e.objects.Has(key) {
		t.Fatalf("avatar key = %v (%v)", first.AvatarKey, err)
	}
	// Replacing the avatar deletes the previous object.
	next := e.presignAndUpload(t, a, profile.UploadAvatar, "image/png", pngBytes)
	if _, err := e.svc.ConfirmAvatar(t.Context(), a, next); err != nil {
		t.Fatal(err)
	}
	if e.objects.Has(*first.AvatarKey) {
		t.Fatal("the replaced avatar must be deleted")
	}

	// A transient storage error keeps the upload and its ticket: the
	// client can confirm again.
	again := e.presignAndUpload(t, a, profile.UploadAvatar, "image/png", pngBytes)
	e.objects.Fail(errors.New("garage: 503"))
	if _, err := e.svc.ConfirmAvatar(t.Context(), a, again); err == nil || errors.Is(err, domain.ErrInvalidFile) {
		t.Fatalf("transient error = %v, want a non-INVALID_FILE error", err)
	}
	e.objects.Fail(nil)
	if !e.objects.Has(again) {
		t.Fatal("a transient error must not delete the upload")
	}
	if _, err := e.svc.ConfirmAvatar(t.Context(), a, again); err != nil {
		t.Fatalf("confirm after a transient error: %v", err)
	}
}

// TC-USER-204, TC-USER-205, TC-USER-210, TC-USER-203: educations,
// experiences and portfolios are seeker-only, scoped to the owner (another
// seeker's record is not found), capped, and update the completeness.
func TestTC_USER_204_ChildCRUDAndIDOR(t *testing.T) {
	e := newEnv(t)
	a := e.register(t, domain.RoleSeeker, "Budi")
	b := e.register(t, domain.RoleSeeker, "Siti")
	emp := e.register(t, domain.RoleEmployer, "HR")
	ctx := t.Context()

	edu, err := e.svc.CreateEducation(ctx, a, domain.EducationFields{Institution: "UI", Degree: "S1", StartDate: day("2023-08-01"), IsCurrent: true})
	if err != nil {
		t.Fatal(err)
	}
	p, _ := e.svc.GetMine(ctx, a)
	if p.Completeness != 25 {
		t.Fatalf("completeness after education = %d", p.Completeness)
	}
	if got := completedKeys(t, p); !slices.Equal(got, []domain.CompletenessKey{"full_name", "education"}) {
		t.Fatalf("completed after education = %v", got)
	}
	_, err = e.svc.CreateEducation(ctx, emp, domain.EducationFields{Institution: "UI", Degree: "S1", StartDate: day("2023-08-01"), IsCurrent: true})
	mustErr(t, err, domain.ErrRoleNotAllowed)
	_, err = e.svc.UpdateEducation(ctx, b, edu.ID, func(f *domain.EducationFields) { f.Institution = "hacked" })
	mustErr(t, err, domain.ErrNotFound)
	mustErr(t, e.svc.DeleteEducation(ctx, b, edu.ID), domain.ErrNotFound)
	_, err = e.svc.UpdateEducation(ctx, a, edu.ID, func(f *domain.EducationFields) { f.IsCurrent = false })
	validationField(t, err, "end_date", "required")
	edu, err = e.svc.UpdateEducation(ctx, a, edu.ID, func(f *domain.EducationFields) { f.GPA = ptr("3.80") })
	if err != nil || *edu.GPA != "3.80" {
		t.Fatalf("update education: %+v %v", edu, err)
	}

	exp, err := e.svc.CreateExperience(ctx, a, domain.ExperienceFields{CompanyName: "Tokopedia", Position: "Intern", EmploymentType: "internship",
		StartDate: day("2025-06-01"), EndDate: ptr(day("2025-08-31")), Achievements: []string{"Shipped"}})
	if err != nil {
		t.Fatal(err)
	}
	mustErr(t, e.svc.DeleteExperience(ctx, b, exp.ID), domain.ErrNotFound)
	list, err := e.svc.ListExperiences(ctx, b)
	if err != nil || len(list) != 0 {
		t.Fatalf("b sees %d experiences (%v)", len(list), err)
	}

	port, err := e.svc.CreatePortfolio(ctx, a, domain.PortfolioFields{Title: "Site", URL: "https://budi.dev", Type: "website"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.UpdatePortfolio(ctx, b, port.ID, func(f *domain.PortfolioFields) { f.Title = "x" })
	mustErr(t, err, domain.ErrNotFound)

	p, _ = e.svc.GetMine(ctx, a)
	if p.Completeness != 35 {
		t.Fatalf("completeness = %d, want 35", p.Completeness)
	}
	if err := e.svc.DeleteEducation(ctx, a, edu.ID); err != nil {
		t.Fatal(err)
	}
	p, _ = e.svc.GetMine(ctx, a)
	if p.Completeness != 20 {
		t.Fatalf("completeness after delete = %d, want 20", p.Completeness)
	}

	// At most MaxItems portfolios.
	for i := 1; i < profile.DefaultConfig().MaxItems; i++ {
		if _, err := e.svc.CreatePortfolio(ctx, a, domain.PortfolioFields{Title: fmt.Sprint(i), URL: "https://budi.dev", Type: "other"}); err != nil {
			t.Fatal(err)
		}
	}
	_, err = e.svc.CreatePortfolio(ctx, a, domain.PortfolioFields{Title: "over", URL: "https://budi.dev", Type: "other"})
	mustErr(t, err, domain.ErrLimitReached)
}

type skillEvent struct {
	UserID           uuid.UUID   `json:"user_id"`
	ProfileVersion   int64       `json:"profile_version"`
	SkillIDs         []uuid.UUID `json:"skill_ids"`
	VerifiedSkillIDs []uuid.UUID `json:"verified_skill_ids"`
}

func (e *env) lastSkillEvent(t *testing.T, userID uuid.UUID, n int) skillEvent {
	t.Helper()
	evs := e.events(t, userID)
	if len(evs) != n {
		t.Fatalf("%d skill events, want %d", len(evs), n)
	}
	var ev skillEvent
	if err := json.Unmarshal(evs[n-1], &ev); err != nil {
		t.Fatal(err)
	}
	return ev
}

// TC-USER-206: the skills master is searchable by prefix and similarity,
// filterable by category and paginated.
func TestTC_USER_206_SearchSkills(t *testing.T) {
	e := newEnv(t)
	e.skill(t, "JavaScript", "technical")
	e.skill(t, "Java", "technical")
	e.skill(t, "Public Speaking", "soft")
	ctx := t.Context()

	got, total, err := e.svc.SearchSkills(ctx, profile.SkillQuery{Q: "java", Page: 1, PerPage: 20})
	if err != nil {
		t.Fatal(err)
	}
	names := func(s []profile.SkillView) []string {
		var out []string
		for _, v := range s {
			out = append(out, v.Name)
		}
		return out
	}
	if total < 2 || !slices.Contains(names(got), "Java") || !slices.Contains(names(got), "JavaScript") || names(got)[0] != "Java" {
		t.Fatalf("search java = %v (total %d)", names(got), total)
	}
	got, _, err = e.svc.SearchSkills(ctx, profile.SkillQuery{Q: "javscript", Page: 1, PerPage: 20})
	if err != nil || !slices.Contains(names(got), "JavaScript") {
		t.Fatalf("typo search = %v %v", names(got), err)
	}
	got, _, err = e.svc.SearchSkills(ctx, profile.SkillQuery{Category: "soft", Page: 1, PerPage: 20})
	if err != nil || slices.Contains(names(got), "Java") || !slices.Contains(names(got), "Public Speaking") {
		t.Fatalf("category = %v %v", names(got), err)
	}
	// LIKE wildcards in the query are literal.
	e.skill(t, "C#", "technical")
	for _, q := range []string{"%", "_"} {
		got, _, err = e.svc.SearchSkills(ctx, profile.SkillQuery{Q: q, Page: 1, PerPage: 20})
		if err != nil || len(got) != 0 {
			t.Fatalf("wildcard %q matched %v %v", q, names(got), err)
		}
	}
	got, _, err = e.svc.SearchSkills(ctx, profile.SkillQuery{Q: "c#", Page: 1, PerPage: 20})
	if err != nil || len(got) == 0 || got[0].Name != "C#" {
		t.Fatalf("c# = %v %v", names(got), err)
	}
	got, total, err = e.svc.SearchSkills(ctx, profile.SkillQuery{Page: 2, PerPage: 1})
	if err != nil || len(got) != 1 || total < 3 {
		t.Fatalf("page 2 = %v total %d %v", names(got), total, err)
	}
}

// TC-USER-207: add, change and remove skills with a level; a duplicate is
// a conflict; every change publishes findme.user.skill_profile_updated.v1
// with the full skill set and an increasing profile_version.
func TestTC_USER_207_UserSkills(t *testing.T) {
	e := newEnv(t)
	a := e.register(t, domain.RoleSeeker, "Budi")
	b := e.register(t, domain.RoleSeeker, "Siti")
	goID := e.skill(t, "Go", "technical")
	jsID := e.skill(t, "JavaScript", "technical")
	ctx := t.Context()

	us, err := e.svc.AddUserSkill(ctx, a, goID, "beginner")
	if err != nil {
		t.Fatal(err)
	}
	if us.Name != "Go" || us.Level != "beginner" || us.Verified {
		t.Fatalf("added = %+v", us)
	}
	ev := e.lastSkillEvent(t, a.UserID, 1)
	if ev.ProfileVersion != 1 || !slices.Equal(ev.SkillIDs, []uuid.UUID{goID}) || len(ev.VerifiedSkillIDs) != 0 {
		t.Fatalf("event 1 = %+v", ev)
	}
	_, err = e.svc.AddUserSkill(ctx, a, goID, "expert")
	mustErr(t, err, domain.ErrDuplicate)
	_, err = e.svc.AddUserSkill(ctx, a, uuid.Must(uuid.NewV7()), "expert")
	validationField(t, err, "skill_id", "not_found")
	_, err = e.svc.AddUserSkill(ctx, a, jsID, "guru")
	validationField(t, err, "level", "invalid_value")

	js, err := e.svc.AddUserSkill(ctx, a, jsID, "intermediate")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.UpdateUserSkill(ctx, a, js.ID, "advanced"); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.UpdateUserSkill(ctx, b, js.ID, "expert")
	mustErr(t, err, domain.ErrNotFound)
	mustErr(t, e.svc.DeleteUserSkill(ctx, b, js.ID), domain.ErrNotFound)
	ev = e.lastSkillEvent(t, a.UserID, 3)
	if ev.ProfileVersion != 3 || len(ev.SkillIDs) != 2 {
		t.Fatalf("event 3 = %+v", ev)
	}
	if err := e.svc.DeleteUserSkill(ctx, a, us.ID); err != nil {
		t.Fatal(err)
	}
	ev = e.lastSkillEvent(t, a.UserID, 4)
	if ev.ProfileVersion != 4 || !slices.Equal(ev.SkillIDs, []uuid.UUID{jsID}) {
		t.Fatalf("event 4 = %+v", ev)
	}
	// The full outbox row is a valid CloudEvent with a schema-valid payload.
	var raw []byte
	if err := e.pool.QueryRow(ctx, `SELECT payload FROM user_profile.outbox_events WHERE aggregate_id = $1 ORDER BY created_at DESC LIMIT 1`, a.UserID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	eventschema.RequireValidEvent(t, raw)
}

func (e *env) uploadResume(t *testing.T, a profile.Actor, primary bool) profile.ResumeView {
	t.Helper()
	key := e.presignAndUpload(t, a, profile.UploadResume, "application/pdf", pdfBytes)
	r, err := e.svc.ConfirmResume(t.Context(), a, key, "cv.pdf", primary)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TC-USER-208: a confirmed resume is stored as pending and parsed in the
// background; a successful parse applies skills, experience and education
// in one transaction; a failed parse keeps the file and changes nothing in
// the profile; only a failed parse can be retried.
func TestTC_USER_208_ResumeParse(t *testing.T) {
	e := newEnv(t)
	a := e.register(t, domain.RoleSeeker, "Budi")
	goID := e.skill(t, "Go", "technical")
	e.skill(t, "Svelte", "technical")
	ctx := t.Context()

	// Wrong bytes: rejected, nothing stored.
	spoof := e.presignAndUpload(t, a, profile.UploadResume, "application/pdf", htmlBytes)
	_, err := e.svc.ConfirmResume(ctx, a, spoof, "cv.pdf", false)
	mustErr(t, err, domain.ErrInvalidFile)
	if list, _ := e.svc.ListResumes(ctx, a); len(list) != 0 {
		t.Fatal("an invalid file must not be stored")
	}

	e.parser.Set(domain.ParsedResume{}, &domain.ParseError{Code: domain.ParseErrNoText})
	r := e.uploadResume(t, a, false)
	if r.ParseStatus != domain.ParsePending || e.kicks == 0 || !r.IsPrimary || r.SHA256 == "" {
		t.Fatalf("confirmed = %+v kicks %d", r, e.kicks)
	}
	before, _ := e.svc.GetMine(ctx, a)
	worked, err := e.svc.ParseNext(ctx)
	if err != nil || !worked {
		t.Fatalf("ParseNext = %v %v", worked, err)
	}
	list, _ := e.svc.ListResumes(ctx, a)
	if list[0].ParseStatus != domain.ParseFailed || list[0].ParseErrorCode == nil || *list[0].ParseErrorCode != domain.ParseErrNoText || list[0].ParsedData != nil {
		t.Fatalf("failed parse = %+v", list[0])
	}
	after, _ := e.svc.GetMine(ctx, a)
	if after.UpdatedAt != before.UpdatedAt || after.Completeness != before.Completeness {
		t.Fatal("a failed parse must not touch the profile")
	}
	if skills, _ := e.svc.ListUserSkills(ctx, a); len(skills) != 0 {
		t.Fatal("a failed parse must not add skills")
	}
	if worked, _ := e.svc.ParseNext(ctx); worked {
		t.Fatal("nothing should be pending")
	}

	// Retry with a working parser.
	e.parser.Set(domain.ParsedResume{
		Name: ptr("Budi"), Email: ptr("budi@example.com"), Skills: []string{"go", "Svelte", "Cobol"},
		Experience: []domain.ParsedExperience{
			{CompanyName: "Tokopedia", Position: "Intern", StartDate: ptr(day("2025-06-01")), EndDate: ptr(day("2025-08-31"))},
			{CompanyName: "No dates", Position: "Skipped"},
		},
		Education: []domain.ParsedEducation{{Institution: "Universitas Indonesia", Degree: ptr("S1"), StartDate: ptr(day("2023-01-01"))}},
	}, nil)
	rr, err := e.svc.RetryParse(ctx, a, r.ID)
	if err != nil || rr.ParseStatus != domain.ParsePending {
		t.Fatalf("retry = %+v %v", rr, err)
	}
	if worked, err := e.svc.ParseNext(ctx); err != nil || !worked {
		t.Fatalf("ParseNext = %v %v", worked, err)
	}
	list, _ = e.svc.ListResumes(ctx, a)
	if list[0].ParseStatus != domain.ParseParsed || list[0].ParsedData == nil || list[0].ParseErrorCode != nil {
		t.Fatalf("parsed = %+v", list[0])
	}
	skills, _ := e.svc.ListUserSkills(ctx, a)
	if len(skills) != 2 || skills[0].Level != "beginner" {
		t.Fatalf("skills from resume = %+v", skills)
	}
	if exps, _ := e.svc.ListExperiences(ctx, a); len(exps) != 1 || exps[0].CompanyName != "Tokopedia" {
		t.Fatalf("experiences from resume = %+v", exps)
	}
	if edus, _ := e.svc.ListEducations(ctx, a); len(edus) != 1 || edus[0].Degree != "S1" || !edus[0].IsCurrent {
		t.Fatalf("educations from resume = %+v", edus)
	}
	ev := e.lastSkillEvent(t, a.UserID, 1)
	if !slices.Contains(ev.SkillIDs, goID) {
		t.Fatalf("parse event = %+v", ev)
	}
	_, err = e.svc.RetryParse(ctx, a, r.ID)
	mustErr(t, err, domain.ErrParseNotRetryable)

	// Parsing the same data again adds no duplicates.
	r2 := e.uploadResume(t, a, false)
	if _, err := e.svc.ParseNext(ctx); err != nil {
		t.Fatal(err)
	}
	if exps, _ := e.svc.ListExperiences(ctx, a); len(exps) != 1 {
		t.Fatalf("duplicate experience from a second parse: %d", len(exps))
	}
	// A file that cannot be read from storage fails the parse instead of
	// staying pending forever; it can be retried.
	r4 := e.uploadResume(t, a, false)
	e.objects.Remove(r4.ObjectKey)
	if _, err := e.svc.ParseNext(ctx); err != nil {
		t.Fatal(err)
	}
	if got := resumeByID(t, e, a, r4.ID); got.ParseStatus != domain.ParseFailed || got.ParseErrorCode == nil ||
		*got.ParseErrorCode != domain.ParseErrStorage {
		t.Fatalf("missing object parse = %+v", got)
	}
	if _, err := e.svc.RetryParse(ctx, a, r4.ID); err != nil {
		t.Fatalf("retry after storage failure: %v", err)
	}
	if err := e.svc.DeleteResume(ctx, a, r4.ID); err != nil {
		t.Fatal(err)
	}

	// A resume deleted before its parse is skipped.
	r3 := e.uploadResume(t, a, false)
	if err := e.svc.DeleteResume(ctx, a, r3.ID); err != nil {
		t.Fatal(err)
	}
	for {
		worked, err := e.svc.ParseNext(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !worked {
			break
		}
	}
	_ = r2
}

func resumeByID(t *testing.T, e *env, a profile.Actor, id uuid.UUID) profile.ResumeView {
	t.Helper()
	list, err := e.svc.ListResumes(t.Context(), a)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range list {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("resume %s not listed", id)
	return profile.ResumeView{}
}

// TC-USER-208: a parse that hangs fails with TIMEOUT and the worker moves
// on; nothing is written to the profile.
func TestTC_USER_208_ParseTimeout(t *testing.T) {
	e := newEnv(t, func(c *profile.Config) { c.ParseTimeout = 200 * time.Millisecond })
	a := e.register(t, domain.RoleSeeker, "Budi")
	release := e.parser.Hang()
	defer release()
	r := e.uploadResume(t, a, false)
	before, _ := e.svc.GetMine(t.Context(), a)
	start := time.Now()
	if worked, err := e.svc.ParseNext(t.Context()); err != nil || !worked {
		t.Fatalf("ParseNext = %v %v", worked, err)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("ParseNext waited for the hung parser")
	}
	got := resumeByID(t, e, a, r.ID)
	if got.ParseStatus != domain.ParseFailed || got.ParseErrorCode == nil || *got.ParseErrorCode != domain.ParseErrTimeout {
		t.Fatalf("timed-out parse = %+v", got)
	}
	after, _ := e.svc.GetMine(t.Context(), a)
	if after.UpdatedAt != before.UpdatedAt {
		t.Fatal("a timed-out parse must not touch the profile")
	}
}

// TC-USER-209: the first resume is primary; exactly one primary exists;
// deleting the primary promotes the newest remaining resume.
func TestTC_USER_209_PrimaryResume(t *testing.T) {
	e := newEnv(t)
	a := e.register(t, domain.RoleSeeker, "Budi")
	b := e.register(t, domain.RoleSeeker, "Siti")
	ctx := t.Context()

	r1 := e.uploadResume(t, a, false)
	r2 := e.uploadResume(t, a, false)
	r3 := e.uploadResume(t, a, true)
	primaries := func() []uuid.UUID {
		list, err := e.svc.ListResumes(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		var out []uuid.UUID
		for _, r := range list {
			if r.IsPrimary {
				out = append(out, r.ID)
			}
		}
		return out
	}
	if !r1.IsPrimary || r2.IsPrimary || !slices.Equal(primaries(), []uuid.UUID{r3.ID}) {
		t.Fatalf("primaries = %v", primaries())
	}
	_, err := e.svc.SetPrimaryResume(ctx, b, r1.ID)
	mustErr(t, err, domain.ErrNotFound)

	// Concurrent switches leave exactly one primary.
	var wg sync.WaitGroup
	for _, id := range []uuid.UUID{r1.ID, r2.ID, r1.ID, r2.ID} {
		wg.Go(func() {
			if _, err := e.svc.SetPrimaryResume(context.Background(), a, id); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if p := primaries(); len(p) != 1 {
		t.Fatalf("primaries after race = %v", p)
	}

	if _, err := e.svc.SetPrimaryResume(ctx, a, r1.ID); err != nil {
		t.Fatal(err)
	}
	mustErr(t, e.svc.DeleteResume(ctx, b, r1.ID), domain.ErrNotFound)
	if err := e.svc.DeleteResume(ctx, a, r1.ID); err != nil {
		t.Fatal(err)
	}
	if p := primaries(); !slices.Equal(p, []uuid.UUID{r3.ID}) {
		t.Fatalf("promoted = %v, want newest %v", p, r3.ID)
	}

	// gRPC read for Job: owner-checked, primary or explicit.
	f, err := e.svc.ResumeForService(ctx, a.UserID, uuid.Nil, true)
	if err != nil || f.ID != r3.ID || f.ContentType != "application/pdf" || f.SHA256 == "" ||
		!strings.HasPrefix(f.DownloadURL, "http://garage.internal/") {
		t.Fatalf("primary for service = %+v %v (the URL must be signed for the services' endpoint)", f, err)
	}
	_, err = e.svc.ResumeForService(ctx, b.UserID, uuid.Nil, true)
	mustErr(t, err, domain.ErrNoPrimaryResume)
	_, err = e.svc.ResumeForService(ctx, b.UserID, r2.ID, false)
	mustErr(t, err, domain.ErrNotFound)
	_, err = e.svc.ResumeForService(ctx, a.UserID, r1.ID, false)
	mustErr(t, err, domain.ErrNotFound)
}

// TC-USER-211: video CVs: type, 60-second limit, cap and owner scope.
func TestTC_USER_211_VideoCv(t *testing.T) {
	e := newEnv(t)
	a := e.register(t, domain.RoleSeeker, "Budi")
	b := e.register(t, domain.RoleSeeker, "Siti")
	ctx := t.Context()

	_, err := e.svc.PresignUpload(ctx, a, profile.UploadVideo, profile.UploadRequest{ContentType: "video/quicktime", ContentLength: 10, FileName: "a.mov"})
	mustErr(t, err, domain.ErrInvalidFile)
	key := e.presignAndUpload(t, a, profile.UploadVideo, "video/mp4", mp4Bytes)
	_, err = e.svc.ConfirmVideoCv(ctx, a, key, 61)
	validationField(t, err, "duration_seconds", "out_of_range")
	v, err := e.svc.ConfirmVideoCv(ctx, a, key, 45)
	if err != nil || v.DurationSeconds != 45 || v.FileType != "mp4" || v.URL == "" {
		t.Fatalf("video = %+v %v", v, err)
	}
	mustErr(t, e.svc.DeleteVideoCv(ctx, b, v.ID), domain.ErrNotFound)
	for range profile.DefaultConfig().MaxVideoCvs - 1 {
		k := e.presignAndUpload(t, a, profile.UploadVideo, "video/mp4", mp4Bytes)
		if _, err := e.svc.ConfirmVideoCv(ctx, a, k, 30); err != nil {
			t.Fatal(err)
		}
	}
	k := e.presignAndUpload(t, a, profile.UploadVideo, "video/mp4", mp4Bytes)
	_, err = e.svc.ConfirmVideoCv(ctx, a, k, 30)
	mustErr(t, err, domain.ErrLimitReached)
	if err := e.svc.DeleteVideoCv(ctx, a, v.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := e.svc.ListVideoCvs(ctx, a); len(list) != profile.DefaultConfig().MaxVideoCvs-1 {
		t.Fatalf("videos = %d", len(list))
	}
}

// TC-USER-212: the seeker profile read is for employer, campus and admin
// readers only, covers seekers only and carries no contact data.
func TestTC_USER_212_PublicProfile(t *testing.T) {
	e := newEnv(t)
	a := e.register(t, domain.RoleSeeker, "Budi")
	b := e.register(t, domain.RoleSeeker, "Siti")
	emp := e.register(t, domain.RoleEmployer, "HR")
	campus := e.register(t, domain.RoleCampus, "Kampus")
	admin := actor(uuid.Must(uuid.NewV7()), domain.RoleAdmin)
	ctx := t.Context()
	goID := e.skill(t, "Go", "technical")
	if _, err := e.svc.AddUserSkill(ctx, a, goID, "advanced"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.UpdateMine(ctx, a, func(f *domain.ProfileFields) { f.Phone = ptr("+628123456789"); f.Headline = ptr("CS") }); err != nil {
		t.Fatal(err)
	}

	for _, reader := range []profile.Actor{emp, campus, admin} {
		v, err := e.svc.PublicProfile(ctx, reader, a.UserID)
		if err != nil {
			t.Fatalf("%s read: %v", reader.Role, err)
		}
		if v.FullName != "Budi" || len(v.Skills) != 1 || v.Skills[0].Name != "Go" || *v.Headline != "CS" {
			t.Fatalf("%s view = %+v", reader.Role, v)
		}
	}
	_, err := e.svc.PublicProfile(ctx, b, a.UserID)
	mustErr(t, err, domain.ErrRoleNotAllowed)
	_, err = e.svc.PublicProfile(ctx, a, a.UserID)
	mustErr(t, err, domain.ErrRoleNotAllowed)
	_, err = e.svc.PublicProfile(ctx, emp, campus.UserID)
	mustErr(t, err, domain.ErrNotFound)
	_, err = e.svc.PublicProfile(ctx, emp, uuid.Must(uuid.NewV7()))
	mustErr(t, err, domain.ErrNotFound)

	// gRPC read for Job and AI.
	sp, err := e.svc.ProfileForService(ctx, a.UserID)
	if err != nil || sp.FullName != "Budi" || len(sp.Skills) != 1 || sp.ProfileVersion != 1 {
		t.Fatalf("profile for service = %+v %v", sp, err)
	}
	_, err = e.svc.ProfileForService(ctx, emp.UserID)
	mustErr(t, err, domain.ErrNotFound)
}

// The S2 migration has a working Down section: up, down to the F2
// baseline, and up again.
func TestUserProfileMigrationDownUp(t *testing.T) {
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	ctx := context.Background()
	for _, step := range []string{"up", "down", "up"} {
		if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, step, io.Discard); err != nil {
			t.Fatalf("migrate %s: %v", step, err)
		}
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema = 'user_profile' AND table_name IN
		('profiles','educations','experiences','skills','user_skills','resumes','portfolios','video_cvs')`).Scan(&n); err != nil || n != 8 {
		t.Fatalf("tables after down/up = %d %v", n, err)
	}
}

// The S2 seed runs twice without errors, loads the skills master and a
// demo seeker whose stored completeness matches the domain formula.
func TestS2SeedIdempotent(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for range 2 {
		if err := service.Seed(ctx, e.dsn, seeds.FS, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	var skills int
	if err := e.pool.QueryRow(ctx, `SELECT count(*) FROM user_profile.skills`).Scan(&skills); err != nil || skills < 100 {
		t.Fatalf("skills = %d %v", skills, err)
	}
	// S13: the skills of the demo jobs have stable ids (ADR-0025).
	var svelte string
	if err := e.pool.QueryRow(ctx, `SELECT id::text FROM user_profile.skills WHERE name = 'Svelte'`).Scan(&svelte); err != nil ||
		svelte != "01990000-0000-7000-8000-000000001310" {
		t.Fatalf("Svelte id = %q %v", svelte, err)
	}
	demo := profile.Actor{UserID: uuid.MustParse("01990000-0000-7000-8000-000000000001"), Role: domain.RoleSeeker}
	p, err := e.svc.GetMine(ctx, demo)
	if err != nil {
		t.Fatal(err)
	}
	c, err := e.svc.ListUserSkills(ctx, demo)
	if err != nil || len(c) != 4 {
		t.Fatalf("demo skills = %d %v", len(c), err)
	}
	want := domain.Completeness(p.Profile, domain.Counts{Educations: 1, Experiences: 1, Skills: len(c)})
	if p.Completeness != want {
		t.Fatalf("seeded completeness = %d, formula gives %d", p.Completeness, want)
	}
}

// The S16 seed opts the demo seeker into the talent pool once; an opt-out
// (stored as no talent_pool key) survives a re-seed (ADR-0028).
func TestS16SeedKeepsOptOut(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	optedIn := func() bool {
		t.Helper()
		var in bool
		if err := e.pool.QueryRow(ctx, `SELECT coalesce((preferences->>'talent_pool')::boolean, false) FROM user_profile.profiles
			WHERE user_id = '01990000-0000-7000-8000-000000000001'`).Scan(&in); err != nil {
			t.Fatal(err)
		}
		return in
	}
	if err := service.Seed(ctx, e.dsn, seeds.FS, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !optedIn() {
		t.Fatal("demo seeker not opted in by the first seed")
	}
	if _, err := e.pool.Exec(ctx, `UPDATE user_profile.profiles SET preferences = preferences - 'talent_pool'
		WHERE user_id = '01990000-0000-7000-8000-000000000001'`); err != nil {
		t.Fatal(err)
	}
	if err := service.Seed(ctx, e.dsn, seeds.FS, io.Discard); err != nil {
		t.Fatal(err)
	}
	if optedIn() {
		t.Fatal("a re-seed opted the demo seeker back in")
	}
}
