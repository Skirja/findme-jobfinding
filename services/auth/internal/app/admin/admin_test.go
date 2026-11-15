package admin_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

func eventData(t *testing.T, data any) map[string]string {
	t.Helper()
	b, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]string
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// TC-ADMIN-703: only a live admin account may act (ADR-0029 §1).
func TestTC_ADMIN_703_ActorMustBeLiveAdmin(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	seeker, _ := h.register(t, "seeker@findme.test", domain.RoleSeeker)

	for name, actor := range map[string]uuid.UUID{"seeker": seeker.ID, "unknown": uuid.Must(uuid.NewV7())} {
		if _, err := h.svc.GetUser(ctx, actor, seeker.ID); !errors.Is(err, admin.ErrPermissionDenied) {
			t.Fatalf("%s actor: err = %v", name, err)
		}
		if _, err := h.svc.ListUsers(ctx, actor, admin.ListInput{}); !errors.Is(err, admin.ErrPermissionDenied) {
			t.Fatalf("%s actor list: err = %v", name, err)
		}
		if _, err := h.svc.DailyStats(ctx, actor, "2026-11-13"); !errors.Is(err, admin.ErrPermissionDenied) {
			t.Fatalf("%s actor stats: err = %v", name, err)
		}
	}
	// A deleted admin is no longer a live admin.
	other, err := h.auth.CreateAdmin(ctx, "other-admin@findme.test", "SecurePass123!")
	if err != nil {
		t.Fatal(err)
	}
	h.store.Mu.Lock()
	for i := range h.store.State.Users {
		if h.store.State.Users[i].ID == other.ID {
			at := clockNow
			h.store.State.Users[i].DeletedAt = &at
		}
	}
	h.store.Mu.Unlock()
	if _, err := h.svc.GetUser(ctx, other.ID, seeker.ID); !errors.Is(err, admin.ErrPermissionDenied) {
		t.Fatalf("deleted admin: err = %v", err)
	}
}

// TC-ADMIN-703: the detail returns any account, deleted ones included; an
// unknown account is NotFound; a lapsed suspension reads as active.
func TestTC_ADMIN_703_GetUser(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	seeker, _ := h.register(t, "seeker@findme.test", domain.RoleSeeker)

	got, err := h.svc.GetUser(ctx, h.admin.ID, seeker.ID)
	if err != nil || got.ID != seeker.ID || got.Email != "seeker@findme.test" || got.Status != domain.StatusActive {
		t.Fatalf("get = %+v %v", got, err)
	}
	if _, err := h.svc.GetUser(ctx, h.admin.ID, uuid.Must(uuid.NewV7())); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown: err = %v", err)
	}
	// Admins may read admin accounts, themselves included.
	if got, err := h.svc.GetUser(ctx, h.admin.ID, h.admin.ID); err != nil || got.Role != domain.RoleAdmin {
		t.Fatalf("self = %+v %v", got, err)
	}

	if _, err := h.svc.SuspendUser(ctx, h.admin.ID, seeker.ID, "spam", 1); err != nil {
		t.Fatal(err)
	}
	h.advance(25 * time.Hour)
	got, err = h.svc.GetUser(ctx, h.admin.ID, seeker.ID)
	if err != nil || got.Status != domain.StatusActive || got.SuspendedUntil != nil || got.StatusReason != nil {
		t.Fatalf("lapsed = %+v %v", got, err)
	}

	if _, err := h.svc.DeleteUser(ctx, h.admin.ID, seeker.ID); err != nil {
		t.Fatal(err)
	}
	got, err = h.svc.GetUser(ctx, h.admin.ID, seeker.ID)
	if err != nil || got.DeletedAt == nil {
		t.Fatalf("deleted = %+v %v", got, err)
	}
}

// TC-ADMIN-702: the list turns the filters into one store query, escapes
// LIKE wildcards, pages by decimal offset and rejects bad input.
func TestTC_ADMIN_702_ListUsers(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	h.store.listRows = []domain.User{h.admin, h.admin}
	h.store.listTotal = 5

	page, err := h.svc.ListUsers(ctx, h.admin.ID, admin.ListInput{
		Role: "seeker", Status: "suspended", Query: "  Budi_50%\\x ", Sort: "email:asc", PageSize: 2, PageToken: "2",
	})
	if err != nil {
		t.Fatal(err)
	}
	q := h.store.lastQuery
	if q.Role == nil || *q.Role != domain.RoleSeeker || q.Status == nil || *q.Status != domain.StatusSuspended || q.Deleted {
		t.Fatalf("query filters = %+v", q)
	}
	if q.EmailPattern == nil || *q.EmailPattern != `%budi\_50\%\\x%` {
		t.Fatalf("pattern = %v", q.EmailPattern)
	}
	if q.Sort != admin.SortEmailAsc || q.Offset != 2 || q.Limit != 2 || !q.Now.Equal(clockNow) {
		t.Fatalf("query = %+v", q)
	}
	if page.Total != 5 || len(page.Users) != 2 || page.NextPageToken != "4" {
		t.Fatalf("page = %+v", page)
	}

	// Last page: no next token. Deleted switches to the deleted listing.
	h.store.listTotal = 4
	page, err = h.svc.ListUsers(ctx, h.admin.ID, admin.ListInput{Status: "deleted", PageSize: 2, PageToken: "2"})
	if err != nil || page.NextPageToken != "" {
		t.Fatalf("last page = %+v %v", page, err)
	}
	q = h.store.lastQuery
	if !q.Deleted || q.Status != nil || q.Role != nil || q.EmailPattern != nil || q.Sort != admin.SortCreatedDesc {
		t.Fatalf("deleted query = %+v", q)
	}

	// Defaults and the cap of 100.
	if _, err := h.svc.ListUsers(ctx, h.admin.ID, admin.ListInput{}); err != nil || h.store.lastQuery.Limit != admin.DefaultPageSize || h.store.lastQuery.Offset != 0 {
		t.Fatalf("defaults = %+v %v", h.store.lastQuery, err)
	}
	if _, err := h.svc.ListUsers(ctx, h.admin.ID, admin.ListInput{PageSize: 500, PageToken: "0"}); err != nil || h.store.lastQuery.Limit != admin.MaxPageSize {
		t.Fatalf("cap = %+v %v", h.store.lastQuery, err)
	}

	bad := map[string]admin.ListInput{
		"role":      {Role: "root"},
		"status":    {Status: "gone"},
		"sort":      {Sort: "name:asc"},
		"token":     {PageToken: "abc"},
		"neg token": {PageToken: "-1"},
		"neg size":  {PageSize: -1},
		"query":     {Query: strings.Repeat("a", 101)},
	}
	for name, in := range bad {
		if _, err := h.svc.ListUsers(ctx, h.admin.ID, in); !errors.Is(err, admin.ErrInvalidArgument) {
			t.Fatalf("%s: err = %v", name, err)
		}
	}
}

// TC-ADMIN-704: a suspension sets the end and reason, revokes every session
// in the same transaction (events with reason suspended, revoked-sid
// markers) and blocks login until it lapses; then login works again and the
// row is set back to active.
func TestTC_ADMIN_704_SuspendRevokesSessions(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	seeker, first := h.register(t, "seeker@findme.test", domain.RoleSeeker)
	second, err := h.login(t, "seeker@findme.test")
	if err != nil {
		t.Fatal(err)
	}

	got, err := h.svc.SuspendUser(ctx, h.admin.ID, seeker.ID, "  Spam berulang  ", 7)
	if err != nil {
		t.Fatal(err)
	}
	until := clockNow.Add(7 * 24 * time.Hour)
	if got.Status != domain.StatusSuspended || got.SuspendedUntil == nil || !got.SuspendedUntil.Equal(until) ||
		got.StatusReason == nil || *got.StatusReason != "Spam berulang" {
		t.Fatalf("suspended = %+v", got)
	}
	if row := h.user(t, seeker.ID); row.Status != domain.StatusSuspended || !row.SuspendedUntil.Equal(until) {
		t.Fatalf("row = %+v", row)
	}
	for _, s := range []uuid.UUID{sidOf(t, first), sidOf(t, second)} {
		if !h.revoker.Has(s) {
			t.Fatalf("sid %s not marked revoked", s)
		}
	}
	events := h.store.EventsOf("findme.auth.session_revoked.v1")
	if len(events) != 2 {
		t.Fatalf("session_revoked events = %d", len(events))
	}
	for _, e := range events {
		if d := eventData(t, e.Data); d["reason"] != "suspended" || d["user_id"] != seeker.ID.String() {
			t.Fatalf("event = %v", d)
		}
	}
	if _, err := h.auth.Refresh(ctx, refreshOf(first)); err == nil {
		t.Fatal("refresh of a revoked session succeeded")
	}
	if _, err := h.login(t, "seeker@findme.test"); !errors.Is(err, domain.ErrAccountUnavailable) {
		t.Fatalf("login while suspended: err = %v", err)
	}

	// A new suspension replaces the end and the reason.
	got, err = h.svc.SuspendUser(ctx, h.admin.ID, seeker.ID, "Ulangi", 1)
	if err != nil || !got.SuspendedUntil.Equal(clockNow.Add(24*time.Hour)) || *got.StatusReason != "Ulangi" {
		t.Fatalf("re-suspend = %+v %v", got, err)
	}

	// Lazy expiry: past the end, login succeeds and the row is active.
	h.advance(24 * time.Hour)
	if _, err := h.login(t, "seeker@findme.test"); err != nil {
		t.Fatalf("login after the suspension: %v", err)
	}
	if row := h.user(t, seeker.ID); row.Status != domain.StatusActive || row.SuspendedUntil != nil || row.StatusReason != nil {
		t.Fatalf("row after expiry = %+v", row)
	}
}

// TC-ADMIN-704: input bounds and state rules of a suspension.
func TestTC_ADMIN_704_SuspendRules(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	seeker, _ := h.register(t, "seeker@findme.test", domain.RoleSeeker)
	other, err := h.auth.CreateAdmin(ctx, "other@findme.test", "SecurePass123!")
	if err != nil {
		t.Fatal(err)
	}

	for name, c := range map[string]struct {
		reason string
		days   int
	}{
		"empty reason": {"   ", 7}, "long reason": {strings.Repeat("é", 501), 7}, "zero days": {"x", 0}, "366 days": {"x", 366},
	} {
		if _, err := h.svc.SuspendUser(ctx, h.admin.ID, seeker.ID, c.reason, c.days); !errors.Is(err, admin.ErrInvalidArgument) {
			t.Fatalf("%s: err = %v", name, err)
		}
	}
	if _, err := h.svc.SuspendUser(ctx, h.admin.ID, seeker.ID, strings.Repeat("é", 500), 365); err != nil {
		t.Fatalf("bounds: %v", err)
	}
	if _, err := h.svc.SuspendUser(ctx, h.admin.ID, other.ID, "x", 1); !errors.Is(err, admin.ErrInvalidState) {
		t.Fatalf("admin target: err = %v", err)
	}
	if _, err := h.svc.SuspendUser(ctx, h.admin.ID, h.admin.ID, "x", 1); !errors.Is(err, admin.ErrInvalidState) {
		t.Fatalf("self: err = %v", err)
	}
	if _, err := h.svc.SuspendUser(ctx, h.admin.ID, uuid.Must(uuid.NewV7()), "x", 1); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown: err = %v", err)
	}
	if _, err := h.svc.BanUser(ctx, h.admin.ID, seeker.ID, "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.SuspendUser(ctx, h.admin.ID, seeker.ID, "x", 1); !errors.Is(err, admin.ErrInvalidState) {
		t.Fatalf("banned: err = %v", err)
	}
}

// TC-ADMIN-705: a ban from active or suspended revokes the sessions with
// reason banned; a banned account cannot be banned again.
func TestTC_ADMIN_705_Ban(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	emp, sess := h.register(t, "employer@findme.test", domain.RoleEmployer)
	if _, err := h.svc.SuspendUser(ctx, h.admin.ID, emp.ID, "first", 3); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.BanUser(ctx, h.admin.ID, emp.ID, ""); !errors.Is(err, admin.ErrInvalidArgument) {
		t.Fatalf("empty reason: err = %v", err)
	}
	got, err := h.svc.BanUser(ctx, h.admin.ID, emp.ID, "Penipuan")
	if err != nil || got.Status != domain.StatusBanned || got.SuspendedUntil != nil || *got.StatusReason != "Penipuan" {
		t.Fatalf("ban = %+v %v", got, err)
	}
	if !h.revoker.Has(sidOf(t, sess)) {
		t.Fatal("session not revoked")
	}
	if _, err := h.login(t, "employer@findme.test"); !errors.Is(err, domain.ErrAccountUnavailable) {
		t.Fatalf("login while banned: err = %v", err)
	}
	if _, err := h.svc.BanUser(ctx, h.admin.ID, emp.ID, "again"); !errors.Is(err, admin.ErrInvalidState) {
		t.Fatalf("ban twice: err = %v", err)
	}
	if _, err := h.svc.BanUser(ctx, h.admin.ID, h.admin.ID, "x"); !errors.Is(err, admin.ErrInvalidState) {
		t.Fatalf("ban self: err = %v", err)
	}

	// A fresh account banned from active: its session event says banned.
	seeker, s2 := h.register(t, "seeker@findme.test", domain.RoleSeeker)
	if _, err := h.svc.BanUser(ctx, h.admin.ID, seeker.ID, "Spam"); err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range h.store.EventsOf("findme.auth.session_revoked.v1") {
		d := eventData(t, e.Data)
		if d["sid"] == sidOf(t, s2).String() {
			found = d["reason"] == "banned"
		}
	}
	if !found {
		t.Fatal("no session_revoked event with reason banned")
	}
}

// TC-ADMIN-706: restore lifts a suspension or a ban; an active account
// cannot be restored.
func TestTC_ADMIN_706_Restore(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	seeker, _ := h.register(t, "seeker@findme.test", domain.RoleSeeker)
	if _, err := h.svc.RestoreUser(ctx, h.admin.ID, seeker.ID); !errors.Is(err, admin.ErrInvalidState) {
		t.Fatalf("restore active: err = %v", err)
	}
	for _, act := range []func() error{
		func() error { _, err := h.svc.SuspendUser(ctx, h.admin.ID, seeker.ID, "x", 30); return err },
		func() error { _, err := h.svc.BanUser(ctx, h.admin.ID, seeker.ID, "x"); return err },
	} {
		if err := act(); err != nil {
			t.Fatal(err)
		}
		got, err := h.svc.RestoreUser(ctx, h.admin.ID, seeker.ID)
		if err != nil || got.Status != domain.StatusActive || got.SuspendedUntil != nil || got.StatusReason != nil {
			t.Fatalf("restore = %+v %v", got, err)
		}
		if _, err := h.login(t, "seeker@findme.test"); err != nil {
			t.Fatalf("login after restore: %v", err)
		}
	}
	if _, err := h.svc.RestoreUser(ctx, h.admin.ID, h.admin.ID); !errors.Is(err, admin.ErrInvalidState) {
		t.Fatalf("restore self: err = %v", err)
	}
	if _, err := h.svc.RestoreUser(ctx, h.admin.ID, uuid.Must(uuid.NewV7())); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("restore unknown: err = %v", err)
	}
}

// TC-ADMIN-707: delete soft-deletes, revokes the sessions and publishes
// findme.user.deleted.v1 (deleted_by admin); a deleted account cannot be
// suspended, banned, restored or deleted again (NotFound).
func TestTC_ADMIN_707_Delete(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	campus, _ := h.register(t, "campus@findme.test", domain.RoleCampus)
	if _, err := h.svc.SuspendUser(ctx, h.admin.ID, campus.ID, "x", 2); err != nil {
		t.Fatal(err)
	}
	// Sign in again after a restore so a live session exists at delete.
	if _, err := h.svc.RestoreUser(ctx, h.admin.ID, campus.ID); err != nil {
		t.Fatal(err)
	}
	live, err := h.login(t, "campus@findme.test")
	if err != nil {
		t.Fatal(err)
	}

	got, err := h.svc.DeleteUser(ctx, h.admin.ID, campus.ID)
	if err != nil || got.DeletedAt == nil || !got.DeletedAt.Equal(clockNow) {
		t.Fatalf("delete = %+v %v", got, err)
	}
	if !h.revoker.Has(sidOf(t, live)) {
		t.Fatal("session not revoked")
	}
	ev := h.store.EventsOf("findme.user.deleted.v1")
	if len(ev) != 1 || ev[0].AggregateID != campus.ID {
		t.Fatalf("user.deleted events = %+v", ev)
	}
	d := eventData(t, ev[0].Data)
	if d["user_id"] != campus.ID.String() || d["role"] != "campus" || d["deleted_by"] != "admin" || d["deleted_at"] == "" {
		t.Fatalf("user.deleted data = %v", d)
	}
	if _, err := h.login(t, "campus@findme.test"); !errors.Is(err, domain.ErrAccountUnavailable) {
		t.Fatalf("login after delete: err = %v", err)
	}
	for name, act := range map[string]func() error{
		"delete":  func() error { _, err := h.svc.DeleteUser(ctx, h.admin.ID, campus.ID); return err },
		"suspend": func() error { _, err := h.svc.SuspendUser(ctx, h.admin.ID, campus.ID, "x", 1); return err },
		"ban":     func() error { _, err := h.svc.BanUser(ctx, h.admin.ID, campus.ID, "x"); return err },
		"restore": func() error { _, err := h.svc.RestoreUser(ctx, h.admin.ID, campus.ID); return err },
	} {
		if err := act(); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("%s deleted: err = %v", name, err)
		}
	}
	if _, err := h.svc.DeleteUser(ctx, h.admin.ID, h.admin.ID); !errors.Is(err, admin.ErrInvalidState) {
		t.Fatalf("delete self: err = %v", err)
	}
}

// TC-ADMIN-704, TC-ADMIN-705, TC-ADMIN-707: the revoked-sid markers are set
// even when the caller's context is cancelled right after the commit, so
// the revoked access tokens stop working at once (ADR-0029 §2).
func TestTC_ADMIN_704_MarkersSurviveCancelledCaller(t *testing.T) {
	h := newHarness(t)
	seeker, s1 := h.register(t, "seeker@findme.test", domain.RoleSeeker)
	employer, s2 := h.register(t, "employer@findme.test", domain.RoleEmployer)
	campus, s3 := h.register(t, "campus@findme.test", domain.RoleCampus)

	for name, c := range map[string]struct {
		sess auth.Session
		act  func(ctx context.Context) error
	}{
		"suspend": {s1, func(ctx context.Context) error {
			_, err := h.svc.SuspendUser(ctx, h.admin.ID, seeker.ID, "Spam", 7)
			return err
		}},
		"ban": {s2, func(ctx context.Context) error {
			_, err := h.svc.BanUser(ctx, h.admin.ID, employer.ID, "Penipuan")
			return err
		}},
		"delete": {s3, func(ctx context.Context) error {
			_, err := h.svc.DeleteUser(ctx, h.admin.ID, campus.ID)
			return err
		}},
	} {
		ctx, cancel := context.WithCancel(t.Context())
		h.store.afterCommit = cancel
		err := c.act(ctx)
		h.store.afterCommit = nil
		cancel()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !h.revoker.Has(sidOf(t, c.sess)) {
			t.Fatalf("%s: the session's revoked-sid marker was skipped for a cancelled caller", name)
		}
	}
}

// TC-ADMIN-701: the daily stats read the counts of one UTC day and list
// every role, zeros included.
func TestTC_ADMIN_701_DailyStats(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	h.store.counts = admin.UserCounts{
		Live:      map[domain.Role]int64{domain.RoleSeeker: 5, domain.RoleEmployer: 2, domain.RoleAdmin: 1},
		New:       map[domain.Role]int64{domain.RoleSeeker: 1},
		Suspended: 1, Banned: 2,
	}
	st, err := h.svc.DailyStats(ctx, h.admin.ID, "2026-11-12")
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC)
	if !h.store.countsAt[0].Equal(day) || !h.store.countsAt[1].Equal(day.Add(24*time.Hour)) || !h.store.countsAt[2].Equal(clockNow) {
		t.Fatalf("counts window = %v", h.store.countsAt)
	}
	if st.TotalUsers != 8 || st.Suspended != 1 || st.Banned != 2 {
		t.Fatalf("stats = %+v", st)
	}
	want := []admin.RoleCount{{Role: domain.RoleSeeker, Count: 5}, {Role: domain.RoleEmployer, Count: 2}, {Role: domain.RoleCampus, Count: 0}, {Role: domain.RoleAdmin, Count: 1}}
	for i, rc := range want {
		if st.UsersByRole[i] != rc {
			t.Fatalf("users_by_role = %+v", st.UsersByRole)
		}
	}
	if len(st.NewUsersByRole) != 4 || st.NewUsersByRole[0].Count != 1 || st.NewUsersByRole[1].Count != 0 {
		t.Fatalf("new_users_by_role = %+v", st.NewUsersByRole)
	}
	for _, bad := range []string{"", "2026-13-01", "13-11-2026", "2026-11-12T00:00:00Z"} {
		if _, err := h.svc.DailyStats(ctx, h.admin.ID, bad); !errors.Is(err, admin.ErrInvalidArgument) {
			t.Fatalf("date %q: err = %v", bad, err)
		}
	}
}

// TC-ADMIN-722: the nil actor is the Admin service's own scheduled run
// (the platform stats aggregator, ADR-0030 §4) and reads the stats; any
// other actor must still be a live admin account.
func TestTC_ADMIN_722_DailyStatsScheduledRun(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	h.store.counts = admin.UserCounts{
		Live: map[domain.Role]int64{domain.RoleSeeker: 3, domain.RoleEmployer: 1},
		New:  map[domain.Role]int64{domain.RoleSeeker: 2},
	}
	st, err := h.svc.DailyStats(ctx, uuid.Nil, "2026-11-12")
	if err != nil {
		t.Fatalf("scheduled run: err = %v", err)
	}
	if st.TotalUsers != 4 || st.NewUsersByRole[0].Count != 2 {
		t.Fatalf("scheduled run stats = %+v", st)
	}
	seeker, _ := h.register(t, "seeker@findme.test", domain.RoleSeeker)
	if _, err := h.svc.DailyStats(ctx, seeker.ID, "2026-11-12"); !errors.Is(err, admin.ErrPermissionDenied) {
		t.Fatalf("seeker actor: err = %v", err)
	}
	if _, err := h.svc.DailyStats(ctx, uuid.Nil, "2026-13-01"); !errors.Is(err, admin.ErrInvalidArgument) {
		t.Fatalf("scheduled run bad date: err = %v", err)
	}
	// The nil actor opens no other admin use case.
	if _, err := h.svc.GetUser(ctx, uuid.Nil, seeker.ID); !errors.Is(err, admin.ErrPermissionDenied) {
		t.Fatalf("nil actor get user: err = %v", err)
	}
}
