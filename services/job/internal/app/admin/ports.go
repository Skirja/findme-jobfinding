// Package admin holds the admin use cases of the Job service (SRS FR-701,
// FR-708–FR-713, ADR-0029): the organization verification queue and
// review, the job moderation table and decisions, and the totals of the
// admin dashboard. Only the Admin service calls them (gRPC allowlist), on
// behalf of an actor with the admin role. Adapters implement the ports in
// this file.
package admin

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Tx is the unit of work over the job schema. Deleted organizations and
// jobs, and draft jobs, are domain.ErrNotFound and never listed.
type Tx interface {
	// ListOrganizations returns one page of the matching organizations,
	// oldest update first, and the number of all matches.
	ListOrganizations(ctx context.Context, f OrgFilter, p Page) ([]domain.Organization, int64, error)
	// LockOrganization reads an organization FOR UPDATE.
	LockOrganization(ctx context.Context, id uuid.UUID) (domain.Organization, error)
	// SetVerification writes the verification status, note and time of o.
	SetVerification(ctx context.Context, o domain.Organization, at time.Time) error
	// ListJobs returns one page of the matching jobs, newest first, and the
	// number of all matches.
	ListJobs(ctx context.Context, f JobFilter, p Page) ([]Job, int64, error)
	// LockJob reads a job FOR UPDATE.
	LockJob(ctx context.Context, id uuid.UUID) (Job, error)
	// SetModeration writes the moderation status, reason, admin and time
	// of j.
	SetModeration(ctx context.Context, j Job) error
	// Stats returns the live totals and the counters of [from, to).
	Stats(ctx context.Context, from, to time.Time) (Stats, error)
	// AddEvent writes an outbox event in the transaction.
	AddEvent(ctx context.Context, e outbox.Event) error
}

// Store runs fn in one database transaction, committing only when fn
// returns nil.
type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}

// MediaSigner signs the download URLs of organization logos and photos,
// the same way the public organization profile does (TDD §5.5).
type MediaSigner interface {
	PresignGet(ctx context.Context, kind organization.UploadKind, key string) (organization.Presigned, error)
}
