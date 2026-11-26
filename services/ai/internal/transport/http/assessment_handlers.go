package httptransport

import (
	"context"
	"time"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/assessment"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/transport/http/gen"
)

func optInt32(n *int) *int32 {
	if n == nil {
		return nil
	}
	v := toInt32(*n)
	return &v
}

func toAssessmentSkill(s domain.SkillInfo) gen.AssessmentSkill {
	return gen.AssessmentSkill{Id: s.ID, Name: s.Name, Category: s.Category}
}

func toAssessment(v assessment.View) gen.Assessment {
	var expires *time.Time
	if v.ActiveExpiresAt != nil {
		t := *v.ActiveExpiresAt
		expires = &t
	}
	return gen.Assessment{
		Id: v.ID, Skill: toAssessmentSkill(v.Skill), Title: v.Title, DurationSeconds: toInt32(v.DurationSeconds),
		QuestionCount: toInt32(v.QuestionCount), PassScore: toInt32(v.PassScore), MaxAttempts: toInt32(v.MaxAttempts),
		AttemptsUsed: toInt32(v.AttemptsUsed), Passed: v.Passed, BestScore: optInt32(v.BestScore),
		ActiveSessionExpiresAt: expires, ActiveSessionRemainingSeconds: optInt32(v.ActiveRemaining),
	}
}

func toBadge(b assessment.BadgeView) gen.Badge {
	return gen.Badge{
		Id: b.ID, AssessmentId: b.AssessmentID, Skill: toAssessmentSkill(b.Skill), Score: toInt32(b.Score),
		IssuedAt: b.IssuedAt, SkillVerified: b.Verification == domain.VerificationVerified,
	}
}

// ListAssessments implements FR-631 and FR-636.
func (s *Server) ListAssessments(ctx context.Context, req gen.ListAssessmentsRequestObject) (gen.ListAssessmentsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	views, err := s.assessment.List(ctx, a, req.Params.SkillId)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]gen.Assessment, len(views))
	for i, v := range views {
		out[i] = toAssessment(v)
	}
	return gen.ListAssessments200JSONResponse{Success: true, Data: out}, nil
}

// StartAssessment implements FR-632 and FR-636. The correct answers are
// never returned.
func (s *Server) StartAssessment(ctx context.Context, req gen.StartAssessmentRequestObject) (gen.StartAssessmentResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.assessment.Start(ctx, a, req.AssessmentId, language(req.Params.AcceptLanguage))
	if err != nil {
		return nil, mapErr(err)
	}
	qs := make([]gen.AssessmentQuestion, len(v.Questions))
	for i, q := range v.Questions {
		qs[i] = gen.AssessmentQuestion{
			Id: q.ID, Type: gen.AssessmentQuestionType(q.Type), Question: q.Question, Options: nonNil(q.Options),
		}
	}
	return gen.StartAssessment200JSONResponse{Success: true, Data: gen.AssessmentSession{
		SessionId: v.SessionID, AssessmentId: v.AssessmentID, Questions: qs, TimeLimitMinutes: toInt32(v.TimeLimitMinutes),
		StartedAt: v.StartedAt, ExpiresAt: v.ExpiresAt, RemainingSeconds: toInt32(v.RemainingSeconds),
		AttemptsUsed: toInt32(v.AttemptsUsed), MaxAttempts: toInt32(v.MaxAttempts),
	}}, nil
}

// SubmitAssessment implements FR-633–FR-636.
func (s *Server) SubmitAssessment(ctx context.Context, req gen.SubmitAssessmentRequestObject) (gen.SubmitAssessmentResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	answers := make(map[string]int, len(req.Body.Answers))
	for k, v := range req.Body.Answers {
		answers[k] = int(v)
	}
	r, err := s.assessment.Submit(ctx, a, req.AssessmentId, req.Body.SessionId, answers)
	if err != nil {
		return nil, mapErr(err)
	}
	out := gen.AssessmentResult{
		AssessmentId: r.AssessmentID, Score: toInt32(r.Score), Passed: r.Passed, PassScore: toInt32(r.PassScore),
		CorrectCount: toInt32(r.CorrectCount), QuestionCount: toInt32(r.QuestionCount), BadgeIssued: r.BadgeIssued,
		SkillVerified: r.SkillVerified, AttemptsUsed: toInt32(r.AttemptsUsed), MaxAttempts: toInt32(r.MaxAttempts),
	}
	if r.Badge != nil {
		b := toBadge(*r.Badge)
		out.Badge = &b
	}
	return gen.SubmitAssessment200JSONResponse{Success: true, Data: out}, nil
}

// ListBadges implements FR-637.
func (s *Server) ListBadges(ctx context.Context, _ gen.ListBadgesRequestObject) (gen.ListBadgesResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	badges, err := s.assessment.Badges(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]gen.Badge, len(badges))
	for i, b := range badges {
		out[i] = toBadge(b)
	}
	return gen.ListBadges200JSONResponse{Success: true, Data: out}, nil
}
