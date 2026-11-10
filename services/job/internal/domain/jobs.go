package domain

// This file covers job postings (SRS FR-301–FR-310, ERD §6.3–6.4): the
// lifecycle draft → active → closed (expired by deadline), the validation
// rules and the duplicate copy. It does no I/O.

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

// JobStatus is the lifecycle status of a job (FR-304, FR-305).
type JobStatus string

// Job statuses.
const (
	JobDraft   JobStatus = "draft"
	JobActive  JobStatus = "active"
	JobClosed  JobStatus = "closed"
	JobExpired JobStatus = "expired"
)

// Moderation is the admin moderation state, separate from the lifecycle.
type Moderation string

// Moderation states (moderated in S17).
const (
	ModerationPending  Moderation = "pending"
	ModerationApproved Moderation = "approved"
	ModerationFlagged  Moderation = "flagged"
	ModerationRejected Moderation = "rejected"
)

// Visibility is the audience of a job.
type Visibility string

// Visibilities (FR-802).
const (
	VisibilityPublic     Visibility = "public"
	VisibilityCampusOnly Visibility = "campus_only"
)

// EmploymentType is the kind of engagement.
type EmploymentType string

// Employment types.
const (
	EmploymentInternship EmploymentType = "internship"
	EmploymentFullTime   EmploymentType = "full_time"
	EmploymentPartTime   EmploymentType = "part_time"
	EmploymentContract   EmploymentType = "contract"
	EmploymentFreelance  EmploymentType = "freelance"
)

// ExperienceLevel is the targeted candidate level.
type ExperienceLevel string

// Experience levels.
const (
	LevelInternship ExperienceLevel = "internship"
	LevelEntry      ExperienceLevel = "entry_level"
)

var (
	employmentTypes  = []EmploymentType{EmploymentInternship, EmploymentFullTime, EmploymentPartTime, EmploymentContract, EmploymentFreelance}
	experienceLevels = []ExperienceLevel{LevelInternship, LevelEntry}
	currencyRe       = regexp.MustCompile(`^[A-Z]{3}$`)
)

// Job errors mapped by the transports.
var (
	// ErrEntitlementRequired: the organization has no post left to publish.
	ErrEntitlementRequired = errors.New("entitlement required")
	// ErrUnavailable: a service the use case depends on cannot be reached;
	// nothing was changed.
	ErrUnavailable = errors.New("dependency unavailable")
)

// Field error codes of jobs.
const (
	CodeTooShort = "too_short"
	CodePastDate = "past_date"
)

// Job field limits (FR-310, OpenAPI JobCreate).
const (
	MinJobTitle       = 5
	MaxJobTitle       = 255
	MinJobDescription = 50
	MaxJobDescription = 20000
	MaxRequirements   = 10000
	MaxLocation       = 100
	MaxDurationMonths = 60
	MaxExperienceYrs  = 50
	MaxJobSkills      = 20
)

// Job is a job posting (ERD §6.4). Dates (StartDate, Deadline) are calendar
// dates held as UTC midnight.
type Job struct {
	ID                 uuid.UUID
	OrganizationID     uuid.UUID
	CategoryID         *uuid.UUID
	Title              string
	Slug               string
	Description        string
	Requirements       *string
	EmploymentType     EmploymentType
	ExperienceLevel    ExperienceLevel
	City               *string
	Province           *string
	IsRemote           bool
	SalaryMin          *int64
	SalaryMax          *int64
	Currency           string
	DurationMonths     *int32
	StartDate          *time.Time
	Deadline           *time.Time
	ExperienceYearsMin int32
	RequiredSkills     []uuid.UUID
	NiceSkills         []uuid.UUID
	IsFeatured         bool
	IsSponsored        bool
	Status             JobStatus
	Moderation         Moderation
	Visibility         Visibility
	AudienceOrgID      *uuid.UUID
	ViewCount          int32
	ApplicationCount   int32
	PostedAt           *time.Time
	ClosedAt           *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// Jakarta is the platform time zone (WIB, UTC+7, no daylight saving): the
// day a deadline refers to.
var Jakarta = time.FixedZone("WIB", 7*60*60)

// JobToday is the current calendar date in Asia/Jakarta, as UTC midnight.
func JobToday(now time.Time) time.Time {
	y, m, d := now.In(Jakarta).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// NormalizeJob trims the texts (blank optional texts become nil), defaults
// the currency and removes duplicate skill ids.
func NormalizeJob(j *Job) {
	j.Title = strings.TrimSpace(j.Title)
	j.Description = strings.TrimSpace(j.Description)
	j.Requirements = trimOrNil(j.Requirements)
	j.City = trimOrNil(j.City)
	j.Province = trimOrNil(j.Province)
	if j.Currency == "" {
		j.Currency = "IDR"
	}
	j.RequiredSkills = uniqueIDs(j.RequiredSkills)
	j.NiceSkills = uniqueIDs(j.NiceSkills)
}

func uniqueIDs(ids []uuid.UUID) []uuid.UUID {
	if len(ids) == 0 {
		return nil
	}
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// hasControlExceptBreaks reports a control character other than a line
// break or tab, which multi-line texts may hold.
func hasControlExceptBreaks(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool {
		return unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t'
	}) >= 0
}

func (c *checker) length(field, v string, minLen, maxLen int, multiline bool) {
	n := utf8.RuneCountInString(v)
	switch {
	case minLen > 0 && n == 0:
		c.add(field, CodeRequired)
	case n < minLen:
		c.add(field, CodeTooShort)
	case n > maxLen:
		c.add(field, CodeOutOfRange)
	case multiline && hasControlExceptBreaks(v), !multiline && hasControl(v):
		c.add(field, CodeInvalidValue)
	}
}

func (c *checker) optionalText(field string, v *string, maxLen int, multiline bool) {
	if v != nil {
		c.length(field, *v, 0, maxLen, multiline)
	}
}

// ValidateJob checks the rules a job must always satisfy (FR-301, FR-310;
// the deadline is checked by ValidateDeadline). Run NormalizeJob first.
func ValidateJob(j Job) error {
	var c checker
	c.length("title", j.Title, MinJobTitle, MaxJobTitle, false)
	c.length("description", j.Description, MinJobDescription, MaxJobDescription, true)
	c.optionalText("requirements", j.Requirements, MaxRequirements, true)
	c.optionalText("location_city", j.City, MaxLocation, false)
	c.optionalText("location_province", j.Province, MaxLocation, false)
	if !slices.Contains(employmentTypes, j.EmploymentType) {
		c.add("employment_type", CodeInvalidValue)
	}
	if !slices.Contains(experienceLevels, j.ExperienceLevel) {
		c.add("experience_level", CodeInvalidValue)
	}
	switch {
	case j.SalaryMin != nil && *j.SalaryMin < 0:
		c.add("salary_min", CodeOutOfRange)
	case j.SalaryMax != nil && *j.SalaryMax < 0:
		c.add("salary_max", CodeOutOfRange)
	case j.SalaryMin != nil && j.SalaryMax != nil && *j.SalaryMin > *j.SalaryMax:
		c.add("salary_min", CodeOutOfRange)
	}
	if !currencyRe.MatchString(j.Currency) {
		c.add("currency", CodeInvalidValue)
	}
	if j.DurationMonths != nil && (*j.DurationMonths < 1 || *j.DurationMonths > MaxDurationMonths) {
		c.add("duration_months", CodeOutOfRange)
	}
	if j.ExperienceYearsMin < 0 || j.ExperienceYearsMin > MaxExperienceYrs {
		c.add("experience_years_min", CodeOutOfRange)
	}
	switch j.Visibility {
	case VisibilityPublic:
		if j.AudienceOrgID != nil {
			c.add("audience_organization_id", CodeInvalidValue)
		}
	case VisibilityCampusOnly:
		if j.AudienceOrgID == nil {
			c.add("audience_organization_id", CodeRequired)
		}
	default:
		c.add("visibility", CodeInvalidValue)
	}
	if len(j.RequiredSkills) > MaxJobSkills {
		c.add("required_skills", CodeOutOfRange)
	}
	if len(j.NiceSkills) > MaxJobSkills {
		c.add("nice_to_have_skills", CodeOutOfRange)
	}
	for _, s := range j.NiceSkills {
		if slices.Contains(j.RequiredSkills, s) {
			c.add("nice_to_have_skills", CodeInvalidValue)
			break
		}
	}
	return c.err()
}

// ValidateDeadline checks FR-310: the application deadline is not before
// today (Asia/Jakarta).
func ValidateDeadline(j Job, today time.Time) error {
	if j.Deadline != nil && j.Deadline.Before(today) {
		return Invalid("application_deadline", CodePastDate)
	}
	return nil
}

// Editable reports whether the job content may change (FR-302): drafts and
// active jobs only.
func (j Job) Editable() bool { return j.Status == JobDraft || j.Status == JobActive }

// Publish moves a draft to active and sets posted_at (FR-304).
func (j *Job) Publish(now time.Time) error {
	if j.Status != JobDraft {
		return ErrConflict
	}
	j.Status, j.PostedAt, j.UpdatedAt = JobActive, &now, now
	return nil
}

// Close moves an active job to closed and sets closed_at (FR-305).
func (j *Job) Close(now time.Time) error {
	if j.Status != JobActive {
		return ErrConflict
	}
	j.Status, j.ClosedAt, j.UpdatedAt = JobClosed, &now, now
	return nil
}

// Duplicate copies the content of j into a new draft (FR-309).
// Applications, counters, moderation, posted_at, closed_at and the premium
// flags are not copied; a deadline before today is dropped.
func (j Job) Duplicate(id uuid.UUID, slug string, now time.Time) Job {
	d := j
	d.ID, d.Slug = id, slug
	d.Status, d.Moderation = JobDraft, ModerationPending
	d.ViewCount, d.ApplicationCount = 0, 0
	d.PostedAt, d.ClosedAt = nil, nil
	d.IsFeatured, d.IsSponsored = false, false
	d.RequiredSkills = slices.Clone(j.RequiredSkills)
	d.NiceSkills = slices.Clone(j.NiceSkills)
	if d.Deadline != nil && d.Deadline.Before(JobToday(now)) {
		d.Deadline = nil
	}
	d.CreatedAt, d.UpdatedAt = now, now
	return d
}

// JobSlugBase is the slug of a job before the uniqueness suffix: the title
// and the organization slug, at most MaxSlugBase characters.
func JobSlugBase(title, orgSlug string) string {
	s := Slugify(title + " " + orgSlug)
	if len(s) > MaxSlugBase {
		s = strings.TrimRight(s[:MaxSlugBase], "-")
	}
	return s
}

// Category is a job category; ParentID is nil for a top-level one
// (ERD §6.3).
type Category struct {
	ID       uuid.UUID
	Name     string
	Slug     string
	ParentID *uuid.UUID
}
