package domain

import (
	"time"

	"github.com/google/uuid"
)

// Report target types (ERD §10.1).
const (
	TargetUser          = "user"
	TargetOrganization  = "organization"
	TargetJob           = "job"
	TargetMessage       = "message"
	TargetCompanyReview = "company_review"
)

// Report statuses (ERD §10.1, ADR-0030 §3).
const (
	ReportPending   = "pending"
	ReportReviewed  = "reviewed"
	ReportResolved  = "resolved"
	ReportDismissed = "dismissed"
)

// ReportAction is an admin decision on a report (ADR-0030 §3).
type ReportAction string

// Report actions.
const (
	ReportReview      ReportAction = "review"
	ReportDismiss     ReportAction = "dismiss"
	ReportWarn        ReportAction = "warn"
	ReportSuspendUser ReportAction = "suspend_user"
	ReportBanUser     ReportAction = "ban_user"
	ReportRemoveJob   ReportAction = "remove_job"
	ReportFlagJob     ReportAction = "flag_job"
)

// ReportTargetTypes are the valid target types.
var ReportTargetTypes = []string{TargetUser, TargetOrganization, TargetJob, TargetMessage, TargetCompanyReview}

// ReportReasons are the valid report reasons.
var ReportReasons = []string{"spam", "inappropriate", "fraud", "other"}

// AllowedFor reports whether the action applies to the target type.
func (a ReportAction) AllowedFor(targetType string) bool {
	switch a {
	case ReportReview, ReportDismiss, ReportWarn:
		return true
	case ReportSuspendUser, ReportBanUser:
		return targetType == TargetUser
	case ReportRemoveJob, ReportFlagJob:
		return targetType == TargetJob
	}
	return false
}

// Valid reports whether a is a known action.
func (a ReportAction) Valid() bool {
	switch a {
	case ReportReview, ReportDismiss, ReportWarn, ReportSuspendUser, ReportBanUser, ReportRemoveJob, ReportFlagJob:
		return true
	}
	return false
}

// From are the statuses the action may start from: only a pending report
// can be reviewed, and pending or reviewed ones dismissed or resolved.
func (a ReportAction) From() []string {
	if a == ReportReview {
		return []string{ReportPending}
	}
	return []string{ReportPending, ReportReviewed}
}

// To is the status the action leads to.
func (a ReportAction) To() string {
	switch a {
	case ReportReview:
		return ReportReviewed
	case ReportDismiss:
		return ReportDismissed
	}
	return ReportResolved
}

// LogAction is the moderation log action of the report row.
func (a ReportAction) LogAction() string {
	switch a {
	case ReportReview:
		return ActionReview
	case ReportDismiss:
		return ActionDismiss
	}
	return ActionResolve
}

// NewReport is a report to create.
type NewReport struct {
	ReporterID  uuid.UUID
	TargetType  string
	TargetID    uuid.UUID
	Reason      string
	Description *string
}

// Report is a stored report.
type Report struct {
	ID             uuid.UUID
	ReporterID     uuid.UUID
	TargetType     string
	TargetID       uuid.UUID
	Reason         string
	Description    *string
	Status         string
	ResolvedBy     *uuid.UUID
	ResolutionNote *string
	ResolvedAt     *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// ReportFilter filters the report table (FR-714); empty means any.
type ReportFilter struct {
	Status     string
	TargetType string
}

// ReportDecision is an admin decision to store: the report moves to To
// when its status is still one of From.
type ReportDecision struct {
	ReportID uuid.UUID
	AdminID  uuid.UUID
	From     []string
	To       string
	Note     *string
}

// Report target resolutions (U6, H-11): how the label and link of a
// report's target were read from the owning service.
const (
	// TargetResolved is a target the owning service returned.
	TargetResolved = "resolved"
	// TargetMissing is a target the owning service no longer has.
	TargetMissing = "missing"
	// TargetGeneric is a target type Admin does not look up (message,
	// company_review); the client shows a generic label.
	TargetGeneric = "generic"
	// TargetUnavailable is a lookup that failed; the client may retry.
	TargetUnavailable = "unavailable"
)

// ReportTarget is the label and link of a report's target. Label and Ref
// are nil when there is none.
type ReportTarget struct {
	Label      *string
	Ref        *string
	Resolution string
}

// ReportView is a report with its target as the admin sees it.
type ReportView struct {
	Report
	Target ReportTarget
}

// JobSummary is the display data of a job (Job GetJobSummaries).
type JobSummary struct {
	ID    uuid.UUID
	Title string
	Slug  string
	// Listed is true when the job is active, not rejected by moderation and
	// its organization is live.
	Listed bool
	// Visibility is public or campus_only; only a public job has a page
	// anyone, the admin included, can open.
	Visibility string
}

// JobVisibilityPublic is the visibility of a job anyone can open.
const JobVisibilityPublic = "public"

// OrganizationSummary is the display data of an organization (Job
// GetOrganizationSummaries).
type OrganizationSummary struct {
	ID   uuid.UUID
	Name string
	Slug string
}

// UserSummary is the display data of a user (User GetUserSummaries).
// FullName is empty when the profile has no name yet.
type UserSummary struct {
	ID       uuid.UUID
	FullName string
}
