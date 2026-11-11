package profile

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// SkillQuery is a search of the skills master (FR-206).
type SkillQuery struct {
	Q        string
	Category string
	Page     int
	PerPage  int
}

// SkillView is a master skill with its icon as a presigned URL.
type SkillView struct {
	domain.Skill
	IconURL *string
}

// MaxSkillLookup caps the ids of one SkillsByIDs call (GetSkills).
const MaxSkillLookup = 100

// SkillsByIDs resolves master skills for another service (Job GetSkills,
// FR-301); unknown ids are left out.
func (s *Service) SkillsByIDs(ctx context.Context, ids []uuid.UUID) ([]domain.Skill, error) {
	var out []domain.Skill
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out, err = tx.SkillsByIDs(ctx, ids)
		return err
	})
	return out, err
}

// SearchSkills searches the skills master; any authenticated role may.
func (s *Service) SearchSkills(ctx context.Context, q SkillQuery) ([]SkillView, int64, error) {
	q.Q = strings.TrimSpace(q.Q)
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PerPage < 1 || q.PerPage > 100 {
		q.PerPage = 20
	}
	var (
		skills []domain.Skill
		total  int64
	)
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		skills, total, err = tx.SearchSkills(ctx, q)
		return err
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]SkillView, len(skills))
	for i, sk := range skills {
		out[i] = SkillView{Skill: sk}
		if sk.IconKey != nil {
			u, err := s.d.Objects.PresignGet(ctx, UploadAvatar, *sk.IconKey)
			if err != nil {
				return nil, 0, err
			}
			out[i].IconURL = &u.URL
		}
	}
	return out, total, nil
}

// ListUserSkills lists the caller's skills by name.
func (s *Service) ListUserSkills(ctx context.Context, a Actor) ([]domain.UserSkill, error) {
	var out []domain.UserSkill
	err := s.read(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p domain.Profile) error {
		var err error
		out, err = tx.ListUserSkills(ctx, p.ID)
		return err
	})
	return out, err
}

func checkLevel(level string) error {
	if !slices.Contains(domain.SkillLevels, level) {
		return domain.Invalid("level", domain.CodeInvalidValue)
	}
	return nil
}

// AddUserSkill adds a master skill with a level (FR-207) and publishes the
// new skill set.
func (s *Service) AddUserSkill(ctx context.Context, a Actor, skillID uuid.UUID, level string) (domain.UserSkill, error) {
	if err := checkLevel(level); err != nil {
		return domain.UserSkill{}, err
	}
	var out domain.UserSkill
	err := s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, k *counter) error {
		sk, err := tx.Skill(ctx, skillID)
		if isNotFound(err) {
			return domain.Invalid("skill_id", domain.CodeNotFound)
		}
		if err != nil {
			return err
		}
		c, err := k.get(ctx)
		if err != nil {
			return err
		}
		if err := checkCap(c.Skills, s.cfg.MaxItems); err != nil {
			return err
		}
		out = domain.UserSkill{ID: newID(), ProfileID: p.ID, SkillID: sk.ID, Name: sk.Name, Category: sk.Category, Level: level}
		if err := tx.InsertUserSkill(ctx, out, s.now()); err != nil {
			return err
		}
		k.add(func(c *domain.Counts) { c.Skills++ })
		return s.skillProfileUpdated(ctx, tx, p)
	})
	return out, err
}

// UpdateUserSkill changes the level of one of the caller's skills.
func (s *Service) UpdateUserSkill(ctx context.Context, a Actor, id uuid.UUID, level string) (domain.UserSkill, error) {
	if err := checkLevel(level); err != nil {
		return domain.UserSkill{}, err
	}
	var out domain.UserSkill
	err := s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, _ *counter) error {
		us, err := tx.UserSkill(ctx, p.ID, id)
		if err != nil {
			return err
		}
		if err := tx.UpdateUserSkillLevel(ctx, p.ID, id, level, s.now()); err != nil {
			return err
		}
		us.Level = level
		out = us
		return s.skillProfileUpdated(ctx, tx, p)
	})
	return out, err
}

// DeleteUserSkill removes one of the caller's skills.
func (s *Service) DeleteUserSkill(ctx context.Context, a Actor, id uuid.UUID) error {
	return s.mutate(ctx, a, seekerOnly, func(ctx context.Context, tx Tx, p *domain.Profile, _ *counter) error {
		if err := deleted(tx.DeleteUserSkill(ctx, p.ID, id)); err != nil {
			return err
		}
		return s.skillProfileUpdated(ctx, tx, p)
	})
}

// UserSummary is the display data and role of one user (Chat
// GetUserSummaries, ADR-0023).
type UserSummary struct {
	UserID    uuid.UUID
	Role      string
	FullName  string
	AvatarKey string
}

// MaxUserSummaries caps the ids of one UserSummaries call.
const MaxUserSummaries = 100

// UserSummaries returns the display data of users for Chat (FR-402,
// FR-403); users without a live profile are left out.
func (s *Service) UserSummaries(ctx context.Context, ids []uuid.UUID) ([]UserSummary, error) {
	var out []UserSummary
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out, err = tx.UserSummaries(ctx, ids)
		return err
	})
	return out, err
}
