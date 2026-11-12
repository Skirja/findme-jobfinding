package eventstransport

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
)

type recordSignals struct {
	analyses []applications.ResumeAnalysis
	badges   []applications.IssuedBadge
	events   []uuid.UUID
}

func (r *recordSignals) ApplyResumeAnalysisIn(_ context.Context, _ applications.Tx, eventID uuid.UUID, a applications.ResumeAnalysis) (bool, error) {
	r.analyses = append(r.analyses, a)
	r.events = append(r.events, eventID)
	return true, nil
}

func (r *recordSignals) ApplySkillBadgeIn(_ context.Context, _ applications.Tx, eventID uuid.UUID, b applications.IssuedBadge) (bool, error) {
	r.badges = append(r.badges, b)
	r.events = append(r.events, eventID)
	return true, nil
}

// TC-JOB-340: the applicant AI consumer reads resume analyses and skill
// badges from AI's stream into the applicant projection; malformed data
// and unknown subjects are permanent.
func TestTC_JOB_340_ApplicantAIHandler(t *testing.T) {
	c := ApplicantAIConsumer
	if c.Stream != "FINDME_AI" || c.Durable != "job-applicant-ai" ||
		!slices.Equal(c.Subjects, []string{SubjectResumeAnalysisCompleted, SubjectSkillBadgeIssued}) {
		t.Fatalf("consumer = %+v", c)
	}
	if SubjectResumeAnalysisCompleted != "findme.resume.analysis_completed.v1" || SubjectSkillBadgeIssued != "findme.skill.badge_issued.v1" {
		t.Fatalf("subjects = %s %s", SubjectResumeAnalysisCompleted, SubjectSkillBadgeIssued)
	}
	rec := &recordSignals{}
	h := ApplicantAIHandler(rec, nilBinder{})
	user, resume, analysis := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	skill, badge := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	at := "2026-11-12T08:30:00.123456Z"
	want, _ := time.Parse(time.RFC3339Nano, at)

	ev1 := uuid.Must(uuid.NewV7())
	ok := `{"user_id":"` + user.String() + `","resume_id":"` + resume.String() + `","analysis_id":"` + analysis.String() +
		`","ats_score":78,"analyzed_at":"` + at + `"}`
	if err := h(t.Context(), nil, natsx.Event{ID: ev1, Type: SubjectResumeAnalysisCompleted, Data: []byte(ok)}); err != nil {
		t.Fatal(err)
	}
	if len(rec.analyses) != 1 || rec.analyses[0] != (applications.ResumeAnalysis{UserID: user, ResumeID: resume, AtsScore: 78, AnalyzedAt: want}) ||
		rec.events[0] != ev1 {
		t.Fatalf("analysis = %+v", rec.analyses)
	}

	ev2 := uuid.Must(uuid.NewV7())
	okBadge := `{"user_id":"` + user.String() + `","skill_id":"` + skill.String() + `","badge_id":"` + badge.String() +
		`","score":85,"issued_at":"` + at + `"}`
	if err := h(t.Context(), nil, natsx.Event{ID: ev2, Type: SubjectSkillBadgeIssued, Data: []byte(okBadge)}); err != nil {
		t.Fatal(err)
	}
	if len(rec.badges) != 1 || rec.badges[0] != (applications.IssuedBadge{UserID: user, SkillID: skill, BadgeID: badge, Score: 85, IssuedAt: want}) ||
		rec.events[1] != ev2 {
		t.Fatalf("badge = %+v", rec.badges)
	}

	u, r, a, s, b := user.String(), resume.String(), analysis.String(), skill.String(), badge.String()
	bad := map[string][]string{
		SubjectResumeAnalysisCompleted: {
			`{`,
			`{"resume_id":"` + r + `","analysis_id":"` + a + `","ats_score":78,"analyzed_at":"` + at + `"}`,
			`{"user_id":"` + u + `","analysis_id":"` + a + `","ats_score":78,"analyzed_at":"` + at + `"}`,
			`{"user_id":"` + u + `","resume_id":"` + r + `","analysis_id":"` + a + `","analyzed_at":"` + at + `"}`,
			`{"user_id":"` + u + `","resume_id":"` + r + `","analysis_id":"` + a + `","ats_score":101,"analyzed_at":"` + at + `"}`,
			`{"user_id":"` + u + `","resume_id":"` + r + `","analysis_id":"` + a + `","ats_score":-1,"analyzed_at":"` + at + `"}`,
			`{"user_id":"` + u + `","resume_id":"` + r + `","analysis_id":"` + a + `","ats_score":78}`,
		},
		SubjectSkillBadgeIssued: {
			`{`,
			`{"skill_id":"` + s + `","badge_id":"` + b + `","score":85,"issued_at":"` + at + `"}`,
			`{"user_id":"` + u + `","badge_id":"` + b + `","score":85,"issued_at":"` + at + `"}`,
			`{"user_id":"` + u + `","skill_id":"` + s + `","score":85,"issued_at":"` + at + `"}`,
			`{"user_id":"` + u + `","skill_id":"` + s + `","badge_id":"` + b + `","issued_at":"` + at + `"}`,
			`{"user_id":"` + u + `","skill_id":"` + s + `","badge_id":"` + b + `","score":101,"issued_at":"` + at + `"}`,
			`{"user_id":"` + u + `","skill_id":"` + s + `","badge_id":"` + b + `","score":85}`,
		},
		"findme.resume.other.v1": {ok},
	}
	for subject, payloads := range bad {
		for _, p := range payloads {
			if err := h(t.Context(), nil, natsx.Event{ID: uuid.Must(uuid.NewV7()), Type: subject, Data: []byte(p)}); !errors.Is(err, natsx.ErrPermanent) {
				t.Fatalf("%s %q = %v", subject, p, err)
			}
		}
	}
	if len(rec.analyses) != 1 || len(rec.badges) != 1 {
		t.Fatalf("malformed applied: %d analyses, %d badges", len(rec.analyses), len(rec.badges))
	}
}
