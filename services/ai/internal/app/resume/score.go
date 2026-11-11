package resume

import "github.com/Skirja/findme-jobfinding/services/ai/internal/domain"

// Scored is the deterministic part of an analysis.
type Scored struct {
	Breakdown   domain.ScoreBreakdown
	Found       []string
	Missing     []string
	Issues      []string
	Suggestions []domain.Suggestion
}

// Score scores resume text against the reference keywords.
func Score(_ string, _ []string, _ domain.Language) Scored { return Scored{} }
