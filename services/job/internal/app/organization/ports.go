// Package organization holds the organization use cases of the Job service
// (SRS FR-221–FR-228): company and campus profiles, logo and photo uploads,
// culture, benefits and academic metadata, the verification request, member
// invitations by email, member removal, the public profile and the reads
// other services make over gRPC. Adapters implement the ports in this file.
package organization

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Tx is the unit of work over the job schema. Member and invitation queries
// are scoped by organization, so a record of another organization is
// domain.ErrNotFound.
type Tx interface {
	// SlugsWithPrefix returns the slugs equal to base or of the form
	// base-<n>, deleted organizations included.
	SlugsWithPrefix(ctx context.Context, base string) ([]string, error)
	// InsertOrganization fails with domain.ErrSlugTaken when the slug is in
	// use.
	InsertOrganization(ctx context.Context, o domain.Organization) error
	Organization(ctx context.Context, id uuid.UUID) (domain.Organization, error)
	// LockOrganization reads an organization FOR UPDATE: mutations of one
	// organization run one after another, so the photo cap holds.
	LockOrganization(ctx context.Context, id uuid.UUID) (domain.Organization, error)
	OrganizationBySlug(ctx context.Context, slug string) (domain.Organization, error)
	Organizations(ctx context.Context, ids []uuid.UUID) ([]domain.Organization, error)
	// UpdateOrganization writes every mutable field of o.
	UpdateOrganization(ctx context.Context, o domain.Organization, at time.Time) error

	// InsertMember fails with domain.ErrDuplicate when the user already
	// belongs to an organization.
	InsertMember(ctx context.Context, m domain.Member) error
	// DeleteStaleMemberships removes the user's memberships in soft-deleted
	// organizations.
	DeleteStaleMemberships(ctx context.Context, userID uuid.UUID) error
	// MemberByUser is the membership of a user in a live organization.
	MemberByUser(ctx context.Context, userID uuid.UUID) (domain.Member, error)
	Member(ctx context.Context, orgID, id uuid.UUID) (domain.Member, error)
	ListMembers(ctx context.Context, orgID uuid.UUID) ([]domain.Member, error)
	DeleteMember(ctx context.Context, orgID, id uuid.UUID) (bool, error)

	InsertInvitation(ctx context.Context, i domain.Invitation) error
	// RevokeOpenInvitations revokes every invitation of email that is
	// neither accepted nor revoked, expired ones included.
	RevokeOpenInvitations(ctx context.Context, orgID uuid.UUID, email string, at time.Time) error
	PendingInvitations(ctx context.Context, orgID uuid.UUID, now time.Time) ([]domain.Invitation, error)
	RevokePendingInvitation(ctx context.Context, orgID, id uuid.UUID, now time.Time) (bool, error)
	CountPendingInvitations(ctx context.Context, orgID uuid.UUID, now time.Time) (int, error)
	// Invitation reads an invitation by token hash without locking it.
	Invitation(ctx context.Context, tokenHash string) (domain.Invitation, error)
	// LockInvitation reads an invitation by token hash FOR UPDATE.
	LockInvitation(ctx context.Context, tokenHash string) (domain.Invitation, error)
	MarkInvitationAccepted(ctx context.Context, id, userID uuid.UUID, at time.Time) error

	// PublicActiveJobs lists at most limit active public jobs of the
	// organization, featured first, then newest.
	PublicActiveJobs(ctx context.Context, orgID uuid.UUID, limit int) ([]JobSummary, error)
}

// Store runs fn in one database transaction, committing only when fn
// returns nil.
type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}

// UploadKind is what an upload is for.
type UploadKind string

// Upload kinds.
const (
	UploadLogo  UploadKind = "logo"
	UploadPhoto UploadKind = "photo"
)

// MaxPhotoBytes is the size limit of one organization photo (FR-223).
const MaxPhotoBytes = 5 << 20

// UploadSpec is the bucket, size limit and allowed types of an upload kind
// (FR-222, FR-223, TDD §5.5).
type UploadSpec struct {
	Bucket   string
	MaxBytes int64
	Kinds    []s3x.Kind
}

// AllowsMIME reports whether a declared Content-Type is allowed.
func (s UploadSpec) AllowsMIME(ct string) bool {
	ct = strings.ToLower(strings.TrimSpace(strings.SplitN(ct, ";", 2)[0]))
	return slices.ContainsFunc(s.Kinds, func(k s3x.Kind) bool { return s3x.MIME(k) == ct })
}

// UploadSpecs maps each kind to its rules: jpg, png or webp, 2 MB for the
// logo and 5 MB for a photo.
var UploadSpecs = map[UploadKind]UploadSpec{
	UploadLogo:  {Bucket: s3x.BucketMedia, MaxBytes: s3x.MaxImageBytes, Kinds: s3x.ImageKinds},
	UploadPhoto: {Bucket: s3x.BucketMedia, MaxBytes: MaxPhotoBytes, Kinds: s3x.ImageKinds},
}

// Presigned is a URL the browser calls directly.
type Presigned struct {
	URL     string
	Method  string
	Headers map[string]string
	Expires time.Time
}

// ObjectStore is the Garage bucket access of the service (ADR-0012).
// PresignPut and Confirm fail with domain.ErrInvalidFile on a type, size or
// magic-byte mismatch (a missing object included); other errors are
// transient storage failures.
type ObjectStore interface {
	PresignPut(ctx context.Context, kind UploadKind, key, contentType string, length int64) (Presigned, error)
	Confirm(ctx context.Context, kind UploadKind, key string) error
	// Promote moves a confirmed upload from its staging key to its final
	// key; domain.ErrNotFound when the staging object is gone.
	Promote(ctx context.Context, kind UploadKind, staging, final string) error
	// PresignGet signs a 5-minute download URL for a browser.
	PresignGet(ctx context.Context, kind UploadKind, key string) (Presigned, error)
	Delete(ctx context.Context, kind UploadKind, key string) error
}

// Ticket records a presigned upload issued to a user, so confirm accepts
// only keys this user was given.
type Ticket struct {
	Key    string     `json:"key"`
	UserID uuid.UUID  `json:"user_id"`
	Kind   UploadKind `json:"kind"`
}

// TicketOwner and TicketKey let go-kit/uploadticket store a Ticket.
func (t Ticket) TicketOwner() uuid.UUID { return t.UserID }

// TicketKey is the object key of the ticket.
func (t Ticket) TicketKey() string { return t.Key }

// TicketStore keeps upload tickets for a TTL (Redis, go-kit/uploadticket),
// keyed by user and object key. Peek reads one; Take removes it atomically. Both fail with
// domain.ErrUploadNotFound when it is missing.
type TicketStore interface {
	Put(ctx context.Context, t Ticket, ttl time.Duration) error
	Peek(ctx context.Context, userID uuid.UUID, key string) (Ticket, error)
	Take(ctx context.Context, userID uuid.UUID, key string) (Ticket, error)
}

// Invite is a member invitation email (Notification TEMPLATE_MEMBER_INVITE).
type Invite struct {
	To               string
	Locale           string
	Link             string
	OrganizationName string
	// IdempotencyKey is unique per invitation, so a retry never sends twice.
	IdempotencyKey string
}

// ErrPermanent marks a Mailer error that a retry cannot fix (a rejected
// request or a refused caller), so the email is not tried again.
var ErrPermanent = errors.New("permanent mail error")

// Mailer sends invitation emails through Notification SendTransactionalEmail
// (one-time links never travel through NATS).
type Mailer interface {
	SendInvite(ctx context.Context, i Invite) error
}
