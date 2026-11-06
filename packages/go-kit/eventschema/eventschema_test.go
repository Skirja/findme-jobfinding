package eventschema

import (
	"os"
	"path"
	"strings"
	"testing"
)

const sampleDataSchema = `{
	"$schema": "https://json-schema.org/draft/2020-12/schema",
	"type": "object",
	"required": ["sample_id"],
	"properties": { "sample_id": { "type": "string", "format": "uuid" } },
	"additionalProperties": false
}`

const validEvent = `{
	"specversion": "1.0",
	"id": "0192a3b4-c5d6-7e8f-9123-456789abcdef",
	"source": "findme/job",
	"type": "findme.sample.created.v1",
	"time": "2026-07-24T10:00:00Z",
	"datacontenttype": "application/json",
	"data": { "sample_id": "0192a3b4-c5d6-7e8f-9123-456789abcdef" }
}`

// fixtureContracts builds a contracts directory holding the real envelope
// schema from this repository and a sample data schema.
func fixtureContracts(t *testing.T) string {
	t.Helper()
	repo, err := FindContractsDir(".")
	if err != nil {
		t.Fatal(err)
	}
	envelope, err := readContract(repo, envelopeFile)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, dir, envelopeFile, string(envelope))
	write(t, dir, "events/sample/created.v1.schema.json", sampleDataSchema)
	return dir
}

// write creates dir/rel (slash-separated) with its parent directories.
func write(t *testing.T, dir, rel, content string) {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	if err := root.MkdirAll(path.Dir(rel), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile(rel, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestValidateEvent(t *testing.T) {
	v := New(fixtureContracts(t))

	tests := []struct {
		name    string
		event   string
		wantErr string
	}{
		{name: "valid event", event: validEvent},
		{
			name:    "missing id",
			event:   strings.Replace(validEvent, `"id": "0192a3b4-c5d6-7e8f-9123-456789abcdef",`, "", 1),
			wantErr: "envelope",
		},
		{
			name:    "id is not a UUIDv7",
			event:   strings.Replace(validEvent, `"id": "0192a3b4-c5d6-7e8f`, `"id": "0192a3b4-c5d6-4e8f`, 1),
			wantErr: "envelope",
		},
		{
			name:    "type does not follow the subject pattern",
			event:   strings.Replace(validEvent, "findme.sample.created.v1", "sample.created", 1),
			wantErr: "envelope",
		},
		{
			name:    "unknown source",
			event:   strings.Replace(validEvent, "findme/job", "findme/web", 1),
			wantErr: "envelope",
		},
		{
			name:    "unknown envelope attribute",
			event:   strings.Replace(validEvent, `"specversion"`, `"extra": 1, "specversion"`, 1),
			wantErr: "envelope",
		},
		{
			name:    "data does not match its schema",
			event:   strings.Replace(validEvent, `"sample_id": "0192a3b4-c5d6-7e8f-9123-456789abcdef"`, `"sample_id": "nope"`, 1),
			wantErr: "data of findme.sample.created.v1",
		},
		{
			name:    "no schema for the event type",
			event:   strings.Replace(validEvent, "findme.sample.created.v1", "findme.sample.deleted.v1", 1),
			wantErr: "events/sample/deleted.v1.schema.json",
		},
		{name: "not JSON", event: "{", wantErr: "not valid JSON"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := v.ValidateEvent([]byte(tc.event))
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("want valid, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("want error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestCheckSchemas_RepositoryContracts(t *testing.T) {
	dir, err := FindContractsDir(".")
	if err != nil {
		t.Fatal(err)
	}
	checked, err := CheckSchemas(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		envelopeFile,
		"websocket/v1/client-frame.schema.json",
		"websocket/v1/server-frame.schema.json",
	} {
		found := false
		for _, got := range checked {
			found = found || got == want
		}
		if !found {
			t.Errorf("%s was not checked; checked %v", want, checked)
		}
	}
}

func TestCheckSchemas_RejectsInvalidSchemas(t *testing.T) {
	tests := []struct {
		name    string
		schema  string
		wantErr string
	}{
		{
			name:    "older draft",
			schema:  `{"$schema": "http://json-schema.org/draft-07/schema#", "type": "object"}`,
			wantErr: "$schema must be",
		},
		{
			name:    "missing $schema",
			schema:  `{"type": "object"}`,
			wantErr: "$schema must be",
		},
		{
			name:    "fails the meta-schema",
			schema:  `{"$schema": "https://json-schema.org/draft/2020-12/schema", "type": 5}`,
			wantErr: "bad.schema.json",
		},
		{name: "not JSON", schema: `{`, wantErr: "not valid JSON"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, "websocket/v1/bad.schema.json", tc.schema)
			_, err := CheckSchemas(dir)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("want error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}
