// Package service is the shared entrypoint of the FINDME service template
// (TDD §3.1, §8): it dispatches the subcommands serve, migrate up|down|reset|status,
// seed and healthcheck, so every cmd/<svc>/main.go only wires its own
// adapters. Migrations never run on startup.
package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"path"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib" // database/sql driver "pgx" for goose
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/database"
)

// App describes one service.
type App struct {
	// Name is the service name, e.g. "auth".
	Name string
	// Schema is the Postgres schema the service owns, e.g. "user_profile".
	Schema string
	// Migrations holds the goose *.sql files at its root.
	Migrations fs.FS
	// Seeds holds the *.sql seed files at its root.
	Seeds fs.FS
	// DatabaseURL returns the DSN of role findme_<svc>.
	DatabaseURL func() (string, error)
	// HTTPPort returns the HTTP port, used by healthcheck.
	HTTPPort func() (int, error)
	// Serve runs the service until ctx is canceled.
	Serve func(ctx context.Context) error
	// Commands are extra service-specific subcommands, keyed by name; each
	// gets the arguments after its name (for example Auth's
	// `admin create`). Optional.
	Commands map[string]func(ctx context.Context, args []string) error
	// Out receives command output (default os.Stdout).
	Out io.Writer
}

const usage = "usage: %s serve | migrate up|down|reset|status | seed | healthcheck | <service command>\n"

// Main runs the subcommand in args and returns the process exit code.
func (a App) Main(args []string) int {
	if a.Out == nil {
		a.Out = os.Stdout
	}
	LoadDotEnv()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	var err error
	switch cmd {
	case "serve":
		err = a.Serve(ctx)
	case "migrate":
		sub := ""
		if len(args) > 1 {
			sub = args[1]
		}
		err = a.migrate(ctx, sub, args[min(len(args), 2):])
	case "seed":
		err = a.seed(ctx)
	case "healthcheck":
		err = a.healthcheck(ctx)
	default:
		run, ok := a.Commands[cmd]
		if !ok {
			_, _ = fmt.Fprintf(os.Stderr, usage, a.Name)
			return 2
		}
		err = run(ctx, args[1:])
	}
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "%s %s: %v\n", a.Name, cmd, err)
		return 1
	}
	return 0
}

// ErrUsage reports an unknown migrate subcommand.
var ErrUsage = errors.New("migrate needs up, down, reset or status")

// ErrResetNotConfirmed reports a `migrate reset` without `--confirm=<schema>` naming the
// service's own schema. Reset runs every Down section and wipes the schema, so the operator
// must name what is destroyed (dev and CI only, ADR-0033).
var ErrResetNotConfirmed = errors.New("migrate reset drops every table of the schema; confirm with --confirm=<schema>")

func (a App) migrate(ctx context.Context, sub string, flags []string) error {
	if !slices.Contains([]string{"up", "down", "reset", "status"}, sub) {
		return ErrUsage
	}
	if sub == "reset" && (a.Schema == "" || !slices.Equal(flags, []string{"--confirm=" + a.Schema})) {
		return ErrResetNotConfirmed
	}
	dsn, err := a.DatabaseURL()
	if err != nil {
		return err
	}
	return Migrate(ctx, dsn, a.Schema, a.Migrations, sub, a.Out)
}

// Migrate runs goose against schema with the version table
// <schema>.goose_db_version (ERD §16).
func Migrate(ctx context.Context, dsn, schema string, migrations fs.FS, sub string, out io.Writer) error {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	store, err := database.NewStore(database.DialectPostgres, schema+".goose_db_version")
	if err != nil {
		return err
	}
	p, err := goose.NewProvider(database.DialectCustom, db, migrations, goose.WithStore(store))
	if err != nil {
		return fmt.Errorf("goose: %w", err)
	}
	switch sub {
	case "up":
		res, err := p.Up(ctx)
		for _, r := range res {
			_, _ = fmt.Fprintf(out, "up %s (%s)\n", r.Source.Path, r.Duration.Round(time.Millisecond))
		}
		return err
	case "reset":
		// Every Down section, newest first, back to an empty schema (ADR-0033: the
		// migrations down-then-up check of TODO Q1). Development and CI only.
		res, err := p.DownTo(ctx, 0)
		for _, r := range res {
			_, _ = fmt.Fprintf(out, "down %s\n", r.Source.Path)
		}
		return err
	case "down":
		r, err := p.Down(ctx)
		if r != nil {
			_, _ = fmt.Fprintf(out, "down %s\n", r.Source.Path)
		}
		if errors.Is(err, goose.ErrNoNextVersion) {
			_, _ = fmt.Fprintln(out, "nothing to roll back")
			return nil
		}
		return err
	default:
		st, err := p.Status(ctx)
		for _, s := range st {
			applied := "pending"
			if s.State == goose.StateApplied {
				applied = "applied " + s.AppliedAt.UTC().Format(time.RFC3339)
			}
			_, _ = fmt.Fprintf(out, "%-60s %s\n", s.Source.Path, applied)
		}
		return err
	}
}

func (a App) seed(ctx context.Context) error {
	dsn, err := a.DatabaseURL()
	if err != nil {
		return err
	}
	return Seed(ctx, dsn, a.Seeds, a.Out)
}

// compareSeedNames orders seed files by slice: the letter prefix, then the
// slice number as a number, so S2 runs before S10 (a later slice builds on
// the rows of an earlier one).
func compareSeedNames(a, b string) int {
	pa, na, ra := splitSeedName(a)
	pb, nb, rb := splitSeedName(b)
	if c := strings.Compare(pa, pb); c != 0 {
		return c
	}
	if na != nb {
		return na - nb
	}
	return strings.Compare(ra, rb)
}

// splitSeedName splits "S10.sql" into "S", 10 and ".sql"; a name without
// a number has number -1.
func splitSeedName(name string) (string, int, string) {
	i := strings.IndexFunc(name, func(r rune) bool { return r >= '0' && r <= '9' })
	if i < 0 {
		return name, -1, ""
	}
	j := i
	n := 0
	for j < len(name) && name[j] >= '0' && name[j] <= '9' {
		n = n*10 + int(name[j]-'0')
		j++
	}
	return name[:i], n, name[j:]
}

// Seed runs every *.sql file of seeds in slice order (compareSeedNames)
// inside one transaction. Seed files must be idempotent (ON CONFLICT DO
// NOTHING).
func Seed(ctx context.Context, dsn string, seeds fs.FS, out io.Writer) error {
	files, err := fs.Glob(seeds, "*.sql")
	if err != nil {
		return err
	}
	slices.SortFunc(files, compareSeedNames)
	if len(files) == 0 {
		_, _ = fmt.Fprintln(out, "no seed files")
		return nil
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close(ctx) }()
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, f := range files {
		body, err := fs.ReadFile(seeds, f)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(body)); err != nil {
			return fmt.Errorf("seed %s: %w", path.Base(f), err)
		}
		_, _ = fmt.Fprintf(out, "seeded %s\n", f)
	}
	return tx.Commit(ctx)
}

func (a App) healthcheck(ctx context.Context) error {
	port, err := a.HTTPPort()
	if err != nil {
		return err
	}
	return Healthcheck(ctx, port)
}

// Healthcheck calls GET /healthz on the local port; used as the
// distroless image HEALTHCHECK, which has no shell or curl.
func Healthcheck(ctx context.Context, port int) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:"+strconv.Itoa(port)+"/healthz", nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz returned %d", resp.StatusCode)
	}
	return nil
}
