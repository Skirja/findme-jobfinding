// Package blog holds the public blog use cases of S19 (FR-1001, FR-1002,
// ADR-0031): the published blog articles of the CMS, readable without a
// token.
package blog

import (
	"context"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Store reads the public blog articles of admin.cms_content: rows with
// type 'blog', status 'published' and no deleted_at (ADR-0031 §1). Every
// other row is invisible.
type Store interface {
	// ListPublishedBlog lists public articles, newest published_at first
	// (then id), of the category when it is not empty, with the matching
	// total. Rows carry only the first domain.BlogBodyPrefixLen characters
	// of the body (BodyCut tells whether it is longer) and no Excerpt.
	ListPublishedBlog(ctx context.Context, category string, offset int64, limit int32) ([]domain.BlogPost, int64, error)
	// GetPublishedBlog returns the public article with the slug and its
	// full body, or domain.ErrNotFound.
	GetPublishedBlog(ctx context.Context, slug string) (domain.BlogPost, error)
	// BlogSitemap returns at most limit public articles, newest
	// published_at first (then id).
	BlogSitemap(ctx context.Context, limit int32) ([]domain.BlogSitemapEntry, error)
}
