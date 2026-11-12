package eventstransport

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
)

// AI events of the applicant projection (API.md §14).
const (
	SubjectResumeAnalysisCompleted = "findme.resume.analysis_completed.v1"
	SubjectSkillBadgeIssued        = "findme.skill.badge_issued.v1"
)

// ApplicantAIConsumer reads resume analyses and skill badges from AI's
// stream into the applicant search projection (FR-340, ADR-0026 §9).
var ApplicantAIConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_AI",
	Durable:  "job-applicant-ai",
	Subjects: []string{SubjectResumeAnalysisCompleted, SubjectSkillBadgeIssued},
}

// AISignals applies the AI events to the projection.
type AISignals interface {
	ApplyResumeAnalysisIn(ctx context.Context, tx applications.Tx, eventID uuid.UUID, a applications.ResumeAnalysis) (bool, error)
	ApplySkillBadgeIn(ctx context.Context, tx applications.Tx, eventID uuid.UUID, b applications.IssuedBadge) (bool, error)
}

type analysisData struct {
	UserID     uuid.UUID  `json:"user_id"`
	ResumeID   uuid.UUID  `json:"resume_id"`
	AnalysisID uuid.UUID  `json:"analysis_id"`
	AtsScore   *int32     `json:"ats_score"`
	AnalyzedAt *time.Time `json:"analyzed_at"`
}

type badgeData struct {
	UserID   uuid.UUID  `json:"user_id"`
	SkillID  uuid.UUID  `json:"skill_id"`
	BadgeID  uuid.UUID  `json:"badge_id"`
	Score    *int32     `json:"score"`
	IssuedAt *time.Time `json:"issued_at"`
}

func validScore(s *int32) bool { return s != nil && *s >= 0 && *s <= 100 }

// ApplicantAIHandler stores a resume analysis or a skill badge in the
// consumer's transaction, together with the processed_events mark (TDD
// §4.3). Malformed data and unknown subjects are permanent (DLQ).
func ApplicantAIHandler(svc AISignals, store Binder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		switch ev.Type {
		case SubjectResumeAnalysisCompleted:
			var d analysisData
			if err := json.Unmarshal(ev.Data, &d); err != nil || d.UserID == uuid.Nil || d.ResumeID == uuid.Nil ||
				d.AnalysisID == uuid.Nil || !validScore(d.AtsScore) || d.AnalyzedAt == nil {
				return fmt.Errorf("%w: malformed %s", natsx.ErrPermanent, ev.Type)
			}
			_, err := svc.ApplyResumeAnalysisIn(ctx, store.Bind(tx), ev.ID, applications.ResumeAnalysis{
				UserID: d.UserID, ResumeID: d.ResumeID, AtsScore: *d.AtsScore, AnalyzedAt: *d.AnalyzedAt,
			})
			return err
		case SubjectSkillBadgeIssued:
			var d badgeData
			if err := json.Unmarshal(ev.Data, &d); err != nil || d.UserID == uuid.Nil || d.SkillID == uuid.Nil ||
				d.BadgeID == uuid.Nil || !validScore(d.Score) || d.IssuedAt == nil {
				return fmt.Errorf("%w: malformed %s", natsx.ErrPermanent, ev.Type)
			}
			_, err := svc.ApplySkillBadgeIn(ctx, store.Bind(tx), ev.ID, applications.IssuedBadge{
				UserID: d.UserID, SkillID: d.SkillID, BadgeID: d.BadgeID, Score: *d.Score, IssuedAt: *d.IssuedAt,
			})
			return err
		}
		return fmt.Errorf("%w: unexpected subject %q", natsx.ErrPermanent, ev.Type)
	}
}
