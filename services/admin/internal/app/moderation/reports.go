package moderation

import (
	"context"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// maxReportDescriptionLen is the report description limit (ADR-0030 §1).
const maxReportDescriptionLen = 1000

// ReportInput is a report to create (POST /reports).
type ReportInput struct {
	TargetType  string
	TargetID    uuid.UUID
	Reason      string
	Description *string
}

// ResolveInput is an admin decision on a report (FR-715).
type ResolveInput struct {
	Action       domain.ReportAction
	Note         *string
	DurationDays *int32
}

// CreateReport creates a pending report for any authenticated role
// (ADR-0030 §1). The target is a logical reference Admin does not check; a
// user report on the caller itself is refused.
func (s *Service) CreateReport(ctx context.Context, a domain.Actor, in ReportInput) (domain.Report, error) {
	if !slices.Contains(domain.ReportTargetTypes, in.TargetType) {
		return domain.Report{}, &domain.FieldError{Field: "target_type", Code: domain.CodeInvalid}
	}
	if !slices.Contains(domain.ReportReasons, in.Reason) {
		return domain.Report{}, &domain.FieldError{Field: "reason", Code: domain.CodeInvalid}
	}
	if in.TargetType == domain.TargetUser && in.TargetID == a.UserID {
		return domain.Report{}, &domain.FieldError{Field: "target_id", Code: domain.CodeInvalid}
	}
	var desc *string
	if in.Description != nil {
		if utf8.RuneCountInString(*in.Description) > maxReportDescriptionLen {
			return domain.Report{}, &domain.FieldError{Field: "description", Code: domain.CodeTooLong}
		}
		desc = optional(strings.TrimSpace(*in.Description))
	}
	return s.d.Reports.Create(ctx, domain.NewReport{
		ReporterID: a.UserID, TargetType: in.TargetType, TargetID: in.TargetID, Reason: in.Reason, Description: desc,
	})
}

// ListReports implements FR-714; each report carries its target's label
// and link (U6, H-11).
func (s *Service) ListReports(ctx context.Context, a domain.Actor, f domain.ReportFilter, p domain.PageRequest) (domain.Page[domain.ReportView], error) {
	if err := authorize(a); err != nil {
		return domain.Page[domain.ReportView]{}, err
	}
	p = p.Normalize()
	items, total, err := s.d.Reports.List(ctx, f, p.Offset(), p.PerPage)
	if err != nil {
		return domain.Page[domain.ReportView]{}, err
	}
	return domain.Page[domain.ReportView]{Items: s.withTargets(ctx, items), Meta: domain.NewPageMeta(p, total)}, nil
}

// ResolveReport implements FR-715 (ADR-0030 §3): the input is checked, the
// report must allow the action, the side action runs in the owning service
// on a mutation context, then the report update and its log rows are
// written in one transaction. A failed side action leaves the report as it
// was; when the report update fails after a successful side action, the
// side action's log row is still written on its own. The answer carries
// the target's label and link like the list (U6, H-11).
func (s *Service) ResolveReport(ctx context.Context, a domain.Actor, id uuid.UUID, in ResolveInput) (domain.ReportView, error) {
	if err := authorize(a); err != nil {
		return domain.ReportView{}, err
	}
	if !in.Action.Valid() {
		return domain.ReportView{}, &domain.FieldError{Field: "action", Code: domain.CodeInvalid}
	}
	note, err := resolveNote(in)
	if err != nil {
		return domain.ReportView{}, err
	}
	if in.Action == domain.ReportSuspendUser {
		if in.DurationDays == nil {
			return domain.ReportView{}, &domain.FieldError{Field: "duration_days", Code: domain.CodeRequired}
		}
		if *in.DurationDays < minSuspendDays || *in.DurationDays > maxSuspendDays {
			return domain.ReportView{}, &domain.FieldError{Field: "duration_days", Code: domain.CodeInvalid}
		}
	}
	r, err := s.d.Reports.Get(ctx, id)
	if err != nil {
		return domain.ReportView{}, err
	}
	if !in.Action.AllowedFor(r.TargetType) {
		return domain.ReportView{}, &domain.FieldError{Field: "action", Code: domain.CodeInvalid}
	}
	if !slices.Contains(in.Action.From(), r.Status) {
		return domain.ReportView{}, domain.ErrInvalidState
	}
	side, err := s.reportSideAction(ctx, a, r, in, note)
	if err != nil {
		return domain.ReportView{}, err
	}
	to := in.Action.To()
	logs := make([]domain.NewLog, 0, 2)
	if side != nil {
		logs = append(logs, *side)
	}
	logs = append(logs, domain.NewLog{
		AdminID: a.UserID, Action: in.Action.LogAction(), EntityType: domain.EntityReport, EntityID: r.ID,
		OldValue: map[string]any{"status": r.Status},
		NewValue: map[string]any{"status": to, "action": string(in.Action)},
		Note:     optional(note),
	})
	// Like the S17 log write, the decision survives a client that goes away
	// after the side action.
	out, err := s.d.Reports.Decide(context.WithoutCancel(ctx), domain.ReportDecision{
		ReportID: r.ID, AdminID: a.UserID, From: in.Action.From(), To: to, Note: optional(note),
	}, logs)
	if err != nil {
		if side != nil {
			s.d.Logger.ErrorContext(ctx, "report decision not stored after its side action succeeded",
				"report_id", r.ID.String(), "action", string(in.Action), "admin_id", a.UserID.String(), "error", err.Error())
			// The side action happened in the owning service, so its log row
			// is written on its own like an S17 action (ADR-0030 §3). A failed
			// write is logged by s.log; the decision's error is the answer.
			_ = s.log(ctx, *side)
		}
		return domain.ReportView{}, err
	}
	return s.withTargets(ctx, []domain.Report{out})[0], nil
}

// resolveNote checks the note: at most 500 characters as sent, then
// trimmed; required for suspend_user and ban_user.
func resolveNote(in ResolveInput) (string, error) {
	needed := in.Action == domain.ReportSuspendUser || in.Action == domain.ReportBanUser
	if in.Note == nil {
		if needed {
			return "", &domain.FieldError{Field: "note", Code: domain.CodeRequired}
		}
		return "", nil
	}
	if needed {
		return requiredReason("note", *in.Note)
	}
	if utf8.RuneCountInString(*in.Note) > maxReasonLen {
		return "", &domain.FieldError{Field: "note", Code: domain.CodeTooLong}
	}
	return strings.TrimSpace(*in.Note), nil
}

// reportSideAction runs the action in Auth or Job and returns the log row
// S17 writes for it (ADR-0029 §7), or nil for review, dismiss and warn.
func (s *Service) reportSideAction(ctx context.Context, a domain.Actor, r domain.Report, in ResolveInput, note string) (*domain.NewLog, error) {
	switch in.Action {
	case domain.ReportSuspendUser:
		days := *in.DurationDays
		return s.reportUserAction(ctx, a, r.TargetID, domain.ActionSuspend, note, func(ctx context.Context) (domain.User, error) {
			return s.d.Users.Suspend(ctx, a.UserID, r.TargetID, note, days)
		})
	case domain.ReportBanUser:
		return s.reportUserAction(ctx, a, r.TargetID, domain.ActionBan, note, func(ctx context.Context) (domain.User, error) {
			return s.d.Users.Ban(ctx, a.UserID, r.TargetID, note)
		})
	case domain.ReportRemoveJob:
		return s.reportJobAction(ctx, a, r, domain.JobRemove, note)
	case domain.ReportFlagJob:
		return s.reportJobAction(ctx, a, r, domain.JobFlag, note)
	}
	return nil, nil
}

// reportUserAction applies the S17 account guards (not the caller, not an
// admin account, not a deleted account) and runs the Auth RPC.
func (s *Service) reportUserAction(ctx context.Context, a domain.Actor, userID uuid.UUID, action, note string, rpc func(ctx context.Context) (domain.User, error)) (*domain.NewLog, error) {
	if userID == a.UserID {
		return nil, domain.ErrInvalidState
	}
	before, err := s.d.Users.Get(ctx, a.UserID, userID)
	if err != nil {
		return nil, err
	}
	if before.DeletedAt != nil {
		return nil, domain.ErrNotFound
	}
	if before.Role == domain.RoleAdmin {
		return nil, domain.ErrInvalidState
	}
	mctx, cancel := mutationContext(ctx)
	defer cancel()
	after, err := rpc(mctx)
	if err != nil {
		return nil, err
	}
	return &domain.NewLog{
		AdminID: a.UserID, Action: action, EntityType: domain.EntityUser, EntityID: userID,
		OldValue: userState(before), NewValue: userState(after), Note: optional(note),
	}, nil
}

// reportJobAction runs Job ModerateJob. Job requires a reason for flag and
// remove while the note is optional for these actions (ADR-0030 §3), so a
// blank note passes the report's reason instead.
func (s *Service) reportJobAction(ctx context.Context, a domain.Actor, r domain.Report, action domain.JobAction, note string) (*domain.NewLog, error) {
	reason := note
	if reason == "" {
		reason = r.Reason
	}
	mctx, cancel := mutationContext(ctx)
	defer cancel()
	j, prev, err := s.d.Jobs.Moderate(mctx, a.UserID, r.TargetID, action, reason, true)
	if err != nil {
		return nil, err
	}
	return &domain.NewLog{
		AdminID: a.UserID, Action: jobLogAction[action], EntityType: domain.EntityJob, EntityID: r.TargetID,
		OldValue: map[string]any{"moderation_status": prev},
		NewValue: map[string]any{"moderation_status": j.ModerationStatus},
		Note:     optional(reason),
	}, nil
}
