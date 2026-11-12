// Package domain holds the entities, value objects and errors of the AI
// service (SRS §3.6, ERD §9, ADR-0024). It imports nothing from app,
// transport or adapter.
package domain

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Errors the transport maps to HTTP (ADR-0024 §3).
var (
	// ErrNotFound is a missing resource or one of another seeker (404).
	ErrNotFound = errors.New("not found")
	// ErrRoleNotAllowed is a caller whose role may not use the endpoint (403).
	ErrRoleNotAllowed = errors.New("role not allowed")
	// ErrUnavailable is a dependency (User, storage) that cannot answer (503).
	ErrUnavailable = errors.New("service unavailable")
	// ErrLLMUnavailable is an LLM call that timed out or a provider that
	// stayed overloaded or unreachable after the retries (503 + Retry-After).
	ErrLLMUnavailable = errors.New("ai provider unavailable")
	// ErrLLMFailed is a provider that rejected the request or answered
	// invalid JSON twice (502 AI_SERVICE_ERROR).
	ErrLLMFailed = errors.New("ai provider error")
)

// FieldError is a semantic validation failure of one request field (422).
type FieldError struct {
	Field string
	Code  string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Code }

// Field error codes.
const (
	CodeRequired   = "required"
	CodeTooShort   = "too_short"
	CodeTooLong    = "too_long"
	CodeInvalid    = "invalid"
	CodeUnreadable = "unreadable"
)

// RoleSeeker is the JWT role allowed to use the S12 AI tools.
const RoleSeeker = "seeker"

// Language of generated free text (ADR-0024 §6).
type Language string

// Languages.
const (
	LangID Language = "id"
	LangEN Language = "en"
)

// ParseLanguage reads an Accept-Language header: English when it starts
// with "en", otherwise Indonesian.
func ParseLanguage(header string) Language {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(header)), "en") {
		return LangEN
	}
	return LangID
}

// Priority of a gap skill or the severity of a suggestion.
type Priority string

// Priorities, most important first.
const (
	PriorityHigh   Priority = "high"
	PriorityMedium Priority = "medium"
	PriorityLow    Priority = "low"
)

// Rank orders priorities: high 0, medium 1, low 2, anything else 3.
func (p Priority) Rank() int {
	switch p {
	case PriorityHigh:
		return 0
	case PriorityMedium:
		return 1
	case PriorityLow:
		return 2
	}
	return 3
}

// Target role limits (ADR-0024 §7).
const (
	TargetRoleMin = 2
	TargetRoleMax = 100
)

// NormalizeTargetRole trims and collapses the spaces of a target role and
// checks its length (2–100 characters) and that it has no control
// characters.
func NormalizeTargetRole(s string) (string, error) {
	for _, r := range s {
		if unicode.IsControl(r) {
			return "", &FieldError{Field: "target_role", Code: CodeInvalid}
		}
	}
	s = strings.Join(strings.Fields(s), " ")
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return "", &FieldError{Field: "target_role", Code: CodeRequired}
	case n < TargetRoleMin:
		return "", &FieldError{Field: "target_role", Code: CodeTooShort}
	case n > TargetRoleMax:
		return "", &FieldError{Field: "target_role", Code: CodeTooLong}
	}
	return s, nil
}

// Prompt is one structured LLM request: the answer must be JSON matching
// Schema (a JSON Schema 2020-12 document).
type Prompt struct {
	// Name identifies the prompt and its schema (json_schema.name).
	Name   string
	Schema []byte
	System string
	// User is the JSON-encoded input of the prompt.
	User string
	// Check, when set, is a semantic check of a schema-valid answer (counts,
	// ranges, uniqueness) the schema cannot express. It is not part of the
	// cache key; an answer that fails it is never cached or returned.
	Check func(json.RawMessage) error
}

// Actor is the authenticated caller.
type Actor struct {
	UserID uuid.UUID
	Role   string
}

// Prompt names; each has its own JSON Schema (ADR-0024 §1).
const (
	PromptResumeAnalysis = "resume_analysis"
	PromptCareerGuide    = "career_guide"
	PromptSkillGap       = "skill_gap"
)
