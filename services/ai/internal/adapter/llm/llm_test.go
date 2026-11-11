package llm_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/llm"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

var schema = []byte(`{
	"type": "object",
	"additionalProperties": false,
	"required": ["answer"],
	"properties": {"answer": {"type": "string", "minLength": 1}}
}`)

func prompt() domain.Prompt {
	return domain.Prompt{Name: "test_prompt", Schema: schema, System: "be brief", User: `{"q":"hello"}`}
}

// completion is an OpenAI chat completion body with content as the answer.
func completion(content string) string {
	b, _ := json.Marshal(map[string]any{
		"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": content}}},
	})
	return string(b)
}

func newClient(url string) *llm.OpenAI {
	return &llm.OpenAI{
		BaseURL: url, APIKey: "k", Model: "m", Timeout: time.Second, MaxTokens: 100,
		Attempts: 3, Backoff: []time.Duration{time.Millisecond, time.Millisecond},
	}
}

// TC-AI-617: the analysis uses an OpenAI-compatible endpoint with a JSON
// schema response format.
func TestTC_AI_617_OpenAICompatibleRequest(t *testing.T) {
	var got map[string]any
	var auth, path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, auth = r.URL.Path, r.Header.Get("Authorization")
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got)
		_, _ = io.WriteString(w, completion(`{"answer":"hi"}`))
	}))
	defer srv.Close()
	out, err := newClient(srv.URL+"/v1").Complete(t.Context(), prompt(), "")
	if err != nil {
		t.Fatal(err)
	}
	if out != `{"answer":"hi"}` {
		t.Fatalf("content %q", out)
	}
	if path != "/v1/chat/completions" || auth != "Bearer k" {
		t.Fatalf("path %q auth %q", path, auth)
	}
	if got["model"] != "m" {
		t.Fatalf("model %v", got["model"])
	}
	rf, _ := got["response_format"].(map[string]any)
	js, _ := rf["json_schema"].(map[string]any)
	if rf["type"] != "json_schema" || js["name"] != "test_prompt" || js["strict"] != true || js["schema"] == nil {
		t.Fatalf("response_format %v", rf)
	}
	msgs, _ := got["messages"].([]any)
	if len(msgs) != 2 {
		t.Fatalf("messages %v", msgs)
	}
}

func TestTC_AI_617_NoAuthorizationWithoutKey(t *testing.T) {
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		_, _ = io.WriteString(w, completion(`{"answer":"hi"}`))
	}))
	defer srv.Close()
	c := newClient(srv.URL)
	c.APIKey = ""
	if _, err := c.Complete(t.Context(), prompt(), ""); err != nil {
		t.Fatal(err)
	}
	if auth != "" {
		t.Fatalf("authorization sent without a key: %q", auth)
	}
}

// TC-AI-617: an LLM timeout is a graceful "unavailable" (503 + retry hint),
// and it is not retried.
func TestTC_AI_617_TimeoutIsUnavailable(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer srv.Close()
	c := newClient(srv.URL)
	c.Timeout = 50 * time.Millisecond
	_, err := c.Complete(t.Context(), prompt(), "")
	if !errors.Is(err, domain.ErrLLMUnavailable) {
		t.Fatalf("err %v, want ErrLLMUnavailable", err)
	}
	if n := calls.Load(); n != 1 {
		t.Fatalf("calls %d, want 1", n)
	}
}

func TestTC_AI_617_RetriesOverloadThenSucceeds(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = io.WriteString(w, completion(`{"answer":"ok"}`))
	}))
	defer srv.Close()
	out, err := newClient(srv.URL).Complete(t.Context(), prompt(), "")
	if err != nil || out != `{"answer":"ok"}` {
		t.Fatalf("out %q err %v", out, err)
	}
	if calls.Load() != 3 {
		t.Fatalf("calls %d", calls.Load())
	}
}

func TestTC_AI_617_OverloadAfterRetriesIsUnavailable(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	_, err := newClient(srv.URL).Complete(t.Context(), prompt(), "")
	if !errors.Is(err, domain.ErrLLMUnavailable) || calls.Load() != 3 {
		t.Fatalf("err %v calls %d", err, calls.Load())
	}
}

func TestTC_AI_617_RejectionIsFailedWithoutRetry(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()
	_, err := newClient(srv.URL).Complete(t.Context(), prompt(), "")
	if !errors.Is(err, domain.ErrLLMFailed) || calls.Load() != 1 {
		t.Fatalf("err %v calls %d", err, calls.Load())
	}
}

func TestTC_AI_617_RetryNoteIsSent(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		_, _ = io.WriteString(w, completion(`{"answer":"ok"}`))
	}))
	defer srv.Close()
	if _, err := newClient(srv.URL).Complete(t.Context(), prompt(), "previous answer was invalid"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "previous answer was invalid") {
		t.Fatalf("retry note missing from %s", body)
	}
}

// fakeProvider answers from a list, one per call.
type fakeProvider struct {
	answers []string
	notes   []string
	calls   int
	err     error
}

func (f *fakeProvider) Complete(_ context.Context, _ domain.Prompt, note string) (string, error) {
	f.calls++
	f.notes = append(f.notes, note)
	if f.err != nil {
		return "", f.err
	}
	return f.answers[min(f.calls-1, len(f.answers)-1)], nil
}

func gen(p llm.Provider) *llm.Generator {
	return &llm.Generator{Provider: p, Cache: llm.NewMemoryCache(), ID: "test", TTL: time.Hour}
}

// TC-AI-617: the output is schema-validated; an invalid answer is retried
// once with the validation error, then accepted.
func TestTC_AI_617_InvalidJSONRetriedOnce(t *testing.T) {
	p := &fakeProvider{answers: []string{`{"answer":""}`, `{"answer":"ok"}`}}
	out, err := gen(p).Generate(t.Context(), prompt())
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"answer":"ok"}` || p.calls != 2 {
		t.Fatalf("out %s calls %d", out, p.calls)
	}
	if p.notes[0] != "" || p.notes[1] == "" {
		t.Fatalf("retry notes %q", p.notes)
	}
}

// TC-AI-617: an answer still invalid after the retry fails cleanly.
func TestTC_AI_617_InvalidJSONTwiceFails(t *testing.T) {
	p := &fakeProvider{answers: []string{`not json`, `{"answer":1}`}}
	_, err := gen(p).Generate(t.Context(), prompt())
	if !errors.Is(err, domain.ErrLLMFailed) || p.calls != 2 {
		t.Fatalf("err %v calls %d", err, p.calls)
	}
}

func TestTC_AI_617_ProviderErrorPassesThrough(t *testing.T) {
	p := &fakeProvider{err: domain.ErrLLMUnavailable}
	if _, err := gen(p).Generate(t.Context(), prompt()); !errors.Is(err, domain.ErrLLMUnavailable) || p.calls != 1 {
		t.Fatalf("err %v calls %d", err, p.calls)
	}
}

// TC-AI-617: valid answers are cached by input hash.
func TestTC_AI_617_CachedByInputHash(t *testing.T) {
	p := &fakeProvider{answers: []string{`{"answer":"ok"}`}}
	g := gen(p)
	for range 2 {
		if _, err := g.Generate(t.Context(), prompt()); err != nil {
			t.Fatal(err)
		}
	}
	other := prompt()
	other.User = `{"q":"other"}`
	if _, err := g.Generate(t.Context(), other); err != nil {
		t.Fatal(err)
	}
	if p.calls != 2 {
		t.Fatalf("calls %d, want 2 (one cached)", p.calls)
	}
}
