// Package domain holds the entities, value objects and errors of the Admin
// service for user management, organization verification, job moderation,
// the dashboard and the moderation log (SRS FR-701–FR-713, FR-721;
// ADR-0029), and for reports, platform statistics, billing administration
// and the CMS (FR-714–FR-720, FR-722; ADR-0030). It imports nothing from
// app, transport or adapter.
package domain

import (
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
)

// Errors the transport maps to HTTP (ADR-0029, API.md §15).
var (
	// ErrRoleNotAllowed is a caller that is not an admin (403 ROLE_NOT_ALLOWED).
	ErrRoleNotAllowed = errors.New("role not allowed")
	// ErrNotFound is an unknown or deleted resource (404).
	ErrNotFound = errors.New("not found")
	// ErrInvalidState is an action the resource's state does not allow, an
	// action on an admin account or on the caller itself (409 INVALID_STATE).
	ErrInvalidState = errors.New("invalid state")
	// ErrForbidden is an action the owning service refused for the caller
	// (403 FORBIDDEN).
	ErrForbidden = errors.New("forbidden")
	// ErrInvalidArgument is a request the owning service rejected as
	// invalid (422 VALIDATION_FAILED).
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrUnavailable is an owning service that cannot answer (503).
	ErrUnavailable = errors.New("service unavailable")
	// ErrAlreadyReported is a second open report by the same reporter on
	// the same target (409 ALREADY_REPORTED, ADR-0030 §1).
	ErrAlreadyReported = errors.New("already reported")
	// ErrSlugTaken is a plan or content slug already in use (409
	// SLUG_TAKEN, ADR-0030 §7, §8).
	ErrSlugTaken = errors.New("slug taken")
	// ErrPlanInUse is a plan delete while a subscription of the plan is
	// pending, active or suspended (409 PLAN_IN_USE, ADR-0030 §7).
	ErrPlanInUse = errors.New("plan in use")
)

// FieldError is a semantic validation failure of one request field (422).
type FieldError struct {
	Field string
	Code  string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Code }

// Field error codes.
const (
	CodeRequired = "required"
	CodeTooLong  = "too_long"
	CodeInvalid  = "invalid"
)

// RoleAdmin is the only role allowed on /admin/* (ADR-0029 §1).
const RoleAdmin = "admin"

// Actor is the authenticated caller.
type Actor struct {
	UserID uuid.UUID
	Role   string
}

// Paging limits of the admin tables (API.md §1.6).
const (
	DefaultPerPage = 20
	MaxPerPage     = 100
)

// PageRequest is a page of a page-based admin table.
type PageRequest struct {
	Page    int32
	PerPage int32
}

// Normalize applies the defaults and the cap.
func (p PageRequest) Normalize() PageRequest {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PerPage < 1 {
		p.PerPage = DefaultPerPage
	}
	if p.PerPage > MaxPerPage {
		p.PerPage = MaxPerPage
	}
	return p
}

// Offset is the number of rows before the page.
func (p PageRequest) Offset() int64 { return int64(p.Page-1) * int64(p.PerPage) }

// PageMeta describes a returned page.
type PageMeta struct {
	Page       int32
	PerPage    int32
	Total      int64
	TotalPages int32
}

// NewPageMeta builds the meta of page p of total rows.
func NewPageMeta(p PageRequest, total int64) PageMeta {
	var n int64
	if p.PerPage > 0 {
		n = (total + int64(p.PerPage) - 1) / int64(p.PerPage)
	}
	pages := int32(math.MaxInt32)
	if n < math.MaxInt32 {
		pages = int32(n)
	}
	return PageMeta{Page: p.Page, PerPage: p.PerPage, Total: total, TotalPages: pages}
}

// Page is one page of items.
type Page[T any] struct {
	Items []T
	Meta  PageMeta
}

// User is the admin view of an account (Auth AdminUserService).
type User struct {
	ID             uuid.UUID
	Email          string
	Role           string
	Status         string
	EmailVerified  bool
	LastLoginAt    *time.Time
	CreatedAt      time.Time
	DeletedAt      *time.Time
	SuspendedUntil *time.Time
	StatusReason   *string
}

// UserFilter filters the user table (FR-702); empty means any.
type UserFilter struct {
	Role   string
	Status string
	Query  string
	Sort   string
}

// AcademicMetadata is the campus metadata of an organization.
type AcademicMetadata struct {
	Accreditation *string  `json:"accreditation"`
	Faculties     []string `json:"faculties"`
	StudyPrograms []string `json:"study_programs"`
	StudentCount  *int32   `json:"student_count"`
}

// Organization is one row of the verification queue (FR-708).
type Organization struct {
	ID                 uuid.UUID
	Name               string
	Slug               string
	Type               string
	OwnerUserID        uuid.UUID
	VerificationStatus string
	VerificationNote   *string
	CreatedAt          time.Time
	UpdatedAt          time.Time
	VerifiedAt         *time.Time
	Description        *string
	Industry           *string
	Website            *string
	LocationCity       *string
	LocationProvince   *string
	EmployeeCount      *int32
	AcademicMetadata   *AcademicMetadata
	LogoURL            *string
	PhotoURLs          []string
}

// ReviewDecision is the admin decision on a pending organization.
type ReviewDecision string

// Review decisions (FR-709, FR-710).
const (
	ReviewVerify ReviewDecision = "verify"
	ReviewReject ReviewDecision = "reject"
)

// Job is one row of the moderation table (FR-711).
type Job struct {
	ID               uuid.UUID
	OrganizationID   uuid.UUID
	OrganizationName string
	// OrganizationSlug names the organization's public page (U6).
	OrganizationSlug string
	Title            string
	Slug             string
	// Description and Requirements are the content shown in the
	// moderation preview (U6, H-12); Requirements is nil when empty.
	Description      string
	Requirements     *string
	Status           string
	ModerationStatus string
	ModerationReason *string
	EmploymentType   string
	LocationCity     *string
	PostedAt         *time.Time
	CreatedAt        time.Time
	ModeratedAt      *time.Time
}

// JobAction is the admin decision on a job (FR-712, FR-713).
type JobAction string

// Job actions.
const (
	JobApprove JobAction = "approve"
	JobFlag    JobAction = "flag"
	JobRemove  JobAction = "remove"
)

// UserStats are the live user totals and the day's new accounts of Auth
// GetDailyStats.
type UserStats struct {
	TotalUsers int64
	ByRole     map[string]int64
	// NewByRole are the accounts created on the requested day, per role.
	NewByRole map[string]int64
}

// JobStats are the live totals of Job GetDailyStats.
type JobStats struct {
	TotalJobs            int64
	ActiveJobs           int64
	TotalApplications    int64
	TotalOrganizations   int64
	PendingVerifications int64
	// Counters of the requested day (S18 aggregator, ADR-0030 §4).
	JobsPosted            int64
	ApplicationsSubmitted int64
	OrganizationsCreated  int64
}

// Growth compares the last 30 complete days with the 30 days before them,
// in percent rounded to one decimal; a figure is nil when the earlier
// window has no rows or sums to 0 (ADR-0030 §6).
type Growth struct {
	Users        *float64
	Jobs         *float64
	Applications *float64
}

// Dashboard is the admin overview (FR-701, ADR-0029 §8, ADR-0030 §6).
// RevenueThisMonth is nil when Payment cannot answer.
type Dashboard struct {
	TotalUsers           int64
	TotalSeekers         int64
	TotalEmployers       int64
	TotalCampusUsers     int64
	TotalOrganizations   int64
	TotalJobs            int64
	TotalActiveJobs      int64
	TotalApplications    int64
	PendingVerifications int64
	PendingReports       *int64
	RevenueThisMonth     *int64
	Growth               *Growth
}

// Moderation log actions (ERD §10.2, ADR-0029 §7).
const (
	ActionApprove = "approve"
	ActionReject  = "reject"
	ActionSuspend = "suspend"
	ActionBan     = "ban"
	ActionVerify  = "verify"
	ActionDelete  = "delete"
	ActionRestore = "restore"
	ActionFlag    = "flag"
	// Report decisions (S18, ADR-0030 §3).
	ActionReview  = "review"
	ActionDismiss = "dismiss"
	ActionResolve = "resolve"
)

// Moderation log entity types.
const (
	EntityUser         = "user"
	EntityOrganization = "organization"
	EntityJob          = "job"
	EntityReport       = "report"
	// EntityCompanyReview is a Job company review (S20, ADR-0032 §5).
	EntityCompanyReview = "company_review"
)

// NewLog is a moderation log entry to write.
type NewLog struct {
	AdminID    uuid.UUID
	Action     string
	EntityType string
	EntityID   uuid.UUID
	OldValue   map[string]any
	NewValue   map[string]any
	Note       *string
}

// LogEntry is a stored moderation log entry. ActorEmail is the acting
// admin's masked email, filled by the use case from Auth (U6); nil when
// Auth does not know the account or cannot answer.
type LogEntry struct {
	ID         uuid.UUID
	AdminID    uuid.UUID
	ActorEmail *string
	Action     string
	EntityType string
	EntityID   uuid.UUID
	OldValue   map[string]any
	NewValue   map[string]any
	Note       *string
	CreatedAt  time.Time
}

// LogFilter filters the moderation log (FR-721); nil or empty means any.
// AdminEmail is the acting admin's email (U6), which the use case turns
// into AdminID through Auth; the store never sees it.
type LogFilter struct {
	AdminID    *uuid.UUID
	AdminEmail string
	Action     string
	EntityType string
	EntityID   *uuid.UUID
}
