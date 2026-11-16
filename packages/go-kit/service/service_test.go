package service

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestMain_UnknownCommandAndMigrateUsage(t *testing.T) {
	a := App{Name: "auth", Out: io.Discard, DatabaseURL: func() (string, error) { return "", errors.New("unused") }}
	if code := a.Main([]string{"bogus"}); code != 2 {
		t.Fatalf("unknown subcommand exit = %d, want 2", code)
	}
	if code := a.Main([]string{"migrate", "sideways"}); code != 1 {
		t.Fatalf("bad migrate subcommand exit = %d, want 1", code)
	}
	if code := a.Main([]string{"migrate", "up"}); code != 1 {
		t.Fatalf("config error must exit 1, got %d", code)
	}
}

// TC-Q1-MIGRATIONS: `migrate reset` wipes the schema, so it refuses to run (before it opens
// the database) unless --confirm names the service's own schema (ADR-0033).
func TestMain_MigrateResetNeedsSchemaConfirmation(t *testing.T) {
	dbOpened := false
	a := App{Name: "user", Schema: "user_profile", Out: io.Discard, DatabaseURL: func() (string, error) {
		dbOpened = true
		return "", errors.New("unused")
	}}
	for _, args := range [][]string{
		{"migrate", "reset"},
		{"migrate", "reset", "--confirm=user"},
		{"migrate", "reset", "--confirm=user_profile", "--confirm=user_profile"},
		{"migrate", "reset", "--confirm", "user_profile"},
	} {
		if err := a.migrate(context.Background(), args[1], args[2:]); !errors.Is(err, ErrResetNotConfirmed) {
			t.Fatalf("%v: err = %v, want ErrResetNotConfirmed", args, err)
		}
		if code := a.Main(args); code != 1 {
			t.Fatalf("%v: exit = %d, want 1", args, code)
		}
	}
	if dbOpened {
		t.Fatal("an unconfirmed reset must not reach the database")
	}
	if code := a.Main([]string{"migrate", "reset", "--confirm=user_profile"}); code != 1 || !dbOpened {
		t.Fatalf("a confirmed reset must reach the database config: code=%d opened=%v", code, dbOpened)
	}
	if err := (App{Name: "x", Out: io.Discard}).migrate(context.Background(), "reset", []string{"--confirm="}); !errors.Is(err, ErrResetNotConfirmed) {
		t.Fatalf("an app without a schema must refuse reset, err = %v", err)
	}
}

func TestMain_ExtraCommands(t *testing.T) {
	var got []string
	a := App{Name: "auth", Out: io.Discard, Commands: map[string]func(context.Context, []string) error{
		"admin": func(_ context.Context, args []string) error { got = args; return nil },
		"fail":  func(context.Context, []string) error { return errors.New("boom") },
	}}
	if code := a.Main([]string{"admin", "create", "--email", "x"}); code != 0 || strings.Join(got, " ") != "create --email x" {
		t.Fatalf("code=%d args=%v", code, got)
	}
	if code := a.Main([]string{"fail"}); code != 1 {
		t.Fatalf("failing command exit = %d", code)
	}
	if code := a.Main([]string{"nope"}); code != 2 {
		t.Fatalf("unknown command exit = %d", code)
	}
}

func TestMain_ServeDefaultAndError(t *testing.T) {
	served := false
	a := App{Name: "x", Out: io.Discard, Serve: func(context.Context) error { served = true; return nil }}
	if code := a.Main(nil); code != 0 || !served {
		t.Fatalf("no args must serve: code=%d served=%v", code, served)
	}
	a.Serve = func(context.Context) error { return errors.New("boom") }
	if code := a.Main([]string{"serve"}); code != 1 {
		t.Fatalf("serve error exit = %d", code)
	}
}

func TestHealthcheck(t *testing.T) {
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(status)
	}))
	defer srv.Close()
	_, portStr, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	port, _ := strconv.Atoi(portStr)
	a := App{Name: "x", Out: io.Discard, HTTPPort: func() (int, error) { return port, nil }}
	if code := a.Main([]string{"healthcheck"}); code != 0 {
		t.Fatalf("healthy exit = %d", code)
	}
	status = http.StatusServiceUnavailable
	if code := a.Main([]string{"healthcheck"}); code != 1 {
		t.Fatalf("unhealthy exit = %d", code)
	}
}

func TestSeed_NoFiles(t *testing.T) {
	if err := Seed(t.Context(), "postgres://invalid", fstest.MapFS{}, io.Discard); err != nil {
		t.Fatalf("an empty seed set must not connect: %v", err)
	}
}

func TestApplyDotEnv(t *testing.T) {
	t.Setenv("FINDME_TEST_KEEP", "from-env")
	input := strings.Join([]string{
		"# comment", "", "FINDME_TEST_A=1", `FINDME_TEST_B="quoted value"`, "export FINDME_TEST_C='single'",
		"FINDME_TEST_KEEP=from-file", "not a pair",
	}, "\n")
	applyDotEnv(bufio.NewScanner(strings.NewReader(input)))
	t.Cleanup(func() {
		for _, k := range []string{"FINDME_TEST_A", "FINDME_TEST_B", "FINDME_TEST_C"} {
			_ = os.Unsetenv(k)
		}
	})
	want := map[string]string{"FINDME_TEST_A": "1", "FINDME_TEST_B": "quoted value", "FINDME_TEST_C": "single", "FINDME_TEST_KEEP": "from-env"}
	for k, v := range want {
		if got := os.Getenv(k); got != v {
			t.Fatalf("%s = %q, want %q", k, got, v)
		}
	}
}

func TestGroup_StopsAllOnFirstError(t *testing.T) {
	g := NewGroup(t.Context())
	stopped := make(chan struct{})
	g.Go(func(ctx context.Context) error { <-ctx.Done(); close(stopped); return nil })
	g.Go(func(context.Context) error { return errors.New("port in use") })
	if err := g.Wait(); err == nil || err.Error() != "port in use" {
		t.Fatalf("Wait = %v", err)
	}
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("other components must stop")
	}
}

func TestHTTP_ShutsDownOnCancel(t *testing.T) {
	var lc net.ListenConfig
	l, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	_ = l.Close()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- HTTP(port, http.NotFoundHandler(), slog.New(slog.NewJSONHandler(io.Discard, nil)))(ctx)
	}()
	time.Sleep(100 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("graceful shutdown returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop")
	}
}

// Seed files run in slice order: S2 before S10.
func TestCompareSeedNames(t *testing.T) {
	files := []string{"S10.sql", "S2.sql", "S9.sql", "F3.sql", "S1.sql", "S10b.sql"}
	slices.SortFunc(files, compareSeedNames)
	want := []string{"F3.sql", "S1.sql", "S2.sql", "S9.sql", "S10.sql", "S10b.sql"}
	if !slices.Equal(files, want) {
		t.Fatalf("order = %v, want %v", files, want)
	}
}
