package domain

// Student affiliations with campus organizations (SRS FR-801, FR-803,
// FR-804, ERD §5.10, ADR-0022).

import (
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// AffiliationStatus is the verification state of an affiliation.
type AffiliationStatus string

// Affiliation statuses: a request starts pending; campus staff verify or
// reject it once.
const (
	AffiliationPending  AffiliationStatus = "pending"
	AffiliationVerified AffiliationStatus = "verified"
	AffiliationRejected AffiliationStatus = "rejected"
)

// Valid reports a known status.
func (s AffiliationStatus) Valid() bool {
	return s == AffiliationPending || s == AffiliationVerified || s == AffiliationRejected
}

// Affiliation errors.
var (
	// ErrInvalidState: the affiliation was already decided (409).
	ErrInvalidState = errors.New("invalid state")
	// ErrOrganizationNotFound: a campus user without a campus organization.
	ErrOrganizationNotFound = errors.New("organization not found")
	// ErrUnavailable: the Job service could not be reached (503).
	ErrUnavailable = errors.New("service unavailable")
)

// Affiliation limits (ADR-0022).
const (
	// MaxAffiliations caps the affiliation requests of one seeker.
	MaxAffiliations = 10
	// EvidenceRetention is how long evidence is kept after the decision
	// (ERD §15.3).
	EvidenceRetention = 30 * 24 * time.Hour
	// MinRejectReason and MaxRejectReason bound a rejection reason.
	MinRejectReason = 5
	MaxRejectReason = 500
)

// Affiliation links a seeker profile to a campus organization.
type Affiliation struct {
	ID              uuid.UUID
	ProfileID       uuid.UUID
	CampusOrgID     uuid.UUID
	StudentNumber   string
	AcademicEmail   *string
	EvidenceKey     *string
	Status          AffiliationStatus
	VerifiedBy      *uuid.UUID
	VerifiedAt      *time.Time
	RejectionReason *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

var studentNumberRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9./-]*$`)

// AffiliationInput is what a seeker submits.
type AffiliationInput struct {
	CampusOrgID   uuid.UUID
	StudentNumber string
	AcademicEmail *string
}

// Normalize trims the input and validates it: the student number is 3–50
// letters, digits, `.`, `-` or `/`; the academic email, when given, is a
// plain address of at most 255 characters.
func (in *AffiliationInput) Normalize() error {
	in.StudentNumber = strings.TrimSpace(in.StudentNumber)
	var fields []FieldError
	n := utf8.RuneCountInString(in.StudentNumber)
	switch {
	case n == 0:
		fields = append(fields, FieldError{"student_number", CodeRequired})
	case n < 3 || n > 50:
		fields = append(fields, FieldError{"student_number", CodeOutOfRange})
	case !studentNumberRe.MatchString(in.StudentNumber):
		fields = append(fields, FieldError{"student_number", CodeInvalidFormat})
	}
	if in.AcademicEmail != nil {
		e := strings.ToLower(strings.TrimSpace(*in.AcademicEmail))
		if e == "" {
			in.AcademicEmail = nil
		} else {
			a, err := mail.ParseAddress(e)
			if err != nil || a.Address != e || len(e) > 255 {
				fields = append(fields, FieldError{"academic_email", CodeInvalidFormat})
			}
			in.AcademicEmail = &e
		}
	}
	if in.CampusOrgID == uuid.Nil {
		fields = append(fields, FieldError{"campus_organization_id", CodeRequired})
	}
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

// NormalizeRejectReason trims a rejection reason and checks its length.
func NormalizeRejectReason(r string) (string, error) {
	r = strings.TrimSpace(r)
	n := utf8.RuneCountInString(r)
	if n == 0 {
		return "", Invalid("reason", CodeRequired)
	}
	if n < MinRejectReason || n > MaxRejectReason {
		return "", Invalid("reason", CodeOutOfRange)
	}
	return r, nil
}

// Decide moves a pending affiliation to verified or rejected; a decided
// one is ErrInvalidState.
func (a *Affiliation) Decide(status AffiliationStatus, by uuid.UUID, reason *string, at time.Time) error {
	if a.Status != AffiliationPending {
		return ErrInvalidState
	}
	a.Status = status
	a.VerifiedBy = &by
	a.VerifiedAt = &at
	a.RejectionReason = reason
	a.UpdatedAt = at
	return nil
}
