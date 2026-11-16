//go:build integration

package service

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
)

var migrations = fstest.MapFS{
	"20261107000001_widgets.sql": {Data: []byte(`-- +goose Up
CREATE TABLE widgets (id int PRIMARY KEY, name text NOT NULL);
-- +goose Down
DROP TABLE widgets;
`)},
}

var seeds = fstest.MapFS{
	"s1.sql": {Data: []byte(`INSERT INTO widgets VALUES (1, 'a') ON CONFLICT DO NOTHING;`)},
	"s2.sql": {Data: []byte(`INSERT INTO widgets VALUES (2, 'b') ON CONFLICT DO NOTHING;`)},
}

func TestMigrateAndSeed(t *testing.T) {
	pg := testkit.StartPostgres(t)
	ctx := context.Background()
	dsn := pg.ServiceURL("job")
	var out bytes.Buffer

	for _, step := range []string{"up", "status", "down", "up"} {
		if err := Migrate(ctx, dsn, "job", migrations, step, &out); err != nil {
			t.Fatalf("migrate %s: %v\n%s", step, err, out.String())
		}
	}
	if !strings.Contains(out.String(), "applied") {
		t.Fatalf("status output: %s", out.String())
	}
	// Seeding twice is idempotent.
	for range 2 {
		if err := Seed(ctx, dsn, seeds, &out); err != nil {
			t.Fatal(err)
		}
	}

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	var n int
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM job.widgets").Scan(&n); err != nil || n != 2 {
		t.Fatalf("widgets = %d, %v", n, err)
	}
	// The version table lives in the service schema, not in public.
	var table string
	if err := conn.QueryRow(ctx, "SELECT to_regclass('job.goose_db_version')::text").Scan(&table); err != nil || table == "" {
		t.Fatalf("goose_db_version must be in schema job: %q %v", table, err)
	}

	// A failing seed rolls back the whole batch.
	bad := fstest.MapFS{
		"a.sql": {Data: []byte(`INSERT INTO widgets VALUES (3, 'c');`)},
		"b.sql": {Data: []byte(`INSERT INTO widgets VALUES (3, 'dup');`)},
	}
	if err := Seed(ctx, dsn, bad, &out); err == nil {
		t.Fatal("duplicate key must fail")
	}
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM job.widgets").Scan(&n); err != nil || n != 2 {
		t.Fatalf("failed seed must roll back, widgets = %d", n)
	}
}

// TC-Q1-MIGRATIONS: `migrate reset` runs every Down section back to an empty schema and a
// later `migrate up` applies everything again (ADR-0033).
func TestMigrateReset(t *testing.T) {
	pg := testkit.StartPostgres(t)
	ctx := context.Background()
	dsn := pg.ServiceURL("job")
	var out bytes.Buffer
	for _, step := range []string{"up", "reset", "reset", "up"} {
		if err := Migrate(ctx, dsn, "job", migrations, step, &out); err != nil {
			t.Fatalf("migrate %s: %v\n%s", step, err, out.String())
		}
	}
	if !strings.Contains(out.String(), "down 20261107000001_widgets.sql") {
		t.Fatalf("reset output: %s", out.String())
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	if err := Migrate(ctx, dsn, "job", migrations, "reset", &out); err != nil {
		t.Fatal(err)
	}
	var table *string
	if err := conn.QueryRow(ctx, "SELECT to_regclass('job.widgets')::text").Scan(&table); err != nil || table != nil {
		t.Fatalf("job.widgets after reset = %v, %v", table, err)
	}
}
