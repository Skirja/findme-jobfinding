package domain

import (
	"errors"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// ApplicationStatus is the tracking status of an application (ERD §6.5,
// FR-337).
type ApplicationStatus string

// Application statuses, in pipeline order; rejected ends any open one.
const (
	AppSubmitted   ApplicationStatus = "submitted"
	AppReviewed    ApplicationStatus = "reviewed"
	AppShortlisted ApplicationStatus = "shortlisted"
	AppInterview   ApplicationStatus = "interview"
	AppOffered     ApplicationStatus = "offered"
	AppRejected    ApplicationStatus = "rejected"
)

// ApplicationStatuses lists every status in pipeline order.
var ApplicationStatuses = []ApplicationStatus{
	AppSubmitted, AppReviewed, AppShortlisted, AppInterview, AppOffered, AppRejected,
}

// rank is the position of an open status in the pipeline.
var rank = map[ApplicationStatus]int{
	AppSubmitted: 0, AppReviewed: 1, AppShortlisted: 2, AppInterview: 3, AppOffered: 4,
}

// Valid reports whether s is a known status.
func (s ApplicationStatus) Valid() bool {
	_, open := rank[s]
	return open || s == AppRejected
}

// Final reports whether no change may follow s.
func (s ApplicationStatus) Final() bool { return s == AppOffered || s == AppRejected }

// CanMoveTo reports whether an employer may change s to next (ADR-0020):
// forward along the pipeline, skipping stages if wanted, or to rejected
// from any open status. The same status, a step back, a change to
// submitted and any change from a final status are refused.
func (s ApplicationStatus) CanMoveTo(next ApplicationStatus) bool {
	if s.Final() || !next.Valid() || next == AppSubmitted {
		return false
	}
	if next == AppRejected {
		return true
	}
	return rank[next] > rank[s]
}

// ErrAlreadyApplied reports a second application of a user to a job
// (FR-333).
var ErrAlreadyApplied = errors.New("already applied")

// ErrIdempotencyKeyReused reports an Idempotency-Key sent again with a
// different body.
var ErrIdempotencyKeyReused = errors.New("idempotency key reused")

// ErrResumeRequired reports a quick apply without any resume.
var ErrResumeRequired = errors.New("resume required")

// ErrResumeNotFound reports a resume that is not the caller's.
var ErrResumeNotFound = errors.New("resume not found")

// Application limits (ADR-0020).
const (
	MaxCoverLetter   = 5000
	MaxAnswers       = 20
	MaxAnswerKey     = 64
	MaxAnswerValue   = 2000
	MaxBulkStatus    = 100
	MaxIdempotentKey = 255
)

// Application is one seeker's application to one job (ERD §6.5).
type Application struct {
	ID          uuid.UUID
	JobID       uuid.UUID
	UserID      uuid.UUID
	Status      ApplicationStatus
	CoverLetter *string
	Answers     map[string]string
	Resume      ResumeSnapshot
	// IdempotencyKey and RequestHash identify the apply request that
	// created the application, so a retry can be replayed.
	IdempotencyKey  *string
	RequestHash     *string
	AppliedAt       time.Time
	StatusUpdatedAt time.Time
}

// ResumeSnapshot is the immutable resume copy taken at apply time (FR-341).
type ResumeSnapshot struct {
	SourceID    uuid.UUID
	ObjectKey   string
	FileName    string
	ContentType string
	Checksum    string
}

// ResumePath is the stable API path of an application's snapshot download
// (ERD §6.5 resume_url).
func ResumePath(applicationID uuid.UUID) string {
	return "/api/v1/applications/" + applicationID.String() + "/resume"
}

// ValidateApplyInput checks the free-text parts of an application.
func ValidateApplyInput(coverLetter *string, answers map[string]string) error {
	var fields []FieldError
	if coverLetter != nil && utf8.RuneCountInString(*coverLetter) > MaxCoverLetter {
		fields = append(fields, FieldError{Field: "cover_letter", Code: CodeOutOfRange})
	}
	bad := len(answers) > MaxAnswers
	for k, val := range answers {
		if k == "" || utf8.RuneCountInString(k) > MaxAnswerKey || utf8.RuneCountInString(val) > MaxAnswerValue {
			bad = true
		}
	}
	if bad {
		fields = append(fields, FieldError{Field: "answers", Code: CodeOutOfRange})
	}
	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}
