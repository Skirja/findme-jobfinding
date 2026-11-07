package config

import (
	"strings"
	"testing"
	"time"
)

type nested struct {
	Port int `env:"T_PORT" default:"8001"`
}

type sample struct {
	nested
	DB      string        `env:"T_DB" required:"true"`
	Debug   bool          `env:"T_DEBUG"`
	Timeout time.Duration `env:"T_TIMEOUT" default:"2s"`
	List    []string      `env:"T_LIST"`
	Size    int64         `env:"T_SIZE"`
	skipped string
}

func env(m map[string]string) LookupFunc {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

func TestLoadFrom_ValuesAndDefaults(t *testing.T) {
	var c sample
	err := LoadFrom(env(map[string]string{
		"T_DB": "postgres://x", "T_DEBUG": "true", "T_LIST": " a, b ,,c ", "T_SIZE": "42",
	}), &c)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.DB != "postgres://x" || !c.Debug || c.Port != 8001 || c.Timeout != 2*time.Second || c.Size != 42 {
		t.Fatalf("unexpected config: %+v", c)
	}
	if strings.Join(c.List, "|") != "a|b|c" {
		t.Fatalf("list = %v", c.List)
	}
	if c.skipped != "" {
		t.Fatal("unexported field must not be set")
	}
}

func TestLoadFrom_AggregatesErrors(t *testing.T) {
	var c sample
	err := LoadFrom(env(map[string]string{
		"T_PORT": "abc", "T_DEBUG": "maybe", "T_TIMEOUT": "soon",
	}), &c)
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"T_DB is required", "T_PORT: must be an integer", "T_DEBUG: must be true or false", "T_TIMEOUT: must be a duration"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q does not mention %q", err, want)
		}
	}
}

func TestLoadFrom_BlankCountsAsMissing(t *testing.T) {
	var c sample
	if err := LoadFrom(env(map[string]string{"T_DB": "   "}), &c); err == nil || !strings.Contains(err.Error(), "T_DB is required") {
		t.Fatalf("blank required value must fail, got %v", err)
	}
}

func TestLoadFrom_RejectsNonPointer(t *testing.T) {
	if err := LoadFrom(env(nil), sample{}); err == nil {
		t.Fatal("expected error for non-pointer destination")
	}
}

func TestLoadFrom_ValueNeverInError(t *testing.T) {
	var c sample
	err := LoadFrom(env(map[string]string{"T_DB": "x", "T_SIZE": "s3cr3t-value"}), &c)
	if err == nil || strings.Contains(err.Error(), "s3cr3t-value") {
		t.Fatalf("error must not echo the raw value: %v", err)
	}
}

func TestParseCallerTokens(t *testing.T) {
	m, err := ParseCallerTokens([]string{"job:tok1", " ai : tok2 "})
	if err != nil || m["tok1"] != "job" || m["tok2"] != "ai" {
		t.Fatalf("got %v, %v", m, err)
	}
	for _, bad := range [][]string{{"job"}, {":tok"}, {"job:"}, {"job:t", "ai:t"}} {
		if _, err := ParseCallerTokens(bad); err == nil {
			t.Fatalf("expected error for %v", bad)
		}
	}
}
