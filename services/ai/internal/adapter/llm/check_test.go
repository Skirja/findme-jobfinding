package llm_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// checkedPrompt is prompt() with a semantic check the schema cannot
// express: the answer must not be "bad".
func checkedPrompt() domain.Prompt {
	p := prompt()
	p.Check = func(raw json.RawMessage) error {
		var a struct {
			Answer string `json:"answer"`
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return err
		}
		if a.Answer == "bad" {
			return errors.New("the answer must not be bad")
		}
		return nil
	}
	return p
}

// TC-AI-632: a schema-valid answer that fails the prompt's check is
// retried once with a note naming the problem; only the valid answer is
// cached.
func TestTC_AI_632_CheckFailureRetriedOnce(t *testing.T) {
	p := &fakeProvider{answers: []string{`{"answer":"bad"}`, `{"answer":"good"}`}}
	g := gen(p)
	out, err := g.Generate(t.Context(), checkedPrompt())
	if err != nil || string(out) != `{"answer":"good"}` || p.calls != 2 {
		t.Fatalf("out %s err %v calls %d", out, err, p.calls)
	}
	if p.notes[0] != "" || !strings.Contains(p.notes[1], "the answer must not be bad") {
		t.Fatalf("retry notes %q", p.notes)
	}
	again, err := g.Generate(t.Context(), checkedPrompt())
	if err != nil || string(again) != `{"answer":"good"}` || p.calls != 2 {
		t.Fatalf("cached %s err %v calls %d", again, err, p.calls)
	}
}

// TC-AI-632: an answer that still fails the check after the retry is
// domain.ErrLLMFailed and is never cached, so a later request asks the
// provider again instead of failing for the cache lifetime.
func TestTC_AI_632_CheckFailureTwiceNotCached(t *testing.T) {
	p := &fakeProvider{answers: []string{`{"answer":"bad"}`}}
	g := gen(p)
	for i, wantCalls := range []int{2, 4} {
		if _, err := g.Generate(t.Context(), checkedPrompt()); !errors.Is(err, domain.ErrLLMFailed) || p.calls != wantCalls {
			t.Fatalf("request %d: err %v calls %d", i+1, err, p.calls)
		}
	}
	p.answers = []string{`{"answer":"good"}`}
	out, err := g.Generate(t.Context(), checkedPrompt())
	if err != nil || string(out) != `{"answer":"good"}` || p.calls != 5 {
		t.Fatalf("after recovery %s err %v calls %d", out, err, p.calls)
	}
}

// TC-AI-632: the check is not part of the cache key, and a cached value
// that fails it is ignored and replaced by a valid answer.
func TestTC_AI_632_InvalidCachedValueIgnored(t *testing.T) {
	p := &fakeProvider{answers: []string{`{"answer":"bad"}`, `{"answer":"good"}`}}
	g := gen(p)
	// Without the check the same prompt caches "bad" under the same key.
	if out, err := g.Generate(t.Context(), prompt()); err != nil || string(out) != `{"answer":"bad"}` || p.calls != 1 {
		t.Fatalf("unchecked %s err %v calls %d", out, err, p.calls)
	}
	out, err := g.Generate(t.Context(), checkedPrompt())
	if err != nil || string(out) != `{"answer":"good"}` || p.calls != 2 {
		t.Fatalf("checked %s err %v calls %d", out, err, p.calls)
	}
	if p.notes[1] != "" {
		t.Fatalf("an ignored cache value is not a rejected answer: note %q", p.notes[1])
	}
	again, err := g.Generate(t.Context(), checkedPrompt())
	if err != nil || string(again) != `{"answer":"good"}` || p.calls != 2 {
		t.Fatalf("replaced cache %s err %v calls %d", again, err, p.calls)
	}
}
