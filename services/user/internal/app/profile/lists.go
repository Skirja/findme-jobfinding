package profile

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// Educations (FR-204), experiences (FR-205) and portfolio links (FR-210).
// They are seeker-only and scoped to the caller's profile: a record of
// another profile is domain.ErrNotFound (no IDOR).

// ListEducations lists the caller's educations, newest first.
func (s *Service) ListEducations(ctx context.Context, a Actor) ([]domain.Education, error) {
	var out []domain.Education
	err := s.read(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p domain.Profile) error {
		var err error
		out, err = tx.ListEducations(ctx, p.ID)
		return err
	})
	return out, err
}

func trimEducation(f *domain.EducationFields) { f.Institution = strings.TrimSpace(f.Institution) }

// CreateEducation adds an education.
func (s *Service) CreateEducation(ctx context.Context, a Actor, f domain.EducationFields) (domain.Education, error) {
	trimEducation(&f)
	if err := f.Validate(); err != nil {
		return domain.Education{}, err
	}
	var out domain.Education
	err := s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, k *counter) error {
		c, err := k.get(ctx)
		if err != nil {
			return err
		}
		if err := checkCap(c.Educations, s.cfg.MaxItems); err != nil {
			return err
		}
		now := s.now()
		out = domain.Education{ID: newID(), ProfileID: p.ID, EducationFields: f, CreatedAt: now, UpdatedAt: now}
		if err := tx.InsertEducation(ctx, out); err != nil {
			return err
		}
		k.add(func(c *domain.Counts) { c.Educations++ })
		return nil
	})
	return out, err
}

// UpdateEducation applies edit to one of the caller's educations.
func (s *Service) UpdateEducation(ctx context.Context, a Actor, id uuid.UUID, edit func(*domain.EducationFields)) (domain.Education, error) {
	var out domain.Education
	err := s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, _ *counter) error {
		e, err := tx.Education(ctx, p.ID, id)
		if err != nil {
			return err
		}
		edit(&e.EducationFields)
		trimEducation(&e.EducationFields)
		if err := e.Validate(); err != nil {
			return err
		}
		e.UpdatedAt = s.now()
		out = e
		return tx.UpdateEducation(ctx, e)
	})
	return out, err
}

// DeleteEducation removes one of the caller's educations.
func (s *Service) DeleteEducation(ctx context.Context, a Actor, id uuid.UUID) error {
	return s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, _ *counter) error {
		return deleted(tx.DeleteEducation(ctx, p.ID, id))
	})
}

// deleted turns "no row deleted" into ErrNotFound.
func deleted(ok bool, err error) error {
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrNotFound
	}
	return nil
}

// ListExperiences lists the caller's experiences, newest first.
func (s *Service) ListExperiences(ctx context.Context, a Actor) ([]domain.Experience, error) {
	var out []domain.Experience
	err := s.read(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p domain.Profile) error {
		var err error
		out, err = tx.ListExperiences(ctx, p.ID)
		return err
	})
	return out, err
}

func trimExperience(f *domain.ExperienceFields) {
	f.CompanyName = strings.TrimSpace(f.CompanyName)
	f.Position = strings.TrimSpace(f.Position)
	if f.Achievements == nil {
		f.Achievements = []string{}
	}
}

// CreateExperience adds an experience.
func (s *Service) CreateExperience(ctx context.Context, a Actor, f domain.ExperienceFields) (domain.Experience, error) {
	trimExperience(&f)
	if err := f.Validate(); err != nil {
		return domain.Experience{}, err
	}
	var out domain.Experience
	err := s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, k *counter) error {
		c, err := k.get(ctx)
		if err != nil {
			return err
		}
		if err := checkCap(c.Experiences, s.cfg.MaxItems); err != nil {
			return err
		}
		now := s.now()
		out = domain.Experience{ID: newID(), ProfileID: p.ID, ExperienceFields: f, CreatedAt: now, UpdatedAt: now}
		if err := tx.InsertExperience(ctx, out); err != nil {
			return err
		}
		k.add(func(c *domain.Counts) { c.Experiences++ })
		return nil
	})
	return out, err
}

// UpdateExperience applies edit to one of the caller's experiences.
func (s *Service) UpdateExperience(ctx context.Context, a Actor, id uuid.UUID, edit func(*domain.ExperienceFields)) (domain.Experience, error) {
	var out domain.Experience
	err := s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, _ *counter) error {
		e, err := tx.Experience(ctx, p.ID, id)
		if err != nil {
			return err
		}
		edit(&e.ExperienceFields)
		trimExperience(&e.ExperienceFields)
		if err := e.Validate(); err != nil {
			return err
		}
		e.UpdatedAt = s.now()
		out = e
		return tx.UpdateExperience(ctx, e)
	})
	return out, err
}

// DeleteExperience removes one of the caller's experiences.
func (s *Service) DeleteExperience(ctx context.Context, a Actor, id uuid.UUID) error {
	return s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, _ *counter) error {
		return deleted(tx.DeleteExperience(ctx, p.ID, id))
	})
}

// ListPortfolios lists the caller's portfolio links, newest first.
func (s *Service) ListPortfolios(ctx context.Context, a Actor) ([]domain.Portfolio, error) {
	var out []domain.Portfolio
	err := s.read(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p domain.Profile) error {
		var err error
		out, err = tx.ListPortfolios(ctx, p.ID)
		return err
	})
	return out, err
}

func trimPortfolio(f *domain.PortfolioFields) {
	f.Title = strings.TrimSpace(f.Title)
	f.URL = strings.TrimSpace(f.URL)
}

// CreatePortfolio adds a portfolio link.
func (s *Service) CreatePortfolio(ctx context.Context, a Actor, f domain.PortfolioFields) (domain.Portfolio, error) {
	trimPortfolio(&f)
	if err := f.Validate(); err != nil {
		return domain.Portfolio{}, err
	}
	var out domain.Portfolio
	err := s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, k *counter) error {
		c, err := k.get(ctx)
		if err != nil {
			return err
		}
		if err := checkCap(c.Portfolios, s.cfg.MaxItems); err != nil {
			return err
		}
		now := s.now()
		out = domain.Portfolio{ID: newID(), ProfileID: p.ID, PortfolioFields: f, CreatedAt: now, UpdatedAt: now}
		if err := tx.InsertPortfolio(ctx, out); err != nil {
			return err
		}
		k.add(func(c *domain.Counts) { c.Portfolios++ })
		return nil
	})
	return out, err
}

// UpdatePortfolio applies edit to one of the caller's portfolio links.
func (s *Service) UpdatePortfolio(ctx context.Context, a Actor, id uuid.UUID, edit func(*domain.PortfolioFields)) (domain.Portfolio, error) {
	var out domain.Portfolio
	err := s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, _ *counter) error {
		e, err := tx.Portfolio(ctx, p.ID, id)
		if err != nil {
			return err
		}
		edit(&e.PortfolioFields)
		trimPortfolio(&e.PortfolioFields)
		if err := e.Validate(); err != nil {
			return err
		}
		e.UpdatedAt = s.now()
		out = e
		return tx.UpdatePortfolio(ctx, e)
	})
	return out, err
}

// DeletePortfolio removes one of the caller's portfolio links.
func (s *Service) DeletePortfolio(ctx context.Context, a Actor, id uuid.UUID) error {
	return s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, _ *counter) error {
		return deleted(tx.DeletePortfolio(ctx, p.ID, id))
	})
}
