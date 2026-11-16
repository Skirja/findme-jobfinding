//go:build integration

package servicetest

import (
	"bytes"
	"context"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
)

const upAndDown = `-- +goose Up
CREATE TYPE mood AS ENUM ('ok', 'meh');
CREATE TABLE widgets (id int PRIMARY KEY, name text NOT NULL, m mood);
-- +goose StatementBegin
CREATE FUNCTION widget_count() RETURNS bigint LANGUAGE sql AS $$ SELECT count(*) FROM widgets $$;
-- +goose StatementEnd
-- +goose Down
DROP FUNCTION widget_count();
DROP TABLE widgets;
DROP TYPE mood;
`

// The round trip passes for migrations whose Down sections undo their Up sections.
func TestMigrationRoundTrip(t *testing.T) {
	MigrationRoundTrip(t, "job", "job",
		fstest.MapFS{"20261116000001_widgets.sql": {Data: []byte(upAndDown)}},
		fstest.MapFS{"S1.sql": {Data: []byte(`INSERT INTO widgets VALUES (1, 'a', 'ok') ON CONFLICT DO NOTHING;`)}})
}

// objects sees the tables, indexes, types and functions a Down section could forget, and not
// the goose version table.
func TestObjects(t *testing.T) {
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL("job")
	var out bytes.Buffer
	fs := fstest.MapFS{"20261116000001_widgets.sql": {Data: []byte(upAndDown)}}
	if err := service.Migrate(context.Background(), dsn, "job", fs, "up", &out); err != nil {
		t.Fatal(err, out.String())
	}
	got := objects(t, dsn, "job")
	for _, want := range []string{"relation r widgets", "relation i widgets_pkey", "type e mood", "function widget_count"} {
		if !slices.Contains(got, want) {
			t.Errorf("objects = %v, missing %q", got, want)
		}
	}
	for _, o := range got {
		if o == "relation r goose_db_version" {
			t.Errorf("objects lists the goose version table: %v", got)
		}
	}
}
