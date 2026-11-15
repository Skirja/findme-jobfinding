package moderation_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation/moderationtest"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

type reviewFixture struct {
	svc     *moderation.Service
	reviews *moderationtest.CompanyReviews
	logs    *moderationtest.Logs
	admin   domain.Actor
	org     uuid.UUID
	// pending, approved and rejected are reviews in that status.
	pending, approved, rejected uuid.UUID
}

func newReviewFixture(t *testing.T) *reviewFixture {
	t.Helper()
	f := &reviewFixture{
		admin:    domain.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleAdmin},
		org:      uuid.Must(uuid.NewV7()),
		pending:  uuid.Must(uuid.NewV7()),
		approved: uuid.Must(uuid.NewV7()),
		rejected: uuid.Must(uuid.NewV7()),
	}
	f.reviews = moderationtest.NewCompanyReviews()
	for id, st := range map[uuid.UUID]string{
		f.pending: domain.CompanyReviewPending, f.approved: domain.CompanyReviewApproved, f.rejected: domain.CompanyReviewRejected,
	} {
		f.reviews.Items[id] = domain.CompanyReview{
			ID: id, OrganizationID: f.org, OrganizationName: "Acme", OrganizationSlug: "acme", UserID: uuid.Must(uuid.NewV7()),
			RatingOverall: 4, RatingCulture: 4, RatingCompensation: 3, RatingWorkLifeBalance: 5,
			Body: "Great mentoring and clear tasks.", Status: st, CreatedAt: now.Add(-time.Hour),
		}
	}
	f.logs = &moderationtest.Logs{}
	f.svc = moderation.New(moderation.Deps{
		CompanyReviews: f.reviews, Logs: f.logs,
		Now:    func() time.Time { return now },
		Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	return f
}

func onlyLog(t *testing.T, logs *moderationtest.Logs) domain.NewLog {
	t.Helper()
	if len(logs.Entries) != 1 {
		t.Fatalf("want exactly one moderation log entry, got %d", len(logs.Entries))
	}
	return logs.Entries[0]
}

// TestTC_REVIEW_1104_RoleNotAllowed: only admins moderate reviews; the
// other roles are refused before any RPC (ADR-0029 §1).
func TestTC_REVIEW_1104_RoleNotAllowed(t *testing.T) {
	ctx := context.Background()
	for _, a := range roles() {
		f := newReviewFixture(t)
		calls := map[string]func() error{
			"list": func() error {
				_, err := f.svc.ListCompanyReviews(ctx, a, domain.CompanyReviewFilter{}, domain.PageRequest{})
				return err
			},
			"approve": func() error { _, err := f.svc.ApproveCompanyReview(ctx, a, f.pending); return err },
			"reject":  func() error { _, err := f.svc.RejectCompanyReview(ctx, a, f.pending, "spam"); return err },
		}
		for name, call := range calls {
			if err := call(); !errors.Is(err, domain.ErrRoleNotAllowed) {
				t.Errorf("role %q %s: err = %v, want ErrRoleNotAllowed", a.Role, name, err)
			}
		}
		if len(f.reviews.Calls()) != 0 || len(f.logs.Entries) != 0 {
			t.Fatalf("role %q reached Job or the log", a.Role)
		}
	}
}

// TestTC_REVIEW_1104_ListDefaultsToPending: the queue shows pending reviews
// unless a status is asked for (ADR-0032 §5).
func TestTC_REVIEW_1104_ListDefaultsToPending(t *testing.T) {
	f := newReviewFixture(t)
	f.reviews.Total = 1
	p, err := f.svc.ListCompanyReviews(context.Background(), f.admin, domain.CompanyReviewFilter{}, domain.PageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	c := f.reviews.Calls()[0]
	if c.AdminID != f.admin.UserID || c.Offset != 0 || c.Limit != domain.DefaultPerPage {
		t.Fatalf("call = %+v", c)
	}
	if flt, ok := c.Filter.(domain.CompanyReviewFilter); !ok || flt.Status != domain.CompanyReviewPending || flt.OrganizationID != nil {
		t.Fatalf("filter = %+v, want status pending and no organization", c.Filter)
	}
	if len(p.Items) != 1 || p.Items[0].ID != f.pending {
		t.Fatalf("items = %+v", p.Items)
	}
	if p.Meta != (domain.PageMeta{Page: 1, PerPage: domain.DefaultPerPage, Total: 1, TotalPages: 1}) {
		t.Fatalf("meta = %+v", p.Meta)
	}
}

func TestTC_REVIEW_1104_ListFilters(t *testing.T) {
	f := newReviewFixture(t)
	f.reviews.Total = 41
	org := f.org
	p, err := f.svc.ListCompanyReviews(context.Background(), f.admin,
		domain.CompanyReviewFilter{Status: domain.CompanyReviewRejected, OrganizationID: &org}, domain.PageRequest{Page: 3, PerPage: 20})
	if err != nil {
		t.Fatal(err)
	}
	c := f.reviews.Calls()[0]
	flt, _ := c.Filter.(domain.CompanyReviewFilter)
	if flt.Status != domain.CompanyReviewRejected || flt.OrganizationID == nil || *flt.OrganizationID != org || c.Offset != 40 || c.Limit != 20 {
		t.Fatalf("call = %+v", c)
	}
	if p.Meta.TotalPages != 3 || p.Meta.Total != 41 {
		t.Fatalf("meta = %+v", p.Meta)
	}
	_, err = f.svc.ListCompanyReviews(context.Background(), f.admin, domain.CompanyReviewFilter{Status: "deleted"}, domain.PageRequest{})
	wantField(t, err, "status", domain.CodeInvalid)
	f.reviews.Err["ListCompanyReviews"] = domain.ErrUnavailable
	if _, err := f.svc.ListCompanyReviews(context.Background(), f.admin, domain.CompanyReviewFilter{}, domain.PageRequest{}); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}

// TestTC_REVIEW_1104_ApproveIsLogged: approve moves pending or rejected to
// approved and writes an approve row with the statuses (ADR-0032 §5).
func TestTC_REVIEW_1104_ApproveIsLogged(t *testing.T) {
	for _, from := range []string{domain.CompanyReviewPending, domain.CompanyReviewRejected} {
		f := newReviewFixture(t)
		id := f.pending
		if from == domain.CompanyReviewRejected {
			id = f.rejected
		}
		r, err := f.svc.ApproveCompanyReview(context.Background(), f.admin, id)
		if err != nil || r.Status != domain.CompanyReviewApproved {
			t.Fatalf("from %s: r = %+v err = %v", from, r, err)
		}
		c := f.reviews.Calls()[0]
		if c.Action != string(domain.CompanyReviewApprove) || c.AdminID != f.admin.UserID || c.ID != id || c.Reason != "" {
			t.Fatalf("call = %+v", c)
		}
		l := onlyLog(t, f.logs)
		wantLog(t, l, f.admin.UserID, domain.ActionApprove, domain.EntityCompanyReview, id)
		if l.OldValue["status"] != from || l.NewValue["status"] != domain.CompanyReviewApproved || l.Note != nil {
			t.Fatalf("log = %+v", l)
		}
		if len(l.OldValue) != 1 || len(l.NewValue) != 1 {
			t.Fatalf("old/new values hold the status only: %+v", l)
		}
	}
}

// TestTC_REVIEW_1104_RejectIsLogged: reject moves pending or approved to
// rejected; the trimmed reason is the note of the reject row and is sent to
// Job, which does not store it (ADR-0032 §5).
func TestTC_REVIEW_1104_RejectIsLogged(t *testing.T) {
	for _, from := range []string{domain.CompanyReviewPending, domain.CompanyReviewApproved} {
		f := newReviewFixture(t)
		id := f.pending
		if from == domain.CompanyReviewApproved {
			id = f.approved
		}
		r, err := f.svc.RejectCompanyReview(context.Background(), f.admin, id, "  Contains personal data  ")
		if err != nil || r.Status != domain.CompanyReviewRejected {
			t.Fatalf("from %s: r = %+v err = %v", from, r, err)
		}
		c := f.reviews.Calls()[0]
		if c.Action != string(domain.CompanyReviewReject) || c.Reason != "Contains personal data" || c.ID != id {
			t.Fatalf("call = %+v", c)
		}
		l := onlyLog(t, f.logs)
		wantLog(t, l, f.admin.UserID, domain.ActionReject, domain.EntityCompanyReview, id)
		if l.OldValue["status"] != from || l.NewValue["status"] != domain.CompanyReviewRejected || l.Note == nil || *l.Note != "Contains personal data" {
			t.Fatalf("log = %+v", l)
		}
	}
}

func TestTC_REVIEW_1104_RejectReasonValidation(t *testing.T) {
	f := newReviewFixture(t)
	_, err := f.svc.RejectCompanyReview(context.Background(), f.admin, f.pending, "   ")
	wantField(t, err, "reason", domain.CodeRequired)
	_, err = f.svc.RejectCompanyReview(context.Background(), f.admin, f.pending, "")
	wantField(t, err, "reason", domain.CodeRequired)
	_, err = f.svc.RejectCompanyReview(context.Background(), f.admin, f.pending, strings.Repeat("r", 501))
	wantField(t, err, "reason", domain.CodeTooLong)
	if len(f.reviews.Calls()) != 0 || len(f.logs.Entries) != 0 {
		t.Fatal("an invalid reason must not reach Job or the log")
	}
	if _, err := f.svc.RejectCompanyReview(context.Background(), f.admin, f.pending, strings.Repeat("r", 500)); err != nil {
		t.Fatalf("500 characters is the limit: %v", err)
	}
}

// TestTC_REVIEW_1104_RefusedDecisions: the transitions Job refuses, an
// unknown review and an unavailable Job are passed through and not logged.
func TestTC_REVIEW_1104_RefusedDecisions(t *testing.T) {
	ctx := context.Background()
	f := newReviewFixture(t)
	if _, err := f.svc.ApproveCompanyReview(ctx, f.admin, f.approved); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("approve approved: %v", err)
	}
	if _, err := f.svc.RejectCompanyReview(ctx, f.admin, f.rejected, "spam"); !errors.Is(err, domain.ErrInvalidState) {
		t.Fatalf("reject rejected: %v", err)
	}
	if _, err := f.svc.ApproveCompanyReview(ctx, f.admin, uuid.Must(uuid.NewV7())); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown review: %v", err)
	}
	f.reviews.Err["ModerateCompanyReview"] = domain.ErrUnavailable
	if _, err := f.svc.RejectCompanyReview(ctx, f.admin, f.pending, "spam"); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("unavailable: %v", err)
	}
	if len(f.logs.Entries) != 0 {
		t.Fatalf("refused decisions must not be logged: %+v", f.logs.Entries)
	}
}

// TestTC_REVIEW_1104_DecisionSurvivesCancelledCaller: the Job mutation runs
// on a live context with a deadline and is logged even when the caller went
// away (ADR-0029 §7).
func TestTC_REVIEW_1104_DecisionSurvivesCancelledCaller(t *testing.T) {
	for name, act := range map[string]func(ctx context.Context, f *reviewFixture) error{
		"approve": func(ctx context.Context, f *reviewFixture) error {
			_, err := f.svc.ApproveCompanyReview(ctx, f.admin, f.pending)
			return err
		},
		"reject": func(ctx context.Context, f *reviewFixture) error {
			_, err := f.svc.RejectCompanyReview(ctx, f.admin, f.pending, "spam")
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newReviewFixture(t)
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if err := act(ctx, f); err != nil {
				t.Fatal(err)
			}
			c := f.reviews.Calls()[0]
			if c.CtxErr != nil || !c.Deadline {
				t.Fatalf("ran on a context with err %v, deadline %v", c.CtxErr, c.Deadline)
			}
			onlyLog(t, f.logs)
		})
	}
}

// TestTC_REVIEW_1104_LogFailureIsError: the decision stays applied in Job,
// but a failed log write is an error (ADR-0029 §7).
func TestTC_REVIEW_1104_LogFailureIsError(t *testing.T) {
	f := newReviewFixture(t)
	f.logs.Err = errors.New("db down")
	if _, err := f.svc.ApproveCompanyReview(context.Background(), f.admin, f.pending); err == nil {
		t.Fatal("a failed log write must fail the request")
	}
}

// TestTC_REVIEW_1104_LogsFilterCompanyReview: the moderation log can be
// filtered by entity_type company_review (FR-721, ADR-0032 §5).
func TestTC_REVIEW_1104_LogsFilterCompanyReview(t *testing.T) {
	f := newReviewFixture(t)
	flt := domain.LogFilter{EntityType: domain.EntityCompanyReview}
	if _, err := f.svc.ListLogs(context.Background(), f.admin, flt, domain.PageRequest{}); err != nil {
		t.Fatal(err)
	}
	if f.logs.Listed.Filter != flt {
		t.Fatalf("listed = %+v", f.logs.Listed)
	}
}
