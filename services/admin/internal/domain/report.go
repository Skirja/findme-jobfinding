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
