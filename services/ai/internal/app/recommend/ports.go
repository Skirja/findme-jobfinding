// Package recommend is the job recommendation use case (FR-601–FR-607,
// ADR-0025): it scores the active jobs against the seeker's profile with a
// deterministic rule score, lets the LLM rate the best candidates, caches
// the result per seeker and serves it until the cache is stale.
package recommend

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Skill is one skill on the seeker's profile.
type Skill struct {
	ID   uuid.UUID
	Name string
}

// Education is one education entry of the profile.
type Education struct {
	Degree       string
	FieldOfStudy string
}

// Experience is one work experience of the profile. End is zero when the
// experience is current.
type Experience struct {
	Position string
	Start    time.Time
	End      time.Time
	Current  bool
}

// Preferences are the seeker's job preferences (FR-214). Zero salaries and
// a nil Remote mean "not set".
type Preferences struct {
	EmploymentTypes  []string
	ExperienceLevels []string
	SalaryMin        int64
	SalaryMax        int64
	Remote           *bool
	// Industries are free-text preferred industries; jobs carry no
	// industry, so only the semantic assist weighs them (ADR-0025 §3).
	Industries []string
}

// Profile is the matching input read from User. Exists is false when the
// profile has not been created yet.
type Profile struct {
	Exists      bool
	Headline    string
	City        string
	Province    string
	Skills      []Skill
	Educations  []Education
	Experiences []Experience
	Preferences Preferences
	// Campuses are the campus organizations that verified the seeker
	// (User CheckCampusAudienceAccess); their campus-only jobs are
	// candidates too (ADR-0025 §12).
	Campuses []uuid.UUID
}

// Job is one active job from Job ListActiveJobs. Zero salaries mean "not
// set".
type Job struct {
	ID                 uuid.UUID
	OrganizationID     uuid.UUID
	Slug               string
	Title              string
	Description        string
	Requirements       string
	EmploymentType     string
	ExperienceLevel    string
	City               string
	Province           string
	IsRemote           bool
	SalaryMin          int64
	SalaryMax          int64
	ExperienceYearsMin int
	RequiredSkills     []uuid.UUID
	NiceSkills         []uuid.UUID
	// Visibility is public or campus_only; AudienceOrgID is the campus of
	// a campus-only job.
	Visibility    string
	AudienceOrgID uuid.UUID
}

// LiveJob is the current state of a cached job (Job GetJobSummaries).
type LiveJob struct {
	Title  string
	Slug   string
	Status string
}

// JobStatusActive is the only status a recommended job may have.
const JobStatusActive = "active"

// Profiles reads the matching profile; an unreachable User is
// domain.ErrUnavailable.
type Profiles interface {
	Profile(ctx context.Context, userID uuid.UUID) (Profile, error)
}

// Jobs reads Job. Every method returns domain.ErrUnavailable when Job
// cannot answer.
type Jobs interface {
	// ActiveJobs returns the newest active public jobs and the campus-only
	// jobs of the given campuses (at most limit).
	ActiveJobs(ctx context.Context, limit int, campuses []uuid.UUID) ([]Job, error)
	// AppliedJobIDs returns the jobs the seeker applied to.
	AppliedJobIDs(ctx context.Context, userID uuid.UUID) (map[uuid.UUID]bool, error)
	// LiveJobs returns the current state of jobs; unknown ones are omitted.
	LiveJobs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]LiveJob, error)
	// Organizations returns the display data of organizations; unknown ones
	// are omitted.
	Organizations(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]domain.JobOrganization, error)
}

// Skills names master-list skills; unknown ids are omitted.
type Skills interface {
	Names(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error)
}

// Logos turns an organization logo key into a short-lived URL.
type Logos interface {
	URL(ctx context.Context, key string) (string, error)
}

// LLM returns the schema-validated JSON answer of a prompt.
type LLM interface {
	Generate(ctx context.Context, p domain.Prompt) (json.RawMessage, error)
}

// Store persists recommendations and runs.
type Store interface {
	// Run returns the seeker's last run; found is false without one.
	Run(ctx context.Context, userID uuid.UUID) (run domain.RecommendationRun, found bool, err error)
	// DismissedJobIDs returns the jobs the seeker dismissed.
	DismissedJobIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
	// Replace stores a run and its recommendations in one transaction: the
	// non-dismissed rows become recs (a job already listed keeps its row
	// id), dismissed rows are never changed, and the dismissed rows of jobs
	// in dropDismissed are deleted.
	Replace(ctx context.Context, run domain.RecommendationRun, recs []domain.Recommendation, dropDismissed []uuid.UUID) error
	// List returns the non-dismissed recommendations, best first.
	List(ctx context.Context, userID uuid.UUID) ([]domain.Recommendation, error)
	// Delete removes recommendations of the seeker.
	Delete(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) error
	// Dismiss marks one of the seeker's recommendations dismissed; another
	// seeker's or an unknown id is domain.ErrNotFound.
	Dismiss(ctx context.Context, userID, id uuid.UUID) error
	// OldDismissed pages, by id, through the dismissed rows of any seeker
	// generated before before.
	OldDismissed(ctx context.Context, before time.Time, after uuid.UUID, limit int) ([]domain.Recommendation, error)
	// DeleteDismissed deletes dismissed rows by id.
	DeleteDismissed(ctx context.Context, ids []uuid.UUID) error
}

// Deps are the ports of the use case.
type Deps struct {
	Profiles Profiles
	Jobs     Jobs
	Skills   Skills
	Logos    Logos
	LLM      LLM
	Store    Store
	Clock    func() time.Time
	Logger   *slog.Logger
	// MaxJobs caps the active jobs scored per regeneration (default 2000).
	MaxJobs int
	// SemanticTimeout bounds the optional LLM assist (default 10 s).
	SemanticTimeout time.Duration
	// Async runs a background regeneration with the service's lifecycle
	// context, so shutdown cancels it (default: a new goroutine with a
	// background context).
	Async func(func(context.Context))
}
