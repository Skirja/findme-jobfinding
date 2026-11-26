// Package moderationtest holds in-memory fakes of the moderation ports for
// the use-case and transport tests.
package moderationtest

import (
	"context"
	"sync"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Call records one port call.
type Call struct {
	Method  string
	AdminID uuid.UUID
	ID      uuid.UUID
	Reason  string
	Days    int32
	Offset  int64
	Limit   int32
	Filter  any
	Notify  bool
	Action  string
	// CtxErr is the context's error when a mutation was called, and
	// Deadline whether that context had a deadline.
	CtxErr   error
	Deadline bool
}

// ctxState reports whether ctx has a deadline and its error.
func ctxState(ctx context.Context) (deadline bool, err error) {
	_, deadline = ctx.Deadline()
	return deadline, ctx.Err()
}

// Recorder collects calls safely across goroutines.
type Recorder struct {
	mu    sync.Mutex
	calls []Call
}

func (r *Recorder) add(c Call) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, c)
}

// Calls returns the recorded calls.
func (r *Recorder) Calls() []Call {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Call(nil), r.calls...)
}

// Users is a fake Auth AdminUserService. Accounts holds the known users;
// Err, when set for a method name, is returned by that method.
type Users struct {
	Recorder
	Accounts map[uuid.UUID]domain.User
	Total    int64
	Err      map[string]error
	Stat     domain.UserStats
}

var _ moderation.Users = (*Users)(nil)

func (f *Users) fail(m string) error { return f.Err[m] }

func (f *Users) user(id uuid.UUID) (domain.User, error) {
	u, ok := f.Accounts[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return u, nil
}

// List implements moderation.Users.
func (f *Users) List(_ context.Context, adminID uuid.UUID, flt domain.UserFilter, offset int64, limit int32) ([]domain.User, int64, error) {
	f.add(Call{Method: "List", AdminID: adminID, Filter: flt, Offset: offset, Limit: limit})
	if err := f.fail("List"); err != nil {
		return nil, 0, err
	}
	out := make([]domain.User, 0, len(f.Accounts))
	for _, u := range f.Accounts {
		// Like Auth GetAllUsers: soft-deleted accounts are listed only
		// for status "deleted", and only they are.
		if (flt.Status == "deleted") != (u.DeletedAt != nil) {
			continue
		}
		out = append(out, u)
	}
	return out, f.Total, nil
}

// Get implements moderation.Users.
func (f *Users) Get(_ context.Context, adminID, userID uuid.UUID) (domain.User, error) {
	f.add(Call{Method: "Get", AdminID: adminID, ID: userID})
	if err := f.fail("Get"); err != nil {
		return domain.User{}, err
	}
	return f.user(userID)
}

func (f *Users) change(ctx context.Context, m string, adminID, userID uuid.UUID, reason string, days int32, apply func(*domain.User)) (domain.User, error) {
	deadline, cerr := ctxState(ctx)
	f.add(Call{Method: m, AdminID: adminID, ID: userID, Reason: reason, Days: days, CtxErr: cerr, Deadline: deadline})
	if err := f.fail(m); err != nil {
		return domain.User{}, err
	}
	u, err := f.user(userID)
	if err != nil {
		return u, err
	}
	apply(&u)
	f.Accounts[userID] = u
	return u, nil
}

// Suspend implements moderation.Users.
func (f *Users) Suspend(ctx context.Context, adminID, userID uuid.UUID, reason string, days int32) (domain.User, error) {
	return f.change(ctx, "Suspend", adminID, userID, reason, days, func(u *domain.User) {
		until := u.CreatedAt.AddDate(0, 0, int(days))
		u.Status, u.SuspendedUntil, u.StatusReason = "suspended", &until, &reason
	})
}

// Ban implements moderation.Users.
func (f *Users) Ban(ctx context.Context, adminID, userID uuid.UUID, reason string) (domain.User, error) {
	return f.change(ctx, "Ban", adminID, userID, reason, 0, func(u *domain.User) {
		u.Status, u.SuspendedUntil, u.StatusReason = "banned", nil, &reason
	})
}

// Restore implements moderation.Users.
func (f *Users) Restore(ctx context.Context, adminID, userID uuid.UUID) (domain.User, error) {
	return f.change(ctx, "Restore", adminID, userID, "", 0, func(u *domain.User) {
		u.Status, u.SuspendedUntil, u.StatusReason = "active", nil, nil
	})
}

// Delete implements moderation.Users.
func (f *Users) Delete(ctx context.Context, adminID, userID uuid.UUID) (domain.User, error) {
	return f.change(ctx, "Delete", adminID, userID, "", 0, func(u *domain.User) {
		at := u.CreatedAt
		u.DeletedAt = &at
	})
}

// Stats implements moderation.Users.
func (f *Users) Stats(_ context.Context, adminID uuid.UUID, date string) (domain.UserStats, error) {
	f.add(Call{Method: "Stats", AdminID: adminID, Reason: date})
	if err := f.fail("Stats"); err != nil {
		return domain.UserStats{}, err
	}
	return f.Stat, nil
}

// Organizations is a fake of the Job organization admin RPCs.
type Organizations struct {
	Recorder
	Orgs  map[uuid.UUID]domain.Organization
	Total int64
	Err   map[string]error
}

var _ moderation.Organizations = (*Organizations)(nil)

// ListPending implements moderation.Organizations.
func (f *Organizations) ListPending(_ context.Context, adminID uuid.UUID, orgType string, offset int64, limit int32) ([]domain.Organization, int64, error) {
	f.add(Call{Method: "ListPending", AdminID: adminID, Filter: orgType, Offset: offset, Limit: limit})
	if err := f.Err["ListPending"]; err != nil {
		return nil, 0, err
	}
	out := make([]domain.Organization, 0, len(f.Orgs))
	for _, o := range f.Orgs {
		out = append(out, o)
	}
	return out, f.Total, nil
}

// Review implements moderation.Organizations.
func (f *Organizations) Review(ctx context.Context, adminID, orgID uuid.UUID, d domain.ReviewDecision, note string) (domain.Organization, error) {
	deadline, cerr := ctxState(ctx)
	f.add(Call{Method: "Review", AdminID: adminID, ID: orgID, Action: string(d), Reason: note, CtxErr: cerr, Deadline: deadline})
	if err := f.Err["Review"]; err != nil {
		return domain.Organization{}, err
	}
	o, ok := f.Orgs[orgID]
	if !ok {
		return o, domain.ErrNotFound
	}
	if d == domain.ReviewVerify {
		o.VerificationStatus = "verified"
	} else {
		o.VerificationStatus = "rejected"
	}
	if note != "" {
		o.VerificationNote = &note
	}
	f.Orgs[orgID] = o
	return o, nil
}

// Jobs is a fake Job JobModerationService.
type Jobs struct {
	Recorder
	Items map[uuid.UUID]domain.Job
	Total int64
	Err   map[string]error
	Stat  domain.JobStats
}

var _ moderation.Jobs = (*Jobs)(nil)

// List implements moderation.Jobs.
func (f *Jobs) List(_ context.Context, adminID uuid.UUID, status string, orgID *uuid.UUID, offset int64, limit int32) ([]domain.Job, int64, error) {
	c := Call{Method: "List", AdminID: adminID, Filter: status, Offset: offset, Limit: limit}
	if orgID != nil {
		c.ID = *orgID
	}
	f.add(c)
	if err := f.Err["List"]; err != nil {
		return nil, 0, err
	}
	out := make([]domain.Job, 0, len(f.Items))
	for _, j := range f.Items {
		out = append(out, j)
	}
	return out, f.Total, nil
}

// Moderate implements moderation.Jobs.
func (f *Jobs) Moderate(ctx context.Context, adminID, jobID uuid.UUID, a domain.JobAction, reason string, notify bool) (domain.Job, string, error) {
	deadline, cerr := ctxState(ctx)
	f.add(Call{Method: "Moderate", AdminID: adminID, ID: jobID, Action: string(a), Reason: reason, Notify: notify, CtxErr: cerr, Deadline: deadline})
	if err := f.Err["Moderate"]; err != nil {
		return domain.Job{}, "", err
	}
	j, ok := f.Items[jobID]
	if !ok {
		return j, "", domain.ErrNotFound
	}
	prev := j.ModerationStatus
	switch a {
	case domain.JobApprove:
		j.ModerationStatus, j.ModerationReason = "approved", nil
	case domain.JobFlag:
		j.ModerationStatus, j.ModerationReason = "flagged", &reason
	case domain.JobRemove:
		j.ModerationStatus, j.ModerationReason = "rejected", &reason
	}
	f.Items[jobID] = j
	return j, prev, nil
}

// Stats implements moderation.Jobs.
func (f *Jobs) Stats(_ context.Context, adminID uuid.UUID, date string) (domain.JobStats, error) {
	f.add(Call{Method: "Stats", AdminID: adminID, Reason: date})
	if err := f.Err["Stats"]; err != nil {
		return domain.JobStats{}, err
	}
	return f.Stat, nil
}

// Logs is an in-memory moderation log.
type Logs struct {
	mu      sync.Mutex
	Entries []domain.NewLog
	Err     error
	// Listed is the last List filter, offset and limit.
	Listed struct {
		Filter domain.LogFilter
		Offset int64
		Limit  int32
	}
	Stored []domain.LogEntry
	Total  int64
}

var _ moderation.Logs = (*Logs)(nil)

// Insert implements moderation.Logs.
func (f *Logs) Insert(_ context.Context, l domain.NewLog) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return f.Err
	}
	f.Entries = append(f.Entries, l)
	return nil
}

// List implements moderation.Logs.
func (f *Logs) List(_ context.Context, flt domain.LogFilter, offset int64, limit int32) ([]domain.LogEntry, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Listed.Filter, f.Listed.Offset, f.Listed.Limit = flt, offset, limit
	return f.Stored, f.Total, nil
}
