// Package jobs holds the job posting use cases of the Job service (SRS
// FR-301–FR-310): drafts, partial updates, soft delete, publish with a post
// entitlement (TDD §6.2), close, duplicate, the my-jobs list, the category
// tree, the plan change that unfeatures listings (FR-514), deadline expiry
// and the job reads AI makes over gRPC. Adapters implement the ports in
// this file.
package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// ListFilter selects a page of an organization's jobs (FR-306).
type ListFilter struct {
	Status         *domain.JobStatus
	ByApplications bool
	Limit, Offset  int
}

// Cursor is the keyset position of the active-jobs listing.
type Cursor struct {
	PostedAt time.Time
	ID       uuid.UUID
}

// Tx is the unit of work over the job schema. Job reads are scoped by
// organization, so another organization's job is domain.ErrNotFound.
type Tx interface {
	// MemberByUser is the membership of a user in a live organization.
	MemberByUser(ctx context.Context, userID uuid.UUID) (domain.Member, error)
	Organization(ctx context.Context, id uuid.UUID) (domain.Organization, error)

	Category(ctx context.Context, id uuid.UUID) (domain.Category, error)
	Categories(ctx context.Context) ([]domain.Category, error)

	// JobSlugsWithPrefix returns the job slugs equal to base or of the form
	// base-<n>, deleted jobs included.
	JobSlugsWithPrefix(ctx context.Context, base string) ([]string, error)
	// InsertJob fails with domain.ErrSlugTaken when the slug is in use.
	InsertJob(ctx context.Context, j domain.Job) error
	Job(ctx context.Context, orgID, id uuid.UUID) (domain.Job, error)
	// LockJob reads a job FOR UPDATE, so changes of one job run one after
	// another (a publish holds it across the entitlement reservation).
	LockJob(ctx context.Context, orgID, id uuid.UUID) (domain.Job, error)
	// JobByID reads any live job (admin reads).
	JobByID(ctx context.Context, id uuid.UUID) (domain.Job, error)
	// UpdateJob writes every mutable field of j.
	UpdateJob(ctx context.Context, j domain.Job) error
	DeleteJob(ctx context.Context, orgID, id uuid.UUID, at time.Time) (bool, error)
	ListJobs(ctx context.Context, orgID uuid.UUID, f ListFilter) ([]domain.Job, error)
	CountJobs(ctx context.Context, orgID uuid.UUID) (map[domain.JobStatus]int64, error)
	// ActiveJobs lists active public jobs posted at or after since (when
	// set), after the cursor (when set), newest first.
	// ActiveJobs lists active public jobs, plus the campus-only jobs of the
	// given campus organizations.
	ActiveJobs(ctx context.Context, since *time.Time, after *Cursor, campuses []uuid.UUID, limit int) ([]domain.Job, error)
	// ExpireJobs marks active jobs whose deadline is before today expired.
	ExpireJobs(ctx context.Context, today, at time.Time) (int64, error)
	// ClearPremium drops the featured and/or sponsored flag of every job of
	// the organization.
	ClearPremium(ctx context.Context, orgID uuid.UUID, featured, sponsored bool, at time.Time) (int64, error)

	// SeekerApplicationRefs lists every application of a seeker (S8).
	SeekerApplicationRefs(ctx context.Context, userID uuid.UUID) ([]Application, error)

	// JobSummaries returns the display data of the live jobs among ids
	// (GetJobSummaries, S11).
	JobSummaries(ctx context.Context, ids []uuid.UUID) ([]JobSummary, error)

	// AddEvent writes an event to the transactional outbox.
	AddEvent(ctx context.Context, e outbox.Event) error
}

// Store runs fn in one database transaction, committing only when fn
// returns nil.
type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}

// Entitlements is what an organization's plan allows now (Payment
// GetOrganizationEntitlements).
type Entitlements struct {
	// PlanName is nil without an active subscription or trial.
	PlanName   *string
	Trial      bool
	ValidUntil *time.Time
	// Unlimited is the campus partnership plan.
	Unlimited         bool
	SubscriptionPosts int32
	Credits           int32
	Featured          bool
	Sponsored         bool
	// Analytics gates the employer analytics (API.md §6.13, ADR-0020).
	Analytics bool
}

// EntitlementService is Payment's entitlement API (TDD §6.2). Reserve fails
// with domain.ErrEntitlementRequired when no post is left; every method
// fails with domain.ErrUnavailable when Payment cannot answer; Commit and
// Release fail with domain.ErrConflict for a stale generation or a
// reservation in the wrong state.
type EntitlementService interface {
	Reserve(ctx context.Context, orgID, jobID uuid.UUID, key string) (int32, error)
	Commit(ctx context.Context, orgID, jobID uuid.UUID, generation int32, key string) error
	Release(ctx context.Context, orgID, jobID uuid.UUID, generation int32, key string) error
	Get(ctx context.Context, orgID uuid.UUID) (Entitlements, error)
}

// SkillDirectory resolves master-list skills (User GetSkills). Unknown ids
// are missing from the result; it fails with domain.ErrUnavailable when
// User cannot answer.
type SkillDirectory interface {
	Resolve(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error)
}

// ErrBadPageToken reports that the page token of the active-jobs listing is malformed.
var ErrBadPageToken = errors.New("bad page token")
