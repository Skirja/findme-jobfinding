package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/blog"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Content also implements blog.Store: the public blog reads the same
// admin.cms_content table (ADR-0031 §1).
var _ blog.Store = (*Content)(nil)

// ListPublishedBlog implements blog.Store.
func (s *Content) ListPublishedBlog(ctx context.Context, category string, offset int64, limit int32) ([]domain.BlogPost, int64, error) {
	q := sqlc.New(s.db)
	cat := optText(category)
	total, err := q.CountPublishedBlog(ctx, cat)
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.ListPublishedBlog(ctx, sqlc.ListPublishedBlogParams{
		BodyPrefix: domain.BlogBodyPrefixLen, Category: cat, RowOffset: offset, RowLimit: int64(limit),
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]domain.BlogPost, len(rows))
	for i, r := range rows {
		p, err := blogPost(r.Slug, r.Title, r.BodyPrefix, r.Metadata, r.PublishedAt, r.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		p.BodyCut = r.BodyCut
		out[i] = p
	}
	return out, total, nil
}

// GetPublishedBlog implements blog.Store.
func (s *Content) GetPublishedBlog(ctx context.Context, slug string) (domain.BlogPost, error) {
	r, err := sqlc.New(s.db).GetPublishedBlog(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.BlogPost{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.BlogPost{}, err
	}
	return blogPost(r.Slug, r.Title, r.Body, r.Metadata, r.PublishedAt, r.UpdatedAt)
}

// BlogSitemap implements blog.Store.
func (s *Content) BlogSitemap(ctx context.Context, limit int32) ([]domain.BlogSitemapEntry, error) {
	rows, err := sqlc.New(s.db).BlogSitemap(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]domain.BlogSitemapEntry, len(rows))
	for i, r := range rows {
		out[i] = domain.BlogSitemapEntry{Slug: r.Slug, LastMod: r.UpdatedAt.UTC()}
	}
	return out, nil
}

func blogPost(slug, title, body string, metadata []byte, published, updated time.Time) (domain.BlogPost, error) {
	p := domain.BlogPost{Slug: slug, Title: title, Body: body, PublishedAt: published.UTC(), UpdatedAt: updated.UTC()}
	if len(metadata) > 0 {
		var m metadataJSON
		if err := json.Unmarshal(metadata, &m); err != nil {
			return domain.BlogPost{}, fmt.Errorf("content metadata: %w", err)
		}
		p.Category, p.SEOTitle, p.SEODescription, p.OGImage = m.Category, m.SEOTitle, m.SEODescription, m.OGImage
	}
	return p, nil
}
