package moderation

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	kitlog "github.com/Skirja/findme-jobfinding/packages/go-kit/log"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Input limits (API.md §10.2–§10.4, ADR-0029 §2, §4, §5).
const (
	maxReasonLen    = 500
	minSuspendDays  = 1
	maxSuspendDays  = 365
	pendingOrgState = "pending"
)

// mutationTimeout bounds a change in the owning service that runs detached
// from the request (see mutationContext).
const mutationTimeout = 15 * time.Second

// mutationContext is the context of a change in the owning service: not
// cancelled with the request, so a caller that goes away after the change
// committed cannot separate the action from its log entry (ADR-0029 §7),
// and bounded by mutationTimeout.
func mutationContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), mutationTimeout)
}

// Deps wires the Service.
type Deps struct {
	Users         Users
	Organizations Organizations
	Jobs          Jobs
	Logs          Logs
	// Reports, Stats and Billing serve the S18 reports and dashboard
	// figures (ADR-0030 §1-§3, §6).
	Reports Reports
	Stats   Stats
	Billing Billing
	// CompanyReviews serves the S20 review moderation (ADR-0032 §5).
	CompanyReviews CompanyReviews
	// JobTargets and UserTargets label the report targets (U6, H-11).
	JobTargets  JobTargets
	UserTargets UserTargets
	Now         func() time.Time
	Logger      *slog.Logger
}

// Service runs the admin use cases.
type Service struct{ d Deps }

// New builds a Service.
func New(d Deps) *Service {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	return &Service{d: d}
}

// authorize lets only admins through (ADR-0029 §1).
func authorize(a domain.Actor) error {
	if a.Role != domain.RoleAdmin {
		return domain.ErrRoleNotAllowed
	}
	return nil
}

// Dashboard implements FR-701: live totals from Auth and Job for today
// (UTC), read concurrently with Payment's revenue of today and Admin's own
// open reports and stats rows. total_users counts the platform users
// (seekers, employers and campus users, not admin accounts), so the role
// totals add up to it (API.md §10.1). Auth, Job and Admin's database are
// required; revenue_this_month is nil when Payment cannot answer (ADR-0030
// §6).
func (s *Service) Dashboard(ctx context.Context, a domain.Actor) (domain.Dashboard, error) {
	if err := authorize(a); err != nil {
		return domain.Dashboard{}, err
	}
	today := domain.UTCDay(s.d.Now())
	date := today.Format(time.DateOnly)
	var (
		wg                       sync.WaitGroup
		users                    domain.UserStats
		jobs                     domain.JobStats
		bill                     domain.BillingStats
		pending                  int64
		rows                     []domain.DailyStats
		usersErr, jobErr, payErr error
		countErr, rangeErr       error
	)
	wg.Go(func() { users, usersErr = s.d.Users.Stats(ctx, a.UserID, date) })
	wg.Go(func() { jobs, jobErr = s.d.Jobs.Stats(ctx, a.UserID, date) })
	wg.Go(func() { bill, payErr = s.d.Billing.DailyStats(ctx, a.UserID, date) })
	wg.Go(func() { pending, countErr = s.d.Reports.CountOpen(ctx) })
	// The rows of the 60 complete days before today cover both growth
	// windows and this month's days before today.
	wg.Go(func() {
		rows, rangeErr = s.d.Stats.Range(ctx, today.AddDate(0, 0, -2*growthWindowDays), today.AddDate(0, 0, -1))
	})
	wg.Wait()
	for _, err := range []error{usersErr, jobErr, countErr, rangeErr} {
		if err != nil {
			return domain.Dashboard{}, err
		}
	}
	seekers, employers, campus := users.ByRole["seeker"], users.ByRole["employer"], users.ByRole["campus"]
	d := domain.Dashboard{
		TotalUsers:           seekers + employers + campus,
		TotalSeekers:         seekers,
		TotalEmployers:       employers,
		TotalCampusUsers:     campus,
		TotalOrganizations:   jobs.TotalOrganizations,
		TotalJobs:            jobs.TotalJobs,
		TotalActiveJobs:      jobs.ActiveJobs,
		TotalApplications:    jobs.TotalApplications,
		PendingVerifications: jobs.PendingVerifications,
		PendingReports:       &pending,
		Growth:               growth(rows, today),
	}
	if payErr == nil {
		var missing int64
		missing, payErr = s.missingRevenue(ctx, a, rows, today)
		if payErr == nil {
			revenue := bill.RevenueIDR + monthRevenue(rows, today) + missing
			d.RevenueThisMonth = &revenue
		}
	}
	if payErr != nil {
		s.d.Logger.WarnContext(ctx, "dashboard revenue unavailable", "error", payErr.Error())
	}
	return d, nil
}

// missingRevenue asks Payment for the revenue of this month's days before
// today that have no platform_stats row (the aggregator missed them), so
// revenue_this_month is never silently short (ADR-0030 §6). The calls run
// concurrently; any failure fails the figure.
func (s *Service) missingRevenue(ctx context.Context, a domain.Actor, rows []domain.DailyStats, today time.Time) (int64, error) {
	have := make(map[time.Time]bool, len(rows))
	for _, r := range rows {
		have[domain.UTCDay(r.StatDate)] = true
	}
	var days []string
	for d := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC); d.Before(today); d = d.AddDate(0, 0, 1) {
		if !have[d] {
			days = append(days, d.Format(time.DateOnly))
		}
	}
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		sum  int64
		errs []error
	)
	for _, day := range days {
		wg.Go(func() {
			st, err := s.d.Billing.DailyStats(ctx, a.UserID, day)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errs = append(errs, err)
				return
			}
			sum += st.RevenueIDR
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return 0, err
	}
	return sum, nil
}

// growthWindowDays is the length of one growth window (ADR-0030 §6).
const growthWindowDays = 30

// monthRevenue sums revenue_idr of this month's rows before today. rows
// cover the 60 days before today; a month is at most 31 days, so every day
// of the month before today is inside them.
func monthRevenue(rows []domain.DailyStats, today time.Time) int64 {
	first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	var sum int64
	for _, r := range rows {
		if !r.StatDate.Before(first) && r.StatDate.Before(today) {
			sum += r.RevenueIDR
		}
	}
	return sum
}

// growth compares the last 30 complete days with the 30 days before them
// (ADR-0030 §6).
func growth(rows []domain.DailyStats, today time.Time) *domain.Growth {
	split := today.AddDate(0, 0, -growthWindowDays)
	var cur, prev domain.DailyCounts
	curRows, prevRows := 0, 0
	for _, r := range rows {
		c := &cur
		if r.StatDate.Before(split) {
			c = &prev
			prevRows++
		} else {
			curRows++
		}
		c.NewUsers += r.Counts.NewUsers
		c.JobsPosted += r.Counts.JobsPosted
		c.ApplicationsSubmitted += r.Counts.ApplicationsSubmitted
	}
	return &domain.Growth{
		Users:        domain.GrowthRate(cur.NewUsers, curRows, prev.NewUsers, prevRows),
		Jobs:         domain.GrowthRate(cur.JobsPosted, curRows, prev.JobsPosted, prevRows),
		Applications: domain.GrowthRate(cur.ApplicationsSubmitted, curRows, prev.ApplicationsSubmitted, prevRows),
	}
}

// ListUsers implements FR-702.
func (s *Service) ListUsers(ctx context.Context, a domain.Actor, f domain.UserFilter, p domain.PageRequest) (domain.Page[domain.User], error) {
	if err := authorize(a); err != nil {
		return domain.Page[domain.User]{}, err
	}
	p = p.Normalize()
	items, total, err := s.d.Users.List(ctx, a.UserID, f, p.Offset(), p.PerPage)
	if err != nil {
		return domain.Page[domain.User]{}, err
	}
	return domain.Page[domain.User]{Items: items, Meta: domain.NewPageMeta(p, total)}, nil
}

// GetUser implements FR-703; a soft-deleted account is returned too.
func (s *Service) GetUser(ctx context.Context, a domain.Actor, id uuid.UUID) (domain.User, error) {
	if err := authorize(a); err != nil {
		return domain.User{}, err
	}
	return s.d.Users.Get(ctx, a.UserID, id)
}

// SuspendUser implements FR-704.
func (s *Service) SuspendUser(ctx context.Context, a domain.Actor, id uuid.UUID, reason string, days int32) (domain.User, error) {
	if err := authorize(a); err != nil {
		return domain.User{}, err
	}
	r, err := requiredReason("reason", reason)
	if err != nil {
		return domain.User{}, err
	}
	if days < minSuspendDays || days > maxSuspendDays {
		return domain.User{}, &domain.FieldError{Field: "duration_days", Code: domain.CodeInvalid}
	}
	return s.changeUser(ctx, a, id, domain.ActionSuspend, &r, func(ctx context.Context) (domain.User, error) {
		return s.d.Users.Suspend(ctx, a.UserID, id, r, days)
	})
}

// BanUser implements FR-705.
func (s *Service) BanUser(ctx context.Context, a domain.Actor, id uuid.UUID, reason string) (domain.User, error) {
	if err := authorize(a); err != nil {
		return domain.User{}, err
	}
	r, err := requiredReason("reason", reason)
	if err != nil {
		return domain.User{}, err
	}
	return s.changeUser(ctx, a, id, domain.ActionBan, &r, func(ctx context.Context) (domain.User, error) {
		return s.d.Users.Ban(ctx, a.UserID, id, r)
	})
}

// RestoreUser implements FR-706.
func (s *Service) RestoreUser(ctx context.Context, a domain.Actor, id uuid.UUID) (domain.User, error) {
	if err := authorize(a); err != nil {
		return domain.User{}, err
	}
	return s.changeUser(ctx, a, id, domain.ActionRestore, nil, func(ctx context.Context) (domain.User, error) {
		return s.d.Users.Restore(ctx, a.UserID, id)
	})
}

// DeleteUser implements FR-707.
func (s *Service) DeleteUser(ctx context.Context, a domain.Actor, id uuid.UUID) (domain.User, error) {
	if err := authorize(a); err != nil {
		return domain.User{}, err
	}
	return s.changeUser(ctx, a, id, domain.ActionDelete, nil, func(ctx context.Context) (domain.User, error) {
		return s.d.Users.Delete(ctx, a.UserID, id)
	})
}

// changeUser reads the account for its previous status, refuses the
// caller itself, admin accounts (409) and deleted accounts (404), runs the
// Auth RPC on a mutation context and logs the change (ADR-0029 §1, §2,
// §7). Auth applies the same rules again with its own state.
func (s *Service) changeUser(ctx context.Context, a domain.Actor, id uuid.UUID, action string, note *string, rpc func(ctx context.Context) (domain.User, error)) (domain.User, error) {
	if id == a.UserID {
		return domain.User{}, domain.ErrInvalidState
	}
	before, err := s.d.Users.Get(ctx, a.UserID, id)
	if err != nil {
		return domain.User{}, err
	}
	if before.DeletedAt != nil {
		return domain.User{}, domain.ErrNotFound
	}
	if before.Role == domain.RoleAdmin {
		return domain.User{}, domain.ErrInvalidState
	}
	mctx, cancel := mutationContext(ctx)
	defer cancel()
	after, err := rpc(mctx)
	if err != nil {
		return domain.User{}, err
	}
	err = s.log(ctx, domain.NewLog{
		AdminID: a.UserID, Action: action, EntityType: domain.EntityUser, EntityID: id,
		OldValue: userState(before), NewValue: userState(after), Note: note,
	})
	return after, err
}

// userState is the status-only snapshot of an account for the log.
func userState(u domain.User) map[string]any {
	v := map[string]any{"status": u.Status}
	if u.SuspendedUntil != nil {
		v["suspended_until"] = u.SuspendedUntil.UTC().Format(time.RFC3339)
	}
	if u.DeletedAt != nil {
		v["deleted_at"] = u.DeletedAt.UTC().Format(time.RFC3339)
	}
	return v
}

// ListPendingOrganizations implements FR-708.
func (s *Service) ListPendingOrganizations(ctx context.Context, a domain.Actor, orgType string, p domain.PageRequest) (domain.Page[domain.Organization], error) {
	if err := authorize(a); err != nil {
		return domain.Page[domain.Organization]{}, err
	}
	p = p.Normalize()
	items, total, err := s.d.Organizations.ListPending(ctx, a.UserID, orgType, p.Offset(), p.PerPage)
	if err != nil {
		return domain.Page[domain.Organization]{}, err
	}
	return domain.Page[domain.Organization]{Items: items, Meta: domain.NewPageMeta(p, total)}, nil
}

// VerifyOrganization implements FR-709; a blank note is stored as null.
func (s *Service) VerifyOrganization(ctx context.Context, a domain.Actor, id uuid.UUID, note *string) (domain.Organization, error) {
	if err := authorize(a); err != nil {
		return domain.Organization{}, err
	}
	var n string
	if note != nil {
		if utf8.RuneCountInString(*note) > maxReasonLen {
			return domain.Organization{}, &domain.FieldError{Field: "note", Code: domain.CodeTooLong}
		}
		n = strings.TrimSpace(*note)
	}
	return s.review(ctx, a, id, domain.ReviewVerify, domain.ActionVerify, n)
}

// RejectOrganization implements FR-710.
func (s *Service) RejectOrganization(ctx context.Context, a domain.Actor, id uuid.UUID, reason string) (domain.Organization, error) {
	if err := authorize(a); err != nil {
		return domain.Organization{}, err
	}
	r, err := requiredReason("reason", reason)
	if err != nil {
		return domain.Organization{}, err
	}
	return s.review(ctx, a, id, domain.ReviewReject, domain.ActionReject, r)
}

// review runs Job ReviewOrganization on a mutation context and logs the
// decision. Only a pending organization can be reviewed (Job answers
// FailedPrecondition otherwise), so the previous status is pending.
func (s *Service) review(ctx context.Context, a domain.Actor, id uuid.UUID, d domain.ReviewDecision, action, note string) (domain.Organization, error) {
	mctx, cancel := mutationContext(ctx)
	defer cancel()
	o, err := s.d.Organizations.Review(mctx, a.UserID, id, d, note)
	if err != nil {
		return domain.Organization{}, err
	}
	err = s.log(ctx, domain.NewLog{
		AdminID: a.UserID, Action: action, EntityType: domain.EntityOrganization, EntityID: id,
		OldValue: map[string]any{"verification_status": pendingOrgState},
		NewValue: map[string]any{"verification_status": o.VerificationStatus},
		Note:     optional(note),
	})
	return o, err
}

// ListJobs implements FR-711.
func (s *Service) ListJobs(ctx context.Context, a domain.Actor, status string, orgID *uuid.UUID, p domain.PageRequest) (domain.Page[domain.Job], error) {
	if err := authorize(a); err != nil {
		return domain.Page[domain.Job]{}, err
	}
	p = p.Normalize()
	items, total, err := s.d.Jobs.List(ctx, a.UserID, status, orgID, p.Offset(), p.PerPage)
	if err != nil {
		return domain.Page[domain.Job]{}, err
	}
	return domain.Page[domain.Job]{Items: items, Meta: domain.NewPageMeta(p, total)}, nil
}

// ApproveJob implements FR-712.
func (s *Service) ApproveJob(ctx context.Context, a domain.Actor, id uuid.UUID) (domain.Job, error) {
	if err := authorize(a); err != nil {
		return domain.Job{}, err
	}
	return s.moderate(ctx, a, id, domain.JobApprove, "", false)
}

// RemoveJob implements FR-713: flag or remove (reject) a job.
func (s *Service) RemoveJob(ctx context.Context, a domain.Actor, id uuid.UUID, action domain.JobAction, reason string, notify bool) (domain.Job, error) {
	if err := authorize(a); err != nil {
		return domain.Job{}, err
	}
	if action != domain.JobFlag && action != domain.JobRemove {
		return domain.Job{}, &domain.FieldError{Field: "action", Code: domain.CodeInvalid}
	}
	r, err := requiredReason("reason", reason)
	if err != nil {
		return domain.Job{}, err
	}
	return s.moderate(ctx, a, id, action, r, notify)
}

// jobLogAction maps a job decision to its log action (ADR-0029 §7).
var jobLogAction = map[domain.JobAction]string{
	domain.JobApprove: domain.ActionApprove,
	domain.JobFlag:    domain.ActionFlag,
	domain.JobRemove:  domain.ActionReject,
}

// moderate runs Job ModerateJob on a mutation context and logs the
// decision. Job returns the moderation_status before the change, read in
// the same transaction as the update; it becomes old_value.
func (s *Service) moderate(ctx context.Context, a domain.Actor, id uuid.UUID, action domain.JobAction, reason string, notify bool) (domain.Job, error) {
	mctx, cancel := mutationContext(ctx)
	defer cancel()
	j, prev, err := s.d.Jobs.Moderate(mctx, a.UserID, id, action, reason, notify)
	if err != nil {
		return domain.Job{}, err
	}
	err = s.log(ctx, domain.NewLog{
		AdminID: a.UserID, Action: jobLogAction[action], EntityType: domain.EntityJob, EntityID: id,
		OldValue: map[string]any{"moderation_status": prev},
		NewValue: map[string]any{"moderation_status": j.ModerationStatus},
		Note:     optional(reason),
	})
	return j, err
}

// ListLogs implements FR-721. Each entry carries its admin's masked email
// (U6, campus-admin-08). f.AdminEmail is resolved through Auth to the admin
// account with exactly that email (ignoring case): no such admin, or one
// that is not f.AdminID when both are given, is an empty page without a
// store query; Auth not answering is its error (503).
func (s *Service) ListLogs(ctx context.Context, a domain.Actor, f domain.LogFilter, p domain.PageRequest) (domain.Page[domain.LogEntry], error) {
	if err := authorize(a); err != nil {
		return domain.Page[domain.LogEntry]{}, err
	}
	p = p.Normalize()
	emails := map[uuid.UUID]*string{}
	if f.AdminEmail != "" {
		admin, ok, err := s.adminByEmail(ctx, a, f.AdminEmail)
		if err != nil {
			return domain.Page[domain.LogEntry]{}, err
		}
		if !ok || (f.AdminID != nil && *f.AdminID != admin.ID) {
			return domain.Page[domain.LogEntry]{Items: []domain.LogEntry{}, Meta: domain.NewPageMeta(p, 0)}, nil
		}
		f.AdminID, f.AdminEmail = &admin.ID, ""
		emails[admin.ID] = maskedEmail(admin.Email)
	}
	items, total, err := s.d.Logs.List(ctx, f, p.Offset(), p.PerPage)
	if err != nil {
		return domain.Page[domain.LogEntry]{}, err
	}
	s.actorEmails(ctx, a, items, emails)
	return domain.Page[domain.LogEntry]{Items: items, Meta: domain.NewPageMeta(p, total)}, nil
}

// authQueryMax is the longest email query Auth GetAllUsers takes (API.md
// §10.2); the contract allows an admin_email of up to 254 characters.
const authQueryMax = 100

// userStatusDeleted is the Auth GetAllUsers status of soft-deleted accounts.
const userStatusDeleted = "deleted"

// adminByEmail finds the admin account whose email equals email, ignoring
// case, through Auth GetAllUsers (role admin, email substring). A longer
// email than Auth's query limit is searched by its first authQueryMax
// characters, which every account with that email contains. Live accounts
// are searched first; only when none matches are soft-deleted ones, whose
// log entries still show their masked email (Auth GetUser answers for
// them), so an admin removed since can still be filtered by email.
func (s *Service) adminByEmail(ctx context.Context, a domain.Actor, email string) (domain.User, bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	query := email
	if r := []rune(query); len(r) > authQueryMax {
		query = string(r[:authQueryMax])
	}
	for _, status := range []string{"", userStatusDeleted} {
		f := domain.UserFilter{Role: domain.RoleAdmin, Status: status, Query: query}
		users, _, err := s.d.Users.List(ctx, a.UserID, f, 0, domain.MaxPerPage)
		if err != nil {
			return domain.User{}, false, err
		}
		for _, u := range users {
			if u.Role == domain.RoleAdmin && strings.EqualFold(u.Email, email) {
				return u, true, nil
			}
		}
	}
	return domain.User{}, false, nil
}

// maxEmailLookups bounds the concurrent Auth GetUser calls of one page.
const maxEmailLookups = 8

// actorEmails sets each entry's masked admin email, reading every admin
// not in known once from Auth GetUser. An account Auth does not know, or
// an Auth error, leaves the email nil; errors are logged, not returned.
func (s *Service) actorEmails(ctx context.Context, a domain.Actor, items []domain.LogEntry, known map[uuid.UUID]*string) {
	var missing []uuid.UUID
	for _, e := range items {
		if _, ok := known[e.AdminID]; !ok {
			known[e.AdminID] = nil
			missing = append(missing, e.AdminID)
		}
	}
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		failed error
		slots  = make(chan struct{}, maxEmailLookups)
	)
	for _, id := range missing {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			u, err := s.d.Users.Get(ctx, a.UserID, id)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				known[id] = maskedEmail(u.Email)
			case !errors.Is(err, domain.ErrNotFound):
				failed = err
			}
		})
	}
	wg.Wait()
	if failed != nil {
		s.d.Logger.WarnContext(ctx, "moderation log admin email lookup failed", "error", failed.Error())
	}
	for i := range items {
		items[i].ActorEmail = known[items[i].AdminID]
	}
}

// maskedEmail keeps the first character and the domain:
// "budi@example.com" becomes "b***@example.com" (U6, campus-admin-08).
func maskedEmail(email string) *string {
	if email == "" {
		return nil
	}
	m := kitlog.MaskEmail(email)
	return &m
}

// log writes a moderation log entry after the owning service accepted the
// action (ADR-0029 §7). The write survives a client that disconnects after
// the RPC. A failure is logged and answered 500; the action is not rolled
// back (no distributed transaction).
func (s *Service) log(ctx context.Context, l domain.NewLog) error {
	if err := s.d.Logs.Insert(context.WithoutCancel(ctx), l); err != nil {
		s.d.Logger.ErrorContext(ctx, "moderation log insert failed after the action succeeded",
			"action", l.Action, "entity_type", l.EntityType, "entity_id", l.EntityID.String(),
			"admin_id", l.AdminID.String(), "error", err.Error())
		return fmt.Errorf("moderation log: %w", err)
	}
	return nil
}

// requiredReason checks a reason: at most 500 characters as sent, then
// trimmed; a blank reason is required.
func requiredReason(field, s string) (string, error) {
	if utf8.RuneCountInString(s) > maxReasonLen {
		return "", &domain.FieldError{Field: field, Code: domain.CodeTooLong}
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return "", &domain.FieldError{Field: field, Code: domain.CodeRequired}
	}
	return s, nil
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
