package reviews_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/reviews"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

type orgKey struct{ org, user uuid.UUID }

// memStore is an in-memory reviews.Store; a failed fn discards its writes.
type memStore struct {
	mu        sync.Mutex
	companies map[uuid.UUID]bool
	offered   map[orgKey]uuid.UUID
	reviews   map[uuid.UUID]reviews.AdminReview
}

func newMem() *memStore {
	return &memStore{companies: map[uuid.UUID]bool{}, offered: map[orgKey]uuid.UUID{}, reviews: map[uuid.UUID]reviews.AdminReview{}}
}

func (m *memStore) InTx(ctx context.Context, fn func(ctx context.Context, tx reviews.Tx) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	t := &memTx{m: m, writes: map[uuid.UUID]reviews.AdminReview{}}
	if err := fn(ctx, t); err != nil {
		return err
	}
	for id, r := range t.writes {
		m.reviews[id] = r
	}
	return nil
}

type memTx struct {
	m      *memStore
	writes map[uuid.UUID]reviews.AdminReview
}

func (t *memTx) all() []reviews.AdminReview {
	var out []reviews.AdminReview
	for id, r := range t.m.reviews {
		if w, ok := t.writes[id]; ok {
			r = w
		}
		out = append(out, r)
	}
	for id, r := range t.writes {
		if _, ok := t.m.reviews[id]; !ok {
			out = append(out, r)
		}
	}
	return out
}

func (t *memTx) Company(_ context.Context, id uuid.UUID) error {
	if !t.m.companies[id] {
		return domain.ErrNotFound
	}
	return nil
}

func (t *memTx) OfferedApplication(_ context.Context, orgID, userID uuid.UUID) (uuid.UUID, error) {
	id, ok := t.m.offered[orgKey{orgID, userID}]
	if !ok {
		return uuid.Nil, domain.ErrNotFound
	}
	return id, nil
}

func (t *memTx) HasReview(_ context.Context, orgID, userID uuid.UUID) (bool, error) {
	for _, x := range t.all() {
		if x.OrganizationID == orgID && x.UserID == userID {
			return true, nil
		}
	}
	return false, nil
}

func (t *memTx) InsertReview(_ context.Context, r reviews.Review) (reviews.Review, error) {
	for _, x := range t.all() {
		if x.OrganizationID == r.OrganizationID && x.UserID == r.UserID {
			return reviews.Review{}, domain.ErrDuplicate
		}
	}
	r.ID = uuid.Must(uuid.NewV7())
	r.CreatedAt = time.Now().UTC()
	r.UpdatedAt = r.CreatedAt
	t.writes[r.ID] = reviews.AdminReview{Review: r, OrganizationName: "Org", OrganizationSlug: "org"}
	return r, nil
}

func (t *memTx) ApprovedReviews(_ context.Context, orgID uuid.UUID, limit, offset int) ([]reviews.Review, error) {
	var out []reviews.Review
	for _, r := range t.all() {
		if r.OrganizationID == orgID && r.Status == reviews.StatusApproved {
			out = append(out, r.Review)
		}
	}
	slices.SortFunc(out, func(a, b reviews.Review) int { return b.CreatedAt.Compare(a.CreatedAt) })
	if offset >= len(out) {
		return nil, nil
	}
	return out[offset:min(len(out), offset+limit)], nil
}

func (t *memTx) ApprovedTotals(_ context.Context, orgID uuid.UUID) (reviews.Totals, error) {
	var s reviews.Totals
	for _, r := range t.all() {
		if r.OrganizationID != orgID || r.Status != reviews.StatusApproved {
			continue
		}
		s.Count++
		s.Overall.Add(r.Ratings.Overall)
		s.Culture.Add(r.Ratings.Culture)
		s.Compensation.Add(r.Ratings.Compensation)
		s.WorkLifeBalance.Add(r.Ratings.WorkLifeBalance)
		s.Distribution[r.Ratings.Overall-1]++
	}
	return s, nil
}

func (t *memTx) ListForModeration(_ context.Context, f reviews.Filter, p reviews.Page) ([]reviews.AdminReview, int64, error) {
	var out []reviews.AdminReview
	for _, r := range t.all() {
		if r.Status == f.Status && (f.OrganizationID == nil || r.OrganizationID == *f.OrganizationID) {
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b reviews.AdminReview) int { return a.CreatedAt.Compare(b.CreatedAt) })
	total := int64(len(out))
	if p.Offset >= len(out) {
		return nil, total, nil
	}
	return out[p.Offset:min(len(out), p.Offset+p.Limit)], total, nil
}

func (t *memTx) LockReview(_ context.Context, id uuid.UUID) (reviews.AdminReview, error) {
	if r, ok := t.writes[id]; ok {
		return r, nil
	}
	r, ok := t.m.reviews[id]
	if !ok {
		return reviews.AdminReview{}, domain.ErrNotFound
	}
	return r, nil
}

func (t *memTx) SetStatus(_ context.Context, r reviews.Review) error {
	cur, err := t.LockReview(context.Background(), r.ID)
	if err != nil {
		return err
	}
	cur.Review = r
	t.writes[r.ID] = cur
	return nil
}

var now = time.Date(2026, 11, 15, 8, 0, 0, 0, time.UTC)

func newSvc(m *memStore) *reviews.Service {
	return reviews.New(reviews.Deps{Store: m, Clock: func() time.Time { return now }})
}

func seeker() reviews.Actor {
	return reviews.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleSeeker}
}

func adminActor() reviews.Actor {
	return reviews.Actor{UserID: uuid.Must(uuid.NewV7()), Role: domain.RoleAdmin}
}

func input() reviews.CreateInput {
	title := "  Tempat magang yang baik  "
	return reviews.CreateInput{
		Ratings: reviews.Ratings{Overall: 4, Culture: 5, Compensation: 3, WorkLifeBalance: 4},
		Title:   &title,
		Body:    "  Mentor sabar dan proyeknya nyata, banyak belajar di sini.  ",
	}
}

// company adds a live company and returns its id.
func (m *memStore) company() uuid.UUID {
	id := uuid.Must(uuid.NewV7())
	m.companies[id] = true
	return id
}

// eligible records an offered application of a to org.
func (m *memStore) eligible(org uuid.UUID, a reviews.Actor) uuid.UUID {
	app := uuid.Must(uuid.NewV7())
	m.offered[orgKey{org, a.UserID}] = app
	return app
}

func fieldCode(err error, field string) string {
	var v *domain.ValidationError
	if !errors.As(err, &v) {
		return ""
	}
	for _, f := range v.Fields {
		if f.Field == field {
			return f.Code
		}
	}
	return ""
}

// TC-REVIEW-1101: only a seeker with an offered application at a live
// company may review it, once; the input is checked and trimmed and the
// review is stored pending with the application as evidence (ADR-0032
// §1-§3).
func TestTC_REVIEW_1101_WriteReview(t *testing.T) {
	m := newMem()
	svc := newSvc(m)
	ctx := t.Context()
	org := m.company()
	a := seeker()
	app := m.eligible(org, a)

	for _, role := range []domain.Role{domain.RoleEmployer, domain.RoleCampus, domain.RoleAdmin, ""} {
		if _, err := svc.Create(ctx, reviews.Actor{UserID: a.UserID, Role: role}, org, input()); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("role %q = %v, want ErrRoleNotAllowed", role, err)
		}
	}
	if _, err := svc.Create(ctx, a, uuid.Must(uuid.NewV7()), input()); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown organization = %v, want ErrNotFound", err)
	}
	if _, err := svc.Create(ctx, seeker(), org, input()); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("seeker without an offered application = %v, want ErrForbidden", err)
	}

	r, err := svc.Create(ctx, a, org, input())
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != reviews.StatusPending || r.OrganizationID != org || r.UserID != a.UserID ||
		r.ApplicationID == nil || *r.ApplicationID != app {
		t.Fatalf("stored review = %+v", r)
	}
	if r.Title == nil || *r.Title != "Tempat magang yang baik" || r.Body != "Mentor sabar dan proyeknya nyata, banyak belajar di sini." {
		t.Fatalf("title/body not trimmed: %q %q", ptrStr(r.Title), r.Body)
	}
	if r.Ratings != (reviews.Ratings{Overall: 4, Culture: 5, Compensation: 3, WorkLifeBalance: 4}) {
		t.Fatalf("ratings = %+v", r.Ratings)
	}

	if _, err := svc.Create(ctx, a, org, input()); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("second review = %v, want ErrDuplicate", err)
	}
	// Also after a rejection (ADR-0032 §2).
	if _, _, err := svc.Moderate(ctx, adminActor(), r.ID, reviews.DecisionReject, "Mengandung data pribadi"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, a, org, input()); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("review after rejection = %v, want ErrDuplicate", err)
	}

	// A blank title is stored as null; the same seeker may review another
	// company where they were offered.
	other := m.company()
	m.eligible(other, a)
	in := input()
	blank := "   "
	in.Title = &blank
	r2, err := svc.Create(ctx, a, other, in)
	if err != nil || r2.Title != nil {
		t.Fatalf("blank title = %v %v", ptrStr(r2.Title), err)
	}
}

func ptrStr(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

// TC-REVIEW-1101, TC-REVIEW-1103: every rating is required and 1-5; the
// title is at most 120 characters, the body 20-5000 after trimming.
// TC-REVIEW-1101: a second review is 409 even when the evidence of the
// first one is gone (ADR-0032 §2): the one-review rule comes before the
// eligibility check.
func TestTC_REVIEW_1101_DuplicateWithoutEvidence(t *testing.T) {
	m := newMem()
	svc := newSvc(m)
	ctx := t.Context()
	org := m.company()
	a := seeker()
	m.eligible(org, a)
	if _, err := svc.Create(ctx, a, org, input()); err != nil {
		t.Fatal(err)
	}
	delete(m.offered, orgKey{org, a.UserID})
	if _, err := svc.Create(ctx, a, org, input()); !errors.Is(err, domain.ErrDuplicate) {
		t.Fatalf("second review without evidence = %v, want ErrDuplicate", err)
	}
}

func TestTC_REVIEW_1101_Validation(t *testing.T) {
	m := newMem()
	svc := newSvc(m)
	org := m.company()
	a := seeker()
	m.eligible(org, a)
	long := strings.Repeat("é", 121)
	cases := []struct {
		name  string
		edit  func(*reviews.CreateInput)
		field string
		code  string
	}{
		{"overall 0", func(in *reviews.CreateInput) { in.Ratings.Overall = 0 }, "rating_overall", domain.CodeOutOfRange},
		{"overall 6", func(in *reviews.CreateInput) { in.Ratings.Overall = 6 }, "rating_overall", domain.CodeOutOfRange},
		{"culture 0", func(in *reviews.CreateInput) { in.Ratings.Culture = 0 }, "rating_culture", domain.CodeOutOfRange},
		{"compensation 6", func(in *reviews.CreateInput) { in.Ratings.Compensation = 6 }, "rating_compensation", domain.CodeOutOfRange},
		{"work-life -1", func(in *reviews.CreateInput) { in.Ratings.WorkLifeBalance = -1 }, "rating_work_life_balance", domain.CodeOutOfRange},
		{"title 121", func(in *reviews.CreateInput) { in.Title = &long }, "title", domain.CodeOutOfRange},
		{"body empty", func(in *reviews.CreateInput) { in.Body = "    " }, "body", domain.CodeTooShort},
		{"body 19 after trim", func(in *reviews.CreateInput) { in.Body = "   " + strings.Repeat("a", 19) + "   " }, "body", domain.CodeTooShort},
		{"body 5001", func(in *reviews.CreateInput) { in.Body = strings.Repeat("a", 5001) }, "body", domain.CodeOutOfRange},
	}
	for _, c := range cases {
		in := input()
		c.edit(&in)
		_, err := svc.Create(t.Context(), a, org, in)
		if got := fieldCode(err, c.field); got != c.code {
			t.Fatalf("%s: %v, want %s:%s", c.name, err, c.field, c.code)
		}
	}
	// Boundaries are accepted: 20-character body, 120-character title,
	// ratings 1 and 5.
	in := input()
	in.Body = strings.Repeat("b", 20)
	t120 := strings.Repeat("é", 120)
	in.Title = &t120
	in.Ratings = reviews.Ratings{Overall: 1, Culture: 5, Compensation: 1, WorkLifeBalance: 5}
	if _, err := svc.Create(t.Context(), a, org, in); err != nil {
		t.Fatalf("boundaries: %v", err)
	}
}

// TC-REVIEW-1103: the summary averages each category over the approved
// reviews, rounded to one decimal, null when there is none; the
// distribution counts the overall ratings.
func TestTC_REVIEW_1103_Summarize(t *testing.T) {
	empty := reviews.Summarize(reviews.Totals{})
	if empty.Count != 0 || empty.AverageOverall != nil || empty.AverageCulture != nil ||
		empty.AverageCompensation != nil || empty.AverageWorkLifeBalance != nil || empty.Distribution != [5]int64{} {
		t.Fatalf("empty summary = %+v", empty)
	}
	s := reviews.Summarize(reviews.Totals{
		Count:           4,
		Overall:         reviews.Agg{Sum: 17, N: 4}, // 4.25 -> 4.3
		Culture:         reviews.Agg{Sum: 11, N: 3}, // 3.666 -> 3.7
		Compensation:    reviews.Agg{Sum: 9, N: 4},  // 2.25 -> 2.3
		WorkLifeBalance: reviews.Agg{Sum: 0, N: 0},
		Distribution:    [5]int64{0, 0, 1, 1, 2},
	})
	if s.Count != 4 || s.Distribution != [5]int64{0, 0, 1, 1, 2} {
		t.Fatalf("summary = %+v", s)
	}
	for name, c := range map[string]struct {
		got  *float64
		want float64
	}{"overall": {s.AverageOverall, 4.3}, "culture": {s.AverageCulture, 3.7}, "compensation": {s.AverageCompensation, 2.3}} {
		if c.got == nil || *c.got != c.want {
			t.Fatalf("%s average = %v, want %v", name, c.got, c.want)
		}
	}
	if s.AverageWorkLifeBalance != nil {
		t.Fatalf("a category without ratings must be null, got %v", *s.AverageWorkLifeBalance)
	}
}

// TC-REVIEW-1102, TC-REVIEW-1103: the public list of a company holds only
// approved reviews, newest first, with the summary over all of them.
func TestTC_REVIEW_1102_PublicList(t *testing.T) {
	m := newMem()
	svc := newSvc(m)
	ctx := t.Context()
	if _, err := svc.List(ctx, uuid.Must(uuid.NewV7()), 10, 0); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown organization = %v, want ErrNotFound", err)
	}
	org := m.company()
	page, err := svc.List(ctx, org, 10, 0)
	if err != nil || len(page.Reviews) != 0 || page.Summary.Count != 0 || page.Summary.AverageOverall != nil {
		t.Fatalf("empty company = %+v %v", page, err)
	}
	var ids []uuid.UUID
	for i, overall := range []int{5, 3, 4} {
		a := seeker()
		m.eligible(org, a)
		in := input()
		in.Ratings.Overall = overall
		r, err := svc.Create(ctx, a, org, in)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, r.ID)
		if i < 2 {
			if _, _, err := svc.Moderate(ctx, adminActor(), r.ID, reviews.DecisionApprove, ""); err != nil {
				t.Fatal(err)
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
	page, err = svc.List(ctx, org, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Reviews) != 2 || page.Reviews[0].ID != ids[1] || page.Reviews[1].ID != ids[0] {
		t.Fatalf("approved reviews newest first = %+v", page.Reviews)
	}
	if page.Summary.Count != 2 || page.Summary.AverageOverall == nil || *page.Summary.AverageOverall != 4 ||
		page.Summary.Distribution != [5]int64{0, 0, 1, 0, 1} {
		t.Fatalf("summary = %+v", page.Summary)
	}
}

// TC-REVIEW-1104: only an identified admin moderates; approve applies to
// pending or rejected, reject to pending or approved with a 1-500
// character reason; anything else is a conflict. The previous status is
// returned and the moderator and time are stored.
func TestTC_REVIEW_1104_Moderation(t *testing.T) {
	m := newMem()
	svc := newSvc(m)
	ctx := t.Context()
	org := m.company()
	a := seeker()
	m.eligible(org, a)
	r, err := svc.Create(ctx, a, org, input())
	if err != nil {
		t.Fatal(err)
	}
	admin := adminActor()

	for _, x := range []reviews.Actor{a, {UserID: a.UserID, Role: domain.RoleEmployer}, {Role: domain.RoleAdmin}} {
		if _, _, err := svc.Moderate(ctx, x, r.ID, reviews.DecisionApprove, ""); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("actor %+v = %v, want ErrRoleNotAllowed", x, err)
		}
		if _, err := svc.ListForModeration(ctx, x, reviews.Filter{}, reviews.Page{Limit: 10}); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("list by %+v = %v, want ErrRoleNotAllowed", x, err)
		}
	}
	if _, _, err := svc.Moderate(ctx, admin, uuid.Must(uuid.NewV7()), reviews.DecisionApprove, ""); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown review = %v, want ErrNotFound", err)
	}
	if _, _, err := svc.Moderate(ctx, admin, r.ID, "", ""); fieldCode(err, "decision") != domain.CodeInvalidValue {
		t.Fatalf("no decision = %v", err)
	}
	if _, _, err := svc.Moderate(ctx, admin, r.ID, reviews.DecisionReject, "   "); fieldCode(err, "reason") != domain.CodeRequired {
		t.Fatalf("reject without reason = %v", err)
	}
	if _, _, err := svc.Moderate(ctx, admin, r.ID, reviews.DecisionReject, strings.Repeat("x", 501)); fieldCode(err, "reason") != domain.CodeOutOfRange {
		t.Fatalf("reject with a 501-character reason = %v", err)
	}

	steps := []struct {
		d    reviews.Decision
		prev reviews.Status
		next reviews.Status
		ok   bool
	}{
		{reviews.DecisionReject, reviews.StatusPending, reviews.StatusRejected, true},
		{reviews.DecisionReject, reviews.StatusRejected, "", false},
		{reviews.DecisionApprove, reviews.StatusRejected, reviews.StatusApproved, true},
		{reviews.DecisionApprove, reviews.StatusApproved, "", false},
		{reviews.DecisionReject, reviews.StatusApproved, reviews.StatusRejected, true},
	}
	for i, st := range steps {
		got, prev, err := svc.Moderate(ctx, admin, r.ID, st.d, strings.Repeat("r", 500))
		if !st.ok {
			if !errors.Is(err, domain.ErrConflict) {
				t.Fatalf("step %d: %s from %s = %v, want ErrConflict", i, st.d, st.prev, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		if prev != st.prev || got.Status != st.next || got.ModeratedBy == nil || *got.ModeratedBy != admin.UserID ||
			got.ModeratedAt == nil || !got.ModeratedAt.Equal(now) {
			t.Fatalf("step %d: prev %s review %+v", i, prev, got.Review)
		}
	}

	// Approve from pending.
	b := seeker()
	m.eligible(org, b)
	r2, err := svc.Create(ctx, b, org, input())
	if err != nil {
		t.Fatal(err)
	}
	got, prev, err := svc.Moderate(ctx, admin, r2.ID, reviews.DecisionApprove, "ignored")
	if err != nil || prev != reviews.StatusPending || got.Status != reviews.StatusApproved {
		t.Fatalf("approve pending = %s %+v %v", prev, got.Review, err)
	}
}

// TC-REVIEW-1104: the moderation queue lists pending reviews by default,
// filters by status and organization, and refuses an unknown status.
func TestTC_REVIEW_1104_ModerationQueue(t *testing.T) {
	m := newMem()
	svc := newSvc(m)
	ctx := t.Context()
	admin := adminActor()
	org, other := m.company(), m.company()
	var ids []uuid.UUID
	for _, o := range []uuid.UUID{org, org, other} {
		a := seeker()
		m.eligible(o, a)
		r, err := svc.Create(ctx, a, o, input())
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, r.ID)
		time.Sleep(2 * time.Millisecond)
	}
	if _, _, err := svc.Moderate(ctx, admin, ids[1], reviews.DecisionApprove, ""); err != nil {
		t.Fatal(err)
	}
	p, err := svc.ListForModeration(ctx, admin, reviews.Filter{}, reviews.Page{Limit: 1})
	if err != nil || p.Total != 2 || len(p.Items) != 1 || p.Items[0].ID != ids[0] || p.Next != "1" {
		t.Fatalf("default pending queue = %+v %v", p, err)
	}
	p, err = svc.ListForModeration(ctx, admin, reviews.Filter{}, reviews.Page{Offset: 1, Limit: 1})
	if err != nil || len(p.Items) != 1 || p.Items[0].ID != ids[2] || p.Next != "" {
		t.Fatalf("second page = %+v %v", p, err)
	}
	p, err = svc.ListForModeration(ctx, admin, reviews.Filter{Status: reviews.StatusApproved}, reviews.Page{Limit: 10})
	if err != nil || p.Total != 1 || p.Items[0].ID != ids[1] {
		t.Fatalf("approved = %+v %v", p, err)
	}
	p, err = svc.ListForModeration(ctx, admin, reviews.Filter{OrganizationID: &other}, reviews.Page{Limit: 10})
	if err != nil || p.Total != 1 || p.Items[0].ID != ids[2] {
		t.Fatalf("by organization = %+v %v", p, err)
	}
	if _, err := svc.ListForModeration(ctx, admin, reviews.Filter{Status: "deleted"}, reviews.Page{Limit: 10}); fieldCode(err, "status") != domain.CodeInvalidValue {
		t.Fatalf("unknown status = %v", err)
	}
}
