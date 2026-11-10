//go:build integration

package httptransport_test

import (
	"context"
	"io"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/config"
	"github.com/Skirja/findme-jobfinding/services/notification/migrations"
)

// TC-NOTIF-902..TC-NOTIF-905, TC-NOTIF-907: the same scenario over the
// real Postgres store, so the SQL scoping by user is what blocks IDOR.
func TestTC_NOTIF_902_HTTPOverPostgres(t *testing.T) {
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	if err := service.Migrate(context.Background(), dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	store := postgres.NewStore(pool)
	RunInboxScenario(t, store, newService(store))
}
