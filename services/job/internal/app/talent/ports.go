// Package talent holds the talent pool use cases of the Job service (SRS
// FR-361–FR-363, ADR-0028): the employer's candidate search over the
// applicant search projection, candidate invitations to apply, the seeker's
// invitations, and the talent columns of the projection fed by User events.
// Adapters implement the ports in this file.
package talent

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Invitation statuses (ERD §6.7).
const (
	StatusSent     = "sent"
	StatusAccepted = "accepted"
	StatusDeclined = "declined"
	StatusExpired  = "expired"
)

// Filter selects a page of the talent pool (FR-361). Nil fields do not
// filter.
type Filter struct {
	// Q is matched as a case-insensitive substring of the name or headline.
	Q               *string
	SkillID         *uuid.UUID
	BadgeSkillID    *uuid.UUID
	MinAtsScore     *int32
	LocationCity    *string
	EmploymentType  *string
	ExperienceLevel *string
	Limit, Offset   int
}

// Match is one candidate row of the projection.
type Match struct {
	UserID   uuid.UUID
	AtsScore *int32
}

// Target is a job of the caller's organization that an invitation names.
type Target struct {
	JobID uuid.UUID
	// Open tells whether the job accepts applications today.
	Open bool
	// Audience is the campus of a campus_only job; nil for a public job.
	Audience *uuid.UUID
}

// Invitation is one candidate invitation (ERD §6.7). Status is the stored
// status; Effective reports an expired one.
type Invitation struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	UserID         uuid.UUID
	JobID          uuid.UUID
	Message        *string
	Status         string
	CreatedAt      time.Time
	ExpiresAt      time.Time
}

// Effective is the status as the API reports it at now: a sent invitation
// past its expiry is expired.
func (i Invitation) Effective(now time.Time) string {
	if i.Status == StatusSent && !now.Before(i.ExpiresAt) {
		return StatusExpired
	}
	return i.Status
}

// JobRef is the job of an invitation as the seeker sees it.
type JobRef struct {
	Slug, Title string
	Status      domain.JobStatus
	Deadline    *time.Time
}

// OrgRef is the inviting organization as the seeker sees it.
type OrgRef struct {
	Name, Slug string
	LogoKey    *string
}

// SeekerInvitation is an invitation with its job and organization.
type SeekerInvitation struct {
	Invitation
	Job     JobRef
	Org     OrgRef
	Applied bool
}

// Profile is the content of findme.user.talent_profile_updated.v1.
type Profile struct {
	UserID           uuid.UUID
	Version          int64
	Discoverable     bool
	FullName         string
	Headline         *string
	City             *string
	EmploymentTypes  []string
	ExperienceLevels []string
}

// Tx is the unit of work over the job schema.
type Tx interface {
	MemberByUser(ctx context.Context, userID uuid.UUID) (domain.Member, error)
	Organization(ctx context.Context, id uuid.UUID) (domain.Organization, error)

	SearchTalent(ctx context.Context, f Filter) ([]Match, int64, error)
	// TalentVisible reports whether the user is in the talent pool.
	TalentVisible(ctx context.Context, userID uuid.UUID) (bool, error)
	// InviteTarget reads a live job of the organization; anything else is
	// domain.ErrNotFound.
	InviteTarget(ctx context.Context, orgID, jobID uuid.UUID, today time.Time) (Target, error)
	// InsertCandidateInvitation stores a new invitation; it reports false
	// and stores nothing when the organization already invited the user to
	// the job.
	InsertCandidateInvitation(ctx context.Context, inv Invitation) (bool, error)
	// RenewCandidateInvitation sends an expired invitation again (new
	// message, sent time and expiry); it reports false and changes nothing
	// unless the stored one is still sent and expired.
	RenewCandidateInvitation(ctx context.Context, inv Invitation) (bool, error)
	CandidateInvitationOf(ctx context.Context, orgID, userID, jobID uuid.UUID) (Invitation, error)

	SeekerInvitations(ctx context.Context, userID uuid.UUID, limit, offset int) ([]SeekerInvitation, int64, error)
	// SeekerInvitation is ErrNotFound for another user's invitation.
	SeekerInvitation(ctx context.Context, userID, id uuid.UUID) (SeekerInvitation, error)
	LockSeekerInvitation(ctx context.Context, userID, id uuid.UUID) (Invitation, error)
	SetCandidateInvitationStatus(ctx context.Context, id uuid.UUID, status string, at time.Time) error

	// ApplyTalentProfile stores the profile unless a version at least as
	// new is stored; it reports whether it changed anything.
	ApplyTalentProfile(ctx context.Context, p Profile, eventID uuid.UUID, at time.Time) (bool, error)
	// ForgetTalentUser empties a deleted user's projection row into a tombstone and erases their
	// invitations (ADR-0028).
	ForgetTalentUser(ctx context.Context, userID uuid.UUID, at time.Time) error
}

// Store runs fn in one database transaction, committing only when fn
// returns nil.
type Store interface {
	InTx(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}

// Skill is one skill of a candidate profile.
type Skill struct {
	ID       uuid.UUID
	Name     string
	Level    string
	Verified bool
}

// CandidateProfile is a candidate's display data from User GetUserProfile.
type CandidateProfile struct {
	FullName     string
	Headline     *string
	City         *string
	AvatarKey    *string
	Completeness int32
	Skills       []Skill
}

// Profiles reads candidate profiles from User. Unknown or deleted users
// are missing from the result; it fails with domain.ErrUnavailable when
// User cannot answer.
type Profiles interface {
	Candidates(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]CandidateProfile, error)
}

// Plans reads whether an organization's plan has the talent pool feature
// (Payment GetOrganizationEntitlements); domain.ErrUnavailable when Payment
// cannot answer.
type Plans interface {
	TalentPool(ctx context.Context, orgID uuid.UUID) (bool, error)
}

// CampusAccess reports whether a campus verified a seeker (User
// CheckCampusAudienceAccess); domain.ErrUnavailable when User cannot
// answer.
type CampusAccess interface {
	CampusAccess(ctx context.Context, userID, audience uuid.UUID) (bool, error)
}

// Media presigns 5-minute GETs of images in findme-media.
type Media interface {
	AvatarURL(ctx context.Context, key string) (string, error)
	LogoURL(ctx context.Context, key string) (string, error)
}
