//go:build integration

package postgres_test

import (
	"context"
	"io"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/config"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/admin/migrations"
)

// TestTC_REVIEW_1104_ModerationLogRows stores the approve and reject rows of
// a company review decision, with the status values and the reject reason
// as the note, and reads them back by entity_type company_review
// (ADR-0032 §5; no Admin migration is needed).
func TestTC_REVIEW_1104_ModerationLogRows(t *testing.T) {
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

	admin, review := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	reason := "Contains personal data"
	for _, l := range []domain.NewLog{
		{AdminID: admin, Action: domain.ActionApprove, EntityType: domain.EntityCompanyReview, EntityID: review,
			OldValue: map[string]any{"status": "pending"}, NewValue: map[string]any{"status": "approved"}},
		{AdminID: admin, Action: domain.ActionReject, EntityType: domain.EntityCompanyReview, EntityID: review,
			OldValue: map[string]any{"status": "approved"}, NewValue: map[string]any{"status": "rejected"}, Note: &reason},
		{AdminID: admin, Action: domain.ActionFlag, EntityType: domain.EntityJob, EntityID: uuid.Must(uuid.NewV7())},
	} {
		if err := logs.Insert(ctx, l); err != nil {
			t.Fatal(err)
		}
	}
	got, total, err := logs.List(ctx, domain.LogFilter{EntityType: domain.EntityCompanyReview}, 0, 10)
	if err != nil || total != 2 || len(got) != 2 {
		t.Fatalf("company_review rows: total %d %+v err %v", total, got, err)
	}
	byAction := map[string]domain.LogEntry{}
	for _, e := range got {
		if e.EntityID != review || e.AdminID != admin {
			t.Fatalf("row = %+v", e)
		}
		byAction[e.Action] = e
	}
	ap, rj := byAction[domain.ActionApprove], byAction[domain.ActionReject]
	if ap.OldValue["status"] != "pending" || ap.NewValue["status"] != "approved" || ap.Note != nil {
		t.Fatalf("approve row = %+v", ap)
	}
	if rj.OldValue["status"] != "approved" || rj.NewValue["status"] != "rejected" || rj.Note == nil || *rj.Note != reason {
		t.Fatalf("reject row = %+v", rj)
	}
}
