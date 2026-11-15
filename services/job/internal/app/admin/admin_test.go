package admin_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization/organizationtest"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// memStore is an in-memory admin.Store; a failed fn discards its writes.
type memStore struct {
	mu     sync.Mutex
	orgs   map[uuid.UUID]domain.Organization
	jobs   map[uuid.UUID]admin.Job
	events []outbox.Event
	stats  admin.Stats
	from   time.Time
	to     time.Time
}

func newMem() *memStore {
	return &memStore{orgs: map[uuid.UUID]domain.Organization{}, jobs: map[uuid.UUID]admin.Job{}}
}

func (m *memStore) InTx(ctx context.Context, fn func(ctx context.Context, tx admin.Tx) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	t := &memTx{m: m, orgs: map[uuid.UUID]domain.Organization{}, jobs: map[uuid.UUID]admin.Job{}}
	if err := fn(ctx, t); err != nil {
		return err
	}
	for id, o := range t.orgs {
		m.orgs[id] = o
	}
	for id, j := range t.jobs {
		m.jobs[id] = j
	}
	m.events = append(m.events, t.events...)
	return nil
}

type memTx struct {
	m      *memStore
	orgs   map[uuid.UUID]domain.Organization
	jobs   map[uuid.UUID]admin.Job
	events []outbox.Event
}

func (t *memTx) ListOrganizations(_ context.Context, f admin.OrgFilter, p admin.Page) ([]domain.Organization, int64, error) {
	var all []domain.Organization
	for _, o := range t.m.orgs {
		if (f.Status == nil || o.VerificationStatus == *f.Status) && (f.Type == nil || o.Type == *f.Type) {
			all = append(all, o)
		}
	}
	slices.SortFunc(all, func(a, b domain.Organization) int { return a.UpdatedAt.Compare(b.UpdatedAt) })
	total := int64(len(all))
	if p.Offset >= len(all) {
		return nil, total, nil
	}
	return all[p.Offset:min(len(all), p.Offset+p.Limit)], total, nil
}

func (t *memTx) LockOrganization(_ context.Context, id uuid.UUID) (domain.Organization, error) {
	o, ok := t.m.orgs[id]
	if !ok {
		return domain.Organization{}, domain.ErrNotFound
	}
	return o, nil
}

func (t *memTx) SetVerification(_ context.Context, o domain.Organization, at time.Time) error {
	o.UpdatedAt = at
	t.orgs[o.ID] = o
	return nil
}

func (t *memTx) ListJobs(_ context.Context, f admin.JobFilter, p admin.Page) ([]admin.Job, int64, error) {
	var all []admin.Job
	for _, j := range t.m.jobs {
		if (f.Moderation == nil || j.Moderation == *f.Moderation) && (f.OrganizationID == nil || j.OrganizationID == *f.OrganizationID) {
			all = append(all, j)
		}
	}
	slices.SortFunc(all, func(a, b admin.Job) int { return b.CreatedAt.Compare(a.CreatedAt) })
	total := int64(len(all))
	if p.Offset >= len(all) {
		return nil, total, nil
	}
	return all[p.Offset:min(len(all), p.Offset+p.Limit)], total, nil
}

func (t *memTx) LockJob(_ context.Context, id uuid.UUID) (admin.Job, error) {
	j, ok := t.m.jobs[id]
	if !ok {
		return admin.Job{}, domain.ErrNotFound
	}
	return j, nil
}

func (t *memTx) SetModeration(_ context.Context, j admin.Job) error {
	t.jobs[j.ID] = j
	return nil
}

func (t *memTx) Stats(_ context.Context, from, to time.Time) (admin.Stats, error) {
	t.m.from, t.m.to = from, to
	return t.m.stats, nil
}

func (t *memTx) AddEvent(_ context.Context, e outbox.Event) error {
	t.events = append(t.events, e)
	return nil
}

var (
	now      = time.Date(2026, 11, 13, 9, 30, 0, 0, time.UTC)
	adminAct = admin.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleAdmin}
)

func newSvc(m *memStore) *admin.Service {
	return admin.New(admin.Deps{Store: m, Media: organizationtest.NewObjects(), Clock: func() time.Time { return now }})
}

func ptr[T any](v T) *T { return &v }

func addOrg(m *memStore, t domain.OrgType, st domain.VerificationStatus, updated time.Time) domain.Organization {
	o := domain.Organization{
		ID: uuid.Must(uuid.NewV7()), OwnerUserID: uuid.Must(uuid.NewV7()), Type: t, Name: "Org " + string(t), Slug: uuid.NewString(),
		Photos: []domain.Photo{}, Benefits: []string{}, VerificationStatus: st, CreatedAt: updated, UpdatedAt: updated,
	}
	m.orgs[o.ID] = o
	return o
}

func addJob(m *memStore, mod domain.Moderation, created time.Time) admin.Job {
	j := admin.Job{
		ID: uuid.Must(uuid.NewV7()), OrganizationID: uuid.Must(uuid.NewV7()), OrganizationName: "Tech Startup",
		OwnerUserID: uuid.Must(uuid.NewV7()), Title: "Frontend Intern", Slug: uuid.NewString(),
		Status: domain.JobActive, Moderation: mod, EmploymentType: domain.EmploymentInternship, CreatedAt: created,
	}
	m.jobs[j.ID] = j
	return j
}

func isValidation(err error, field string) bool {
	var v *domain.ValidationError
	return errors.As(err, &v) && len(v.Fields) == 1 && v.Fields[0].Field == field
}

// TC-ADMIN-708: the page token is a decimal offset and the page size is
// capped at 100; anything else is malformed.
func TestTC_ADMIN_708_ParsePage(t *testing.T) {
	cases := []struct {
		token string
		size  int32
		want  admin.Page
		ok    bool
	}{
		{"", 0, admin.Page{Offset: 0, Limit: admin.DefaultPageSize}, true},
		{"0", 10, admin.Page{Offset: 0, Limit: 10}, true},
		{"40", 20, admin.Page{Offset: 40, Limit: 20}, true},
		{"", 500, admin.Page{Offset: 0, Limit: admin.MaxPageSize}, true},
		{"-1", 10, admin.Page{}, false},
		{"abc", 10, admin.Page{}, false},
		{"1.5", 10, admin.Page{}, false},
		{"", -1, admin.Page{}, false},
	}
	for _, c := range cases {
		got, err := admin.ParsePage(c.token, c.size)
		if c.ok && (err != nil || got != c.want) {
			t.Errorf("ParsePage(%q, %d) = %v, %v; want %v", c.token, c.size, got, err, c.want)
		}
		if !c.ok && !isValidation(err, "page_token") && !isValidation(err, "page_size") {
			t.Errorf("ParsePage(%q, %d) = %v; want a validation error", c.token, c.size, err)
		}
	}
}

// TC-ADMIN-708: only an admin actor may use the admin use cases; every
// other role is refused before anything is read.
func TestTC_ADMIN_708_ActorMustBeAdmin(t *testing.T) {
	m := newMem()
	svc := newSvc(m)
	ctx := t.Context()
	org := addOrg(m, domain.TypeCompany, domain.StatusPending, now)
	job := addJob(m, domain.ModerationPending, now)
	for _, a := range []admin.Actor{
		{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleEmployer},
		{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleSeeker},
		{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleCampus},
		{UserID: uuid.Nil, Role: domain.RoleAdmin},
	} {
		if _, err := svc.ListOrganizations(ctx, a, admin.OrgFilter{}, admin.Page{Limit: 10}); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Errorf("list orgs as %v = %v", a, err)
		}
		if _, err := svc.ReviewOrganization(ctx, a, org.ID, admin.DecisionVerify, ""); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Errorf("review as %v = %v", a, err)
		}
		if _, err := svc.ListJobs(ctx, a, admin.JobFilter{}, admin.Page{Limit: 10}); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Errorf("list jobs as %v = %v", a, err)
		}
		if _, _, err := svc.ModerateJob(ctx, a, job.ID, admin.ModerateInput{Action: admin.ActionApprove}); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Errorf("moderate as %v = %v", a, err)
		}
		// The nil admin actor is the Admin aggregator's scheduled run for
		// DailyStats only (TC-ADMIN-722).
		if a.Role == domain.RoleAdmin {
			continue
		}
		if _, err := svc.DailyStats(ctx, a, "2026-11-13"); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Errorf("stats as %v = %v", a, err)
		}
	}
	if m.orgs[org.ID].VerificationStatus != domain.StatusPending || m.jobs[job.ID].Moderation != domain.ModerationPending || len(m.events) != 0 {
		t.Fatal("a refused call changed state")
	}
}

// TC-ADMIN-708: the queue filters by status and type, oldest request
// first, signs the logo and photos, and reports the total and the offset of
// the next page.
func TestTC_ADMIN_708_ListOrganizations(t *testing.T) {
	m := newMem()
	svc := newSvc(m)
	ctx := t.Context()
	first := addOrg(m, domain.TypeCompany, domain.StatusPending, now.Add(-3*time.Hour))
	first.LogoKey = ptr("organizations/logo.png")
	first.Photos = []domain.Photo{{ID: uuid.Must(uuid.NewV7()), Key: "organizations/a.jpg"}, {ID: uuid.Must(uuid.NewV7()), Key: "organizations/b.jpg"}}
	m.orgs[first.ID] = first
	campus := addOrg(m, domain.TypeCampus, domain.StatusPending, now.Add(-2*time.Hour))
	addOrg(m, domain.TypeCompany, domain.StatusUnverified, now.Add(-4*time.Hour))

	pending := domain.StatusPending
	page, err := svc.ListOrganizations(ctx, adminAct, admin.OrgFilter{Status: &pending}, admin.Page{Limit: 1})
	if err != nil || page.Total != 2 || len(page.Items) != 1 || page.Items[0].Org.ID != first.ID || page.Next != "1" {
		t.Fatalf("first page = %+v, %v", page, err)
	}
	media := organizationtest.NewObjects()
	logo, _ := media.PresignGet(ctx, organization.UploadLogo, "organizations/logo.png")
	photo, _ := media.PresignGet(ctx, organization.UploadPhoto, "organizations/b.jpg")
	v := page.Items[0]
	if v.LogoURL == nil || *v.LogoURL != logo.URL || len(v.PhotoURLs) != 2 || v.PhotoURLs[1] != photo.URL {
		t.Fatalf("urls = %v %v", v.LogoURL, v.PhotoURLs)
	}
	page, err = svc.ListOrganizations(ctx, adminAct, admin.OrgFilter{Status: &pending}, admin.Page{Offset: 1, Limit: 1})
	if err != nil || len(page.Items) != 1 || page.Items[0].Org.ID != campus.ID || page.Next != "" || page.Items[0].LogoURL != nil {
		t.Fatalf("last page = %+v, %v", page, err)
	}
	campusType := domain.TypeCampus
	page, err = svc.ListOrganizations(ctx, adminAct, admin.OrgFilter{Status: &pending, Type: &campusType}, admin.Page{Limit: 10})
	if err != nil || page.Total != 1 || page.Items[0].Org.ID != campus.ID {
		t.Fatalf("campus filter = %+v, %v", page, err)
	}
	bad := domain.VerificationStatus("waiting")
	if _, err := svc.ListOrganizations(ctx, adminAct, admin.OrgFilter{Status: &bad}, admin.Page{Limit: 10}); !isValidation(err, "verification_status") {
		t.Fatalf("bad status = %v", err)
	}
	badType := domain.OrgType("school")
	if _, err := svc.ListOrganizations(ctx, adminAct, admin.OrgFilter{Type: &badType}, admin.Page{Limit: 10}); !isValidation(err, "type") {
		t.Fatalf("bad type = %v", err)
	}
}

// TC-ADMIN-709: verifying a pending organization sets verified_at and the
// note and writes findme.organization.verification_updated.v1 in the same
// transaction; only a pending organization can be reviewed.
func TestTC_ADMIN_709_VerifyOrganization(t *testing.T) {
	m := newMem()
	svc := newSvc(m)
	ctx := t.Context()
	org := addOrg(m, domain.TypeCompany, domain.StatusPending, now.Add(-time.Hour))
	if _, err := svc.ReviewOrganization(ctx, adminAct, org.ID, admin.DecisionVerify, strings.Repeat("n", admin.MaxReason+1)); !isValidation(err, "note") {
		t.Fatalf("long note = %v", err)
	}
	if _, err := svc.ReviewOrganization(ctx, adminAct, org.ID, admin.Decision("maybe"), ""); !isValidation(err, "decision") {
		t.Fatalf("bad decision = %v", err)
	}
	v, err := svc.ReviewOrganization(ctx, adminAct, org.ID, admin.DecisionVerify, "  Dokumen lengkap  ")
	if err != nil {
		t.Fatal(err)
	}
	got := m.orgs[org.ID]
	if v.Org.VerificationStatus != domain.StatusVerified || got.VerificationStatus != domain.StatusVerified ||
		got.VerifiedAt == nil || !got.VerifiedAt.Equal(now) || got.VerificationNote == nil || *got.VerificationNote != "Dokumen lengkap" {
		t.Fatalf("verified = %+v", got)
	}
	if len(m.events) != 1 || m.events[0].Subject != admin.SubjectOrganizationVerificationUpdated || m.events[0].AggregateID != org.ID {
		t.Fatalf("events = %+v", m.events)
	}
	var data map[string]any
	raw, _ := json.Marshal(m.events[0].Data)
	_ = json.Unmarshal(raw, &data)
	if data["status"] != "verified" || data["owner_user_id"] != org.OwnerUserID.String() || data["type"] != "company" || data["reason"] != nil {
		t.Fatalf("event data = %v", data)
	}
	if _, err := svc.ReviewOrganization(ctx, adminAct, org.ID, admin.DecisionVerify, ""); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("verify twice = %v", err)
	}
	if _, err := svc.ReviewOrganization(ctx, adminAct, uuid.Must(uuid.NewV7()), admin.DecisionVerify, ""); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown = %v", err)
	}
	if len(m.events) != 1 {
		t.Fatal("a refused review wrote an event")
	}
}

// TC-ADMIN-710: rejecting needs a reason of 1-500 characters, stores it as
// the verification note and publishes it.
func TestTC_ADMIN_710_RejectOrganization(t *testing.T) {
	m := newMem()
	svc := newSvc(m)
	ctx := t.Context()
	org := addOrg(m, domain.TypeCampus, domain.StatusPending, now.Add(-time.Hour))
	for _, reason := range []string{"", "   ", strings.Repeat("r", admin.MaxReason+1)} {
		if _, err := svc.ReviewOrganization(ctx, adminAct, org.ID, admin.DecisionReject, reason); !isValidation(err, "note") {
			t.Fatalf("reason %q = %v", reason, err)
		}
	}
	reason := strings.Repeat("r", admin.MaxReason)
	if _, err := svc.ReviewOrganization(ctx, adminAct, org.ID, admin.DecisionReject, reason); err != nil {
		t.Fatal(err)
	}
	got := m.orgs[org.ID]
	if got.VerificationStatus != domain.StatusRejected || got.VerifiedAt != nil || got.VerificationNote == nil || *got.VerificationNote != reason {
		t.Fatalf("rejected = %+v", got)
	}
	var data map[string]any
	raw, _ := json.Marshal(m.events[0].Data)
	_ = json.Unmarshal(raw, &data)
	if data["status"] != "rejected" || data["reason"] != reason || data["type"] != "campus" {
		t.Fatalf("event data = %v", data)
	}
	unverified := addOrg(m, domain.TypeCompany, domain.StatusUnverified, now)
	if _, err := svc.ReviewOrganization(ctx, adminAct, unverified.ID, admin.DecisionReject, "x"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("unverified = %v", err)
	}
}

// TC-ADMIN-712, TC-ADMIN-713: the moderation state machine.
func TestTC_ADMIN_713_ModerationTransitions(t *testing.T) {
	cases := []struct {
		from   domain.Moderation
		action admin.Action
		want   domain.Moderation
		ok     bool
	}{
		{domain.ModerationPending, admin.ActionApprove, domain.ModerationApproved, true},
		{domain.ModerationFlagged, admin.ActionApprove, domain.ModerationApproved, true},
		{domain.ModerationApproved, admin.ActionApprove, "", false},
		{domain.ModerationRejected, admin.ActionApprove, "", false},
		{domain.ModerationPending, admin.ActionFlag, domain.ModerationFlagged, true},
		{domain.ModerationApproved, admin.ActionFlag, domain.ModerationFlagged, true},
		// A flagged job is not flagged again, so the employer is not
		// notified twice (ADR-0029 §5).
		{domain.ModerationFlagged, admin.ActionFlag, "", false},
		{domain.ModerationRejected, admin.ActionFlag, "", false},
		{domain.ModerationPending, admin.ActionRemove, domain.ModerationRejected, true},
		{domain.ModerationApproved, admin.ActionRemove, domain.ModerationRejected, true},
		{domain.ModerationFlagged, admin.ActionRemove, domain.ModerationRejected, true},
		{domain.ModerationRejected, admin.ActionRemove, "", false},
	}
	for _, c := range cases {
		m := newMem()
		svc := newSvc(m)
		j := addJob(m, c.from, now.Add(-time.Hour))
		got, prev, err := svc.ModerateJob(t.Context(), adminAct, j.ID, admin.ModerateInput{Action: c.action, Reason: "Konten menyesatkan"})
		if c.ok {
			stored := m.jobs[j.ID]
			if err != nil || got.Moderation != c.want || prev != c.from || stored.Moderation != c.want || stored.ModeratedBy == nil ||
				*stored.ModeratedBy != adminAct.UserID || stored.ModeratedAt == nil || !stored.ModeratedAt.Equal(now) {
				t.Errorf("%s %s = %+v, %v", c.from, c.action, stored, err)
			}
			continue
		}
		if !errors.Is(err, domain.ErrConflict) || m.jobs[j.ID].Moderation != c.from {
			t.Errorf("%s %s = %v, want conflict", c.from, c.action, err)
		}
	}
}

// TC-ADMIN-713: flag and remove need a reason of 1-500 characters; an
// approval keeps no reason.
func TestTC_ADMIN_713_ReasonRules(t *testing.T) {
	m := newMem()
	svc := newSvc(m)
	ctx := t.Context()
	j := addJob(m, domain.ModerationPending, now)
	for _, a := range []admin.Action{admin.ActionFlag, admin.ActionRemove} {
		for _, r := range []string{"", "  ", strings.Repeat("x", admin.MaxReason+1)} {
			if _, _, err := svc.ModerateJob(ctx, adminAct, j.ID, admin.ModerateInput{Action: a, Reason: r}); !isValidation(err, "reason") {
				t.Fatalf("%s reason %q = %v", a, r, err)
			}
		}
	}
	if _, _, err := svc.ModerateJob(ctx, adminAct, j.ID, admin.ModerateInput{Action: admin.Action("hide"), Reason: "x"}); !isValidation(err, "action") {
		t.Fatalf("bad action = %v", err)
	}
	if _, _, err := svc.ModerateJob(ctx, adminAct, uuid.Must(uuid.NewV7()), admin.ModerateInput{Action: admin.ActionApprove}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown job = %v", err)
	}
	got, _, err := svc.ModerateJob(ctx, adminAct, j.ID, admin.ModerateInput{Action: admin.ActionApprove, Reason: "ignored", Notify: true})
	if err != nil || got.Reason != nil || len(m.events) != 0 {
		t.Fatalf("approve = %+v, %v, events %d", got, err, len(m.events))
	}
}

// TC-ADMIN-713: flag and remove publish findme.job.moderated.v1 to the
// organization owner only when the admin asks to notify the employer.
func TestTC_ADMIN_713_RemoveJobNotifiesEmployer(t *testing.T) {
	m := newMem()
	svc := newSvc(m)
	ctx := t.Context()
	quiet := addJob(m, domain.ModerationPending, now)
	if _, _, err := svc.ModerateJob(ctx, adminAct, quiet.ID, admin.ModerateInput{Action: admin.ActionFlag, Reason: "Cek gaji"}); err != nil {
		t.Fatal(err)
	}
	if len(m.events) != 0 {
		t.Fatal("flag without notify_employer wrote an event")
	}
	j := addJob(m, domain.ModerationApproved, now)
	got, _, err := svc.ModerateJob(ctx, adminAct, j.ID, admin.ModerateInput{Action: admin.ActionRemove, Reason: " Lowongan palsu ", Notify: true})
	if err != nil || got.Reason == nil || *got.Reason != "Lowongan palsu" {
		t.Fatalf("remove = %+v, %v", got, err)
	}
	if len(m.events) != 1 || m.events[0].Subject != admin.SubjectJobModerated || m.events[0].AggregateType != "job" || m.events[0].AggregateID != j.ID {
		t.Fatalf("events = %+v", m.events)
	}
	var data map[string]any
	raw, _ := json.Marshal(m.events[0].Data)
	_ = json.Unmarshal(raw, &data)
	if data["owner_user_id"] != j.OwnerUserID.String() || data["moderation_status"] != "rejected" || data["reason"] != "Lowongan palsu" ||
		data["job_title"] != j.Title || data["organization_id"] != j.OrganizationID.String() || data["moderated_at"] != now.Format(time.RFC3339Nano) {
		t.Fatalf("event data = %v", data)
	}
}

// TC-ADMIN-711: the moderation list filters by status and organization,
// newest first, with the offset of the next page.
func TestTC_ADMIN_711_ListJobs(t *testing.T) {
	m := newMem()
	svc := newSvc(m)
	ctx := t.Context()
	older := addJob(m, domain.ModerationPending, now.Add(-2*time.Hour))
	newer := addJob(m, domain.ModerationPending, now.Add(-time.Hour))
	addJob(m, domain.ModerationApproved, now)
	pending := domain.ModerationPending
	page, err := svc.ListJobs(ctx, adminAct, admin.JobFilter{Moderation: &pending}, admin.Page{Limit: 1})
	if err != nil || page.Total != 2 || page.Items[0].ID != newer.ID || page.Next != "1" {
		t.Fatalf("page = %+v, %v", page, err)
	}
	page, err = svc.ListJobs(ctx, adminAct, admin.JobFilter{OrganizationID: &older.OrganizationID}, admin.Page{Limit: 10})
	if err != nil || page.Total != 1 || page.Items[0].ID != older.ID || page.Next != "" {
		t.Fatalf("org filter = %+v, %v", page, err)
	}
	bad := domain.Moderation("hidden")
	if _, err := svc.ListJobs(ctx, adminAct, admin.JobFilter{Moderation: &bad}, admin.Page{Limit: 10}); !isValidation(err, "moderation_status") {
		t.Fatalf("bad status = %v", err)
	}
}

// TC-ADMIN-701: the daily stats read one UTC day; the date must be
// YYYY-MM-DD.
func TestTC_ADMIN_701_DailyStats(t *testing.T) {
	m := newMem()
	m.stats = admin.Stats{TotalJobs: 4, ActiveJobs: 3}
	svc := newSvc(m)
	got, err := svc.DailyStats(t.Context(), adminAct, "2026-11-12")
	if err != nil || got != m.stats {
		t.Fatalf("stats = %+v, %v", got, err)
	}
	from := time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC)
	if !m.from.Equal(from) || !m.to.Equal(from.AddDate(0, 0, 1)) {
		t.Fatalf("window = %v..%v", m.from, m.to)
	}
	for _, d := range []string{"", "2026-13-01", "12-11-2026", "2026-11-12T00:00:00Z"} {
		if _, err := svc.DailyStats(t.Context(), adminAct, d); !isValidation(err, "date") {
			t.Fatalf("date %q = %v", d, err)
		}
	}
}

// TC-ADMIN-722: the nil admin actor is the Admin service's own scheduled
// run (the platform stats aggregator, ADR-0030 §4) and reads the stats; a
// non-admin role is still refused, nil ID or not.
func TestTC_ADMIN_722_DailyStatsScheduledRun(t *testing.T) {
	m := newMem()
	m.stats = admin.Stats{TotalJobs: 2, JobsPosted: 1}
	svc := newSvc(m)
	got, err := svc.DailyStats(t.Context(), admin.Actor{UserID: uuid.Nil, Role: domain.RoleAdmin}, "2026-11-12")
	if err != nil || got != m.stats {
		t.Fatalf("scheduled run = %+v, %v", got, err)
	}
	for _, a := range []admin.Actor{
		{UserID: uuid.Nil, Role: domain.RoleEmployer},
		{UserID: uuid.Nil},
		{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleSeeker},
	} {
		if _, err := svc.DailyStats(t.Context(), a, "2026-11-12"); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("stats as %v = %v", a, err)
		}
	}
}
