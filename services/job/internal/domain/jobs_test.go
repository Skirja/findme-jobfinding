package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

func validJob() domain.Job {
	return domain.Job{
		ID: uuid.Must(uuid.NewV7()), OrganizationID: uuid.Must(uuid.NewV7()),
		Title: "Frontend Intern", Slug: "frontend-intern-tech",
		Description:    strings.Repeat("Bangun antarmuka web. ", 5),
		EmploymentType: domain.EmploymentInternship, ExperienceLevel: domain.LevelInternship,
		Currency: "IDR", Status: domain.JobDraft, Moderation: domain.ModerationPending,
		Visibility: domain.VisibilityPublic,
	}
}

func fieldCodes(err error) map[string]string {
	var ve *domain.ValidationError
	if !errors.As(err, &ve) {
		return nil
	}
	out := map[string]string{}
	for _, f := range ve.Fields {
		out[f.Field] = f.Code
	}
	return out
}


// TC-JOB-310: title at least 5 and description at least 50 characters,
// counted without surrounding spaces.
func TestTC_JOB_310_TitleAndDescriptionLength(t *testing.T) {
	j := validJob()
	if err := domain.ValidateJob(j); err != nil {
		t.Fatalf("valid job: %v", err)
	}
	cases := []struct {
		name  string
		edit  func(*domain.Job)
		field string
	}{
		{"short title", func(j *domain.Job) { j.Title = "Dev" }, "title"},
		{"padded short title", func(j *domain.Job) { j.Title = "  Dev   " }, "title"},
		{"short description", func(j *domain.Job) { j.Description = strings.Repeat("a", 49) }, "description"},
		{"padded description", func(j *domain.Job) { j.Description = "  " + strings.Repeat("a", 49) + "   " }, "description"},
		{"salary range", func(j *domain.Job) { j.SalaryMin, j.SalaryMax = ptr[int64](5), ptr[int64](4) }, "salary_min"},
		{"negative salary", func(j *domain.Job) { j.SalaryMin = ptr[int64](-1) }, "salary_min"},
		{"bad currency", func(j *domain.Job) { j.Currency = "rupiah" }, "currency"},
		{"unknown type", func(j *domain.Job) { j.EmploymentType = "volunteer" }, "employment_type"},
		{"unknown level", func(j *domain.Job) { j.ExperienceLevel = "senior" }, "experience_level"},
		{"zero duration", func(j *domain.Job) { j.DurationMonths = ptr[int32](0) }, "duration_months"},
		{"experience years", func(j *domain.Job) { j.ExperienceYearsMin = 51 }, "experience_years_min"},
		{"control character", func(j *domain.Job) { j.Title = "Frontend\x00Intern" }, "title"},
		{"public with audience", func(j *domain.Job) { j.AudienceOrgID = ptr(uuid.Must(uuid.NewV7())) }, "audience_organization_id"},
		{"campus without audience", func(j *domain.Job) { j.Visibility = domain.VisibilityCampusOnly }, "audience_organization_id"},
		{"skill twice", func(j *domain.Job) {
			s := uuid.Must(uuid.NewV7())
			j.RequiredSkills = []uuid.UUID{s}
			j.NiceSkills = []uuid.UUID{s}
		}, "nice_to_have_skills"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			j := validJob()
			tc.edit(&j)
			domain.NormalizeJob(&j)
			if _, ok := fieldCodes(domain.ValidateJob(j))[tc.field]; !ok {
				t.Fatalf("errors = %v, want field %s", domain.ValidateJob(j), tc.field)
			}
		})
	}
	// Exactly at the limits is valid.
	j = validJob()
	j.Title = "  Devop  "
	j.Description = " " + strings.Repeat("a", 50) + " "
	domain.NormalizeJob(&j)
	if err := domain.ValidateJob(j); err != nil {
		t.Fatalf("boundary: %v", err)
	}
	if j.Title != "Devop" {
		t.Fatalf("title not trimmed: %q", j.Title)
	}
}

// TC-JOB-310: the deadline is not before today in Asia/Jakarta.
func TestTC_JOB_310_DeadlineNotInPast(t *testing.T) {
	// 2026-11-10 01:00 WIB is still 2026-11-09 in UTC.
	now := time.Date(2026, 11, 9, 18, 0, 0, 0, time.UTC)
	today := domain.JobToday(now)
	if want := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC); !today.Equal(want) {
		t.Fatalf("today = %v, want %v", today, want)
	}
	j := validJob()
	j.Deadline = ptr(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	if err := domain.ValidateDeadline(j, today); err != nil {
		t.Fatalf("today is allowed: %v", err)
	}
	j.Deadline = ptr(time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC))
	if c := fieldCodes(domain.ValidateDeadline(j, today))["application_deadline"]; c != domain.CodePastDate {
		t.Fatalf("yesterday code = %q", c)
	}
	j.Deadline = nil
	if err := domain.ValidateDeadline(j, today); err != nil {
		t.Fatalf("no deadline: %v", err)
	}
}

// TC-JOB-304, TC-JOB-305: draft → active → closed; any other transition is
// a conflict.
func TestTC_JOB_304_StateMachine(t *testing.T) {
	now := time.Date(2026, 11, 10, 3, 0, 0, 0, time.UTC)
	j := validJob()
	if err := j.Close(now); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("close draft = %v", err)
	}
	if err := j.Publish(now); err != nil {
		t.Fatal(err)
	}
	if j.Status != domain.JobActive || j.PostedAt == nil || !j.PostedAt.Equal(now) {
		t.Fatalf("published = %+v", j)
	}
	if err := j.Publish(now); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("publish active = %v", err)
	}
	later := now.Add(time.Hour)
	if err := j.Close(later); err != nil {
		t.Fatal(err)
	}
	if j.Status != domain.JobClosed || j.ClosedAt == nil || !j.ClosedAt.Equal(later) {
		t.Fatalf("closed = %+v", j)
	}
	for _, f := range []func(time.Time) error{j.Publish, j.Close} {
		if err := f(later); !errors.Is(err, domain.ErrConflict) {
			t.Fatalf("from closed = %v", err)
		}
	}
	if j.Editable() {
		t.Fatal("a closed job is not editable")
	}
	expired := validJob()
	expired.Status = domain.JobExpired
	if expired.Editable() || expired.Publish(now) == nil || expired.Close(now) == nil {
		t.Fatal("an expired job only reads")
	}
}

// TC-JOB-309: a duplicate is a fresh draft without counters, moderation,
// timestamps or premium flags; a past deadline is dropped.
func TestTC_JOB_309_Duplicate(t *testing.T) {
	now := time.Date(2026, 11, 10, 3, 0, 0, 0, time.UTC)
	j := validJob()
	j.Status, j.Moderation = domain.JobClosed, domain.ModerationApproved
	j.ViewCount, j.ApplicationCount = 40, 7
	j.PostedAt, j.ClosedAt = ptr(now.Add(-48*time.Hour)), ptr(now.Add(-time.Hour))
	j.IsFeatured, j.IsSponsored = true, true
	j.Deadline = ptr(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC))
	j.StartDate = ptr(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	j.RequiredSkills = []uuid.UUID{uuid.Must(uuid.NewV7())}
	id := uuid.Must(uuid.NewV7())
	d := j.Duplicate(id, "frontend-intern-tech-2", now)
	if d.ID != id || d.Slug != "frontend-intern-tech-2" || d.Status != domain.JobDraft || d.Moderation != domain.ModerationPending {
		t.Fatalf("identity = %+v", d)
	}
	if d.ViewCount != 0 || d.ApplicationCount != 0 || d.PostedAt != nil || d.ClosedAt != nil || d.IsFeatured || d.IsSponsored {
		t.Fatalf("copied state = %+v", d)
	}
	if d.Deadline != nil || d.StartDate == nil || d.Title != j.Title || len(d.RequiredSkills) != 1 {
		t.Fatalf("content = %+v", d)
	}
	if !d.CreatedAt.Equal(now) || !d.UpdatedAt.Equal(now) {
		t.Fatalf("times = %v %v", d.CreatedAt, d.UpdatedAt)
	}
	d.RequiredSkills[0] = uuid.Nil
	if j.RequiredSkills[0] == uuid.Nil {
		t.Fatal("skills slice is shared with the original")
	}
}

// TC-JOB-301: the slug base joins the title and the organization slug.
func TestTC_JOB_301_SlugBase(t *testing.T) {
	if got := domain.JobSlugBase("Frontend Intern (Svelte)!", "findme-demo-tech"); got != "frontend-intern-svelte-findme-demo-tech" {
		t.Fatalf("slug = %q", got)
	}
	long := domain.JobSlugBase(strings.Repeat("panjang ", 60), "org")
	if len(long) > 200 || strings.HasSuffix(long, "-") {
		t.Fatalf("long slug = %q (%d)", long, len(long))
	}
}
