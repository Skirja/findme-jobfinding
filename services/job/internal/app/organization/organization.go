package organization

import (
	"context"
	"errors"
	"strconv"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// PhotoView is a gallery photo with its presigned URL.
type PhotoView struct {
	ID  uuid.UUID
	URL string
}

// View is an organization as its members see it, with presigned URLs.
type View struct {
	Org     domain.Organization
	LogoURL *string
	Photos  []PhotoView
	MyRole  domain.MemberRole
}

// view signs the logo and photo URLs of o.
func (s *Service) view(ctx context.Context, o domain.Organization, role domain.MemberRole) (View, error) {
	logo, photos, err := s.urls(ctx, o)
	if err != nil {
		return View{}, err
	}
	return View{Org: o, LogoURL: logo, Photos: photos, MyRole: role}, nil
}

func (s *Service) urls(ctx context.Context, o domain.Organization) (*string, []PhotoView, error) {
	var logo *string
	if o.LogoKey != nil {
		p, err := s.d.Objects.PresignGet(ctx, UploadLogo, *o.LogoKey)
		if err != nil {
			return nil, nil, err
		}
		logo = &p.URL
	}
	photos := make([]PhotoView, len(o.Photos))
	for i, ph := range o.Photos {
		p, err := s.d.Objects.PresignGet(ctx, UploadPhoto, ph.Key)
		if err != nil {
			return nil, nil, err
		}
		photos[i] = PhotoView{ID: ph.ID, URL: p.URL}
	}
	return logo, photos, nil
}

// CreateInput is a new organization (FR-221).
type CreateInput struct {
	Type          domain.OrgType
	Name          string
	Description   *string
	Industry      *string
	Website       *string
	City          *string
	Province      *string
	EmployeeCount *int32
}

// slugAttempts bounds the retries when concurrent creates race for a slug.
const slugAttempts = 3

// Create creates the caller's organization; the caller becomes its owner.
// The type must match the role, and a caller who already belongs to an
// organization gets ErrDuplicate.
func (s *Service) Create(ctx context.Context, a Actor, in CreateInput) (View, error) {
	t, err := orgType(a)
	if err != nil {
		return View{}, err
	}
	if in.Type != t {
		return View{}, domain.ErrRoleNotAllowed
	}
	now := s.now()
	o := domain.Organization{
		ID: newID(), OwnerUserID: a.UserID, Type: t, Name: in.Name,
		Description: in.Description, Industry: in.Industry, Website: in.Website, City: in.City, Province: in.Province,
		EmployeeCount: in.EmployeeCount, Photos: []domain.Photo{}, Benefits: []string{},
		VerificationStatus: domain.StatusUnverified, CreatedAt: now, UpdatedAt: now,
	}
	domain.Normalize(&o)
	if err := domain.ValidateOrganization(o); err != nil {
		return View{}, err
	}
	base := domain.Slugify(o.Name)
	for attempt := 1; ; attempt++ {
		err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
			if err := ensureFree(ctx, tx, a.UserID); err != nil {
				return err
			}
			taken, err := tx.SlugsWithPrefix(ctx, base)
			if err != nil {
				return err
			}
			o.Slug = freeSlug(base, taken)
			if err := tx.InsertOrganization(ctx, o); err != nil {
				return err
			}
			return tx.InsertMember(ctx, domain.Member{
				ID: newID(), OrganizationID: o.ID, UserID: a.UserID, Role: domain.MemberOwner, JoinedAt: &now, CreatedAt: now,
			})
		})
		if !errors.Is(err, domain.ErrSlugTaken) || attempt == slugAttempts {
			break
		}
	}
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, o, domain.MemberOwner)
}

// ensureFree fails with ErrDuplicate when the user belongs to a live
// organization. Memberships of soft-deleted organizations are dropped
// first, so their former members can create or join another one.
func ensureFree(ctx context.Context, tx Tx, userID uuid.UUID) error {
	if err := tx.DeleteStaleMemberships(ctx, userID); err != nil {
		return err
	}
	_, err := tx.MemberByUser(ctx, userID)
	if err == nil {
		return domain.ErrDuplicate
	}
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	return err
}

// freeSlug is base, or base-<n> with the smallest n ≥ 2 not taken.
func freeSlug(base string, taken []string) string {
	used := map[string]bool{}
	for _, t := range taken {
		used[t] = true
	}
	if !used[base] {
		return base
	}
	for n := 2; ; n++ {
		if s := base + "-" + strconv.Itoa(n); !used[s] {
			return s
		}
	}
}

// Mine returns the caller's organization.
func (s *Service) Mine(ctx context.Context, a Actor) (View, error) {
	var (
		org  domain.Organization
		role domain.MemberRole
	)
	err := s.within(ctx, a, anyMember, false, func(_ context.Context, sc *scope) error {
		org, role = *sc.org, sc.member.Role
		return nil
	})
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, org, role)
}

// Opt is a nullable PATCH field: Set false leaves the value unchanged; Set
// true with a nil Value clears it.
type Opt[T any] struct {
	Set   bool
	Value *T
}

// Set builds a specified Opt.
func Set[T any](v *T) Opt[T] { return Opt[T]{Set: true, Value: v} }

func (o Opt[T]) apply(dst **T) {
	if o.Set {
		*dst = o.Value
	}
}

// UpdateInput is a partial update; the type and slug never change.
type UpdateInput struct {
	Name          *string
	Description   Opt[string]
	Industry      Opt[string]
	Website       Opt[string]
	City          Opt[string]
	Province      Opt[string]
	EmployeeCount Opt[int32]
}

// Update edits the caller's organization (managers only).
func (s *Service) Update(ctx context.Context, a Actor, in UpdateInput) (View, error) {
	return s.mutate(ctx, a, managers, func(_ context.Context, sc *scope) error {
		o := sc.org
		if in.Name != nil {
			o.Name = *in.Name
		}
		in.Description.apply(&o.Description)
		in.Industry.apply(&o.Industry)
		in.Website.apply(&o.Website)
		in.City.apply(&o.City)
		in.Province.apply(&o.Province)
		in.EmployeeCount.apply(&o.EmployeeCount)
		return nil
	})
}

// UpdateCulture replaces the culture and/or the benefits (FR-224; company
// only, managers only). A nil argument leaves that part unchanged.
func (s *Service) UpdateCulture(ctx context.Context, a Actor, culture *domain.Culture, benefits *[]string) (View, error) {
	return s.mutate(ctx, a, managers, func(_ context.Context, sc *scope) error {
		if culture != nil {
			c := *culture
			if c.Values == nil {
				c.Values = []string{}
			}
			sc.org.Culture = &c
		}
		if benefits != nil {
			sc.org.Benefits = append([]string{}, *benefits...)
		}
		return nil
	})
}

// UpdateAcademic replaces the academic metadata (FR-224; campus only,
// managers only).
func (s *Service) UpdateAcademic(ctx context.Context, a Actor, m domain.AcademicMetadata) (View, error) {
	return s.mutate(ctx, a, managers, func(_ context.Context, sc *scope) error {
		if m.Faculties == nil {
			m.Faculties = []string{}
		}
		if m.StudyPrograms == nil {
			m.StudyPrograms = []string{}
		}
		sc.org.Academic = &m
		return nil
	})
}

// RequestVerification puts the organization in the admin queue: owner
// only, from unverified or rejected to pending (FR-228, FR-708).
func (s *Service) RequestVerification(ctx context.Context, a Actor) (View, error) {
	return s.mutate(ctx, a, ownerOnly, func(_ context.Context, sc *scope) error {
		switch sc.org.VerificationStatus {
		case domain.StatusUnverified, domain.StatusRejected:
			// A new request starts clean: the earlier rejection reason no
			// longer applies.
			sc.org.VerificationStatus = domain.StatusPending
			sc.org.VerificationNote = nil
			return nil
		}
		return domain.ErrConflict
	})
}
