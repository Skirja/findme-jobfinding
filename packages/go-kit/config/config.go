// Package config loads service configuration from environment variables
// only, validates it at startup and fails fast (TDD §17).
//
// Fields are bound with struct tags:
//
//	Port     int           `env:"FINDME_AUTH_HTTP_PORT" default:"8001"`
//	DBURL    string        `env:"FINDME_AUTH_DATABASE_URL" required:"true"`
//	Timeout  time.Duration `env:"FINDME_AUTH_TIMEOUT" default:"2s"`
//	Callers  []string      `env:"FINDME_AUTH_GRPC_CALLER_TOKENS"` // comma separated
//
// Nested structs without an env tag are walked recursively, so a service
// config can embed Common.
package config

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// LookupFunc returns the value of an environment variable.
type LookupFunc func(key string) (string, bool)

// Load fills dst (a pointer to a struct) from the process environment.
func Load(dst any) error { return LoadFrom(os.LookupEnv, dst) }

// LoadFrom fills dst using lookup. Every problem is collected and returned
// together, so one restart shows the full list.
func LoadFrom(lookup LookupFunc, dst any) error {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return errors.New("config: destination must be a pointer to a struct")
	}
	var errs []error
	walk(lookup, v.Elem(), &errs)
	return errors.Join(errs...)
}

// MustLoad calls Load and exits with status 1 on any error. Values are never
// printed, only variable names.
func MustLoad(dst any) {
	if err := Load(dst); err != nil {
		fmt.Fprintf(os.Stderr, "invalid configuration:\n%v\n", err)
		os.Exit(1)
	}
}

func walk(lookup LookupFunc, v reflect.Value, errs *[]error) {
	t := v.Type()
	for i := range t.NumField() {
		f := t.Field(i)
		fv := v.Field(i)
		if !f.IsExported() && !f.Anonymous {
			continue
		}
		key, ok := f.Tag.Lookup("env")
		if !ok {
			if fv.Kind() == reflect.Struct {
				walk(lookup, fv, errs)
			}
			continue
		}
		raw, present := lookup(key)
		raw = strings.TrimSpace(raw)
		if !present || raw == "" {
			if def, hasDef := f.Tag.Lookup("default"); hasDef {
				raw, present = def, true
			}
		}
		if !present || raw == "" {
			if f.Tag.Get("required") == "true" {
				*errs = append(*errs, fmt.Errorf("%s is required", key))
			}
			continue
		}
		if err := set(fv, raw); err != nil {
			*errs = append(*errs, fmt.Errorf("%s: %w", key, err))
		}
	}
}

var durationType = reflect.TypeFor[time.Duration]()

func set(fv reflect.Value, raw string) error {
	if fv.Type() == durationType {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return errors.New("must be a duration such as 2s or 5m")
		}
		fv.SetInt(int64(d))
		return nil
	}
	switch fv.Kind() {
	case reflect.String:
		fv.SetString(raw)
	case reflect.Int, reflect.Int64:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return errors.New("must be an integer")
		}
		fv.SetInt(n)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return errors.New("must be true or false")
		}
		fv.SetBool(b)
	case reflect.Slice:
		if fv.Type().Elem().Kind() != reflect.String {
			return errors.New("unsupported slice type")
		}
		var out []string
		for p := range strings.SplitSeq(raw, ",") {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		fv.Set(reflect.ValueOf(out))
	default:
		return fmt.Errorf("unsupported field type %s", fv.Type())
	}
	return nil
}

// ParseCallerTokens parses "caller:token,caller2:token2" into a map of
// token → caller name, as used by FINDME_<SVC>_GRPC_CALLER_TOKENS.
func ParseCallerTokens(entries []string) (map[string]string, error) {
	out := make(map[string]string, len(entries))
	for _, e := range entries {
		name, tok, ok := strings.Cut(e, ":")
		name, tok = strings.TrimSpace(name), strings.TrimSpace(tok)
		if !ok || name == "" || tok == "" {
			return nil, errors.New("caller tokens must be caller:token pairs")
		}
		if _, dup := out[tok]; dup {
			return nil, fmt.Errorf("caller %s reuses another caller's token", name)
		}
		out[tok] = name
	}
	return out, nil
}
