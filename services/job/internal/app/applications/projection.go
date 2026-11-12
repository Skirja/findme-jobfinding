package applications

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
)

// ApplyResumeAnalysis applies findme.resume.analysis_completed.v1 to the
// applicant projection (FR-340, ADR-0026 §9); an analysis not newer than
// the stored one changes nothing. It reports whether the projection
// changed.
func (s *Service) ApplyResumeAnalysis(ctx context.Context, eventID uuid.UUID, a ResumeAnalysis) (bool, error) {
	var changed bool
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		changed, err = s.ApplyResumeAnalysisIn(ctx, tx, eventID, a)
		return err
	})
	return changed, err
}

// ApplyResumeAnalysisIn is ApplyResumeAnalysis inside a transaction the
// caller owns: the event consumer's, so the processed_events mark and the
// projection commit together (TDD §4.3).
func (s *Service) ApplyResumeAnalysisIn(ctx context.Context, tx Tx, eventID uuid.UUID, a ResumeAnalysis) (bool, error) {
	a.AnalyzedAt = a.AnalyzedAt.UTC().Truncate(time.Microsecond)
	return tx.ApplyResumeAnalysis(ctx, a, eventID, s.now())
}

// ApplySkillBadge applies findme.skill.badge_issued.v1 to the applicant
// projection (FR-340, ADR-0026 §9): the badge replaces the applicant's
// badge of the same skill. It reports whether the projection changed,
// which a stored badge always does.
func (s *Service) ApplySkillBadge(ctx context.Context, eventID uuid.UUID, b IssuedBadge) (bool, error) {
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		_, err := s.ApplySkillBadgeIn(ctx, tx, eventID, b)
		return err
	})
	return err == nil, err
}

// ApplySkillBadgeIn is ApplySkillBadge inside a transaction the caller
// owns (the event consumer's).
func (s *Service) ApplySkillBadgeIn(ctx context.Context, tx Tx, eventID uuid.UUID, b IssuedBadge) (bool, error) {
	b.IssuedAt = b.IssuedAt.UTC().Truncate(time.Microsecond)
	if err := tx.ApplySkillBadge(ctx, b, eventID, s.now()); err != nil {
		return false, err
	}
	return true, nil
}

// nameBadges names the skills of the rows' badges through one User
// GetSkills read and orders each applicant's badges newest first. A badge
// whose skill left the master list is not shown, since it has no name.
// When GetSkills fails, every applicant is listed without badges rather
// than failing the list: only the names are missing, and the
// badge_skill_id filter has already run on the projection.
func (s *Service) nameBadges(ctx context.Context, rows []ApplicantRow) [][]NamedBadge {
	var ids []uuid.UUID
	for _, r := range rows {
		for _, b := range r.Badges {
			ids = append(ids, b.SkillID)
		}
	}
	out := make([][]NamedBadge, len(rows))
	skills := map[uuid.UUID]Skill{}
	if len(ids) > 0 {
		slices.SortFunc(ids, func(a, b uuid.UUID) int { return cmp.Compare(a.String(), b.String()) })
		ids = slices.Compact(ids)
		sctx, cancel := context.WithTimeout(ctx, s.cfg.ProfileTimeout)
		named, err := s.d.Skills.Catalog(sctx, ids)
		cancel()
		if err != nil {
			s.d.Logger.WarnContext(ctx, "badge skills unavailable, listing applicants without badges", "error", err.Error())
		} else {
			skills = named
		}
	}
	for i, r := range rows {
		named := make([]NamedBadge, 0, len(r.Badges))
		for _, b := range r.Badges {
			if sk, ok := skills[b.SkillID]; ok {
				named = append(named, NamedBadge{Badge: b, Skill: sk})
			}
		}
		slices.SortStableFunc(named, func(a, b NamedBadge) int { return b.IssuedAt.Compare(a.IssuedAt) })
		out[i] = named
	}
	return out
}
