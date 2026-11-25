package profile

import (
	"context"
	"errors"
	"reflect"
	"strings"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// View is a profile with its avatar as a presigned URL.
type View struct {
	domain.Profile
	AvatarURL *string
	// VerifiedCampuses are the "Verified Student" badges (FR-804).
	VerifiedCampuses []VerifiedCampus
	// SkillBadges are the skills verified by an AI assessment, newest
	// first (FR-638).
	SkillBadges []SkillBadge
	// CompletenessItems are the FR-203 components behind Completeness.
	CompletenessItems []domain.CompletenessItem
}

// withCompleteness sets the FR-203 items of the view from its profile and
// the list sizes c, and the score from those items, so the response always
// holds sum(completed weights) == completeness.
func (v *View) withCompleteness(c domain.Counts) {
	v.CompletenessItems = domain.CompletenessItems(v.Profile, c)
	v.Completeness = domain.CompletenessScore(v.CompletenessItems)
}

// Registration is the payload of findme.user.registered.v1 the profile
// needs.
type Registration struct {
	UserID   uuid.UUID
	FullName string
	Role     domain.Role
}

// OnUserRegistered creates the empty profile of a new account inside the
// consumer's transaction (findme.user.registered.v1). Admin accounts get
// no profile; a redelivered event is a no-op.
func (s *Service) OnUserRegistered(ctx context.Context, tx Tx, r Registration) error {
	if r.Role == domain.RoleAdmin {
		return nil
	}
	p := domain.Profile{
		ID: newID(), UserID: r.UserID, Role: r.Role, FullName: strings.TrimSpace(r.FullName), Language: "id",
		CreatedAt: s.now(),
	}
	if p.FullName == "" {
		p.FullName = "-"
	}
	created, err := tx.InsertProfile(ctx, p)
	if err != nil || !created {
		return err
	}
	return s.refreshCompleteness(ctx, tx, &p)
}

// GetMine returns the caller's profile (FR-201, FR-203).
func (s *Service) GetMine(ctx context.Context, a Actor) (View, error) {
	var (
		out    View
		refs   []VerifiedCampusRef
		counts domain.Counts
	)
	err := s.read(ctx, a, profileOwners, func(ctx context.Context, tx Tx, p domain.Profile) error {
		v, err := s.profileView(ctx, p)
		out = v
		if err != nil {
			return err
		}
		if counts, err = tx.Counts(ctx, p.ID); err != nil {
			return err
		}
		refs, err = tx.VerifiedCampuses(ctx, p.UserID)
		return err
	})
	if err != nil {
		return View{}, err
	}
	out.withCompleteness(counts)
	out.VerifiedCampuses = s.nameCampuses(ctx, refs)
	return out, nil
}

// UpdateMine applies edit to the caller's editable fields (FR-213, FR-214,
// FR-1202) and validates the result.
func (s *Service) UpdateMine(ctx context.Context, a Actor, edit func(*domain.ProfileFields)) (View, error) {
	var (
		out    *domain.Profile
		refs   []VerifiedCampusRef
		counts domain.Counts
	)
	err := s.mutate(ctx, a, profileOwners, func(ctx context.Context, tx Tx, p *domain.Profile, k *counter) error {
		var err error
		if refs, err = tx.VerifiedCampuses(ctx, p.UserID); err != nil {
			return err
		}
		// An edit of the fields changes no list, so these counts are also
		// the ones the completeness refresh uses.
		if counts, err = k.get(ctx); err != nil {
			return err
		}
		f := p.Fields()
		before := talentFields(*p)
		edit(&f)
		f.FullName = strings.TrimSpace(f.FullName)
		if err := f.Validate(); err != nil {
			return err
		}
		p.SetFields(f)
		p.UpdatedAt = s.now()
		out = p
		if err := tx.UpdateProfileFields(ctx, *p); err != nil {
			return err
		}
		// Only a change of what the talent pool shows is published, so an
		// edit of the bio or phone neither emits nor reorders the search.
		if after := talentFields(*p); !reflect.DeepEqual(before, after) {
			return s.talentProfileUpdated(ctx, tx, p, after)
		}
		return nil
	})
	if err != nil {
		return View{}, err
	}
	v, err := s.profileView(ctx, *out)
	if err != nil {
		return View{}, err
	}
	v.withCompleteness(counts)
	v.VerifiedCampuses = s.nameCampuses(ctx, refs)
	return v, nil
}

func (s *Service) profileView(ctx context.Context, p domain.Profile) (View, error) {
	v := View{Profile: p}
	if p.AvatarKey != nil {
		u, err := s.d.Objects.PresignGet(ctx, UploadAvatar, *p.AvatarKey)
		if err != nil {
			return View{}, err
		}
		v.AvatarURL = &u.URL
	}
	return v, nil
}

// PublicView is the seeker profile shown to authorized readers (FR-212).
// It has no contact data and no files.
type PublicView struct {
	UserID       uuid.UUID
	FullName     string
	Headline     *string
	Bio          *string
	LocationCity *string
	AvatarURL    *string
	Skills       []domain.UserSkill
	Educations   []domain.Education
	Experiences  []domain.Experience
	Portfolios   []domain.Portfolio
	// VerifiedCampuses are the "Verified Student" badges (FR-804).
	VerifiedCampuses []VerifiedCampus
	// SkillBadges are the skills verified by an AI assessment, newest
	// first (FR-638).
	SkillBadges []SkillBadge
}

// PublicProfile returns a seeker's profile to an employer, campus or admin
// reader: the meaning of the seeker_profile:read permission (TDD §5.2,
// owner decision 2026-11-09). Non-seeker profiles are not found.
func (s *Service) PublicProfile(ctx context.Context, a Actor, userID uuid.UUID) (PublicView, error) {
	if err := allow(a, profileReaders); err != nil {
		return PublicView{}, err
	}
	var (
		v    PublicView
		refs []VerifiedCampusRef
	)
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		sp, err := s.loadFull(ctx, tx, userID)
		if err != nil {
			return err
		}
		if refs, err = tx.VerifiedCampuses(ctx, userID); err != nil {
			return err
		}
		pv, err := s.profileView(ctx, sp.Profile)
		if err != nil {
			return err
		}
		v = PublicView{
			UserID: sp.UserID, FullName: sp.FullName, Headline: sp.Headline, Bio: sp.Bio, LocationCity: sp.LocationCity,
			AvatarURL: pv.AvatarURL, Skills: sp.Skills, Educations: sp.Educations, Experiences: sp.Experiences,
			Portfolios: sp.Portfolios, SkillBadges: skillBadges(sp.Skills),
		}
		return nil
	})
	if err != nil {
		return PublicView{}, err
	}
	v.VerifiedCampuses = s.nameCampuses(ctx, refs)
	return v, nil
}

// FullProfile is a seeker profile with its lists.
type FullProfile struct {
	domain.Profile
	Skills      []domain.UserSkill
	Educations  []domain.Education
	Experiences []domain.Experience
	Portfolios  []domain.Portfolio
}

// loadFull reads a seeker profile and its lists; other roles are not found.
func (s *Service) loadFull(ctx context.Context, tx Tx, userID uuid.UUID) (FullProfile, error) {
	p, err := tx.ProfileByUserID(ctx, userID)
	if err != nil {
		return FullProfile{}, err
	}
	if p.Role != domain.RoleSeeker {
		return FullProfile{}, domain.ErrNotFound
	}
	f := FullProfile{Profile: p}
	if f.Skills, err = tx.ListUserSkills(ctx, p.ID); err != nil {
		return FullProfile{}, err
	}
	if f.Educations, err = tx.ListEducations(ctx, p.ID); err != nil {
		return FullProfile{}, err
	}
	if f.Experiences, err = tx.ListExperiences(ctx, p.ID); err != nil {
		return FullProfile{}, err
	}
	if f.Portfolios, err = tx.ListPortfolios(ctx, p.ID); err != nil {
		return FullProfile{}, err
	}
	return f, nil
}

// ProfileForService returns a seeker profile to Job or AI over gRPC
// (GetUserProfile).
func (s *Service) ProfileForService(ctx context.Context, userID uuid.UUID) (FullProfile, error) {
	var f FullProfile
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		f, err = s.loadFull(ctx, tx, userID)
		return err
	})
	return f, err
}

// isNotFound reports a missing row.
func isNotFound(err error) bool { return errors.Is(err, domain.ErrNotFound) }
