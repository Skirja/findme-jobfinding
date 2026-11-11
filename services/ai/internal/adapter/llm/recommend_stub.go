package llm

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Stub relevance of the job_match prompt (FR-607): a base for every job
// plus a step per profile term (skill, or a word of at least 4 letters of
// the headline, positions or fields of study) found in the job's title,
// description or skills.
const (
	stubRelevanceBase = 30
	stubRelevanceStep = 15
	stubRelevanceMax  = 95
	stubTermMinLen    = 4
)

type stubMatchInput struct {
	Profile struct {
		Headline      string   `json:"headline"`
		Positions     []string `json:"positions"`
		FieldsOfStudy []string `json:"fields_of_study"`
		Skills        []string `json:"skills"`
	} `json:"profile"`
	Jobs []struct {
		JobID       string   `json:"job_id"`
		Title       string   `json:"title"`
		Description string   `json:"description"`
		Skills      []string `json:"skills"`
	} `json:"jobs"`
}

func stubTerms(in stubMatchInput) []string {
	seen := map[string]bool{}
	var out []string
	add := func(t string) {
		t = strings.ToLower(strings.TrimSpace(t))
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	for _, s := range in.Profile.Skills {
		add(s)
	}
	texts := append([]string{in.Profile.Headline}, in.Profile.Positions...)
	for _, t := range append(texts, in.Profile.FieldsOfStudy...) {
		for _, w := range strings.FieldsFunc(t, func(r rune) bool { return !unicode.IsLetter(r) }) {
			if utf8.RuneCountInString(w) >= stubTermMinLen {
				add(w)
			}
		}
	}
	return out
}

// stubJobMatch rates every job of the input deterministically.
func stubJobMatch(user string) (any, error) {
	var in stubMatchInput
	if err := json.Unmarshal([]byte(user), &in); err != nil {
		return nil, fmt.Errorf("%w: stub input: %w", domain.ErrLLMFailed, err)
	}
	terms := stubTerms(in)
	matches := make([]map[string]any, len(in.Jobs))
	for i, j := range in.Jobs {
		text := strings.ToLower(j.Title + " " + j.Description + " " + strings.Join(j.Skills, " "))
		hits := 0
		for _, t := range terms {
			if hasWord(text, t) {
				hits++
			}
		}
		matches[i] = map[string]any{"job_id": j.JobID, "relevance": min(stubRelevanceMax, stubRelevanceBase+stubRelevanceStep*hits)}
	}
	return map[string]any{"matches": matches}, nil
}
