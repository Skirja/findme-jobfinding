package recommend

import (
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Match is the rule-based match of one job.
type Match struct {
	Rule          float64
	Reasons       []domain.Reason
	MatchedSkills []string
	GapSkillIDs   []uuid.UUID
}

// Score computes the rule-based match of a job.
func Score(_ Profile, _ Job, _ time.Time) Match {
	return Match{}
}

// ProfileHash fingerprints the matching inputs of a profile.
func ProfileHash(_ Profile) string {
	return ""
}

// RenderReason writes a reason as a sentence.
func RenderReason(_ domain.Reason, _ domain.Language) string {
	return ""
}
