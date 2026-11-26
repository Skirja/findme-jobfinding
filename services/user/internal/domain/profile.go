// Package domain holds the seeker profile model of the User service (SRS
// FR-201–FR-214, FR-1202): entities, validation rules and the profile
// completeness formula. It does no I/O.
package domain

import (
	"errors"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Role is the account role carried by the access token.
type Role string

// Roles (API.md §2.3).
const (
	RoleSeeker   Role = "seeker"
	RoleEmployer Role = "employer"
	RoleCampus   Role = "campus"
	RoleAdmin    Role = "admin"
)

// Sentinel errors mapped by the transports.
var (
	ErrNotFound          = errors.New("not found")
	ErrProfileNotFound   = errors.New("profile not found")
	ErrRoleNotAllowed    = errors.New("role not allowed")
	ErrDuplicate         = errors.New("duplicate resource")
	ErrLimitReached      = errors.New("limit reached")
	ErrInvalidFile       = errors.New("invalid file")
	ErrUploadNotFound    = errors.New("upload not found")
	ErrParseNotRetryable = errors.New("parse not retryable")
	// ErrNoPrimaryResume: the user has no resume to use as primary.
	ErrNoPrimaryResume = errors.New("no primary resume")
)

// FieldError is one field-level validation failure.
type FieldError struct {
	Field string
	Code  string
}

// ValidationError lists the field errors of one request (422).
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	parts := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		parts[i] = f.Field + ": " + f.Code
	}
	return "validation failed: " + strings.Join(parts, ", ")
}

// Invalid builds a ValidationError with one field.
func Invalid(field, code string) error {
	return &ValidationError{Fields: []FieldError{{Field: field, Code: code}}}
}

// Field error codes.
const (
	CodeRequired      = "required"
	CodeInvalidValue  = "invalid_value"
	CodeInvalidFormat = "invalid_format"
	CodeOutOfRange    = "out_of_range"
	CodeDateRange     = "date_range"
	CodeMustBeNull    = "must_be_null"
	CodeInvalidURL    = "invalid_url"
	CodeSalaryRange   = "salary_range"
	CodeNotFound      = "not_found"
)

type checker struct{ fields []FieldError }

func (c *checker) add(field, code string) { c.fields = append(c.fields, FieldError{field, code}) }

func (c *checker) err() error {
	if len(c.fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: c.fields}
}

func blank(s string) bool { return strings.TrimSpace(s) == "" }

func blankPtr(s *string) bool { return s == nil || blank(*s) }

func oneOf(v string, allowed ...string) bool { return slices.Contains(allowed, v) }

// SocialLinks are optional social handles or URLs.
type SocialLinks struct {
	GitHub   *string `json:"github,omitempty"`
	LinkedIn *string `json:"linkedin,omitempty"`
	Twitter  *string `json:"twitter,omitempty"`
	Website  *string `json:"website,omitempty"`
}

// Preferences are the job preferences used by recommendations (FR-214).
type Preferences struct {
	EmploymentType  []string `json:"employment_type,omitempty"`
	ExperienceLevel []string `json:"experience_level,omitempty"`
	SalaryMin       *int64   `json:"salary_min,omitempty"`
	SalaryMax       *int64   `json:"salary_max,omitempty"`
	Remote          *bool    `json:"remote,omitempty"`
	Industries      []string `json:"industries,omitempty"`
	// TalentPool is the seeker's opt-in to the employer talent pool
	// (FR-361, ADR-0028); only opted-in seekers can be found and invited.
	TalentPool bool `json:"talent_pool,omitempty"`
}

// Job enums referenced by preferences (ERD §6 jobs).
var (
	PreferenceEmploymentTypes = []string{"full_time", "part_time", "contract", "freelance", "internship"}
	ExperienceLevels          = []string{"internship", "entry_level"}
)

// ProfileFields are the fields the owner edits (FR-201, FR-213, FR-214,
// FR-1202).
type ProfileFields struct {
	FullName         string
	Phone            *string
	Bio              *string
	LocationCity     *string
	LocationProvince *string
	Headline         *string
	Language         string
	SocialLinks      SocialLinks
	Preferences      Preferences
}

// Languages of the UI (FR-1202).
var Languages = []string{"id", "en"}

// phonePattern is the +62 format of LOC-05.
var phonePattern = regexp.MustCompile(`^\+62[0-9]{8,13}$`)

// Validate checks the domain rules the contract cannot express.
func (f ProfileFields) Validate() error {
	var c checker
	if blank(f.FullName) {
		c.add("full_name", CodeRequired)
	}
	if f.Phone != nil && !phonePattern.MatchString(*f.Phone) {
		c.add("phone", CodeInvalidFormat)
	}
	if !oneOf(f.Language, Languages...) {
		c.add("language", CodeInvalidValue)
	}
	p := f.Preferences
	for _, v := range p.EmploymentType {
		if !oneOf(v, PreferenceEmploymentTypes...) {
			c.add("preferences.employment_type", CodeInvalidValue)
			break
		}
	}
	for _, v := range p.ExperienceLevel {
		if !oneOf(v, ExperienceLevels...) {
			c.add("preferences.experience_level", CodeInvalidValue)
			break
		}
	}
	if p.SalaryMin != nil && p.SalaryMax != nil && *p.SalaryMax < *p.SalaryMin {
		c.add("preferences.salary_max", CodeSalaryRange)
	}
	return c.err()
}

// Profile is a user's profile (ERD §5.1). Every account except admins has
// one; only seeker profiles carry educations, experiences and the rest.
type Profile struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	Role             Role
	FullName         string
	Phone            *string
	Bio              *string
	LocationCity     *string
	LocationProvince *string
	Headline         *string
	Language         string
	SocialLinks      SocialLinks
	Preferences      Preferences
	// AvatarKey is the avatar object key in the findme-media bucket.
	AvatarKey      *string
	Completeness   int
	ProfileVersion int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Fields returns the editable fields.
func (p Profile) Fields() ProfileFields {
	return ProfileFields{
		FullName: p.FullName, Phone: p.Phone, Bio: p.Bio, LocationCity: p.LocationCity,
		LocationProvince: p.LocationProvince, Headline: p.Headline, Language: p.Language,
		SocialLinks: p.SocialLinks, Preferences: p.Preferences,
	}
}

// SetFields replaces the editable fields.
func (p *Profile) SetFields(f ProfileFields) {
	p.FullName, p.Phone, p.Bio, p.LocationCity, p.LocationProvince = f.FullName, f.Phone, f.Bio, f.LocationCity, f.LocationProvince
	p.Headline, p.Language, p.SocialLinks, p.Preferences = f.Headline, f.Language, f.SocialLinks, f.Preferences
}

// Int32 converts a bounded count or size to int32, saturating out-of-range
// values.
func Int32(n int) int32 {
	switch {
	case n > math.MaxInt32:
		return math.MaxInt32
	case n < math.MinInt32:
		return math.MinInt32
	}
	return int32(n)
}

// Int16 converts a bounded value, such as a score, to int16, saturating
// out-of-range values.
func Int16(n int) int16 {
	switch {
	case n > math.MaxInt16:
		return math.MaxInt16
	case n < math.MinInt16:
		return math.MinInt16
	}
	return int16(n)
}

// Counts are the list sizes the completeness formula and caps use.
type Counts struct {
	Educations  int
	Experiences int
	Skills      int
	Resumes     int
	Portfolios  int
	VideoCvs    int
}

// Completeness weights (SRS §3.2, owner decision 2026-11-09). They sum to
// 100. Location counts when both city and province are set; skills count
// from MinSkillsForCompleteness.
const (
	WeightFullName    = 10
	WeightHeadline    = 10
	WeightBio         = 10
	WeightPhone       = 5
	WeightLocation    = 5
	WeightAvatar      = 10
	WeightEducation   = 15
	WeightExperience  = 10
	WeightSkills      = 15
	WeightResume      = 10
	MinSkillsComplete = 3
)

// CompletenessKey names one FR-203 component of the completeness.
type CompletenessKey string

// The FR-203 components, in the SRS order.
const (
	CompletenessFullName   CompletenessKey = "full_name"
	CompletenessHeadline   CompletenessKey = "headline"
	CompletenessBio        CompletenessKey = "bio"
	CompletenessPhone      CompletenessKey = "phone"
	CompletenessLocation   CompletenessKey = "location"
	CompletenessAvatar     CompletenessKey = "avatar"
	CompletenessEducation  CompletenessKey = "education"
	CompletenessExperience CompletenessKey = "experience"
	CompletenessSkills     CompletenessKey = "skills"
	CompletenessResume     CompletenessKey = "resume"
)

// CompletenessItem is one weighted component and whether the profile
// fills it.
type CompletenessItem struct {
	Key       CompletenessKey
	Weight    int
	Completed bool
}

// CompletenessItems returns the FR-203 components of p with the list sizes
// c, in the SRS order. It is the single rule behind Completeness.
func CompletenessItems(p Profile, c Counts) []CompletenessItem {
	return []CompletenessItem{
		{CompletenessFullName, WeightFullName, !blank(p.FullName)},
		{CompletenessHeadline, WeightHeadline, !blankPtr(p.Headline)},
		{CompletenessBio, WeightBio, !blankPtr(p.Bio)},
		{CompletenessPhone, WeightPhone, !blankPtr(p.Phone)},
		{CompletenessLocation, WeightLocation, !blankPtr(p.LocationCity) && !blankPtr(p.LocationProvince)},
		{CompletenessAvatar, WeightAvatar, !blankPtr(p.AvatarKey)},
		{CompletenessEducation, WeightEducation, c.Educations > 0},
		{CompletenessExperience, WeightExperience, c.Experiences > 0},
		{CompletenessSkills, WeightSkills, c.Skills >= MinSkillsComplete},
		{CompletenessResume, WeightResume, c.Resumes > 0},
	}
}

// CompletenessScore is the sum of the weights of the completed items.
func CompletenessScore(items []CompletenessItem) int {
	score := 0
	for _, it := range items {
		if it.Completed {
			score += it.Weight
		}
	}
	return score
}

// Completeness returns the profile completeness in percent (FR-203).
func Completeness(p Profile, c Counts) int {
	return CompletenessScore(CompletenessItems(p, c))
}

// checkDates applies the rules shared by educations and experiences:
// a current entry has no end date; a finished one has an end date that is
// not before the start.
func checkDates(c *checker, start time.Time, end *time.Time, current bool) {
	switch {
	case current && end != nil:
		c.add("end_date", CodeMustBeNull)
	case !current && end == nil:
		c.add("end_date", CodeRequired)
	case end != nil && end.Before(start):
		c.add("end_date", CodeDateRange)
	}
}

// Degrees accepted for an education (ERD §5.2).
var Degrees = []string{"SMA/SMK", "D3", "S1", "S2"}

// EducationFields are the editable fields of an education (FR-204).
type EducationFields struct {
	Institution  string
	Degree       string
	FieldOfStudy *string
	GPA          *string
	StartDate    time.Time
	EndDate      *time.Time
	IsCurrent    bool
	Description  *string
}

// Validate checks the education rules.
func (f EducationFields) Validate() error {
	var c checker
	if blank(f.Institution) {
		c.add("institution", CodeRequired)
	}
	if !oneOf(f.Degree, Degrees...) {
		c.add("degree", CodeInvalidValue)
	}
	if f.GPA != nil {
		g, err := strconv.ParseFloat(*f.GPA, 64)
		switch {
		case err != nil:
			c.add("gpa", CodeInvalidFormat)
		case g < 0 || g > 4:
			c.add("gpa", CodeOutOfRange)
		}
	}
	checkDates(&c, f.StartDate, f.EndDate, f.IsCurrent)
	return c.err()
}

// Education is one education entry (ERD §5.2).
type Education struct {
	ID        uuid.UUID
	ProfileID uuid.UUID
	EducationFields
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ExperienceEmploymentTypes are the experience types (ERD §5.3).
var ExperienceEmploymentTypes = []string{"internship", "full_time", "part_time", "freelance"}

// ExperienceFields are the editable fields of an experience (FR-205).
type ExperienceFields struct {
	CompanyName    string
	Position       string
	EmploymentType string
	StartDate      time.Time
	EndDate        *time.Time
	IsCurrent      bool
	Description    *string
	Achievements   []string
}

// Validate checks the experience rules.
func (f ExperienceFields) Validate() error {
	var c checker
	if blank(f.CompanyName) {
		c.add("company_name", CodeRequired)
	}
	if blank(f.Position) {
		c.add("position", CodeRequired)
	}
	if !oneOf(f.EmploymentType, ExperienceEmploymentTypes...) {
		c.add("employment_type", CodeInvalidValue)
	}
	for i, a := range f.Achievements {
		if blank(a) {
			c.add("achievements["+strconv.Itoa(i)+"]", CodeRequired)
		}
	}
	checkDates(&c, f.StartDate, f.EndDate, f.IsCurrent)
	return c.err()
}

// Experience is one work experience (ERD §5.3).
type Experience struct {
	ID        uuid.UUID
	ProfileID uuid.UUID
	ExperienceFields
	CreatedAt time.Time
	UpdatedAt time.Time
}

// PortfolioTypes are the portfolio link types (ERD §5.8).
var PortfolioTypes = []string{"github", "behance", "linkedin", "website", "other"}

// PortfolioFields are the editable fields of a portfolio link (FR-210).
type PortfolioFields struct {
	Title       string
	URL         string
	Type        string
	Description *string
}

// Validate checks the portfolio rules: the URL is an absolute http(s) URL.
func (f PortfolioFields) Validate() error {
	var c checker
	if blank(f.Title) {
		c.add("title", CodeRequired)
	}
	if !ValidWebURL(f.URL) {
		c.add("url", CodeInvalidURL)
	}
	if !oneOf(f.Type, PortfolioTypes...) {
		c.add("type", CodeInvalidValue)
	}
	return c.err()
}

// Portfolio is one portfolio link (ERD §5.8).
type Portfolio struct {
	ID        uuid.UUID
	ProfileID uuid.UUID
	PortfolioFields
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Skill categories and levels (ERD §5.4, §5.5).
var (
	SkillCategories = []string{"technical", "soft", "language", "tool"}
	SkillLevels     = []string{"beginner", "intermediate", "advanced", "expert"}
)

// Skill is a master skill (FR-206).
type Skill struct {
	ID       uuid.UUID
	Name     string
	Category string
	IconKey  *string
}

// UserSkill is a skill on a profile (FR-207).
type UserSkill struct {
	ID         uuid.UUID
	ProfileID  uuid.UUID
	SkillID    uuid.UUID
	Name       string
	Category   string
	Level      string
	Verified   bool
	VerifiedAt *time.Time
	// VerificationReferenceID is the AI assessment that verified the skill
	// and VerificationScore its score (FR-635, ADR-0026 §7).
	VerificationReferenceID *uuid.UUID
	VerificationScore       *int16
}

// MaxVideoSeconds is the video CV duration limit (FR-211).
const MaxVideoSeconds = 60

// ValidVideoDuration reports whether a video CV duration is allowed.
func ValidVideoDuration(seconds int) bool { return seconds >= 1 && seconds <= MaxVideoSeconds }

// VideoCv is one video CV (ERD §5.9).
type VideoCv struct {
	ID              uuid.UUID
	ProfileID       uuid.UUID
	ObjectKey       string
	ThumbnailKey    *string
	DurationSeconds int
	FileType        string
	UploadedAt      time.Time
}
