package admin

import (
	"context"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Event subjects written to the outbox (API.md §14).
const (
	SubjectOrganizationVerificationUpdated = "findme.organization.verification_updated.v1"
	SubjectJobModerated                    = "findme.job.moderated.v1"
)

// Limits of the admin RPCs (moderation.proto, organization.proto).
const (
	DefaultPageSize = 20
	MaxPageSize     = 100
	// MaxReason bounds a review note, a rejection reason and a moderation
	// reason, in characters.
	MaxReason = 500
)

// Deps are the ports of the service.
type Deps struct {
	Store Store
	Media MediaSigner
	Clock func() time.Time
}

// Service implements the admin use cases.
type Service struct {
	d Deps
}

// New builds the service.
func New(d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	return &Service{d: d}
}

// now is the current time at the database's precision (microseconds), so
// responses and events carry the instant that is stored.
func (s *Service) now() time.Time { return s.d.Clock().UTC().Truncate(time.Microsecond) }

// Actor is the acting admin, passed by the Admin service.
type Actor struct {
	UserID uuid.UUID
	Role   domain.Role
}

// authorize lets only an identified admin through (ADR-0029 §1).
func authorize(a Actor) error {
	if a.Role != domain.RoleAdmin || a.UserID == uuid.Nil {
		return domain.ErrRoleNotAllowed
	}
	return nil
}

// Page is an offset page.
type Page struct {
	Offset, Limit int
}

// ParsePage reads a PageRequest: token is the decimal offset ("" is 0) and
// size is capped at MaxPageSize (0 means DefaultPageSize).
func ParsePage(token string, size int32) (Page, error) {
	p := Page{Limit: DefaultPageSize}
	switch {
	case size < 0:
		return Page{}, domain.Invalid("page_size", domain.CodeOutOfRange)
	case size > 0:
		p.Limit = min(int(size), MaxPageSize)
	}
	if token == "" {
		return p, nil
	}
	if strings.TrimLeft(token, "0123456789") != "" {
		return Page{}, domain.Invalid("page_token", domain.CodeInvalidValue)
	}
	n, err := strconv.Atoi(token)
	if err != nil {
		return Page{}, domain.Invalid("page_token", domain.CodeInvalidValue)
	}
	p.Offset = n
	return p, nil
}

// next is the token of the page after one that returned n of total rows.
func (p Page) next(n int, total int64) string {
	end := p.Offset + n
	if n == 0 || int64(end) >= total {
		return ""
	}
	return strconv.Itoa(end)
}

// reason trims a free-text reason and checks its length; required makes
// an empty one invalid. An empty optional reason is nil.
func reason(field, text string, required bool) (*string, error) {
	t := strings.TrimSpace(text)
	if t == "" {
		if required {
			return nil, domain.Invalid(field, domain.CodeRequired)
		}
		return nil, nil
	}
	if utf8.RuneCountInString(t) > MaxReason {
		return nil, domain.Invalid(field, domain.CodeOutOfRange)
	}
	return &t, nil
}

// OrgFilter narrows the verification queue; nil means any.
type OrgFilter struct {
	Status *domain.VerificationStatus
	Type   *domain.OrgType
}

func (f OrgFilter) validate() error {
	if f.Status != nil {
		switch *f.Status {
		case domain.StatusUnverified, domain.StatusPending, domain.StatusVerified, domain.StatusRejected:
		default:
			return domain.Invalid("verification_status", domain.CodeInvalidValue)
		}
	}
	if f.Type != nil && *f.Type != domain.TypeCompany && *f.Type != domain.TypeCampus {
		return domain.Invalid("type", domain.CodeInvalidValue)
	}
	return nil
}

// OrgView is an organization with the review material: its logo and
// photos signed like the public profile (ADR-0029 §4).
type OrgView struct {
	Org       domain.Organization
	LogoURL   *string
	PhotoURLs []string
}

// OrgPage is one page of the verification queue.
type OrgPage struct {
	Items []OrgView
	// Next is the offset of the next page; empty on the last page.
	Next  string
	Total int64
}

// ListOrganizations lists organizations for review, oldest request first
// (FR-708).
func (s *Service) ListOrganizations(ctx context.Context, a Actor, f OrgFilter, p Page) (OrgPage, error) {
	if err := authorize(a); err != nil {
		return OrgPage{}, err
	}
	if err := f.validate(); err != nil {
		return OrgPage{}, err
	}
	var (
		list  []domain.Organization
		total int64
	)
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		list, total, err = tx.ListOrganizations(ctx, f, p)
		return err
	})
	if err != nil {
		return OrgPage{}, err
	}
	out := OrgPage{Items: make([]OrgView, len(list)), Total: total, Next: p.next(len(list), total)}
	for i, o := range list {
		if out.Items[i], err = s.orgView(ctx, o); err != nil {
			return OrgPage{}, err
		}
	}
	return out, nil
}

func (s *Service) orgView(ctx context.Context, o domain.Organization) (OrgView, error) {
	v := OrgView{Org: o, PhotoURLs: make([]string, len(o.Photos))}
	if o.LogoKey != nil {
		p, err := s.d.Media.PresignGet(ctx, organization.UploadLogo, *o.LogoKey)
		if err != nil {
			return OrgView{}, err
		}
		v.LogoURL = &p.URL
	}
	for i, ph := range o.Photos {
		p, err := s.d.Media.PresignGet(ctx, organization.UploadPhoto, ph.Key)
		if err != nil {
			return OrgView{}, err
		}
		v.PhotoURLs[i] = p.URL
	}
	return v, nil
}

// Decision is the admin decision on a pending organization.
type Decision string

// Decisions.
const (
	DecisionVerify Decision = "verify"
	DecisionReject Decision = "reject"
)

// verificationEvent is the data of
// findme.organization.verification_updated.v1.
type verificationEvent struct {
	OrganizationID uuid.UUID `json:"organization_id"`
	Type           string    `json:"type"`
	OwnerUserID    uuid.UUID `json:"owner_user_id"`
	Status         string    `json:"status"`
	Reason         *string   `json:"reason"`
	ReviewedAt     time.Time `json:"reviewed_at"`
}

// ReviewOrganization verifies or rejects a pending organization (FR-709,
// FR-710): note is the optional verification note or the required
// rejection reason. Anything but a pending organization is
// domain.ErrConflict. The decision and its event commit together.
func (s *Service) ReviewOrganization(ctx context.Context, a Actor, id uuid.UUID, d Decision, note string) (OrgView, error) {
	if err := authorize(a); err != nil {
		return OrgView{}, err
	}
	if d != DecisionVerify && d != DecisionReject {
		return OrgView{}, domain.Invalid("decision", domain.CodeInvalidValue)
	}
	text, err := reason("note", note, d == DecisionReject)
	if err != nil {
		return OrgView{}, err
	}
	now := s.now()
	var o domain.Organization
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		if o, err = tx.LockOrganization(ctx, id); err != nil {
			return err
		}
		if o.VerificationStatus != domain.StatusPending {
			return domain.ErrConflict
		}
		ev := verificationEvent{OrganizationID: o.ID, Type: string(o.Type), OwnerUserID: o.OwnerUserID, ReviewedAt: now}
		o.VerificationNote, o.UpdatedAt = text, now
		if d == DecisionVerify {
			o.VerificationStatus, o.VerifiedAt = domain.StatusVerified, &now
		} else {
			o.VerificationStatus, o.VerifiedAt, ev.Reason = domain.StatusRejected, nil, text
		}
		ev.Status = string(o.VerificationStatus)
		if err := tx.SetVerification(ctx, o, now); err != nil {
			return err
		}
		return tx.AddEvent(ctx, outbox.Event{
			Subject: SubjectOrganizationVerificationUpdated, AggregateType: "organization", AggregateID: o.ID, Data: ev,
		})
	})
	if err != nil {
		return OrgView{}, err
	}
	return s.orgView(ctx, o)
}

// Job is one row of the moderation table.
type Job struct {
	ID               uuid.UUID
	OrganizationID   uuid.UUID
	OrganizationName string
	// OwnerUserID is the owner of the organization, told about a flag or
	// removal.
	OwnerUserID uuid.UUID
	// OrganizationSlug names the organization's public page (U6).
	OrganizationSlug string
	Title            string
	Slug             string
	// Description and Requirements are the content of the moderation
	// preview (U6, H-12); Requirements is nil when the job has none.
	Description    string
	Requirements   *string
	Status         domain.JobStatus
	Moderation     domain.Moderation
	Reason         *string
	ModeratedBy    *uuid.UUID
	ModeratedAt    *time.Time
	EmploymentType domain.EmploymentType
	City           *string
	PostedAt       *time.Time
	CreatedAt      time.Time
}

// JobFilter narrows the moderation table; nil means any.
type JobFilter struct {
	Moderation     *domain.Moderation
	OrganizationID *uuid.UUID
}

func validModeration(m domain.Moderation) bool {
	switch m {
	case domain.ModerationPending, domain.ModerationApproved, domain.ModerationFlagged, domain.ModerationRejected:
		return true
	}
	return false
}

// JobPage is one page of the moderation table.
type JobPage struct {
	Items []Job
	// Next is the offset of the next page; empty on the last page.
	Next  string
	Total int64
}

// ListJobs lists the jobs for moderation, newest first (FR-711).
func (s *Service) ListJobs(ctx context.Context, a Actor, f JobFilter, p Page) (JobPage, error) {
	if err := authorize(a); err != nil {
		return JobPage{}, err
	}
	if f.Moderation != nil && !validModeration(*f.Moderation) {
		return JobPage{}, domain.Invalid("moderation_status", domain.CodeInvalidValue)
	}
	var out JobPage
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out.Items, out.Total, err = tx.ListJobs(ctx, f, p)
		return err
	})
	if err != nil {
		return JobPage{}, err
	}
	out.Next = p.next(len(out.Items), out.Total)
	return out, nil
}

// Action is the admin decision on a job.
type Action string

// Actions (ADR-0029 §5).
const (
	ActionApprove Action = "approve"
	ActionFlag    Action = "flag"
	ActionRemove  Action = "remove"
)

// ModerateInput is one moderation decision.
type ModerateInput struct {
	Action Action
	// Reason is required for flag and remove (1-500 characters) and
	// ignored for approve.
	Reason string
	// Notify publishes findme.job.moderated.v1 for flag and remove.
	Notify bool
}

// transition is the moderation status an action leads to from from, or
// false when the action does not apply (ADR-0029 §5): approve only from
// pending or flagged, flag only from pending or approved (a flagged job is
// not flagged again, so the employer is not notified twice), remove from
// anything but rejected.
func transition(from domain.Moderation, a Action) (domain.Moderation, bool) {
	switch a {
	case ActionApprove:
		return domain.ModerationApproved, from == domain.ModerationPending || from == domain.ModerationFlagged
	case ActionFlag:
		return domain.ModerationFlagged, from == domain.ModerationPending || from == domain.ModerationApproved
	case ActionRemove:
		return domain.ModerationRejected, from != domain.ModerationRejected
	}
	return "", false
}

// moderatedEvent is the data of findme.job.moderated.v1.
type moderatedEvent struct {
	JobID            uuid.UUID `json:"job_id"`
	OrganizationID   uuid.UUID `json:"organization_id"`
	OwnerUserID      uuid.UUID `json:"owner_user_id"`
	JobTitle         string    `json:"job_title"`
	ModerationStatus string    `json:"moderation_status"`
	Reason           string    `json:"reason"`
	ModeratedAt      time.Time `json:"moderated_at"`
}

// ModerateJob approves, flags or removes a job (FR-712, FR-713). A flagged
// job stays listed; a removed one is rejected and hidden from every public
// listing. An action that does not apply is domain.ErrConflict. With
// Notify, flag and remove write findme.job.moderated.v1 for the
// organization owner in the same transaction. It also returns the
// moderation status the job had before the decision, read under the same
// row lock as the update.
func (s *Service) ModerateJob(ctx context.Context, a Actor, id uuid.UUID, in ModerateInput) (Job, domain.Moderation, error) {
	if err := authorize(a); err != nil {
		return Job{}, "", err
	}
	if in.Action != ActionApprove && in.Action != ActionFlag && in.Action != ActionRemove {
		return Job{}, "", domain.Invalid("action", domain.CodeInvalidValue)
	}
	var text *string
	if in.Action != ActionApprove {
		var err error
		if text, err = reason("reason", in.Reason, true); err != nil {
			return Job{}, "", err
		}
	}
	now := s.now()
	var (
		j    Job
		prev domain.Moderation
	)
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		if j, err = tx.LockJob(ctx, id); err != nil {
			return err
		}
		prev = j.Moderation
		next, ok := transition(j.Moderation, in.Action)
		if !ok {
			return domain.ErrConflict
		}
		by := a.UserID
		j.Moderation, j.Reason, j.ModeratedBy, j.ModeratedAt = next, text, &by, &now
		if err := tx.SetModeration(ctx, j); err != nil {
			return err
		}
		if in.Action == ActionApprove || !in.Notify {
			return nil
		}
		return tx.AddEvent(ctx, outbox.Event{
			Subject: SubjectJobModerated, AggregateType: "job", AggregateID: j.ID,
			Data: moderatedEvent{
				JobID: j.ID, OrganizationID: j.OrganizationID, OwnerUserID: j.OwnerUserID, JobTitle: j.Title,
				ModerationStatus: string(next), Reason: *text, ModeratedAt: now,
			},
		})
	})
	if err != nil {
		return Job{}, "", err
	}
	return j, prev, nil
}

// Stats are the live totals and the counters of one UTC day (FR-701,
// FR-722).
type Stats struct {
	TotalJobs             int64
	ActiveJobs            int64
	TotalApplications     int64
	TotalOrganizations    int64
	PendingVerifications  int64
	JobsPosted            int64
	ApplicationsSubmitted int64
	OrganizationsCreated  int64
}

// DailyStats returns the totals and the counters of the UTC day date
// (YYYY-MM-DD). The actor is an identified admin or, with the nil user ID,
// the Admin service's own scheduled run (its platform stats aggregator,
// ADR-0030 §4); only Admin can reach JobModerationService (caller
// allowlist, TDD §4.2).
func (s *Service) DailyStats(ctx context.Context, a Actor, date string) (Stats, error) {
	if a.Role != domain.RoleAdmin {
		return Stats{}, domain.ErrRoleNotAllowed
	}
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return Stats{}, domain.Invalid("date", domain.CodeInvalidValue)
	}
	var out Stats
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out, err = tx.Stats(ctx, day, day.AddDate(0, 0, 1))
		return err
	})
	return out, err
}
