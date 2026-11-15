package moderationtest

import (
	"context"
	"sort"
	"time"
	"unicode/utf8"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/blog"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

var _ blog.Store = (*Content)(nil)

// public is the ADR-0031 §1 rule: a live, published blog item.
func (f *Content) public() []domain.Content {
	var out []domain.Content
	for id, c := range f.Items {
		if !f.Deleted[id] && c.Type == domain.ContentTypeBlog && c.Status == domain.ContentPublished {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		pi, pj := published(out[i]), published(out[j])
		if !pi.Equal(pj) {
			return pi.After(pj)
		}
		return out[i].ID.String() > out[j].ID.String()
	})
	return out
}

func published(c domain.Content) time.Time {
	if c.PublishedAt != nil {
		return *c.PublishedAt
	}
	return c.UpdatedAt
}

func blogPost(c domain.Content) domain.BlogPost {
	return domain.BlogPost{
		Slug: c.Slug, Title: c.Title, Body: c.Body, Category: c.Metadata.Category, SEOTitle: c.Metadata.SEOTitle,
		SEODescription: c.Metadata.SEODescription, OGImage: c.Metadata.OGImage, PublishedAt: published(c), UpdatedAt: c.UpdatedAt,
	}
}

// ListPublishedBlog implements blog.Store.
func (f *Content) ListPublishedBlog(_ context.Context, category string, offset int64, limit int32) ([]domain.BlogPost, int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, 0, f.Err
	}
	var all []domain.BlogPost
	for _, c := range f.public() {
		if category != "" && (c.Metadata.Category == nil || *c.Metadata.Category != category) {
			continue
		}
		p := blogPost(c)
		if utf8.RuneCountInString(p.Body) > domain.BlogBodyPrefixLen {
			p.Body, p.BodyCut = string([]rune(p.Body)[:domain.BlogBodyPrefixLen]), true
		}
		all = append(all, p)
	}
	total := int64(len(all))
	if offset >= total {
		return nil, total, nil
	}
	end := min(offset+int64(limit), total)
	return all[offset:end], total, nil
}

// GetPublishedBlog implements blog.Store.
func (f *Content) GetPublishedBlog(_ context.Context, slug string) (domain.BlogPost, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return domain.BlogPost{}, f.Err
	}
	for _, c := range f.public() {
		if c.Slug == slug {
			return blogPost(c), nil
		}
	}
	return domain.BlogPost{}, domain.ErrNotFound
}

// BlogSitemap implements blog.Store.
func (f *Content) BlogSitemap(_ context.Context, limit int32) ([]domain.BlogSitemapEntry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	var out []domain.BlogSitemapEntry
	for _, c := range f.public() {
		if len(out) >= int(limit) {
			break
		}
		out = append(out, domain.BlogSitemapEntry{Slug: c.Slug, LastMod: c.UpdatedAt})
	}
	return out, nil
}
