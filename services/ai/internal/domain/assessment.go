package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// PromptAssessmentQuestions generates the questions of an assessment
// session (FR-632, ADR-0026 §2).
const PromptAssessmentQuestions = "assessment_questions"

// Assessment rules (ADR-0026 §2–§4).
const (
	// AssessmentQuestionCount is the number of questions of a session.
	AssessmentQuestionCount = 10
	// AssessmentOptionCount is the number of options of a question.
	AssessmentOptionCount = 4
	// AssessmentGrace is accepted after expires_at before a submission is
	// too late.
	AssessmentGrace = 30 * time.Second
	// QuestionTypeMultipleChoice is the only graded question type.
	QuestionTypeMultipleChoice = "multiple_choice"
)

// Assessment conflicts (409, ADR-0026 §3).
var (
	// ErrAssessmentPassed is a start of an assessment that is already passed.
	ErrAssessmentPassed = errors.New("assessment already passed")
	// ErrMaxAttempts is a start with no attempt left and no open session.
	ErrMaxAttempts = errors.New("max attempts reached")
	// ErrSessionNotActive is a submission for a session that is not the open
	// one.
	ErrSessionNotActive = errors.New("session not active")
	// ErrTimeExpired is a submission after the time limit plus the grace.
	ErrTimeExpired = errors.New("assessment time expired")
	// ErrVerificationRejected is a User verification refused with a
	// non-retryable code (ADR-0026 §6): the badge is final as failed.
	ErrVerificationRejected = errors.New("skill verification rejected")
)

// Question is one stored multiple-choice question; Correct is never
// returned to the seeker.
type Question struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	Question string   `json:"question"`
	Options  []string `json:"options"`
	Correct  int      `json:"correct_index"`
}

// Assessment is the per-user assessment of one profile skill (ERD §9.3).
type Assessment struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	SkillID      uuid.UUID
	Title        string
	Questions    []Question
	Score        *int
	BestScore    *int
	Passed       bool
	MaxAttempts  int
	AttemptsUsed int
	// SessionID and ExpiresAt describe the last session that is not closed;
	// it is open only until ExpiresAt.
	SessionID   *uuid.UUID
	StartedAt   *time.Time
	ExpiresAt   *time.Time
	CompletedAt *time.Time
}

// OpenAt reports whether a session is open at now.
func (a Assessment) OpenAt(now time.Time) bool {
	return a.SessionID != nil && a.ExpiresAt != nil && now.Before(*a.ExpiresAt)
}

// VerificationStatus is the state of the User verification of a badge's
// skill (ADR-0026 §6).
type VerificationStatus string

// Verification statuses.
const (
	VerificationPending      VerificationStatus = "pending"
	VerificationVerified     VerificationStatus = "verified"
	VerificationSkillMissing VerificationStatus = "skill_missing"
	// VerificationFailed is final: User rejected the request permanently.
	VerificationFailed VerificationStatus = "failed"
)

// Badge is a skill badge issued for a passed assessment (ERD §9.4).
type Badge struct {
	ID           uuid.UUID
	AssessmentID uuid.UUID
	UserID       uuid.UUID
	SkillID      uuid.UUID
	Score        int
	Verification VerificationStatus
	IssuedAt     time.Time
	// Title is the assessment title, the skill name to show when User
	// cannot name the skill.
	Title string
}

// SkillInfo names a master-list skill. Verified is set only on a profile
// skill: User has verified it (UserSkill.verified).
type SkillInfo struct {
	ID       uuid.UUID
	Name     string
	Category string
	Verified bool
}
