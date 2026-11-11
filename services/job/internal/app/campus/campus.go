// Package campus holds the Job side of the campus integration (SRS FR-801,
// FR-802, FR-805, API.md §6.1, ADR-0022): the public directory of campus
// organizations and the application and internship statistics of a
// campus's verified students. The verified students come from User
// (ListCampusStudentIDs); their applications live here.
package campus

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Directory limits (API.md §1.6).
const (
	DefaultPerPage = 20
	MaxPerPage     = 100
	MaxQueryLen    = 100
)

// Actor is the caller, from the verified access token.
type Actor struct {
	UserID uuid.UUID
	Role   domain.Role
}

// Summary is a campus organization in the directory.
type Summary struct {
	ID           uuid.UUID
	Name, Slug   string
	LogoKey      *string
	Verification domain.VerificationStatus
}

// SummaryView is a Summary with its signed logo.
type SummaryView struct {
	Summary
	LogoURL *string
}

// Range bounds the applications counted: applied at or after From and
// before To; nil is open.
type Range struct {
	From, To *time.Time
}

// Counts are the application figures of a set of students.
type Counts struct {
	ByStatus         map[domain.ApplicationStatus]int64
	Applying         int64
	InternshipTotal  int64
	InternshipActive int64
}

// Stats are the campus statistics (FR-801, FR-805).
type Stats struct {
	VerifiedStudents     int64
	Counts               Counts
	CampusOnlyJobsActive int64
}

// Store holds the reads of the job schema. They are single statements.
type Store interface {
	// MemberOrganization is the user's live organization and its type;
	// domain.ErrNotFound when there is none.
	MemberOrganization(ctx context.Context, userID uuid.UUID) (uuid.UUID, domain.OrgType, error)
	// Campuses returns a page of campus organizations and the number of
	// all matches.
	Campuses(ctx context.Context, q string, limit, offset int) ([]Summary, int64, error)
	// ApplicationCounts counts the applications of users within r.
	ApplicationCounts(ctx context.Context, users []uuid.UUID, r Range) (Counts, error)
	// CampusOnlyJobsActive counts the active campus_only jobs aimed at
	// campus on today.
	CampusOnlyJobsActive(ctx context.Context, campus uuid.UUID, today time.Time) (int64, error)
}

// Students lists the users a campus verified (User ListCampusStudentIDs);
// domain.ErrUnavailable when User cannot be reached.
type Students interface {
	CampusStudentIDs(ctx context.Context, campus uuid.UUID) ([]uuid.UUID, error)
}

// LogoSigner signs a short-lived download URL of an organization logo.
type LogoSigner interface {
	LogoURL(ctx context.Context, key string) (string, error)
}

// Deps are the ports of the service.
type Deps struct {
	Store    Store
	Students Students
	Logos    LogoSigner
	Clock    func() time.Time
	Logger   *slog.Logger
}

// Service implements the campus use cases.
type Service struct{ d Deps }

// New builds the service.
func New(d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.New(slog.DiscardHandler)
	}
	return &Service{d: d}
}

// Page is a page of campuses and the total.
type Page struct {
	Items []SummaryView
	Total int64
}

// Campuses lists live campus organizations by name; q matches the name,
// typo tolerant. It is public.
func (s *Service) Campuses(ctx context.Context, q string, page, perPage int) (Page, error) {
	q = strings.TrimSpace(q)
	if utf8.RuneCountInString(q) > MaxQueryLen {
		return Page{}, domain.Invalid("q", domain.CodeOutOfRange)
	}
	page = max(page, 1)
	if perPage < 1 {
		perPage = DefaultPerPage
	}
	perPage = min(perPage, MaxPerPage)
	list, total, err := s.d.Store.Campuses(ctx, q, perPage, (page-1)*perPage)
	if err != nil {
		return Page{}, err
	}
	out := Page{Total: total, Items: make([]SummaryView, len(list))}
	for i, c := range list {
		out.Items[i] = SummaryView{Summary: c}
		if c.LogoKey != nil && s.d.Logos != nil {
			u, err := s.d.Logos.LogoURL(ctx, *c.LogoKey)
			if err != nil {
				s.d.Logger.WarnContext(ctx, "sign logo failed", "organization_id", c.ID, "error", err)
				continue
			}
			out.Items[i].LogoURL = &u
		}
	}
	return out, nil
}

// Stats returns the statistics of the caller's campus (FR-801, FR-805):
// any member of a campus organization. Dates are Asia/Jakarta days, both
// inclusive.
func (s *Service) Stats(ctx context.Context, a Actor, start, end *time.Time) (Stats, error) {
	if a.Role != domain.RoleCampus {
		return Stats{}, domain.ErrRoleNotAllowed
	}
	if start != nil && end != nil && end.Before(*start) {
		return Stats{}, domain.Invalid("end_date", domain.CodeOutOfRange)
	}
	org, typ, err := s.d.Store.MemberOrganization(ctx, a.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return Stats{}, domain.ErrOrganizationNotFound
		}
		return Stats{}, err
	}
	if typ != domain.TypeCampus {
		return Stats{}, domain.ErrRoleNotAllowed
	}
	students, err := s.d.Students.CampusStudentIDs(ctx, org)
	if err != nil {
		return Stats{}, err
	}
	var r Range
	if start != nil {
		f := dayStart(*start)
		r.From = &f
	}
	if end != nil {
		t := dayStart(*end).AddDate(0, 0, 1)
		r.To = &t
	}
	counts, err := s.d.Store.ApplicationCounts(ctx, students, r)
	if err != nil {
		return Stats{}, err
	}
	active, err := s.d.Store.CampusOnlyJobsActive(ctx, org, domain.JobToday(s.d.Clock()))
	if err != nil {
		return Stats{}, err
	}
	return Stats{VerifiedStudents: int64(len(students)), Counts: counts, CampusOnlyJobsActive: active}, nil
}

// dayStart is midnight of d's calendar date in Asia/Jakarta.
func dayStart(d time.Time) time.Time {
	y, m, day := d.Date()
	return time.Date(y, m, day, 0, 0, 0, 0, domain.Jakarta)
}
