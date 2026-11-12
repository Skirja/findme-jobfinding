// Package llm is the LLM adapter of the AI service (ADR-0024 §1–§2): an
// OpenAI-compatible chat completions client, a deterministic stub provider,
// and a Generator that validates the JSON answer against the prompt's JSON
// Schema and its semantic Check (one retry) and caches valid answers by
// input hash.
package llm

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Provider completes one prompt and returns the raw answer content.
// retryNote, when not empty, tells the model why its previous answer was
// rejected.
type Provider interface {
	Complete(ctx context.Context, p domain.Prompt, retryNote string) (string, error)
}

// Cache stores valid answers by input hash (ephemeral, ADR-0011).
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}

// Generator runs prompts through a Provider with validation and caching.
type Generator struct {
	Provider Provider
	Cache    Cache
	// ID names the provider and model in the cache key.
	ID     string
	TTL    time.Duration
	Logger *slog.Logger

	mu      sync.Mutex
	schemas map[string]*jsonschema.Schema
}

// Generate returns the validated JSON answer of p: it matches the schema
// and passes p.Check. A provider error is returned as is; an answer that is
// still invalid after one retry is domain.ErrLLMFailed. Only valid answers
// are cached, and a cached value that is no longer valid is ignored. Cache
// failures only cost a provider call.
func (g *Generator) Generate(ctx context.Context, p domain.Prompt) (json.RawMessage, error) {
	schema, err := g.schema(p)
	if err != nil {
		return nil, err
	}
	key := g.key(p)
	if g.Cache != nil {
		if b, ok, err := g.Cache.Get(ctx, key); err != nil {
			g.log().WarnContext(ctx, "llm cache read failed", "error", err.Error())
		} else if ok && accept(schema, p, b) == nil {
			return b, nil
		}
	}
	note := ""
	for attempt := range 2 {
		out, err := g.Provider.Complete(ctx, p, note)
		if err != nil {
			return nil, err
		}
		raw := []byte(out)
		verr := accept(schema, p, raw)
		if verr == nil {
			var compact bytes.Buffer
			if err := json.Compact(&compact, raw); err == nil {
				raw = compact.Bytes()
			}
			if g.Cache != nil {
				if err := g.Cache.Set(ctx, key, raw, g.TTL); err != nil {
					g.log().WarnContext(ctx, "llm cache write failed", "error", err.Error())
				}
			}
			return raw, nil
		}
		g.log().WarnContext(ctx, "llm answer rejected", "prompt", p.Name, "attempt", attempt+1, "error", truncate(verr.Error(), 300))
		note = "Your previous answer was rejected: " + truncate(verr.Error(), 500) +
			". Answer again with only a JSON object that matches the schema and the instructions."
	}
	return nil, fmt.Errorf("%w: invalid answer to %s", domain.ErrLLMFailed, p.Name)
}

func (g *Generator) log() *slog.Logger {
	if g.Logger == nil {
		return slog.Default()
	}
	return g.Logger
}

// key is the input hash of a prompt (TDD §6.4).
func (g *Generator) key(p domain.Prompt) string {
	h := sha256.New()
	for _, part := range []string{g.ID, p.Name, string(p.Schema), p.System, p.User} {
		_, _ = fmt.Fprintf(h, "%d:%s|", len(part), part)
	}
	return "ai:llm:" + hex.EncodeToString(h.Sum(nil))
}

// schema compiles a prompt schema once.
func (g *Generator) schema(p domain.Prompt) (*jsonschema.Schema, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if s, ok := g.schemas[p.Name]; ok {
		return s, nil
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(p.Schema))
	if err != nil {
		return nil, fmt.Errorf("prompt %s schema: %w", p.Name, err)
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	url := "urn:findme:ai:prompt:" + p.Name
	if err := c.AddResource(url, doc); err != nil {
		return nil, err
	}
	s, err := c.Compile(url)
	if err != nil {
		return nil, fmt.Errorf("prompt %s schema: %w", p.Name, err)
	}
	if g.schemas == nil {
		g.schemas = map[string]*jsonschema.Schema{}
	}
	g.schemas[p.Name] = s
	return s, nil
}

// accept validates an answer against the prompt schema, then runs the
// prompt's semantic Check on a schema-valid answer.
func accept(s *jsonschema.Schema, p domain.Prompt, raw []byte) error {
	if err := validate(s, raw); err != nil {
		return err
	}
	if p.Check != nil {
		return p.Check(raw)
	}
	return nil
}

func validate(s *jsonschema.Schema, raw []byte) error {
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return errors.New("not valid JSON")
	}
	return s.Validate(inst)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
