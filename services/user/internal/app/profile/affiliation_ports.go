package profile

// Ports of the student affiliation use cases (SRS FR-801–FR-805, ADR-0022).

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// evidenceKinds are the evidence file types: an image of the student ID
// card or a PDF document (FR-803).
var evidenceKinds = []s3x.Kind{s3x.KindJPEG, s3x.KindPNG, s3x.KindWEBP, s3x.KindPDF}

// CampusStudentQuery filters the affiliations of one campus.
type CampusStudentQuery struct {
	CampusID uuid.UUID
	// Status nil lists every status.
	Status *domain.AffiliationStatus
	// Q matches the name (substring) or student number (prefix); it is
	// matched literally.
	Q             string
	Limit, Offset int
}

// CampusStudent is an affiliation with its student's display data.
type CampusStudent struct {
	domain.Affiliation
	UserID    uuid.UUID
	FullName  string
	AvatarKey *string
}

// VerifiedCampusRef is a campus that verified a user.
type VerifiedCampusRef struct {
	CampusID   uuid.UUID
	VerifiedAt time.Time
}

// EvidenceRef is an evidence object due for removal.
type EvidenceRef struct {
	ID  uuid.UUID
	Key string
}

// AffiliationTx is the affiliation part of Tx. Reads that lock say so.
type AffiliationTx interface {
	ListAffiliations(ctx context.Context, profileID uuid.UUID) ([]domain.Affiliation, error)
	CountAffiliations(ctx context.Context, profileID uuid.UUID) (int, error)
	// AffiliationByNumber locks the profile's affiliation with a campus and
	// student number; domain.ErrNotFound when there is none.
	AffiliationByNumber(ctx context.Context, profileID, campusID uuid.UUID, number string) (domain.Affiliation, error)
	// OpenAffiliationExists reports a pending or verified affiliation of the
	// profile with the campus.
	OpenAffiliationExists(ctx context.Context, profileID, campusID uuid.UUID) (bool, error)
	// InsertAffiliation fails with domain.ErrDuplicate on a unique conflict.
	InsertAffiliation(ctx context.Context, a domain.Affiliation) error
	// ReopenAffiliation sets a rejected affiliation pending again with new
	// evidence; domain.ErrDuplicate on a unique conflict.
	ReopenAffiliation(ctx context.Context, a domain.Affiliation) error
	// CampusAffiliation locks one affiliation of a campus; another campus's
	// is domain.ErrNotFound.
	CampusAffiliation(ctx context.Context, campusID, id uuid.UUID) (domain.Affiliation, error)
	DecideAffiliation(ctx context.Context, a domain.Affiliation) error
	CampusAffiliationCounts(ctx context.Context, campusID uuid.UUID) (map[domain.AffiliationStatus]int64, error)
	// ListCampusStudents returns a page and the number of all matches.
	ListCampusStudents(ctx context.Context, q CampusStudentQuery) ([]CampusStudent, int64, error)
	CampusStudent(ctx context.Context, campusID, id uuid.UUID) (CampusStudent, error)
	VerifiedCampuses(ctx context.Context, userID uuid.UUID) ([]VerifiedCampusRef, error)
	// CampusStudentIDs pages the verified students of a campus by user id,
	// after the given id.
	CampusStudentIDs(ctx context.Context, campusID, after uuid.UUID, limit int) ([]uuid.UUID, error)
	// DueEvidence lists up to limit decided affiliations whose evidence is
	// older than cutoff, oldest decision first.
	DueEvidence(ctx context.Context, cutoff time.Time, limit int) ([]EvidenceRef, error)
	// ClearEvidence clears the evidence key when it is still key.
	ClearEvidence(ctx context.Context, id uuid.UUID, key string) error
}

// Campus is a live campus organization.
type Campus struct {
	ID   uuid.UUID
	Name string
}

// CampusInfo is what the badges show of a campus: its name and whether an
// admin verified the organization (FR-228).
type CampusInfo struct {
	Name     string
	Verified bool
}

// CampusDirectory reads campus organizations from the Job service
// (GetOrganizationSummaries, GetMemberOrganization; TDD §4.2). Every method
// fails with domain.ErrUnavailable when Job cannot be reached.
type CampusDirectory interface {
	// Campuses returns the live campus organizations among ids; unknown,
	// deleted and company organizations are absent.
	Campuses(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]CampusInfo, error)
	// MemberCampus is the campus organization userID belongs to;
	// domain.ErrOrganizationNotFound when the user has none or belongs to a
	// company.
	MemberCampus(ctx context.Context, userID uuid.UUID) (Campus, error)
}
