package domain

import (
	"time"

	"github.com/google/uuid"
)

// SuggestionType classifies a resume suggestion (FR-613).
type SuggestionType string

// Suggestion types.
const (
	SuggestKeyword SuggestionType = "keyword"
	SuggestFormat  SuggestionType = "format"
	SuggestLength  SuggestionType = "length"
	SuggestSection SuggestionType = "section"
	SuggestContent SuggestionType = "content"
)

// Suggestion is one improvement of a resume (FR-613).
type Suggestion struct {
	Type       SuggestionType `json:"type"`
	Severity   Priority       `json:"severity"`
	Message    string         `json:"message"`
	Suggestion string         `json:"suggestion"`
}

// ScoreBreakdown holds the deterministic sub-scores of an ATS score
// (FR-612, ADR-0024 §5).
type ScoreBreakdown struct {
	Keywords int `json:"keywords"`
	Sections int `json:"sections"`
	Format   int `json:"format"`
	Length   int `json:"length"`
}

// Total is the ATS score, clamped to 0–100.
func (b ScoreBreakdown) Total() int {
	return min(max(b.Keywords+b.Sections+b.Format+b.Length, 0), 100)
}

// ResumeAnalysis is one stored ATS analysis (ERD §9.1).
type ResumeAnalysis struct {
	ID              uuid.UUID
	UserID          uuid.UUID
	ResumeID        uuid.UUID
	ResumeFileName  string
	ResumeChecksum  string
	ATSScore        int
	Breakdown       ScoreBreakdown
	Suggestions     []Suggestion
	KeywordsFound   []string
	KeywordsMissing []string
	FormatIssues    []string
	Language        Language
	// RawResponse is the LLM answer, kept 90 days (ERD §15).
	RawResponse string
	AnalyzedAt  time.Time
}
