//go:build integration

package postgres_test

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/config"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/admin/migrations"
)

// TestTC_ADMIN_721_ListLogsFilters writes moderation log entries through the
// adapter and reads them back with every filter, newest first, paged with
// the total (ERD §10.2, FR-721).
func TestTC_ADMIN_721_ListLogsFilters(t *testing.T) {
	pg := testkit.StartPostgres(t)
	ctx := context.Background()
	dsn := pg.ServiceURL(config.Name)
	if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	logs := postgres.NewModerationLogs(pool)

	adminA, adminB := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	user, job := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	note := "Spam behavior"
	entries := []domain.NewLog{
		{AdminID: adminA, Action: domain.ActionSuspend, EntityType: domain.EntityUser, EntityID: user,
			OldValue: map[string]any{"status": "active"}, NewValue: map[string]any{"status": "suspended"}, Note: &note},
		{AdminID: adminA, Action: domain.ActionRestore, EntityType: domain.EntityUser, EntityID: user,
			OldValue: map[string]any{"status": "suspended"}, NewValue: map[string]any{"status": "active"}},
		{AdminID: adminB, Action: domain.ActionFlag, EntityType: domain.EntityJob, EntityID: job,
			NewValue: map[string]any{"moderation_status": "flagged"}},
	}
	for _, e := range entries {
		if err := logs.Insert(ctx, e); err != nil {
			t.Fatal(err)
		}
		time.Sleep(5 * time.Millisecond)
	}

	all, total, err := logs.List(ctx, domain.LogFilter{}, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(all) != 3 || all[0].Action != domain.ActionFlag || all[2].Action != domain.ActionSuspend {
		t.Fatalf("all: total %d, %+v (want newest first)", total, all)
	}
	first := all[2]
	if first.AdminID != adminA || first.EntityID != user || first.EntityType != domain.EntityUser ||
		first.OldValue["status"] != "active" || first.NewValue["status"] != "suspended" || first.Note == nil || *first.Note != note ||
		first.ID == uuid.Nil || first.CreatedAt.IsZero() {
		t.Fatalf("round trip = %+v", first)
	}
	if all[0].OldValue != nil || all[0].Note != nil {
		t.Fatalf("null old_value and note must stay null: %+v", all[0])
	}

	page, total, err := logs.List(ctx, domain.LogFilter{}, 1, 1)
	if err != nil || total != 3 || len(page) != 1 || page[0].Action != domain.ActionRestore {
		t.Fatalf("offset 1 limit 1: total %d %+v err %v", total, page, err)
	}

	cases := []struct {
		f    domain.LogFilter
		want int64
	}{
		{domain.LogFilter{AdminID: &adminA}, 2},
		{domain.LogFilter{AdminID: &adminB}, 1},
		{domain.LogFilter{Action: domain.ActionRestore}, 1},
		{domain.LogFilter{EntityType: domain.EntityJob}, 1},
		{domain.LogFilter{EntityID: &user}, 2},
		{domain.LogFilter{AdminID: &adminA, Action: domain.ActionFlag}, 0},
		{domain.LogFilter{EntityType: domain.EntityUser, EntityID: &user, Action: domain.ActionSuspend}, 1},
	}
	for _, c := range cases {
		got, total, err := logs.List(ctx, c.f, 0, 10)
		if err != nil || total != c.want || int64(len(got)) != c.want {
			t.Errorf("filter %+v: total %d len %d err %v, want %d", c.f, total, len(got), err, c.want)
		}
	}

	bad := domain.NewLog{AdminID: adminA, Action: "erase", EntityType: domain.EntityUser, EntityID: user}
	if err := logs.Insert(ctx, bad); err == nil {
		t.Fatal("the action CHECK must refuse an unknown action")
	}
}

// TestTC_ADMIN_721_MigrationDown checks that the moderation_logs migration
// has a working Down section.
func TestTC_ADMIN_721_MigrationDown(t *testing.T) {
	pg := testkit.StartPostgres(t)
	ctx := context.Background()
	dsn := pg.ServiceURL(config.Name)
	for _, step := range []string{"up", "down", "down", "up"} {
		if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, step, io.Discard); err != nil {
			t.Fatalf("migrate %s: %v", step, err)
		}
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := postgres.NewModerationLogs(pool).Insert(ctx, domain.NewLog{
		AdminID: uuid.Must(uuid.NewV7()), Action: domain.ActionBan, EntityType: domain.EntityUser, EntityID: uuid.Must(uuid.NewV7()),
	}); err != nil {
		t.Fatalf("after down and up again: %v", err)
	}
}
