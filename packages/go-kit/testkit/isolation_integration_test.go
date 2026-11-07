//go:build integration

package testkit

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

// TestSchemaIsolation proves that each service role can use only its own
// schema (ADR-0008, ERD §16): for every pair A ≠ B, role A cannot read,
// write or create objects in schema B, while it can in its own schema.
func TestSchemaIsolation(t *testing.T) {
	pg := StartPostgres(t)
	ctx := context.Background()

	// Each service creates a probe table in its own schema.
	for svc, schema := range Schemas {
		conn := connect(ctx, t, pg.ServiceURL(svc))
		if _, err := conn.Exec(ctx, fmt.Sprintf("CREATE TABLE %s.isolation_probe (id int); INSERT INTO %s.isolation_probe VALUES (1)", schema, schema)); err != nil {
			t.Fatalf("%s must manage its own schema %s: %v", svc, schema, err)
		}
		_ = conn.Close(ctx)
	}

	for svcA := range Schemas {
		conn := connect(ctx, t, pg.ServiceURL(svcA))
		for svcB, schemaB := range Schemas {
			if svcA == svcB {
				continue
			}
			for _, stmt := range []string{
				fmt.Sprintf("SELECT id FROM %s.isolation_probe", schemaB),
				fmt.Sprintf("INSERT INTO %s.isolation_probe VALUES (2)", schemaB),
				fmt.Sprintf("CREATE TABLE %s.intruder (id int)", schemaB),
			} {
				_, err := conn.Exec(ctx, stmt)
				if err == nil || !strings.Contains(err.Error(), "permission denied") {
					t.Errorf("role findme_%s on %q: want permission denied, got %v", svcA, stmt, err)
				}
			}
		}
		if _, err := conn.Exec(ctx, "CREATE TABLE public.intruder (id int)"); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Errorf("role findme_%s must not create in public: %v", svcA, err)
		}
		_ = conn.Close(ctx)
	}
}

func connect(ctx context.Context, t *testing.T, dsn string) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	return conn
}
