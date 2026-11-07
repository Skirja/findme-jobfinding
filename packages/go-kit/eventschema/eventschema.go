// Package eventschema validates FINDME contract JSON Schemas (JSON Schema
// 2020-12) and the CloudEvents that services produce and consume.
//
// Layout it expects under the contracts directory (TDD §9):
//
//	events/_envelope/cloudevent.v1.schema.json   CloudEvent envelope
//	events/<aggregate>/<action>.v<n>.schema.json the `data` of findme.<aggregate>.<action>.v<n>
//	websocket/v1/*.schema.json                   WebSocket frames
//
// Event contract tests (TDD §13) call RequireValidEvent on every event a
// service produces or consumes. CheckSchemas backs the CI meta-validation.
package eventschema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	// Draft2020 is the only JSON Schema dialect allowed in contracts.
	Draft2020 = "https://json-schema.org/draft/2020-12/schema"

	envelopeFile = "events/_envelope/cloudevent.v1.schema.json"
)

// typePattern splits a CloudEvent type findme.<aggregate>.<action>.v<n>.
var typePattern = regexp.MustCompile(`^findme\.([a-z][a-z_]*)\.([a-z][a-z_]*)\.(v[1-9][0-9]*)$`)

// Validator validates CloudEvents against the schemas of one contracts
// directory. It is safe for concurrent use and caches compiled schemas.
type Validator struct {
	dir string

	mu      sync.Mutex
	schemas map[string]*jsonschema.Schema
}

// New returns a Validator for the given contracts directory.
func New(contractsDir string) *Validator {
	return &Validator{dir: contractsDir, schemas: map[string]*jsonschema.Schema{}}
}

// FindContractsDir walks up from start to the repository root (the directory
// holding go.work) and returns its contracts/ directory.
func FindContractsDir(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			return filepath.Join(dir, "contracts"), nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("eventschema: go.work not found above " + start)
		}
		dir = parent
	}
}

// ValidateEvent checks a structured-mode CloudEvent: first the envelope, then
// its `data` against the schema selected by the event `type`.
func (v *Validator) ValidateEvent(raw []byte) error {
	if err := v.ValidateEnvelope(raw); err != nil {
		return err
	}

	var head struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return fmt.Errorf("eventschema: decode envelope: %w", err)
	}
	m := typePattern.FindStringSubmatch(head.Type)
	if m == nil {
		return fmt.Errorf("eventschema: type %q does not match findme.<aggregate>.<action>.v<n>", head.Type)
	}
	data, err := v.schema(fmt.Sprintf("events/%s/%s.%s.schema.json", m[1], m[2], m[3]))
	if err != nil {
		return err
	}
	dataInst, err := jsonschema.UnmarshalJSON(bytes.NewReader(head.Data))
	if err != nil {
		return fmt.Errorf("eventschema: decode data: %w", err)
	}
	if err := data.Validate(dataInst); err != nil {
		return fmt.Errorf("eventschema: data of %s: %w", head.Type, err)
	}
	return nil
}

// ValidateEnvelope checks only the CloudEvent envelope, for code that builds
// envelopes generically (go-kit/outbox) without a specific data schema.
func (v *Validator) ValidateEnvelope(raw []byte) error {
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("eventschema: event is not valid JSON: %w", err)
	}
	envelope, err := v.schema(envelopeFile)
	if err != nil {
		return err
	}
	if err := envelope.Validate(inst); err != nil {
		return fmt.Errorf("eventschema: envelope: %w", err)
	}
	return nil
}

// RequireValidEvent fails the test when raw is not a valid FINDME CloudEvent.
// The contracts directory is located from the working directory of the test.
func RequireValidEvent(t testing.TB, raw []byte) {
	t.Helper()
	dir, err := FindContractsDir(".")
	if err != nil {
		t.Fatal(err)
	}
	if err := New(dir).ValidateEvent(raw); err != nil {
		t.Fatal(err)
	}
}

// CheckSchemas meta-validates every *.schema.json under events/ and
// websocket/ of the contracts directory: each must declare JSON Schema
// 2020-12 and compile. It returns the checked paths (relative, slash form).
func CheckSchemas(contractsDir string) ([]string, error) {
	root, err := os.OpenRoot(contractsDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	var checked []string
	var problems []string
	for _, sub := range []string{"events", "websocket"} {
		err := fs.WalkDir(root.FS(), sub, func(rel string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(d.Name(), ".schema.json") {
				return nil
			}
			checked = append(checked, rel)
			if err := checkOne(root, contractsDir, rel); err != nil {
				problems = append(problems, fmt.Sprintf("%s: %v", rel, err))
			}
			return nil
		})
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return checked, err
		}
	}
	if len(problems) > 0 {
		return checked, errors.New("eventschema: invalid schemas:\n  " + strings.Join(problems, "\n  "))
	}
	return checked, nil
}

func checkOne(root *os.Root, contractsDir, rel string) error {
	raw, err := root.ReadFile(rel)
	if err != nil {
		return err
	}
	var head struct {
		Schema string `json:"$schema"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return fmt.Errorf("not valid JSON: %w", err)
	}
	if head.Schema != Draft2020 {
		return fmt.Errorf("$schema must be %q, got %q", Draft2020, head.Schema)
	}
	_, err = compile(filepath.Join(contractsDir, filepath.FromSlash(rel)), raw)
	return err
}

func (v *Validator) schema(rel string) (*jsonschema.Schema, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if s, ok := v.schemas[rel]; ok {
		return s, nil
	}
	raw, err := readContract(v.dir, rel)
	if err != nil {
		return nil, fmt.Errorf("eventschema: schema %s: %w", rel, err)
	}
	s, err := compile(filepath.Join(v.dir, filepath.FromSlash(rel)), raw)
	if err != nil {
		return nil, fmt.Errorf("eventschema: schema %s: %w", rel, err)
	}
	v.schemas[rel] = s
	return s, nil
}

// readContract reads a file of the contracts directory. os.Root keeps the
// read inside that directory whatever the relative path holds.
func readContract(contractsDir, rel string) ([]byte, error) {
	root, err := os.OpenRoot(contractsDir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.ReadFile(rel)
}

// compile compiles one schema document. The compiler validates the document
// against the 2020-12 meta-schema and asserts `format`.
func compile(path string, raw []byte) (*jsonschema.Schema, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	c.AssertFormat()
	if err := c.AddResource(abs, doc); err != nil {
		return nil, err
	}
	return c.Compile(abs)
}
