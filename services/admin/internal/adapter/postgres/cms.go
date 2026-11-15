package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/cms"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Content implements cms.Store over admin.cms_content (ERD §10.3).
type Content struct {
	db *pgxpool.Pool
	tx pgtx.Runner
}

var _ cms.Store = (*Content)(nil)

// NewContent builds the store over pool.
func NewContent(pool *pgxpool.Pool) *Content { return &Content{db: pool, tx: pgtx.Pool{DB: pool}} }

// metadataJSON is the metadata JSON; unset keys are left out.
type metadataJSON struct {
	SEOTitle       *string `json:"seo_title,omitempty"`
	SEODescription *string `json:"seo_description,omitempty"`
	OGImage        *string `json:"og_image,omitempty"`
	Category       *string `json:"category,omitempty"`
}

// contentErr maps the slug index and the parent foreign key.
func contentErr(err error) error {
	switch {
	case pgError(err, uniqueViolation, contentSlugIndex):
		return domain.ErrSlugTaken
	case pgError(err, foreignKeyViolation, contentParentFK):
		return &domain.FieldError{Field: "parent_id", Code: domain.CodeInvalid}
	}
	return err
}

// Create implements cms.Store.
func (s *Content) Create(ctx context.Context, c domain.Content) (domain.Content, error) {
	meta, err := encodeMetadata(c.Metadata)
	if err != nil {
		return domain.Content{}, err
	}
	row, err := sqlc.New(s.db).InsertContent(ctx, sqlc.InsertContentParams{
		Slug: c.Slug, Title: c.Title, Body: c.Body, Type: c.Type, Status: c.Status, ParentID: optUUID(c.ParentID),
		Metadata: meta, AuthorID: c.AuthorID, PublishedAt: c.PublishedAt,
	})
	if err != nil {
		return domain.Content{}, contentErr(err)
	}
	return contentRow(contentFields(row))
}

// Get implements cms.Store.
func (s *Content) Get(ctx context.Context, id uuid.UUID) (domain.Content, error) {
	row, err := sqlc.New(s.db).GetLiveContent(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Content{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Content{}, err
	}
	return contentRow(contentFields(row))
}

// List implements cms.Store.
func (s *Content) List(ctx context.Context, f domain.ContentFilter, offset int64, limit int32) ([]domain.Content, int64, error) {
	q := sqlc.New(s.db)
	typ, status, query := optText(f.Type), optText(f.Status), optText(f.Query)
	total, err := q.CountContent(ctx, sqlc.CountContentParams{Type: typ, Status: status, Q: query})
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.ListContent(ctx, sqlc.ListContentParams{Type: typ, Status: status, Q: query, RowOffset: offset, RowLimit: int64(limit)})
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.Content, len(rows))
	for i, r := range rows {
		c, err := contentRow(contentFields{
			ID: r.ID, Slug: r.Slug, Title: r.Title, Type: r.Type, Status: r.Status, ParentID: r.ParentID, Metadata: r.Metadata,
			AuthorID: r.AuthorID, PublishedAt: r.PublishedAt, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
		})
		if err != nil {
			return nil, 0, err
		}
		out[i] = c
	}
	return out, total, nil
}

// Update implements cms.Store: the row is locked, fn runs on it and the
// result is written in the same transaction.
func (s *Content) Update(ctx context.Context, id uuid.UUID, fn func(cur domain.Content) (domain.Content, error)) (domain.Content, error) {
	var out domain.Content
	err := s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlc.New(tx)
		row, err := q.GetLiveContentForUpdate(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		cur, err := contentRow(contentFields(row))
		if err != nil {
			return err
		}
		next, err := fn(cur)
		if err != nil {
			return err
		}
		meta, err := encodeMetadata(next.Metadata)
		if err != nil {
			return err
		}
		updated, err := q.UpdateContent(ctx, sqlc.UpdateContentParams{
			Slug: next.Slug, Title: next.Title, Body: next.Body, Type: next.Type, Status: next.Status,
			ParentID: optUUID(next.ParentID), Metadata: meta, PublishedAt: next.PublishedAt, ID: id,
		})
		if err != nil {
			return contentErr(err)
		}
		out, err = contentRow(contentFields(updated))
		return err
	})
	return out, err
}

// Delete implements cms.Store: the row is locked, then the live children
// are checked and the row soft-deleted in the same transaction.
func (s *Content) Delete(ctx context.Context, id uuid.UUID) error {
	return s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		q := sqlc.New(tx)
		_, err := q.GetLiveContentForUpdate(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		children, err := q.LiveContentHasChildren(ctx, id)
		if err != nil {
			return err
		}
		if children {
			return domain.ErrInvalidState
		}
		n, err := q.SoftDeleteContent(ctx, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.ErrNotFound
		}
		return nil
	})
}

// Exists implements cms.Store.
func (s *Content) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	return sqlc.New(s.db).LiveContentExists(ctx, id)
}

// InAncestorChain implements cms.Store with a bounded recursive query over
// the live rows.
func (s *Content) InAncestorChain(ctx context.Context, start, item uuid.UUID) (bool, error) {
	return sqlc.New(s.db).ContentInAncestorChain(ctx, sqlc.ContentInAncestorChainParams{
		StartID: start, ItemID: item, MaxDepth: domain.ContentAncestorDepth,
	})
}

func encodeMetadata(m domain.ContentMetadata) ([]byte, error) {
	b, err := json.Marshal(metadataJSON(m))
	if err != nil {
		return nil, fmt.Errorf("content metadata: %w", err)
	}
	return b, nil
}

// contentFields are the columns every content query returns; the sqlc row
// types of those queries convert to it.
type contentFields struct {
	ID          uuid.UUID
	Slug        string
	Title       string
	Body        string
	Type        string
	Status      string
	ParentID    pgtype.UUID
	Metadata    []byte
	AuthorID    uuid.UUID
	PublishedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func contentRow(r contentFields) (domain.Content, error) {
	out := domain.Content{
		ID: r.ID, Slug: r.Slug, Title: r.Title, Body: r.Body, Type: r.Type, Status: r.Status, AuthorID: r.AuthorID,
		PublishedAt: utc(r.PublishedAt), CreatedAt: r.CreatedAt.UTC(), UpdatedAt: r.UpdatedAt.UTC(),
	}
	if r.ParentID.Valid {
		id := uuid.UUID(r.ParentID.Bytes)
		out.ParentID = &id
	}
	if len(r.Metadata) > 0 {
		var m metadataJSON
		if err := json.Unmarshal(r.Metadata, &m); err != nil {
			return domain.Content{}, fmt.Errorf("content metadata: %w", err)
		}
		out.Metadata = domain.ContentMetadata(m)
	}
	return out, nil
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	v := t.UTC()
	return &v
}
