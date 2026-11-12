package domain

import (
	"time"

	"github.com/google/uuid"
)

// PromptJobMatch is the semantic assist prompt of the recommendations
// (FR-607, ADR-0025 §3).
const PromptJobMatch = "job_match"

// Reason kinds of a recommendation (FR-603, ADR-0025 §4). They are stored
// structured and rendered in the request language at read time.
const (
	ReasonSkills          = "skills"
	ReasonLocation        = "location"
	ReasonRemote          = "remote"
	ReasonExperienceLevel = "experience_level"
	ReasonExperienceYears = "experience_years"
	ReasonEmploymentType  = "employment_type"
	ReasonSalary          = "salary"
	ReasonEducation       = "education"
	ReasonSemantic        = "semantic"
)

// Reason is one structured match reason.
type Reason struct {
	Kind   string   `json:"kind"`
	Values []string `json:"values,omitempty"`
}

// JobOrganization is the organization display data of a recommended job.
type JobOrganization struct {
	ID       uuid.UUID `json:"id"`
	Type     string    `json:"type"`
	Name     string    `json:"name"`
	LogoKey  string    `json:"logo_key,omitempty"`
	Verified bool      `json:"verified"`
}

// JobSnapshot is the display data of a recommended job, taken at generation
// time (ADR-0025 §7). Zero salaries mean "not set".
type JobSnapshot struct {
	Slug            string `json:"slug"`
	Title           string `json:"title"`
	EmploymentType  string `json:"employment_type"`
	ExperienceLevel string `json:"experience_level"`
	City            string `json:"city,omitempty"`
	Province        string `json:"province,omitempty"`
	IsRemote        bool   `json:"is_remote"`
	// Visibility is public or campus_only (S13, ADR-0025 §12).
	Visibility   string          `json:"visibility,omitempty"`
	SalaryMin    int64           `json:"salary_min,omitempty"`
	SalaryMax    int64           `json:"salary_max,omitempty"`
	Organization JobOrganization `json:"organization"`
}

// Recommendation is one cached recommendation (ERD §9.5).
type Recommendation struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	JobID         uuid.UUID
	Score         float64
	Reasons       []Reason
	MatchedSkills []string
	GapSkills     []string
	Job           JobSnapshot
	Dismissed     bool
	GeneratedAt   time.Time
}

// RecommendationRun records one regeneration of a seeker's list
// (ADR-0025 §5).
type RecommendationRun struct {
	UserID      uuid.UUID
	ProfileHash string
	GeneratedAt time.Time
	// Invalidated is set when a job was published after GeneratedAt.
	Invalidated bool
	// CampusIDs are the campuses that verified the seeker at generation, so
	// a campus-only posting invalidates only their students' lists.
	CampusIDs []uuid.UUID
}

// Job visibilities (ADR-0025 §12).
const (
	VisibilityPublic     = "public"
	VisibilityCampusOnly = "campus_only"
)

// Recommendation limits (ADR-0025 §1, §5, §8).
const (
	RecommendationKeep       = 50
	RecommendationMaxLimit   = 50
	RecommendationDefLimit   = 10
	RecommendationDefMinimum = 50.0
	RecommendationMaxAge     = 24 * time.Hour
)
