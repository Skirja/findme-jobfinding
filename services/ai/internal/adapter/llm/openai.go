package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// maxAnswerBytes caps the provider answer body (ADR-0024 §1).
const maxAnswerBytes = 1 << 20

// OpenAI is a client of an OpenAI-compatible chat completions endpoint
// (OpenAI, Gemini's OpenAI endpoint, Ollama). Each attempt has its own
// timeout; a timed-out attempt is not retried (domain.ErrLLMUnavailable).
// Network errors, 429 and 5xx are retried up to Attempts with Backoff, then
// are domain.ErrLLMUnavailable; any other non-2xx is domain.ErrLLMFailed.
type OpenAI struct {
	BaseURL   string
	APIKey    string
	Model     string
	Timeout   time.Duration
	MaxTokens int
	Attempts  int
	Backoff   []time.Duration
	HTTP      *http.Client
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type jsonSchemaFormat struct {
	Name   string          `json:"name"`
	Strict bool            `json:"strict"`
	Schema json.RawMessage `json:"schema"`
}

type responseFormat struct {
	Type       string           `json:"type"`
	JSONSchema jsonSchemaFormat `json:"json_schema"`
}

type chatRequest struct {
	Model          string         `json:"model"`
	Messages       []chatMessage  `json:"messages"`
	Temperature    float64        `json:"temperature"`
	MaxTokens      int            `json:"max_tokens,omitempty"`
	ResponseFormat responseFormat `json:"response_format"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// errRetryable marks an attempt that may be retried.
var errRetryable = errors.New("retryable")

// Complete implements Provider.
func (c *OpenAI) Complete(ctx context.Context, p domain.Prompt, retryNote string) (string, error) {
	user := p.User
	if retryNote != "" {
		user += "\n\n" + retryNote
	}
	body, err := json.Marshal(chatRequest{
		Model: c.Model,
		Messages: []chatMessage{
			{Role: "system", Content: p.System},
			{Role: "user", Content: user},
		},
		Temperature: 0.2,
		MaxTokens:   c.MaxTokens,
		ResponseFormat: responseFormat{
			Type:       "json_schema",
			JSONSchema: jsonSchemaFormat{Name: p.Name, Strict: true, Schema: p.Schema},
		},
	})
	if err != nil {
		return "", err
	}
	attempts := max(c.Attempts, 1)
	var last error
	for i := range attempts {
		if i > 0 {
			wait := time.Second
			if len(c.Backoff) > 0 {
				wait = c.Backoff[min(i-1, len(c.Backoff)-1)]
			}
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(wait):
			}
		}
		out, err := c.attempt(ctx, body)
		if err == nil {
			return out, nil
		}
		if !errors.Is(err, errRetryable) {
			return "", err
		}
		last = err
	}
	return "", fmt.Errorf("%w: %w", domain.ErrLLMUnavailable, last)
}

func (c *OpenAI) attempt(ctx context.Context, body []byte) (string, error) {
	actx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	url := strings.TrimRight(c.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(actx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("%w: %w", domain.ErrLLMFailed, err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	res, err := hc.Do(req)
	if err != nil {
		switch {
		case ctx.Err() != nil:
			return "", ctx.Err()
		case errors.Is(actx.Err(), context.DeadlineExceeded):
			return "", fmt.Errorf("%w: timeout after %s", domain.ErrLLMUnavailable, c.Timeout)
		}
		return "", fmt.Errorf("%w: %w", errRetryable, err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxAnswerBytes+1))
	if err != nil {
		if ctx.Err() == nil && errors.Is(actx.Err(), context.DeadlineExceeded) {
			return "", fmt.Errorf("%w: timeout after %s", domain.ErrLLMUnavailable, c.Timeout)
		}
		return "", fmt.Errorf("%w: %w", errRetryable, err)
	}
	switch {
	case res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500:
		return "", fmt.Errorf("%w: status %d", errRetryable, res.StatusCode)
	case res.StatusCode < 200 || res.StatusCode > 299:
		return "", fmt.Errorf("%w: status %d", domain.ErrLLMFailed, res.StatusCode)
	case len(raw) > maxAnswerBytes:
		return "", fmt.Errorf("%w: answer larger than %d bytes", domain.ErrLLMFailed, maxAnswerBytes)
	}
	var cr chatResponse
	if err := json.Unmarshal(raw, &cr); err != nil || len(cr.Choices) == 0 {
		return "", fmt.Errorf("%w: malformed completion", domain.ErrLLMFailed)
	}
	return stripFence(cr.Choices[0].Message.Content), nil
}

// stripFence removes a Markdown code fence some providers wrap JSON in.
func stripFence(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimPrefix(s, "json")
	s = strings.TrimSuffix(strings.TrimSpace(s), "```")
	return strings.TrimSpace(s)
}
