// Package applications holds the application use cases of the Job service
// (SRS FR-331–FR-339, FR-341; ADR-0020): apply and quick apply with an
// immutable resume snapshot, the seeker's tracker, the employer's applicant
// list and status changes, the applicant projection fed by User and AI
// events (FR-340) and the employer analytics. Adapters implement the ports in this file.
package applications

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Target is a job that accepts applications now, with what the events of
// an application name.
type Target struct {
	JobID            uuid.UUID
	OrganizationID   uuid.UUID
	JobTitle         string
	OrganizationName string
	OwnerUserID      uuid.UUID
	// Audience is the campus of a campus_only job; nil for a public job.
	Audience *uuid.UUID
}

// JobRef is the job of an application as the seeker sees it.
type JobRef struct {
	ID      uuid.UUID
	Slug    string
	Title   string
	Status  domain.JobStatus
	OrgID   uuid.UUID
	OrgName string
	OrgSlug string
	LogoKey *string
}

// SeekerApplication is an application with its job.
type SeekerApplication struct {
	domain.Application
	Job JobRef
}

// SeekerFilter selects a page of the seeker's applications (FR-334).
type SeekerFilter struct {
	Status *domain.ApplicationStatus
	// JobID narrows the list to the application to one job.
	JobID *uuid.UUID
	// ByStatusUpdate sorts by the last status change instead of apply time.
	ByStatusUpdate bool
	Limit, Offset  int
}

// ApplicantFilter selects a page of a job's applicants (FR-336).
type ApplicantFilter struct {
	Status      *domain.ApplicationStatus
	SkillID     *uuid.UUID
	MinAtsScore *int32
	// BadgeSkillID keeps applicants holding an AI badge for the skill
	// (FR-340).
	BadgeSkillID *uuid.UUID
	ByAtsScore   bool
	Limit        int
	Offset       int
}

// Badge is one AI skill badge of the applicant projection (ADR-0026 §9);
// the projection stores the skill id, the list names it.
type Badge struct {
	ID       uuid.UUID
	SkillID  uuid.UUID
	Score    int32
	IssuedAt time.Time
}

// NamedBadge is a badge with its skill as the User master list names it.
type NamedBadge struct {
	Badge
	Skill Skill
}

// ApplicantRow is an application with the projection of its applicant.
type ApplicantRow struct {
	domain.Application
	AtsScore *int32
	Badges   []Badge
}

// OrgApplication is an application of the caller's organization, with the
// names its status event carries.
type OrgApplication struct {
	domain.Application
	JobTitle         string
	OrganizationName string
}

// ResumeAccess is what deciding who may download a snapshot needs.
type ResumeAccess struct {
	domain.Application
	OrganizationID uuid.UUID
}

// SkillProfile is the content of findme.user.skill_profile_updated.v1.
type SkillProfile struct {
	UserID         uuid.UUID
	Version        int64
	SkillIDs       []uuid.UUID
	VerifiedSkills []uuid.UUID
}

// ResumeAnalysis is the content of findme.resume.analysis_completed.v1.
type ResumeAnalysis struct {
	UserID     uuid.UUID
	ResumeID   uuid.UUID
	AtsScore   int32
	AnalyzedAt time.Time
}

// IssuedBadge is the content of findme.skill.badge_issued.v1.
type IssuedBadge struct {
	UserID   uuid.UUID
	SkillID  uuid.UUID
	BadgeID  uuid.UUID
	Score    int32
	IssuedAt time.Time
}

// ListingStat is one row of the listing analytics.
type ListingStat struct {
	JobID        uuid.UUID
	JobTitle     string
	Views        int64
	Applications int64
	// HireDays is the mean days from apply to offered, nil without offers.
	HireDays *float64
}

// Funnel is the hiring funnel of an organization.
type Funnel struct {
	ByStatus map[domain.ApplicationStatus]int64
	HireDays *float64
}

// OrgTotals are the organization analytics totals.
type OrgTotals struct {
	TotalJobs, ActiveJobs, TotalApplications int64
}

// Range is an inclusive UTC date range; a nil end is open.
type Range struct {
	From, To *time.Time
}

// Tx is the unit of work over the job schema.
type Tx interface {
	MemberByUser(ctx context.Context, userID uuid.UUID) (domain.Member, error)
	Organization(ctx context.Context, id uuid.UUID) (domain.Organization, error)

	// ApplyTarget reads a job that accepts applications on today (active,
	// public or campus_only, live, not rejected, deadline not passed) without
	// locking it; anything else is domain.ErrNotFound.
	ApplyTarget(ctx context.Context, jobID uuid.UUID, today time.Time) (Target, error)
	// ApplicationOf is the user's application to a job.
	ApplicationOf(ctx context.Context, jobID, userID uuid.UUID) (domain.Application, error)
	// InsertApplication fails with domain.ErrAlreadyApplied when the user
	// already applied to the job.
	InsertApplication(ctx context.Context, a domain.Application) error
	// CountApplication adds one to the job's application_count if the job
	// still accepts applications on today, and locks it against changes for
	// the transaction; otherwise it is domain.ErrNotFound. It is the last
	// statement of an apply, so the applies of one job wait on each other
	// only for this update and the commit.
	CountApplication(ctx context.Context, jobID uuid.UUID, today time.Time) error

	SeekerApplications(ctx context.Context, userID uuid.UUID, f SeekerFilter) ([]SeekerApplication, int64, error)
	SeekerApplication(ctx context.Context, userID, id uuid.UUID) (SeekerApplication, error)
	ResumeAccess(ctx context.Context, id uuid.UUID) (ResumeAccess, error)

	// JobOfOrganization fails with domain.ErrNotFound unless the live job
	// belongs to the organization.
	JobOfOrganization(ctx context.Context, orgID, jobID uuid.UUID) error
	Applicants(ctx context.Context, jobID uuid.UUID, f ApplicantFilter) ([]ApplicantRow, int64, error)
	// LockOrgApplications reads, FOR UPDATE, the applications among ids
	// whose job belongs to the organization; the others are missing.
	LockOrgApplications(ctx context.Context, orgID uuid.UUID, ids []uuid.UUID) ([]OrgApplication, error)
	SetApplicationStatus(ctx context.Context, id uuid.UUID, status domain.ApplicationStatus, at time.Time) error

	// ApplySkillProfile stores the profile unless a version at least as new
	// is stored; it reports whether it changed anything.
	ApplySkillProfile(ctx context.Context, p SkillProfile, eventID uuid.UUID, at time.Time) (bool, error)
	// ApplyResumeAnalysis stores the analysis, creating a missing row,
	// unless an analysis at least as new is stored; it reports whether it
	// changed anything.
	ApplyResumeAnalysis(ctx context.Context, a ResumeAnalysis, eventID uuid.UUID, at time.Time) (bool, error)
	// ApplySkillBadge stores the badge in place of the user's badge of the
	// same skill, creating a missing row.
	ApplySkillBadge(ctx context.Context, b IssuedBadge, eventID uuid.UUID, at time.Time) error

	ListingStats(ctx context.Context, orgID uuid.UUID, jobID *uuid.UUID, r Range) ([]ListingStat, error)
	Funnel(ctx context.Context, orgID uuid.UUID, r Range) (Funnel, error)
	OrgTotals(ctx context.Context, orgID uuid.UUID) (OrgTotals, error)

	// ReferencedSnapshots returns which of the keys an application
	// refers to.
	ReferencedSnapshots(ctx context.Context, keys []string) (map[string]bool, error)

	// AddEvent writes an event to the transactional outbox.
	AddEvent(ctx context.Context, e outbox.Event) error
}

// Store runs fn in one database transaction, committing only when fn
// returns nil.
type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}

// ResumeFile is the owner-checked resume metadata of User
// GetApplicationResume.
type ResumeFile struct {
	ID          uuid.UUID
	FileName    string
	ContentType string
	Checksum    string
	DownloadURL string
}

// ResumeSource reads a seeker's resume from User. A nil resumeID means the
// primary resume. It fails with domain.ErrResumeNotFound for a resume that
// is not the user's, domain.ErrResumeRequired when the user has no resume
// and domain.ErrUnavailable when User cannot answer.
type ResumeSource interface {
	ApplicationResume(ctx context.Context, userID uuid.UUID, resumeID *uuid.UUID) (ResumeFile, error)
}

// SnapshotFiles stores the resume copies of applications (findme-resumes).
// Download fails with domain.ErrInvalidFile above limit bytes and with
// domain.ErrUnavailable when the file cannot be read.
type SnapshotFiles interface {
	Download(ctx context.Context, url string, limit int64) ([]byte, error)
	Put(ctx context.Context, key, contentType string, body []byte) error
	Delete(ctx context.Context, key string) error
	// DownloadURL presigns a 5-minute GET of a stored copy.
	DownloadURL(ctx context.Context, key string) (string, time.Time, error)
	// Stale lists the keys of the copies (SnapshotPrefix) stored before
	// the given time.
	Stale(ctx context.Context, before time.Time) ([]string, error)
}

// SnapshotPrefix is the key prefix of every resume copy (ADR-0020).
const SnapshotPrefix = "job/applications/"

// Profile is a seeker's display data from User GetUserProfile.
type Profile struct {
	FullName     string
	Headline     *string
	City         *string
	AvatarKey    *string
	Completeness int32
}

// ProfileDirectory reads profiles from User. Unknown or deleted users are
// missing from the result; it fails with domain.ErrUnavailable when User
// cannot answer.
type ProfileDirectory interface {
	Profiles(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]Profile, error)
}

// Skill is a master-list skill from User GetSkills.
type Skill struct {
	Name     string
	Category string
}

// SkillCatalog names master-list skills (User GetSkills). Unknown ids are
// missing from the result; it fails with domain.ErrUnavailable when User
// cannot answer.
type SkillCatalog interface {
	Catalog(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]Skill, error)
}

// MediaSigner presigns 5-minute GETs of images in findme-media.
type MediaSigner interface {
	AvatarURL(ctx context.Context, key string) (string, error)
	LogoURL(ctx context.Context, key string) (string, error)
}

// PlanFeatures reads an organization's current plan (Payment
// GetOrganizationEntitlements).
type PlanFeatures interface {
	Get(ctx context.Context, orgID uuid.UUID) (jobs.Entitlements, error)
}
