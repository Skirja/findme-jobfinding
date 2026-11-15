package moderation_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation/moderationtest"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

func ptr[T any](v T) *T { return &v }

// pendingReport stores a report on target with the given status.
func pendingReport(f *fixture, targetType string, target uuid.UUID, status string) domain.Report {
	r := domain.Report{
		ID: uuid.Must(uuid.NewV7()), ReporterID: uuid.Must(uuid.NewV7()), TargetType: targetType, TargetID: target,
		Reason: "fraud", Status: status, CreatedAt: now.UTC(), UpdatedAt: now.UTC(),
	}
	f.reports.Put(r)
	return r
}

// TestTC_ADMIN_714_CreateReportAnyRole: any authenticated role can report
// (ADR-0030 §1); the report starts pending and a blank description is
// stored as null.
func TestTC_ADMIN_714_CreateReportAnyRole(t *testing.T) {
	ctx := context.Background()
	for _, role := range []string{"seeker", "employer", "campus", "admin"} {
		f := newFixture(t)
		a := domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: role}
		r, err := f.svc.CreateReport(ctx, a, moderation.ReportInput{
			TargetType: domain.TargetJob, TargetID: f.job, Reason: "spam", Description: ptr("  Asks for a fee  "),
		})
		if err != nil {
			t.Fatalf("%s: %v", role, err)
		}
		if r.Status != domain.ReportPending || r.ReporterID != a.UserID || r.TargetID != f.job || r.TargetType != domain.TargetJob ||
			r.Reason != "spam" || r.Description == nil || *r.Description != "Asks for a fee" {
			t.Fatalf("%s: report = %+v", role, r)
		}
		blank, err := f.svc.CreateReport(ctx, a, moderation.ReportInput{
			TargetType: domain.TargetOrganization, TargetID: f.org, Reason: "other", Description: ptr("   "),
		})
		if err != nil || blank.Description != nil {
			t.Fatalf("%s: blank description = %+v, %v; want null", role, blank.Description, err)
		}
	}
}

// TestTC_ADMIN_714_CreateReportRules covers the 422 and 409 rules of
// ADR-0030 §1.
func TestTC_ADMIN_714_CreateReportRules(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	me := domain.Actor{UserID: f.seeker, Role: "seeker"}

	_, err := f.svc.CreateReport(ctx, me, moderation.ReportInput{TargetType: domain.TargetUser, TargetID: f.seeker, Reason: "spam"})
	wantField(t, err, "target_id", domain.CodeInvalid)

	// The caller's own id on another target type is not a self report.
	if _, err := f.svc.CreateReport(ctx, me, moderation.ReportInput{TargetType: domain.TargetOrganization, TargetID: f.seeker, Reason: "spam"}); err != nil {
		t.Fatalf("organization report with the caller's id: %v", err)
	}

	_, err = f.svc.CreateReport(ctx, me, moderation.ReportInput{TargetType: domain.TargetJob, TargetID: f.job, Reason: "spam",
		Description: ptr(strings.Repeat("x", 1001))})
	wantField(t, err, "description", domain.CodeTooLong)
	if _, err := f.svc.CreateReport(ctx, me, moderation.ReportInput{TargetType: domain.TargetJob, TargetID: f.job, Reason: "spam",
		Description: ptr(strings.Repeat("é", 1000))}); err != nil {
		t.Fatalf("1000 characters must be accepted: %v", err)
	}

	_, err = f.svc.CreateReport(ctx, me, moderation.ReportInput{TargetType: "post", TargetID: f.job, Reason: "spam"})
	wantField(t, err, "target_type", domain.CodeInvalid)
	_, err = f.svc.CreateReport(ctx, me, moderation.ReportInput{TargetType: domain.TargetJob, TargetID: f.job, Reason: "boring"})
	wantField(t, err, "reason", domain.CodeInvalid)

	// A second open report on the same target is 409 ALREADY_REPORTED.
	if _, err := f.svc.CreateReport(ctx, me, moderation.ReportInput{TargetType: domain.TargetJob, TargetID: f.job, Reason: "fraud"}); !errors.Is(err, domain.ErrAlreadyReported) {
		t.Fatalf("duplicate err = %v, want ErrAlreadyReported", err)
	}
}

// TestTC_ADMIN_714_ListReports: filters and paging go to the store; only
// admins may list (ADR-0030 §2).
func TestTC_ADMIN_714_ListReports(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	pendingReport(f, domain.TargetJob, f.job, domain.ReportPending)
	pendingReport(f, domain.TargetUser, f.seeker, domain.ReportResolved)
	f.reports.Total = 45
	res, err := f.svc.ListReports(ctx, f.admin, domain.ReportFilter{Status: domain.ReportPending, TargetType: domain.TargetJob}, domain.PageRequest{Page: 3, PerPage: 20})
	if err != nil {
		t.Fatal(err)
	}
	if f.reports.Listed.Offset != 40 || f.reports.Listed.Limit != 20 || f.reports.Listed.Filter.Status != domain.ReportPending ||
		f.reports.Listed.Filter.TargetType != domain.TargetJob {
		t.Fatalf("listed = %+v", f.reports.Listed)
	}
	if len(res.Items) != 1 || res.Meta.Total != 45 || res.Meta.TotalPages != 3 {
		t.Fatalf("page = %+v", res)
	}
	for _, a := range roles() {
		if _, err := f.svc.ListReports(ctx, a, domain.ReportFilter{}, domain.PageRequest{}); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Errorf("role %q: err = %v, want ErrRoleNotAllowed", a.Role, err)
		}
		if _, err := f.svc.ResolveReport(ctx, a, uuid.Must(uuid.NewV7()), moderation.ResolveInput{Action: domain.ReportWarn}); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Errorf("role %q resolve: err = %v, want ErrRoleNotAllowed", a.Role, err)
		}
	}
}

func reportLog(t *testing.T, logs []domain.NewLog) domain.NewLog {
	t.Helper()
	for _, l := range logs {
		if l.EntityType == domain.EntityReport {
			return l
		}
	}
	t.Fatalf("no report log row in %+v", logs)
	return domain.NewLog{}
}

// TestTC_ADMIN_715_ResolveActions: every action moves the report to its
// status, runs its side action and writes the report log row plus the S17
// row of the side action (ADR-0030 §3).
func TestTC_ADMIN_715_ResolveActions(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name       string
		target     string
		from       string
		in         moderation.ResolveInput
		wantStatus string
		logAction  string
		// side is the expected side log row (action, entity) or empty.
		sideAction, sideEntity string
	}{
		{"review", domain.TargetMessage, domain.ReportPending, moderation.ResolveInput{Action: domain.ReportReview},
			domain.ReportReviewed, domain.ActionReview, "", ""},
		{"dismiss reviewed", domain.TargetOrganization, domain.ReportReviewed, moderation.ResolveInput{Action: domain.ReportDismiss, Note: ptr("not abusive")},
			domain.ReportDismissed, domain.ActionDismiss, "", ""},
		{"warn", domain.TargetCompanyReview, domain.ReportPending, moderation.ResolveInput{Action: domain.ReportWarn, Note: ptr("warned")},
			domain.ReportResolved, domain.ActionResolve, "", ""},
		{"suspend", domain.TargetUser, domain.ReportPending, moderation.ResolveInput{Action: domain.ReportSuspendUser, Note: ptr("Spam behavior"), DurationDays: ptr(int32(7))},
			domain.ReportResolved, domain.ActionResolve, domain.ActionSuspend, domain.EntityUser},
		{"ban", domain.TargetUser, domain.ReportReviewed, moderation.ResolveInput{Action: domain.ReportBanUser, Note: ptr("Fraud")},
			domain.ReportResolved, domain.ActionResolve, domain.ActionBan, domain.EntityUser},
		{"remove job", domain.TargetJob, domain.ReportPending, moderation.ResolveInput{Action: domain.ReportRemoveJob, Note: ptr("Fee scam")},
			domain.ReportResolved, domain.ActionResolve, domain.ActionReject, domain.EntityJob},
		{"flag job", domain.TargetJob, domain.ReportPending, moderation.ResolveInput{Action: domain.ReportFlagJob, Note: ptr("Check salary")},
			domain.ReportResolved, domain.ActionResolve, domain.ActionFlag, domain.EntityJob},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			target := uuid.Must(uuid.NewV7())
			switch c.target {
			case domain.TargetUser:
				target = f.seeker
			case domain.TargetJob:
				target = f.job
			}
			r := pendingReport(f, c.target, target, c.from)
			got, err := f.svc.ResolveReport(ctx, f.admin, r.ID, c.in)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != c.wantStatus || got.ResolvedBy == nil || *got.ResolvedBy != f.admin.UserID {
				t.Fatalf("report = %+v, want status %s resolved by the admin", got, c.wantStatus)
			}
			if c.in.Note != nil && (got.ResolutionNote == nil || *got.ResolutionNote != *c.in.Note) {
				t.Fatalf("resolution_note = %v, want %q", got.ResolutionNote, *c.in.Note)
			}
			wantRows := 1
			if c.sideAction != "" {
				wantRows = 2
			}
			if len(f.reports.Decided) != wantRows {
				t.Fatalf("log rows = %+v, want %d", f.reports.Decided, wantRows)
			}
			rl := reportLog(t, f.reports.Decided)
			wantLog(t, rl, f.admin.UserID, c.logAction, domain.EntityReport, r.ID)
			if rl.OldValue["status"] != c.from || rl.NewValue["status"] != c.wantStatus || rl.NewValue["action"] != string(c.in.Action) {
				t.Fatalf("report log values = %v -> %v", rl.OldValue, rl.NewValue)
			}
			// Report rows go with the decision only, never through the S17 log
			// insert outside the transaction.
			if len(f.logs.Entries) != 0 {
				t.Fatalf("separate log inserts = %+v, want none", f.logs.Entries)
			}
			userCalls, jobCalls := f.users.Calls(), f.jobs.Calls()
			switch c.sideEntity {
			case "":
				for _, call := range append(userCalls, jobCalls...) {
					if call.Method != "Get" {
						t.Fatalf("no side action expected, got %+v", call)
					}
				}
			case domain.EntityUser:
				side := f.reports.Decided[0]
				wantLog(t, side, f.admin.UserID, c.sideAction, domain.EntityUser, f.seeker)
				if side.OldValue["status"] != "active" || side.Note == nil || *side.Note != *c.in.Note {
					t.Fatalf("side log = %+v", side)
				}
				last := userCalls[len(userCalls)-1]
				if last.ID != f.seeker || last.Reason != *c.in.Note || !last.Deadline || last.CtxErr != nil {
					t.Fatalf("auth call = %+v, want the note as reason on a detached context with a deadline", last)
				}
				if c.in.Action == domain.ReportSuspendUser && (last.Method != "Suspend" || last.Days != 7) {
					t.Fatalf("auth call = %+v, want Suspend for 7 days", last)
				}
				if c.in.Action == domain.ReportBanUser && last.Method != "Ban" {
					t.Fatalf("auth call = %+v, want Ban", last)
				}
			case domain.EntityJob:
				side := f.reports.Decided[0]
				wantLog(t, side, f.admin.UserID, c.sideAction, domain.EntityJob, f.job)
				if side.OldValue["moderation_status"] != "pending" || side.Note == nil || *side.Note != *c.in.Note {
					t.Fatalf("side log = %+v", side)
				}
				if len(jobCalls) != 1 || jobCalls[0].Method != "Moderate" || jobCalls[0].Reason != *c.in.Note || !jobCalls[0].Deadline {
					t.Fatalf("job calls = %+v", jobCalls)
				}
				want := map[domain.ReportAction]string{domain.ReportRemoveJob: "remove", domain.ReportFlagJob: "flag"}[c.in.Action]
				if jobCalls[0].Action != want {
					t.Fatalf("moderate action = %s, want %s", jobCalls[0].Action, want)
				}
				if c.in.Action == domain.ReportRemoveJob && !jobCalls[0].Notify {
					t.Fatal("remove_job must notify the employer")
				}
			}
		})
	}
}

// TestTC_ADMIN_715_ResolvedAt: resolved_at is set on dismissed and
// resolved only (ERD §10.1).
func TestTC_ADMIN_715_ResolvedAt(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	r := pendingReport(f, domain.TargetJob, f.job, domain.ReportPending)
	got, err := f.svc.ResolveReport(ctx, f.admin, r.ID, moderation.ResolveInput{Action: domain.ReportReview})
	if err != nil || got.ResolvedAt != nil {
		t.Fatalf("review: %+v %v, want resolved_at null", got.ResolvedAt, err)
	}
	got, err = f.svc.ResolveReport(ctx, f.admin, r.ID, moderation.ResolveInput{Action: domain.ReportDismiss})
	if err != nil || got.ResolvedAt == nil || got.Status != domain.ReportDismissed {
		t.Fatalf("dismiss: %+v %v, want resolved_at set", got, err)
	}
}

// TestTC_ADMIN_715_ActionTargetRules: an action not allowed for the target
// type is 422 action invalid, before any RPC.
func TestTC_ADMIN_715_ActionTargetRules(t *testing.T) {
	ctx := context.Background()
	in := map[domain.ReportAction]moderation.ResolveInput{
		domain.ReportSuspendUser: {Action: domain.ReportSuspendUser, Note: ptr("x"), DurationDays: ptr(int32(3))},
		domain.ReportBanUser:     {Action: domain.ReportBanUser, Note: ptr("x")},
		domain.ReportRemoveJob:   {Action: domain.ReportRemoveJob},
		domain.ReportFlagJob:     {Action: domain.ReportFlagJob},
	}
	refused := map[string][]domain.ReportAction{
		domain.TargetJob:           {domain.ReportSuspendUser, domain.ReportBanUser},
		domain.TargetUser:          {domain.ReportRemoveJob, domain.ReportFlagJob},
		domain.TargetOrganization:  {domain.ReportSuspendUser, domain.ReportBanUser, domain.ReportRemoveJob, domain.ReportFlagJob},
		domain.TargetMessage:       {domain.ReportSuspendUser, domain.ReportBanUser, domain.ReportRemoveJob, domain.ReportFlagJob},
		domain.TargetCompanyReview: {domain.ReportSuspendUser, domain.ReportBanUser, domain.ReportRemoveJob, domain.ReportFlagJob},
	}
	for target, actions := range refused {
		for _, act := range actions {
			f := newFixture(t)
			r := pendingReport(f, target, uuid.Must(uuid.NewV7()), domain.ReportPending)
			_, err := f.svc.ResolveReport(ctx, f.admin, r.ID, in[act])
			wantField(t, err, "action", domain.CodeInvalid)
			if n := len(f.users.Calls()) + len(f.jobs.Calls()); n != 0 || len(f.reports.Decided) != 0 {
				t.Fatalf("%s on %s: %d RPCs, %d log rows; want none", act, target, n, len(f.reports.Decided))
			}
		}
	}
	f := newFixture(t)
	r := pendingReport(f, domain.TargetJob, f.job, domain.ReportPending)
	_, err := f.svc.ResolveReport(ctx, f.admin, r.ID, moderation.ResolveInput{Action: "delete_everything"})
	wantField(t, err, "action", domain.CodeInvalid)
}

// TestTC_ADMIN_715_RequiredFields: note is required for suspend_user and
// ban_user, duration_days for suspend_user (1-365), note at most 500.
func TestTC_ADMIN_715_RequiredFields(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	r := pendingReport(f, domain.TargetUser, f.seeker, domain.ReportPending)
	cases := []struct {
		in          moderation.ResolveInput
		field, code string
	}{
		{moderation.ResolveInput{Action: domain.ReportSuspendUser, DurationDays: ptr(int32(7))}, "note", domain.CodeRequired},
		{moderation.ResolveInput{Action: domain.ReportSuspendUser, Note: ptr("   "), DurationDays: ptr(int32(7))}, "note", domain.CodeRequired},
		{moderation.ResolveInput{Action: domain.ReportSuspendUser, Note: ptr("spam")}, "duration_days", domain.CodeRequired},
		{moderation.ResolveInput{Action: domain.ReportSuspendUser, Note: ptr("spam"), DurationDays: ptr(int32(0))}, "duration_days", domain.CodeInvalid},
		{moderation.ResolveInput{Action: domain.ReportSuspendUser, Note: ptr("spam"), DurationDays: ptr(int32(366))}, "duration_days", domain.CodeInvalid},
		{moderation.ResolveInput{Action: domain.ReportBanUser}, "note", domain.CodeRequired},
		{moderation.ResolveInput{Action: domain.ReportWarn, Note: ptr(strings.Repeat("n", 501))}, "note", domain.CodeTooLong},
	}
	for _, c := range cases {
		_, err := f.svc.ResolveReport(ctx, f.admin, r.ID, c.in)
		wantField(t, err, c.field, c.code)
	}
	if n := len(f.users.Calls()); n != 0 {
		t.Fatalf("%d auth calls, want none", n)
	}
	// The boundaries are accepted.
	if _, err := f.svc.ResolveReport(ctx, f.admin, r.ID, moderation.ResolveInput{Action: domain.ReportSuspendUser, Note: ptr(strings.Repeat("n", 500)), DurationDays: ptr(int32(365))}); err != nil {
		t.Fatalf("365 days and a 500-character note: %v", err)
	}
}

// TestTC_ADMIN_715_StateConflicts: only pending reports can be reviewed,
// only pending or reviewed ones dismissed or resolved (409 INVALID_STATE);
// no side action runs.
func TestTC_ADMIN_715_StateConflicts(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		status string
		in     moderation.ResolveInput
	}{
		{domain.ReportReviewed, moderation.ResolveInput{Action: domain.ReportReview}},
		{domain.ReportResolved, moderation.ResolveInput{Action: domain.ReportReview}},
		{domain.ReportResolved, moderation.ResolveInput{Action: domain.ReportDismiss}},
		{domain.ReportDismissed, moderation.ResolveInput{Action: domain.ReportWarn}},
		{domain.ReportResolved, moderation.ResolveInput{Action: domain.ReportBanUser, Note: ptr("fraud")}},
		{domain.ReportDismissed, moderation.ResolveInput{Action: domain.ReportSuspendUser, Note: ptr("fraud"), DurationDays: ptr(int32(3))}},
	}
	for _, c := range cases {
		f := newFixture(t)
		r := pendingReport(f, domain.TargetUser, f.seeker, c.status)
		if _, err := f.svc.ResolveReport(ctx, f.admin, r.ID, c.in); !errors.Is(err, domain.ErrInvalidState) {
			t.Fatalf("%s on %s: err = %v, want ErrInvalidState", c.in.Action, c.status, err)
		}
		if n := len(f.users.Calls()); n != 0 || len(f.reports.Decided) != 0 {
			t.Fatalf("%s on %s: %d auth calls, %d log rows; want none", c.in.Action, c.status, n, len(f.reports.Decided))
		}
	}
	f := newFixture(t)
	if _, err := f.svc.ResolveReport(ctx, f.admin, uuid.Must(uuid.NewV7()), moderation.ResolveInput{Action: domain.ReportWarn}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown report: err = %v, want ErrNotFound", err)
	}
}

// TestTC_ADMIN_715_RaceOnDecision: when the report changed between the read
// and the update, the decision is 409 and nothing is written.
func TestTC_ADMIN_715_RaceOnDecision(t *testing.T) {
	f := newFixture(t)
	r := pendingReport(f, domain.TargetJob, f.job, domain.ReportPending)
	f.reports.Err["Decide"] = domain.ErrInvalidState
	if _, err := f.svc.ResolveReport(context.Background(), f.admin, r.ID, moderation.ResolveInput{Action: domain.ReportWarn}); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("err = %v, want ErrInvalidState", err)
	}
}

// TestTC_ADMIN_715_DecideFailsAfterSideAction: when the report update fails
// after a successful side action (a concurrent decision made it
// ErrInvalidState), the side action's own log row is still written and the
// decision's error is returned; the report rows are not written.
func TestTC_ADMIN_715_DecideFailsAfterSideAction(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name       string
		target     string
		in         moderation.ResolveInput
		sideAction string
		sideEntity string
	}{
		{"ban", domain.TargetUser, moderation.ResolveInput{Action: domain.ReportBanUser, Note: ptr("Fraud")}, domain.ActionBan, domain.EntityUser},
		{"remove job", domain.TargetJob, moderation.ResolveInput{Action: domain.ReportRemoveJob}, domain.ActionReject, domain.EntityJob},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			target := f.seeker
			if c.target == domain.TargetJob {
				target = f.job
			}
			r := pendingReport(f, c.target, target, domain.ReportPending)
			f.reports.Err["Decide"] = domain.ErrInvalidState
			if _, err := f.svc.ResolveReport(ctx, f.admin, r.ID, c.in); !errors.Is(err, domain.ErrInvalidState) {
				t.Fatalf("err = %v, want ErrInvalidState", err)
			}
			if len(f.reports.Decided) != 0 {
				t.Fatalf("report rows written despite the failed decision: %+v", f.reports.Decided)
			}
			if len(f.logs.Entries) != 1 {
				t.Fatalf("log rows = %+v, want the side action's row only", f.logs.Entries)
			}
			l := f.logs.Entries[0]
			if l.Action != c.sideAction || l.EntityType != c.sideEntity || l.EntityID != target || l.AdminID != f.admin.UserID {
				t.Fatalf("side log row = %+v, want %s on %s %s", l, c.sideAction, c.sideEntity, target)
			}
		})
	}
	// Without a side action a failed decision writes nothing.
	f := newFixture(t)
	r := pendingReport(f, domain.TargetJob, f.job, domain.ReportPending)
	f.reports.Err["Decide"] = domain.ErrInvalidState
	if _, err := f.svc.ResolveReport(ctx, f.admin, r.ID, moderation.ResolveInput{Action: domain.ReportWarn}); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("warn err = %v, want ErrInvalidState", err)
	}
	if len(f.logs.Entries) != 0 || len(f.reports.Decided) != 0 {
		t.Fatalf("warn wrote rows: logs %+v, decided %+v", f.logs.Entries, f.reports.Decided)
	}
	// A failed side-log write keeps the decision's error.
	f = newFixture(t)
	r = pendingReport(f, domain.TargetUser, f.seeker, domain.ReportPending)
	f.reports.Err["Decide"] = domain.ErrInvalidState
	f.logs.Err = errors.New("db down")
	if _, err := f.svc.ResolveReport(ctx, f.admin, r.ID, moderation.ResolveInput{Action: domain.ReportBanUser, Note: ptr("Fraud")}); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("err with failed log = %v, want ErrInvalidState", err)
	}
}

// TestTC_ADMIN_715_SideActionFails: the side action runs first; when it
// fails its error is returned (404, 409, 503) and the report is unchanged.
func TestTC_ADMIN_715_SideActionFails(t *testing.T) {
	ctx := context.Background()
	for _, want := range []error{domain.ErrUnavailable, domain.ErrNotFound, domain.ErrInvalidState} {
		f := newFixture(t)
		r := pendingReport(f, domain.TargetUser, f.seeker, domain.ReportPending)
		f.users.Err["Ban"] = want
		if _, err := f.svc.ResolveReport(ctx, f.admin, r.ID, moderation.ResolveInput{Action: domain.ReportBanUser, Note: ptr("fraud")}); !errors.Is(err, want) {
			t.Fatalf("ban err = %v, want %v", err, want)
		}
		f.jobs.Err["Moderate"] = want
		j := pendingReport(f, domain.TargetJob, f.job, domain.ReportPending)
		if _, err := f.svc.ResolveReport(ctx, f.admin, j.ID, moderation.ResolveInput{Action: domain.ReportRemoveJob, Note: ptr("scam")}); !errors.Is(err, want) {
			t.Fatalf("remove err = %v, want %v", err, want)
		}
		for _, id := range []uuid.UUID{r.ID, j.ID} {
			if got, _ := f.reports.Get(ctx, id); got.Status != domain.ReportPending {
				t.Fatalf("report changed after a failed side action: %+v", got)
			}
		}
		if len(f.reports.Decided) != 0 || len(f.logs.Entries) != 0 {
			t.Fatal("a failed side action must not be logged")
		}
	}
}

// TestTC_ADMIN_715_UserActionGuards: suspend_user and ban_user follow the
// S17 guards: not the caller itself or an admin account (409), not a
// deleted account (404).
func TestTC_ADMIN_715_UserActionGuards(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	deleted := uuid.Must(uuid.NewV7())
	at := now
	f.users.Accounts[deleted] = domain.User{ID: deleted, Role: "seeker", Status: "active", DeletedAt: &at}
	cases := map[uuid.UUID]error{
		f.admin.UserID: domain.ErrInvalidState,
		f.otherAdmin:   domain.ErrInvalidState,
		deleted:        domain.ErrNotFound,
	}
	for target, want := range cases {
		r := pendingReport(f, domain.TargetUser, target, domain.ReportPending)
		if _, err := f.svc.ResolveReport(ctx, f.admin, r.ID, moderation.ResolveInput{Action: domain.ReportBanUser, Note: ptr("fraud")}); !errors.Is(err, want) {
			t.Fatalf("ban %s: err = %v, want %v", target, err, want)
		}
	}
	for _, c := range f.users.Calls() {
		if c.Method == "Ban" {
			t.Fatalf("Ban called despite a guard: %+v", c)
		}
	}
}

// TestTC_ADMIN_715_JobActionWithoutNote: Job requires a reason for flag and
// remove, the note is optional for remove_job and flag_job, so the report
// reason is passed instead.
func TestTC_ADMIN_715_JobActionWithoutNote(t *testing.T) {
	f := newFixture(t)
	r := pendingReport(f, domain.TargetJob, f.job, domain.ReportPending)
	if _, err := f.svc.ResolveReport(context.Background(), f.admin, r.ID, moderation.ResolveInput{Action: domain.ReportFlagJob}); err != nil {
		t.Fatal(err)
	}
	calls := f.jobs.Calls()
	if len(calls) != 1 || calls[0].Reason != "fraud" {
		t.Fatalf("moderate calls = %+v, want the report reason", calls)
	}
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// TestTC_ADMIN_701_DashboardS18 covers ADR-0030 §6: pending_reports counts
// pending and reviewed reports, revenue_this_month adds this month's stats
// rows before today and Payment's figure for today, growth compares the
// last 30 complete days with the 30 before them.
func TestTC_ADMIN_701_DashboardS18(t *testing.T) {
	f := newFixture(t)
	pendingReport(f, domain.TargetJob, f.job, domain.ReportPending)
	pendingReport(f, domain.TargetUser, f.seeker, domain.ReportReviewed)
	pendingReport(f, domain.TargetUser, f.seeker, domain.ReportResolved)
	pendingReport(f, domain.TargetUser, f.seeker, domain.ReportDismissed)
	// Today (UTC) is 2026-11-13.
	f.stats.Put(domain.DailyStats{StatDate: day(2026, 11, 1), RevenueIDR: 100_000, Counts: domain.DailyCounts{NewUsers: 30, JobsPosted: 10, ApplicationsSubmitted: 0}})
	f.stats.Put(domain.DailyStats{StatDate: day(2026, 11, 12), RevenueIDR: 50_000, Counts: domain.DailyCounts{NewUsers: 3, JobsPosted: 5}})
	// A row of today is not counted: today's revenue comes from Payment.
	f.stats.Put(domain.DailyStats{StatDate: day(2026, 11, 13), RevenueIDR: 999_999, Counts: domain.DailyCounts{NewUsers: 1000}})
	// October rows before the month count only for growth.
	f.stats.Put(domain.DailyStats{StatDate: day(2026, 10, 14), RevenueIDR: 7, Counts: domain.DailyCounts{NewUsers: 3}})
	// The earlier window: 2026-09-14 .. 2026-10-13.
	f.stats.Put(domain.DailyStats{StatDate: day(2026, 9, 14), Counts: domain.DailyCounts{NewUsers: 20, JobsPosted: 10}})
	f.stats.Put(domain.DailyStats{StatDate: day(2026, 10, 13), Counts: domain.DailyCounts{NewUsers: 4, JobsPosted: 0}})
	// Before the earlier window: ignored.
	f.stats.Put(domain.DailyStats{StatDate: day(2026, 9, 13), Counts: domain.DailyCounts{NewUsers: 500, ApplicationsSubmitted: 9}})
	// Payment answers today (25 000) and the month's days without a row
	// (2026-11-02 .. 2026-11-11, 1 000 each).
	f.billing.Stat = domain.BillingStats{RevenueIDR: 1_000}
	f.billing.ByDate = map[string]domain.BillingStats{"2026-11-13": {RevenueIDR: 25_000}}

	d, err := f.svc.Dashboard(context.Background(), f.admin)
	if err != nil {
		t.Fatal(err)
	}
	if d.PendingReports == nil || *d.PendingReports != 2 {
		t.Fatalf("pending_reports = %v, want 2", d.PendingReports)
	}
	if d.RevenueThisMonth == nil || *d.RevenueThisMonth != 185_000 {
		t.Fatalf("revenue_this_month = %v, want 185000", d.RevenueThisMonth)
	}
	calls := f.billing.Calls()
	if len(calls) != 11 {
		t.Fatalf("payment calls = %+v, want today and the 10 missing days", calls)
	}
	asked := map[string]bool{}
	for _, c := range calls {
		if c.AdminID != f.admin.UserID {
			t.Fatalf("payment call as %v", c.AdminID)
		}
		asked[c.Reason] = true
	}
	if !asked["2026-11-13"] || !asked["2026-11-02"] || !asked["2026-11-11"] || asked["2026-11-01"] || asked["2026-11-12"] {
		t.Fatalf("payment dates = %v", asked)
	}
	g := d.Growth
	if g == nil || g.Users == nil || g.Jobs == nil {
		t.Fatalf("growth = %+v", g)
	}
	// Daily averages over the days with a row (ADR-0030 §6): users
	// (30+3+3)/3 = 12 vs (20+4)/2 = 12 → 0%; jobs 15/3 = 5 vs 10/2 = 5 → 0%;
	// applications: earlier window sums to 0 → null.
	if *g.Users != 0 || *g.Jobs != 0 || g.Applications != nil {
		t.Fatalf("growth = users %v jobs %v applications %v", *g.Users, *g.Jobs, g.Applications)
	}
}

// TestTC_ADMIN_701_DashboardS18Nulls: revenue_this_month is null when
// Payment cannot answer (the dashboard still answers) and growth figures
// are null without earlier rows.
// barrier releases its callers once n of them arrived; a caller that waits
// longer than a second gets an error, so a sequential caller fails.
type barrier struct {
	wg   sync.WaitGroup
	done chan struct{}
}

func newBarrier(n int) *barrier {
	b := &barrier{done: make(chan struct{})}
	b.wg.Add(n)
	go func() { b.wg.Wait(); close(b.done) }()
	return b
}

func (b *barrier) arrive() error {
	b.wg.Done()
	select {
	case <-b.done:
		return nil
	case <-time.After(time.Second):
		return errors.New("the dashboard reads did not run concurrently")
	}
}

type barrierUsers struct {
	*moderationtest.Users
	b *barrier
}

func (u barrierUsers) Stats(ctx context.Context, id uuid.UUID, date string) (domain.UserStats, error) {
	if err := u.b.arrive(); err != nil {
		return domain.UserStats{}, err
	}
	return u.Users.Stats(ctx, id, date)
}

type barrierJobs struct {
	*moderationtest.Jobs
	b *barrier
}

func (j barrierJobs) Stats(ctx context.Context, id uuid.UUID, date string) (domain.JobStats, error) {
	if err := j.b.arrive(); err != nil {
		return domain.JobStats{}, err
	}
	return j.Jobs.Stats(ctx, id, date)
}

type barrierBilling struct {
	*moderationtest.Billing
	b *barrier
	// today is the one call that meets the barrier; the later calls for
	// the month's days without a row come after the concurrent reads.
	today string
}

func (p barrierBilling) DailyStats(ctx context.Context, id uuid.UUID, date string) (domain.BillingStats, error) {
	if date == p.today {
		if err := p.b.arrive(); err != nil {
			return domain.BillingStats{}, err
		}
	}
	return p.Billing.DailyStats(ctx, id, date)
}

type barrierReports struct {
	*moderationtest.Reports
	b *barrier
}

func (r barrierReports) CountOpen(ctx context.Context) (int64, error) {
	if err := r.b.arrive(); err != nil {
		return 0, err
	}
	return r.Reports.CountOpen(ctx)
}

type barrierStats struct {
	*moderationtest.Stats
	b *barrier
}

func (s barrierStats) Range(ctx context.Context, from, to time.Time) ([]domain.DailyStats, error) {
	if err := s.b.arrive(); err != nil {
		return nil, err
	}
	return s.Stats.Range(ctx, from, to)
}

// TestTC_ADMIN_701_DashboardConcurrentReads: the three RPCs, the open
// report count and the stats rows are read at the same time.
func TestTC_ADMIN_701_DashboardConcurrentReads(t *testing.T) {
	f := newFixture(t)
	pendingReport(f, domain.TargetJob, f.job, domain.ReportPending)
	b := newBarrier(5)
	svc := moderation.New(moderation.Deps{
		Users: barrierUsers{f.users, b}, Organizations: f.orgs, Jobs: barrierJobs{f.jobs, b}, Logs: f.logs,
		Reports: barrierReports{f.reports, b}, Stats: barrierStats{f.stats, b}, Billing: barrierBilling{f.billing, b, "2026-11-13"},
		Now: func() time.Time { return now }, Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	d, err := svc.Dashboard(context.Background(), f.admin)
	if err != nil {
		t.Fatal(err)
	}
	if d.PendingReports == nil || *d.PendingReports != 1 || d.RevenueThisMonth == nil {
		t.Fatalf("dashboard = %+v", d)
	}
}

// TestTC_ADMIN_701_DashboardReadErrors: an Auth, Job or Admin database
// error fails the dashboard; a Payment error only nulls the revenue.
func TestTC_ADMIN_701_DashboardReadErrors(t *testing.T) {
	ctx := context.Background()
	db := errors.New("db down")
	for name, set := range map[string]func(f *fixture){
		"auth":       func(f *fixture) { f.users.Err["Stats"] = domain.ErrUnavailable },
		"job":        func(f *fixture) { f.jobs.Err["Stats"] = domain.ErrUnavailable },
		"count open": func(f *fixture) { f.reports.Err["CountOpen"] = db },
		"stats rows": func(f *fixture) { f.stats.Err = db },
	} {
		f := newFixture(t)
		set(f)
		if _, err := f.svc.Dashboard(ctx, f.admin); err == nil {
			t.Fatalf("%s error: dashboard succeeded", name)
		}
	}
	f := newFixture(t)
	f.users.Err["Stats"] = domain.ErrUnavailable
	f.reports.Err["CountOpen"] = db
	if _, err := f.svc.Dashboard(ctx, f.admin); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("auth and db errors = %v, want the Auth error first", err)
	}
	f = newFixture(t)
	f.billing.Err = domain.ErrUnavailable
	if d, err := f.svc.Dashboard(ctx, f.admin); err != nil || d.RevenueThisMonth != nil {
		t.Fatalf("payment down = %+v %v, want a dashboard with null revenue", d, err)
	}
}

func TestTC_ADMIN_701_DashboardS18Nulls(t *testing.T) {
	f := newFixture(t)
	f.billing.Err = domain.ErrUnavailable
	f.stats.Put(domain.DailyStats{StatDate: day(2026, 11, 2), RevenueIDR: 10, Counts: domain.DailyCounts{NewUsers: 4}})
	d, err := f.svc.Dashboard(context.Background(), f.admin)
	if err != nil {
		t.Fatal(err)
	}
	if d.RevenueThisMonth != nil {
		t.Fatalf("revenue_this_month = %v, want null when Payment is down", *d.RevenueThisMonth)
	}
	if d.PendingReports == nil || *d.PendingReports != 0 {
		t.Fatalf("pending_reports = %v, want 0", d.PendingReports)
	}
	if d.Growth == nil || d.Growth.Users != nil || d.Growth.Jobs != nil || d.Growth.Applications != nil {
		t.Fatalf("growth = %+v, want every figure null", d.Growth)
	}
}

// TestTC_ADMIN_701_GrowthRounding: daily averages over the days with a
// row, one decimal, negative growth allowed (ADR-0030 §6).
func TestTC_ADMIN_701_GrowthRounding(t *testing.T) {
	if g := domain.GrowthRate(2, 1, 3, 1); g == nil || *g != -33.3 {
		t.Fatalf("2 vs 3 = %v, want -33.3", g)
	}
	if g := domain.GrowthRate(5, 1, 3, 1); g == nil || *g != 66.7 {
		t.Fatalf("5 vs 3 = %v, want 66.7", g)
	}
	// A partly covered earlier window: 30 over 30 days vs 15 over 15 days
	// is the same daily rate.
	if g := domain.GrowthRate(30, 30, 15, 15); g == nil || *g != 0 {
		t.Fatalf("30/30 vs 15/15 = %v, want 0", g)
	}
	if domain.GrowthRate(5, 1, 0, 3) != nil || domain.GrowthRate(5, 1, 0, 0) != nil || domain.GrowthRate(5, 0, 3, 1) != nil {
		t.Fatal("an empty or zero window must be null")
	}
}
