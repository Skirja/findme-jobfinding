//go:build integration

package httptransport_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

const generateJobDesc = "/api/v1/ai/generate-job-description"

// TC-AI-641: a generation the client cancelled answers the documented
// 503 SERVICE_UNAVAILABLE envelope, not an unmapped 500.
func TestTC_AI_641_GenerateJobDescriptionCancelled(t *testing.T) {
	e := newEnv(t)
	body, _ := json.Marshal(jobDescBody())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	req := httptest.NewRequestWithContext(ctx, "POST", generateJobDesc, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.token(t, uuid.New(), "employer"))
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	if rec.Code != 503 || !strings.Contains(rec.Body.String(), `"code":"SERVICE_UNAVAILABLE"`) {
		t.Fatalf("cancelled generation %d %s", rec.Code, rec.Body.String())
	}
}

func jobDescBody() map[string]any {
	return map[string]any{
		"title": "Frontend Intern", "keywords": []string{"Svelte", "TypeScript", "Tailwind"},
		"employment_type": "internship", "experience_level": "internship", "company_name": "Tokopedia",
	}
}

// TC-AI-641, TC-AI-642: an employer gets a description and requirements
// draft; the stub provider makes it deterministic.
func TestTC_AI_641_GenerateJobDescription(t *testing.T) {
	e := newEnv(t)
	tok := e.token(t, uuid.New(), "employer")

	r := e.do(t, "POST", generateJobDesc, tok, jobDescBody(), "Accept-Language", "en-US,en;q=0.9")
	if r.Code != 200 || r.Body["success"] != true {
		t.Fatalf("generate %d %v", r.Code, r.Body)
	}
	d := data(r)
	desc, _ := d["description"].(string)
	reqs, _ := d["requirements"].(string)
	if len([]rune(desc)) < 50 || !strings.Contains(desc, "Frontend Intern") || !strings.Contains(desc, "Tokopedia") {
		t.Fatalf("description %q", desc)
	}
	if !strings.Contains(reqs, "- ") || !strings.Contains(reqs, "Svelte") || d["language"] != "en" {
		t.Fatalf("draft %v", d)
	}
	again := e.do(t, "POST", generateJobDesc, e.token(t, uuid.New(), "employer"), jobDescBody(), "Accept-Language", "en")
	if again.Code != 200 || data(again)["description"] != desc || data(again)["requirements"] != reqs {
		t.Fatalf("same input, different draft: %v", again.Body)
	}
	id := e.do(t, "POST", generateJobDesc, tok, map[string]any{"title": "Frontend Intern"})
	if id.Code != 200 || data(id)["language"] != "id" || data(id)["description"] == desc {
		t.Fatalf("default language draft %d %v", id.Code, id.Body)
	}
}

// TC-AI-641: the generator is employer only, validates its input and maps
// provider failures.
func TestTC_AI_641_GenerateJobDescriptionRefusals(t *testing.T) {
	e := newEnv(t)
	user := uuid.New()
	tok := e.token(t, user, "employer")

	want(t, e.do(t, "POST", generateJobDesc, "", jobDescBody()), 401, "UNAUTHORIZED")
	for _, role := range []string{"seeker", "campus", "admin"} {
		want(t, e.do(t, "POST", generateJobDesc, e.token(t, user, role), jobDescBody()), 403, "ROLE_NOT_ALLOWED")
	}

	short := jobDescBody()
	short["title"] = "  Dev "
	r := e.do(t, "POST", generateJobDesc, tok, short)
	want(t, r, 422, "VALIDATION_FAILED")
	if firstField(r) != "title:too_short" {
		t.Fatalf("errors %v", r.Body["errors"])
	}
	blank := jobDescBody()
	blank["keywords"] = []string{"Go", "   "}
	if r := e.do(t, "POST", generateJobDesc, tok, blank); r.Code != 422 || firstField(r) != "keywords:required" {
		t.Fatalf("blank keyword %d %v", r.Code, r.Body)
	}
	// The limits apply after normalizing: a padded 255-character title and
	// 22 keywords that are 20 once duplicates are dropped are accepted.
	padded := jobDescBody()
	padded["title"] = "   " + strings.Repeat("t", 255) + "   "
	dupes := make([]string, 0, 22)
	for i := range 20 {
		dupes = append(dupes, "kw"+strings.Repeat("x", i))
	}
	padded["keywords"] = append(dupes, "KW", "kwX")
	if r := e.do(t, "POST", generateJobDesc, tok, padded); r.Code != 200 {
		t.Fatalf("normalized limits %d %v", r.Code, r.Body)
	}
	empty := jobDescBody()
	empty["keywords"] = []string{""}
	if r := e.do(t, "POST", generateJobDesc, tok, empty); r.Code != 422 || firstField(r) != "keywords:required" {
		t.Fatalf("empty keyword %d %v", r.Code, r.Body)
	}
	many := jobDescBody()
	kws := make([]string, 21)
	for i := range kws {
		kws[i] = strings.Repeat("k", i+1)
	}
	many["keywords"] = kws
	r = e.do(t, "POST", generateJobDesc, tok, many)
	want(t, r, 422, "VALIDATION_FAILED")
	if firstField(r) != "keywords:maxItems" {
		t.Fatalf("too many keywords %v", r.Body["errors"])
	}
	badType := jobDescBody()
	badType["employment_type"] = "volunteer"
	want(t, e.do(t, "POST", generateJobDesc, tok, badType), 422, "VALIDATION_FAILED")
	extra := jobDescBody()
	extra["salary"] = 1
	want(t, e.do(t, "POST", generateJobDesc, tok, extra), 422, "VALIDATION_FAILED")
	if r := e.do(t, "POST", generateJobDesc, tok, `{"title":`); r.Code != 400 {
		t.Fatalf("malformed body %d %v", r.Code, r.Body)
	}

	e.llm.set(domain.ErrLLMUnavailable)
	r = e.do(t, "POST", generateJobDesc, tok, jobDescBody())
	want(t, r, 503, "SERVICE_UNAVAILABLE")
	if r.Header.Get("Retry-After") != "30" {
		t.Fatalf("Retry-After %q", r.Header.Get("Retry-After"))
	}
	e.llm.set(domain.ErrLLMFailed)
	want(t, e.do(t, "POST", generateJobDesc, tok, jobDescBody()), 502, "AI_SERVICE_ERROR")
	e.llm.set(nil)
}

// TC-AI-641: the generator is rate limited per user (10 per minute).
func TestTC_AI_641_GenerateJobDescriptionRateLimited(t *testing.T) {
	e := newEnv(t)
	tok := e.token(t, uuid.New(), "employer")
	for i := range 10 {
		if r := e.do(t, "POST", generateJobDesc, tok, jobDescBody()); r.Code != 200 {
			t.Fatalf("call %d: %d %v", i, r.Code, r.Body)
		}
	}
	r := e.do(t, "POST", generateJobDesc, tok, jobDescBody())
	want(t, r, 429, "RATE_LIMITED")
	if r.Header.Get("Retry-After") == "" {
		t.Fatal("no Retry-After")
	}
	if r := e.do(t, "POST", generateJobDesc, e.token(t, uuid.New(), "employer"), jobDescBody()); r.Code != 200 {
		t.Fatalf("another employer is limited separately: %d %v", r.Code, r.Body)
	}
}
