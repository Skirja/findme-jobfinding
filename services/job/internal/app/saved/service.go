// Package saved holds the saved jobs, saved searches and job alerts use
// cases of the Job service (SRS FR-351–FR-356; ADR-0021). Adapters
// implement the ports in this file.
package saved

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// SubjectAlertTriggered is the alert event (API.md §14).
const SubjectAlertTriggered = "findme.job.alert_triggered.v1"

// Config holds the limits of the use cases (ADR-0021).
type Config struct {
	// MaxSearches caps the saved searches of one seeker.
	MaxSearches int
	// MaxAlertJobs caps the jobs of one alert.
	MaxAlertJobs int
	// DigestInterval is how often due daily/weekly searches are checked.
	DigestInterval time.Duration
	// Retention is how long job_alerts are kept (ERD §15); digest
	// candidates are limited to jobs posted within it.
	Retention time.Duration
	// DigestBatch is how many due searches one read returns.
	DigestBatch int
	// Location is the calendar of application deadlines (Asia/Jakarta).
	Location *time.Location
}

// DefaultConfig returns the limits recorded in ADR-0021.
func DefaultConfig() Config {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	return Config{
		MaxSearches: 20, MaxAlertJobs: 20, DigestInterval: 15 * time.Minute,
		Retention: 90 * 24 * time.Hour, DigestBatch: 200, Location: loc,
	}
}

// Deps are the ports of the service.
type Deps struct {
	Store Store
	// Campus checks a student's access to campus_only jobs (S10).
	Campus CampusAccess
	// Logos presigns organization logos; nil shows no logo.
	Logos  LogoSigner
	Clock  func() time.Time
	Logger *slog.Logger
}

// Service implements the saved jobs, saved searches and alert use cases.
type Service struct {
	cfg Config
	d   Deps
}

// New builds the service.
func New(cfg Config, d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.New(slog.DiscardHandler)
	}
	if cfg.Location == nil {
		cfg.Location = DefaultConfig().Location
	}
	return &Service{cfg: cfg, d: d}
}

// Actor is the caller, from the verified access token.
type Actor struct {
	UserID uuid.UUID
	Role   domain.Role
}

func (s *Service) now() time.Time { return s.d.Clock().UTC().Truncate(time.Microsecond) }

// today is the calendar date of deadlines.
func (s *Service) today() time.Time {
	t := s.d.Clock().In(s.cfg.Location)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func newID() uuid.UUID { return uuid.Must(uuid.NewV7()) }

// seeker refuses every role but seeker.
func seeker(a Actor) error {
	if a.Role != domain.RoleSeeker {
		return domain.ErrRoleNotAllowed
	}
	return nil
}

// Job is a saved job with its public fields.
type Job struct {
	JobID           uuid.UUID
	Slug            string
	Title           string
	Org             jobs.OrgCard
	EmploymentType  domain.EmploymentType
	ExperienceLevel domain.ExperienceLevel
	City, Province  *string
	IsRemote        bool
	SalaryMin       *int64
	SalaryMax       *int64
	Currency        string
	Deadline        *time.Time
	Status          domain.JobStatus
	PostedAt        time.Time
	SavedAt         time.Time
	LogoURL         *string
}

// Match is one job of one saved search's alert.
type Match struct {
	SearchID   uuid.UUID
	UserID     uuid.UUID
	SearchName string
	Job        domain.AlertJob
}

// DueSearch is a daily or weekly search whose window has passed, locked
// for this transaction.
type DueSearch struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Name      string
	Frequency domain.AlertFrequency
}

// Windows are the cut-offs of due digests: a daily search is due when its
// last alert (or creation) is at or before Daily, a weekly one at or before
// Weekly.
type Windows struct {
	Daily, Weekly time.Time
}

// Tx is the unit of work over the job schema.
type Tx interface {
	// SavableJob fails with domain.ErrNotFound unless the job's page
	// exists; it returns the audience campus of a campus_only job (nil for
	// a public one).
	SavableJob(ctx context.Context, jobID uuid.UUID) (*uuid.UUID, error)
	// InsertSavedJob reports false when the job was already saved.
	InsertSavedJob(ctx context.Context, userID, jobID uuid.UUID, at time.Time) (bool, error)
	SavedJobAt(ctx context.Context, userID, jobID uuid.UUID) (time.Time, error)
	DeleteSavedJob(ctx context.Context, userID, jobID uuid.UUID) error
	SavedJobs(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Job, int64, error)
	SavedAmong(ctx context.Context, userID uuid.UUID, jobIDs []uuid.UUID) (map[uuid.UUID]bool, error)

	// LockUserSearches serializes the cap check of the user's searches.
	LockUserSearches(ctx context.Context, userID uuid.UUID) error
	CountSearches(ctx context.Context, userID uuid.UUID) (int, error)
	InsertSearch(ctx context.Context, s domain.SavedSearch) error
	Searches(ctx context.Context, userID uuid.UUID) ([]domain.SavedSearch, error)
	// SearchOf reads and locks the user's search; another user's is
	// domain.ErrNotFound.
	SearchOf(ctx context.Context, userID, id uuid.UUID) (domain.SavedSearch, error)
	UpdateSearch(ctx context.Context, s domain.SavedSearch) error
	// DeleteSearch fails with domain.ErrNotFound when the user has no such
	// search.
	DeleteSearch(ctx context.Context, userID, id uuid.UUID) error

	// PrepareMatching sets the keyword match of the S7 search (trigram
	// threshold) for the rest of the transaction.
	PrepareMatching(ctx context.Context) error
	// InstantMatches are the instant searches a just-posted job matches,
	// skipping searches it was already alerted to.
	InstantMatches(ctx context.Context, jobID uuid.UUID, today time.Time) ([]Match, error)
	// DueSearchIDs are due daily/weekly searches after the cursor, by id.
	DueSearchIDs(ctx context.Context, w Windows, after uuid.UUID, limit int) ([]uuid.UUID, error)
	// LockDueSearch locks the search if still due and free; otherwise
	// domain.ErrNotFound.
	LockDueSearch(ctx context.Context, id uuid.UUID, w Windows) (DueSearch, error)
	// DigestMatches are the search's new matching jobs, newest first.
	DigestMatches(ctx context.Context, searchID uuid.UUID, today, postedAfter time.Time, limit int) ([]domain.AlertJob, error)
	// RecordAlert stores the alert and sets the search's last_alert_at.
	RecordAlert(ctx context.Context, searchID uuid.UUID, jobs []domain.AlertJob, at time.Time) error
	// DeleteAlertsBefore removes alerts sent before t.
	DeleteAlertsBefore(ctx context.Context, t time.Time) (int64, error)

	// AddEvent writes an event to the transactional outbox.
	AddEvent(ctx context.Context, e outbox.Event) error
}

// LogoSigner presigns an organization logo for 5 minutes (TDD §5.5).
type LogoSigner interface {
	LogoURL(ctx context.Context, key string) (string, error)
}

// Store runs fn in one database transaction, committing only when fn
// returns nil.
type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}
