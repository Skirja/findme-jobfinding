//go:build integration

// Package servicetest holds integration checks shared by every service that
// need both the service template and the test containers (the service
// package's own tests import testkit, so testkit cannot import service).
package servicetest

import (
	"bytes"
	"context"
	"io/fs"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
)

// MigrationRoundTrip checks the migrations and seeds of one service on an
// empty Postgres 18 with the FINDME roles (TODO Q1, ADR-0033):
//
//  1. `migrate up` applies every migration and the seeds run twice (they
//     are idempotent);
//  2. `migrate reset` runs every Down section, newest first, and leaves
//     only the goose version table in the schema: no table, view,
//     sequence, type or function of the service survives;
//  3. `migrate up` and the seeds succeed again on the emptied schema, and
//     the schema holds the same relations as after the first run.
func MigrationRoundTrip(t *testing.T, svc, schema string, migrations, seeds fs.FS) {
	t.Helper()
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(svc)
	ctx := context.Background()
	var out bytes.Buffer
	step := func(name string, run func() error) {
		t.Helper()
		if err := run(); err != nil {
			t.Fatalf("%s: %s: %v\n%s", svc, name, err, out.String())
		}
	}
	migrate := func(sub string) func() error {
		return func() error { return service.Migrate(ctx, dsn, schema, migrations, sub, &out) }
	}
	seed := func() error { return service.Seed(ctx, dsn, seeds, &out) }

	step("migrate up", migrate("up"))
	step("seed", seed)
	step("seed again", seed)
	first := objects(t, dsn, schema)
	if len(first) == 0 {
		t.Fatalf("%s: migrate up created nothing in schema %s", svc, schema)
	}

	step("migrate reset", migrate("reset"))
	if left := objects(t, dsn, schema); len(left) != 0 {
		t.Fatalf("%s: the Down sections left %v in schema %s", svc, left, schema)
	}

	step("migrate up after reset", migrate("up"))
	step("seed after reset", seed)
	if again := objects(t, dsn, schema); !slices.Equal(first, again) {
		t.Fatalf("%s: schema after down and up differs:\nfirst %v\nagain %v", svc, first, again)
	}
}

// objects lists the schema's relations, user types and functions, except the
// goose version table and its sequence, as sorted "kind name" strings.
func objects(t *testing.T, dsn, schema string) []string {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	rows, err := conn.Query(ctx, `
SELECT 'relation ' || c.relkind::text || ' ' || c.relname::text
FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE n.nspname = $1 AND c.relname NOT LIKE 'goose_db_version%'
UNION ALL
SELECT 'type ' || t.typtype::text || ' ' || t.typname::text
FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace
WHERE n.nspname = $1 AND t.typtype IN ('e', 'd', 'r', 'm')
UNION ALL
SELECT 'function ' || p.proname::text
FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
WHERE n.nspname = $1
ORDER BY 1`, schema)
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return names
}
