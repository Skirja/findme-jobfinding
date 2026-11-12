package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// ModerationLogs implements moderation.Logs over admin.moderation_logs
// (ERD §10.2).
type ModerationLogs struct{ q *sqlc.Queries }

var _ moderation.Logs = (*ModerationLogs)(nil)

// NewModerationLogs builds the store over db.
func NewModerationLogs(db sqlc.DBTX) *ModerationLogs { return &ModerationLogs{q: sqlc.New(db)} }

// Insert implements moderation.Logs.
func (s *ModerationLogs) Insert(ctx context.Context, l domain.NewLog) error {
	oldValue, err := marshal(l.OldValue)
	if err != nil {
		return err
	}
	newValue, err := marshal(l.NewValue)
	if err != nil {
		return err
	}
	return s.q.InsertModerationLog(ctx, sqlc.InsertModerationLogParams{
		AdminID: l.AdminID, Action: l.Action, EntityType: l.EntityType, EntityID: l.EntityID,
		OldValue: oldValue, NewValue: newValue, Note: l.Note,
	})
}

// List implements moderation.Logs: newest first, with the matching total.
func (s *ModerationLogs) List(ctx context.Context, f domain.LogFilter, offset int64, limit int32) ([]domain.LogEntry, int64, error) {
	admin, entity := optUUID(f.AdminID), optUUID(f.EntityID)
	action, entityType := optText(f.Action), optText(f.EntityType)
	total, err := s.q.CountModerationLogs(ctx, sqlc.CountModerationLogsParams{
		AdminID: admin, Action: action, EntityType: entityType, EntityID: entity,
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.q.ListModerationLogs(ctx, sqlc.ListModerationLogsParams{
		AdminID: admin, Action: action, EntityType: entityType, EntityID: entity,
		RowOffset: offset, RowLimit: int64(limit),
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.LogEntry, len(rows))
	for i, r := range rows {
		e := domain.LogEntry{
			ID: r.ID, AdminID: r.AdminID, Action: r.Action, EntityType: r.EntityType, EntityID: r.EntityID,
			Note: r.Note, CreatedAt: r.CreatedAt,
		}
		if e.OldValue, err = unmarshal(r.OldValue); err != nil {
			return nil, 0, err
		}
		if e.NewValue, err = unmarshal(r.NewValue); err != nil {
			return nil, 0, err
		}
		out[i] = e
	}
	return out, total, nil
}

func marshal(v map[string]any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("moderation log value: %w", err)
	}
	return b, nil
}

func unmarshal(b []byte) (map[string]any, error) {
	if len(b) == 0 {
		return nil, nil
	}
	var v map[string]any
	if err := json.Unmarshal(b, &v); err != nil {
		return nil, fmt.Errorf("moderation log value: %w", err)
	}
	return v, nil
}

func optUUID(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func optText(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
