//go:build integration

package migrations_test

import (
	"testing"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/service/servicetest"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/config"
	"github.com/Skirja/findme-jobfinding/services/notification/migrations"
	"github.com/Skirja/findme-jobfinding/services/notification/seeds"
)

// TC-Q1-MIGRATIONS: every migration of the service runs down then up on a fresh database and
// the seeds apply before and after it (TODO Q1, ADR-0033).
func TestTC_Q1_MigrationsDownUp(t *testing.T) {
	servicetest.MigrationRoundTrip(t, config.Name, config.Schema, migrations.FS, seeds.FS)
}
