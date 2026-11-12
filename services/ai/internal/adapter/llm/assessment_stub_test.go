package llm_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/llm"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

type stubQuestions struct {
	Questions []struct {
		Question string   `json:"question"`
		Options  []string `json:"options"`
		Correct  int      `json:"correct_index"`
	} `json:"questions"`
}

func stubAssessment(t *testing.T, user string) stubQuestions {
	t.Helper()
	out, err := llm.Stub{}.Complete(t.Context(), domain.Prompt{Name: domain.PromptAssessmentQuestions, User: user}, "")
	if err != nil {
		t.Fatal(err)
	}
	var q stubQuestions
	if err := json.Unmarshal([]byte(out), &q); err != nil {
		t.Fatal(err)
	}
	return q
}

// TC-AI-632: the stub provider answers assessment_questions with the
// requested number of 4-option questions about the skill, deterministic per
// attempt, with the correct index of StubCorrectIndex; options do not give
// the answer away.
func TestTC_AI_632_StubAssessmentQuestions(t *testing.T) {
	first := stubAssessment(t, `{"language":"en","skill":"Go","attempt":1,"question_count":10}`)
	if len(first.Questions) != 10 {
		t.Fatalf("questions %d", len(first.Questions))
	}
	for i, q := range first.Questions {
		if len(q.Options) != 4 || q.Correct != llm.StubCorrectIndex(1, i+1) || !strings.Contains(q.Question, "Go") ||
			!strings.HasPrefix(q.Question, "Attempt 1") {
			t.Fatalf("question %d %+v", i, q)
		}
		for _, o := range q.Options {
			if strings.Contains(strings.ToLower(o), "correct") {
				t.Fatalf("option reveals the answer: %q", o)
			}
		}
	}
	if again := stubAssessment(t, `{"language":"en","skill":"Go","attempt":1,"question_count":10}`); again.Questions[3].Question != first.Questions[3].Question {
		t.Fatal("not deterministic")
	}
	second := stubAssessment(t, `{"language":"id","skill":"Go","attempt":2,"question_count":10}`)
	if second.Questions[0].Question == first.Questions[0].Question || second.Questions[0].Correct != llm.StubCorrectIndex(2, 1) ||
		!strings.HasPrefix(second.Questions[0].Question, "Percobaan 2") {
		t.Fatalf("second attempt %+v", second.Questions[0])
	}
	if llm.StubCorrectIndex(1, 1) == llm.StubCorrectIndex(2, 1) {
		t.Fatal("the correct index does not change between attempts")
	}
}
