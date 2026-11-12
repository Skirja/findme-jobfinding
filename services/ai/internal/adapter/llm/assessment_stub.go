package llm

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

type stubAssessmentInput struct {
	Language      string `json:"language"`
	Skill         string `json:"skill"`
	Attempt       int    `json:"attempt"`
	QuestionCount int    `json:"question_count"`
}

// StubCorrectIndex is the correct option index the stub provider gives
// question n (1-based, the n of "qn") of an attempt, so tests and local
// development can answer a stub assessment (ADR-0026 §2).
func StubCorrectIndex(attempt, n int) int {
	return (attempt + n) % domain.AssessmentOptionCount
}

// stubAssessment writes question_count generic multiple-choice questions
// about the skill. The options do not reveal the answer; the question text
// and the correct index depend on the attempt.
func stubAssessment(user string) (any, error) {
	var in stubAssessmentInput
	if err := json.Unmarshal([]byte(user), &in); err != nil {
		return nil, fmt.Errorf("%w: stub input: %w", domain.ErrLLMFailed, err)
	}
	questions := make([]map[string]any, max(in.QuestionCount, 0))
	for i := range questions {
		n := i + 1
		num, att := strconv.Itoa(n), strconv.Itoa(in.Attempt)
		correct := StubCorrectIndex(in.Attempt, n)
		opts := make([]string, domain.AssessmentOptionCount)
		for j := range opts {
			label := string(rune('A' + j))
			opts[j] = stubText{"Praktik " + label + " dalam " + in.Skill, "Practice " + label + " in " + in.Skill}.in(in.Language)
		}
		questions[i] = map[string]any{
			"question": stubText{
				"Percobaan " + att + ", soal " + num + ": manakah praktik yang tepat dalam " + in.Skill + "?",
				"Attempt " + att + ", question " + num + ": which is the right practice in " + in.Skill + "?",
			}.in(in.Language),
			"options":       opts,
			"correct_index": correct,
		}
	}
	return map[string]any{"questions": questions}, nil
}
