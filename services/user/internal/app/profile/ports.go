// Package profile holds the seeker profile use cases of the User service
// (SRS FR-201–FR-214, FR-1202): the own profile and its lists, the skills
// master, presigned uploads of avatars, resumes and video CVs, the
// background resume parser, the authorized seeker read and the reads other
// services make over gRPC. Adapters implement the ports in this file.
package profile

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// Tx is the unit of work over the user_profile schema. Every child query
// is scoped to the profile ID, so a record of another profile is
// domain.ErrNotFound.
type Tx interface {
	// InsertProfile creates a profile; false when the user already has one.
	InsertProfile(ctx context.Context, p domain.Profile) (bool, error)
	ProfileByUserID(ctx context.Context, userID uuid.UUID) (domain.Profile, error)
	// LockProfile reads a profile FOR UPDATE: mutations of one profile run
	// one after another, so caps, counters and versions stay consistent.
	LockProfile(ctx context.Context, userID uuid.UUID) (domain.Profile, error)
	LockProfileByID(ctx context.Context, id uuid.UUID) (domain.Profile, error)
	UpdateProfileFields(ctx context.Context, p domain.Profile) error
	SetAvatar(ctx context.Context, profileID uuid.UUID, key *string, at time.Time) error
	SetCompleteness(ctx context.Context, profileID uuid.UUID, completeness int) error
	BumpProfileVersion(ctx context.Context, profileID uuid.UUID, at time.Time) (int64, error)
	TouchProfile(ctx context.Context, profileID uuid.UUID, at time.Time) error
	Counts(ctx context.Context, profileID uuid.UUID) (domain.Counts, error)

	ListEducations(ctx context.Context, profileID uuid.UUID) ([]domain.Education, error)
	Education(ctx context.Context, profileID, id uuid.UUID) (domain.Education, error)
	InsertEducation(ctx context.Context, e domain.Education) error
	UpdateEducation(ctx context.Context, e domain.Education) error
	DeleteEducation(ctx context.Context, profileID, id uuid.UUID) (bool, error)
	EducationExists(ctx context.Context, profileID uuid.UUID, institution string, start time.Time) (bool, error)

	ListExperiences(ctx context.Context, profileID uuid.UUID) ([]domain.Experience, error)
	Experience(ctx context.Context, profileID, id uuid.UUID) (domain.Experience, error)
	InsertExperience(ctx context.Context, e domain.Experience) error
	UpdateExperience(ctx context.Context, e domain.Experience) error
	DeleteExperience(ctx context.Context, profileID, id uuid.UUID) (bool, error)
	ExperienceExists(ctx context.Context, profileID uuid.UUID, company, position string, start time.Time) (bool, error)

	ListPortfolios(ctx context.Context, profileID uuid.UUID) ([]domain.Portfolio, error)
	Portfolio(ctx context.Context, profileID, id uuid.UUID) (domain.Portfolio, error)
	InsertPortfolio(ctx context.Context, p domain.Portfolio) error
	UpdatePortfolio(ctx context.Context, p domain.Portfolio) error
	DeletePortfolio(ctx context.Context, profileID, id uuid.UUID) (bool, error)

	// SearchSkills returns one page of the master list and the total.
	SearchSkills(ctx context.Context, q SkillQuery) ([]domain.Skill, int64, error)
	Skill(ctx context.Context, id uuid.UUID) (domain.Skill, error)
	// SkillsByIDs returns the master skills among ids; unknown ids are
	// absent.
	SkillsByIDs(ctx context.Context, ids []uuid.UUID) ([]domain.Skill, error)
	// UserSummaries returns the display data of the live profiles among
	// users (GetUserSummaries, S11); unknown users are absent.
	UserSummaries(ctx context.Context, users []uuid.UUID) ([]UserSummary, error)
	// SkillsByNames matches master skills case-insensitively.
	SkillsByNames(ctx context.Context, names []string) ([]domain.Skill, error)
	ListUserSkills(ctx context.Context, profileID uuid.UUID) ([]domain.UserSkill, error)
	UserSkill(ctx context.Context, profileID, id uuid.UUID) (domain.UserSkill, error)
	// InsertUserSkill fails with domain.ErrDuplicate when the skill is
	// already on the profile.
	InsertUserSkill(ctx context.Context, s domain.UserSkill, at time.Time) error
	// InsertUserSkillIfAbsent adds the skill unless it is already there.
	InsertUserSkillIfAbsent(ctx context.Context, s domain.UserSkill, at time.Time) (bool, error)
	UpdateUserSkillLevel(ctx context.Context, profileID, id uuid.UUID, level string, at time.Time) error
	DeleteUserSkill(ctx context.Context, profileID, id uuid.UUID) (bool, error)
	// SkillSet returns the skill IDs on the profile and the verified ones.
	SkillSet(ctx context.Context, profileID uuid.UUID) (all, verified []uuid.UUID, err error)

	ListResumes(ctx context.Context, profileID uuid.UUID) ([]domain.Resume, error)
	Resume(ctx context.Context, profileID, id uuid.UUID) (domain.Resume, error)
	PrimaryResume(ctx context.Context, profileID uuid.UUID) (domain.Resume, error)
	InsertResume(ctx context.Context, r domain.Resume) error
	ClearPrimaryResume(ctx context.Context, profileID uuid.UUID, at time.Time) error
	SetPrimaryResume(ctx context.Context, profileID, id uuid.UUID, at time.Time) error
	SoftDeleteResume(ctx context.Context, profileID, id uuid.UUID, at time.Time) error
	NewestResume(ctx context.Context, profileID uuid.UUID) (domain.Resume, error)
	ResetResumeParse(ctx context.Context, profileID, id uuid.UUID, at time.Time) error
	// ClaimPendingResume leases the oldest pending resume whose lease is
	// older than leaseBefore; domain.ErrNotFound when there is none.
	ClaimPendingResume(ctx context.Context, now, leaseBefore time.Time) (domain.Resume, error)
	// LockResume reads a resume, deleted or not, FOR UPDATE.
	LockResume(ctx context.Context, id uuid.UUID) (r domain.Resume, deleted bool, err error)
	FinishResumeParse(ctx context.Context, id uuid.UUID, status string, data *domain.ParsedResume, errCode *string, at time.Time) error

	ListVideoCvs(ctx context.Context, profileID uuid.UUID) ([]domain.VideoCv, error)
	InsertVideoCv(ctx context.Context, v domain.VideoCv) error
	SoftDeleteVideoCv(ctx context.Context, profileID, id uuid.UUID, at time.Time) (bool, error)

	// AffiliationTx holds the student affiliation queries (S10).
	AffiliationTx

	// VerificationTx holds the skill verification queries (S14).
	VerificationTx

	// AddEvent writes an event to the transactional outbox.
	AddEvent(ctx context.Context, e outbox.Event) error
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
	UploadAvatar UploadKind = "avatar"
	UploadResume UploadKind = "resume"
	UploadVideo  UploadKind = "video"
	// UploadEvidence is the student ID card or other affiliation evidence
	// (FR-803, S10).
	UploadEvidence UploadKind = "evidence"
)

// UploadSpec is the bucket, size limit and allowed types of an upload kind
// (FR-202, FR-208, FR-211, TDD §5.5).
type UploadSpec struct {
	Bucket   string
	MaxBytes int64
	Kinds    []s3x.Kind
	// Extensions are the file types stored for each allowed kind.
	Extensions []string
}

// AllowsMIME reports whether a declared Content-Type is allowed.
func (s UploadSpec) AllowsMIME(ct string) bool {
	ct = strings.ToLower(strings.TrimSpace(strings.SplitN(ct, ";", 2)[0]))
	return slices.ContainsFunc(s.Kinds, func(k s3x.Kind) bool { return s3x.MIME(k) == ct })
}

// UploadSpecs maps each kind to its rules.
var UploadSpecs = map[UploadKind]UploadSpec{
	UploadAvatar: {Bucket: s3x.BucketMedia, MaxBytes: s3x.MaxImageBytes, Kinds: s3x.ImageKinds, Extensions: []string{"jpg", "png", "webp"}},
	UploadResume: {Bucket: s3x.BucketResumes, MaxBytes: s3x.MaxResumeBytes, Kinds: s3x.ResumeKinds, Extensions: []string{domain.FilePDF, domain.FileDOCX}},
	UploadVideo:  {Bucket: s3x.BucketVideo, MaxBytes: s3x.MaxVideoBytes, Kinds: s3x.VideoKinds, Extensions: []string{"mp4", "webm"}},
	UploadEvidence: {Bucket: s3x.BucketResumes, MaxBytes: s3x.MaxResumeBytes, Kinds: evidenceKinds,
		Extensions: []string{"jpg", "png", "webp", domain.FilePDF}},
}

// Presigned is a URL the browser calls directly.
type Presigned struct {
	URL     string
	Method  string
	Headers map[string]string
	Expires time.Time
}

// Object is a confirmed upload: its size, file type and SHA-256.
type Object struct {
	Size   int64
	Ext    string
	SHA256 string
}

// ObjectStore is the Garage bucket access of the service (ADR-0012).
// Confirm and PresignPut fail with domain.ErrInvalidFile on a type, size or
// magic-byte mismatch (a missing object included); other errors are
// transient storage failures. Get fails with domain.ErrNotFound for a
// missing object.
type ObjectStore interface {
	PresignPut(ctx context.Context, kind UploadKind, key, contentType string, length int64) (Presigned, error)
	Confirm(ctx context.Context, kind UploadKind, key string) (Object, error)
	// Promote moves a confirmed upload from its staging key to its final
	// key (server-side copy, then delete of the staging object).
	Promote(ctx context.Context, kind UploadKind, staging, final string) error
	Get(ctx context.Context, kind UploadKind, key string) ([]byte, error)
	// PresignGet signs a download URL for a browser.
	PresignGet(ctx context.Context, kind UploadKind, key string) (Presigned, error)
	// PresignGetInternal signs a download URL for another service.
	PresignGetInternal(ctx context.Context, kind UploadKind, key string) (Presigned, error)
	Delete(ctx context.Context, kind UploadKind, key string) error
}

// Ticket records a presigned upload issued to a user, so confirm accepts
// only keys this user was given.
type Ticket struct {
	Key      string     `json:"key"`
	UserID   uuid.UUID  `json:"user_id"`
	Kind     UploadKind `json:"kind"`
	FileName string     `json:"file_name"`
}

// TicketOwner and TicketKey let go-kit/uploadticket store a Ticket.
func (t Ticket) TicketOwner() uuid.UUID { return t.UserID }

// TicketKey is the object key of the ticket.
func (t Ticket) TicketKey() string { return t.Key }

// TicketStore keeps upload tickets for a TTL (Redis, ADR-0011), keyed by
// user and object key, so a user can neither see nor consume another
// user's ticket. Peek reads one; Take removes it atomically, so exactly one
// confirm wins. Both fail with domain.ErrUploadNotFound when it is missing.
type TicketStore interface {
	Put(ctx context.Context, t Ticket, ttl time.Duration) error
	Peek(ctx context.Context, userID uuid.UUID, key string) (Ticket, error)
	Take(ctx context.Context, userID uuid.UUID, key string) (Ticket, error)
}

// ResumeParser extracts profile data from a resume file. A failure is a
// *domain.ParseError with a safe code.
type ResumeParser interface {
	Parse(ctx context.Context, fileType string, data []byte) (domain.ParsedResume, error)
}
