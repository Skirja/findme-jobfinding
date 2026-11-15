//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/blog"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/admin/seeds"
)

var blogAt = time.Date(2026, 11, 1, 8, 0, 0, 0, time.UTC)

// createBlog stores an item through the CMS store; age is the number of
// days before blogAt it was published (drafts have no published_at).
func createBlog(t *testing.T, s *postgres.Content, slug, typ, status string, age int, category *string) domain.Content {
	t.Helper()
	c := domain.Content{
		Slug: slug, Title: "Judul " + slug, Body: "## " + slug + "\n\nIsi **artikel**.", Type: typ, Status: status,
		Metadata: domain.ContentMetadata{Category: category}, AuthorID: uuid.Must(uuid.NewV7()),
	}
	if status != domain.ContentDraft {
		at := blogAt.AddDate(0, 0, -age)
		c.PublishedAt = &at
	}
	out, err := s.Create(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func blogSlugs(posts []domain.BlogPost) []string {
	out := make([]string, len(posts))
	for i, p := range posts {
		out[i] = p.Slug
	}
	return out
}

// TestTC_BLOG_1001_BlogStoreFilters: only live, published blog rows;
// published_at DESC then id DESC; the metadata category filter; offset,
// limit and total; the body prefix of list rows.
func TestTC_BLOG_1001_BlogStoreFilters(t *testing.T) {
	pool := migratedPool(t)
	ctx := context.Background()
	s := postgres.NewContent(pool)
	createBlog(t, s, "lama", "blog", domain.ContentPublished, 5, sptr("career_tips"))
	createBlog(t, s, "kembar-a", "blog", domain.ContentPublished, 2, sptr("interview"))
	createBlog(t, s, "kembar-b", "blog", domain.ContentPublished, 2, nil)
	createBlog(t, s, "baru", "blog", domain.ContentPublished, 1, sptr("interview"))
	createBlog(t, s, "draf", "blog", domain.ContentDraft, 0, sptr("interview"))
	createBlog(t, s, "arsip", "blog", domain.ContentArchived, 0, sptr("interview"))
	gone := createBlog(t, s, "dihapus", "blog", domain.ContentPublished, 0, sptr("interview"))
	if err := s.Delete(ctx, gone.ID); err != nil {
		t.Fatal(err)
	}
	createBlog(t, s, "halaman", "page", domain.ContentPublished, 0, sptr("interview"))
	createBlog(t, s, "tanya", "faq", domain.ContentPublished, 0, nil)

	all, total, err := s.ListPublishedBlog(ctx, "", 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	// kembar-b was inserted after kembar-a: its uuidv7 is larger.
	if total != 4 || !slices.Equal(blogSlugs(all), []string{"baru", "kembar-b", "kembar-a", "lama"}) {
		t.Fatalf("all = %d %v", total, blogSlugs(all))
	}
	first := all[0]
	if first.Title != "Judul baru" || first.Body != "## baru\n\nIsi **artikel**." || first.BodyCut || *first.Category != "interview" ||
		!first.PublishedAt.Equal(blogAt.AddDate(0, 0, -1)) || first.UpdatedAt.IsZero() || first.PublishedAt.Location() != time.UTC {
		t.Fatalf("first = %+v", first)
	}
	if all[1].Category != nil {
		t.Fatalf("no category = %+v", all[1])
	}
	page, total, err := s.ListPublishedBlog(ctx, "", 1, 2)
	if err != nil || total != 4 || !slices.Equal(blogSlugs(page), []string{"kembar-b", "kembar-a"}) {
		t.Fatalf("window = %d %v %v", total, blogSlugs(page), err)
	}
	cat, total, err := s.ListPublishedBlog(ctx, "interview", 0, 10)
	if err != nil || total != 2 || !slices.Equal(blogSlugs(cat), []string{"baru", "kembar-a"}) {
		t.Fatalf("interview = %d %v %v", total, blogSlugs(cat), err)
	}
	none, total, err := s.ListPublishedBlog(ctx, "workplace", 0, 10)
	if err != nil || total != 0 || len(none) != 0 {
		t.Fatalf("workplace = %d %v %v", total, none, err)
	}

	long := createBlog(t, s, "panjang", "blog", domain.ContentPublished, 0, nil)
	if _, err := s.Update(ctx, long.ID, func(c domain.Content) (domain.Content, error) {
		c.Body = strings.Repeat("é", domain.BlogBodyPrefixLen+500)
		return c, nil
	}); err != nil {
		t.Fatal(err)
	}
	rows, _, err := s.ListPublishedBlog(ctx, "", 0, 1)
	if err != nil || rows[0].Slug != "panjang" || !rows[0].BodyCut || utf8.RuneCountInString(rows[0].Body) != domain.BlogBodyPrefixLen {
		t.Fatalf("long row = %v cut %v %d runes", err, rows[0].BodyCut, utf8.RuneCountInString(rows[0].Body))
	}
	res, err := blog.New(s).List(ctx, "", domain.PageRequest{PerPage: 1})
	if err != nil || res.Items[0].Excerpt != strings.Repeat("é", domain.BlogExcerptLen)+"…" {
		t.Fatalf("excerpt = %v %q", err, res.Items[0].Excerpt)
	}
}

// TestTC_BLOG_1002_BlogStoreDetailAndSitemap: the detail by slug with the
// full body and metadata, ErrNotFound for every non-public row and for an
// unknown slug; the sitemap lists only public rows, newest first, with
// updated_at and the limit.
func TestTC_BLOG_1002_BlogStoreDetailAndSitemap(t *testing.T) {
	pool := migratedPool(t)
	ctx := context.Background()
	s := postgres.NewContent(pool)
	live, err := s.Create(ctx, domain.Content{
		Slug: "artikel", Title: "Artikel", Body: "# Artikel\n\nIsi.", Type: "blog", Status: domain.ContentPublished,
		Metadata: domain.ContentMetadata{
			Category: sptr("workplace"), SEOTitle: sptr("SEO"), SEODescription: sptr("Deskripsi"), OGImage: sptr("https://cdn.example/a.png"),
		},
		AuthorID: uuid.Must(uuid.NewV7()), PublishedAt: &blogAt,
	})
	if err != nil {
		t.Fatal(err)
	}
	createBlog(t, s, "lebih-lama", "blog", domain.ContentPublished, 3, nil)
	createBlog(t, s, "draf", "blog", domain.ContentDraft, 0, nil)
	createBlog(t, s, "arsip", "blog", domain.ContentArchived, 0, nil)
	gone := createBlog(t, s, "dihapus", "blog", domain.ContentPublished, 0, nil)
	if err := s.Delete(ctx, gone.ID); err != nil {
		t.Fatal(err)
	}
	createBlog(t, s, "kebijakan", "privacy", domain.ContentPublished, 0, nil)

	p, err := s.GetPublishedBlog(ctx, "artikel")
	if err != nil {
		t.Fatal(err)
	}
	if p.Body != "# Artikel\n\nIsi." || p.Title != "Artikel" || *p.Category != "workplace" || *p.SEOTitle != "SEO" ||
		*p.SEODescription != "Deskripsi" || *p.OGImage != "https://cdn.example/a.png" || !p.PublishedAt.Equal(blogAt) ||
		!p.UpdatedAt.Equal(live.UpdatedAt) {
		t.Fatalf("post = %+v", p)
	}
	for _, slug := range []string{"draf", "arsip", "dihapus", "kebijakan", "tidak-ada"} {
		if _, err := s.GetPublishedBlog(ctx, slug); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("%s: %v, want ErrNotFound", slug, err)
		}
	}
	// A deleted slug may be reused; the new live row is the public one.
	again := createBlog(t, s, "dihapus", "blog", domain.ContentPublished, 10, nil)
	if p, err := s.GetPublishedBlog(ctx, "dihapus"); err != nil || !p.UpdatedAt.Equal(again.UpdatedAt) {
		t.Fatalf("reused slug = %+v %v", p, err)
	}

	entries, err := s.BlogSitemap(ctx, domain.BlogSitemapLimit)
	if err != nil {
		t.Fatal(err)
	}
	var slugs []string
	for _, e := range entries {
		slugs = append(slugs, e.Slug)
	}
	if !slices.Equal(slugs, []string{"artikel", "lebih-lama", "dihapus"}) || !entries[0].LastMod.Equal(live.UpdatedAt) ||
		entries[0].LastMod.Location() != time.UTC {
		t.Fatalf("sitemap = %+v", entries)
	}
	if entries, err := s.BlogSitemap(ctx, 1); err != nil || len(entries) != 1 || entries[0].Slug != "artikel" {
		t.Fatalf("limited = %+v %v", entries, err)
	}
}

// TestTC_BLOG_1003_CategoryRoundTrip: metadata.category is stored in the
// JSONB metadata and read back by get, list and update of the CMS store;
// a CMS-published article becomes public.
func TestTC_BLOG_1003_CategoryRoundTrip(t *testing.T) {
	pool := migratedPool(t)
	ctx := context.Background()
	s := postgres.NewContent(pool)
	c := createBlog(t, s, "kategori", "blog", domain.ContentDraft, 0, sptr("cv_resume"))
	if c.Metadata.Category == nil || *c.Metadata.Category != "cv_resume" {
		t.Fatalf("created = %+v", c.Metadata)
	}
	got, err := s.Get(ctx, c.ID)
	if err != nil || got.Metadata.Category == nil || *got.Metadata.Category != "cv_resume" {
		t.Fatalf("get = %+v %v", got.Metadata, err)
	}
	rows, _, err := s.List(ctx, domain.ContentFilter{Type: "blog"}, 0, 10)
	if err != nil || len(rows) != 1 || rows[0].Metadata.Category == nil || *rows[0].Metadata.Category != "cv_resume" {
		t.Fatalf("list = %+v %v", rows, err)
	}
	if _, total, err := s.ListPublishedBlog(ctx, "", 0, 10); err != nil || total != 0 {
		t.Fatalf("draft public: %d %v", total, err)
	}
	now := time.Now().UTC()
	u, err := s.Update(ctx, c.ID, func(cur domain.Content) (domain.Content, error) {
		cur.Status, cur.PublishedAt = domain.ContentPublished, &now
		cur.Metadata.Category = sptr("internship")
		return cur, nil
	})
	if err != nil || *u.Metadata.Category != "internship" {
		t.Fatalf("update = %+v %v", u.Metadata, err)
	}
	pub, total, err := s.ListPublishedBlog(ctx, "internship", 0, 10)
	if err != nil || total != 1 || pub[0].Slug != "kategori" || *pub[0].Category != "internship" {
		t.Fatalf("published = %d %+v %v", total, pub, err)
	}
	var raw string
	if err := pool.QueryRow(ctx, "SELECT metadata->>'category' FROM cms_content WHERE id = $1", c.ID).Scan(&raw); err != nil || raw != "internship" {
		t.Fatalf("stored category = %q %v", raw, err)
	}
}

// TestTC_BLOG_1001_SeedS19: the S19 seed is idempotent and leaves six
// public articles; the draft and the archived article stay hidden.
func TestTC_BLOG_1001_SeedS19(t *testing.T) {
	pool := migratedPool(t)
	ctx := context.Background()
	dsn := pool.Config().ConnString()
	for range 2 {
		if err := service.Seed(ctx, dsn, seeds.FS, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	s := postgres.NewContent(pool)
	posts, total, err := s.ListPublishedBlog(ctx, "", 0, 100)
	if err != nil || total != 6 || len(posts) != 6 {
		t.Fatalf("public = %d %v", total, err)
	}
	categories := map[string]bool{}
	for _, p := range posts {
		if p.Category != nil {
			categories[*p.Category] = true
		}
	}
	if len(categories) != len(domain.BlogCategories) {
		t.Fatalf("categories = %v, want every category", categories)
	}
	for _, slug := range []string{"checklist-sebelum-wawancara-online", "lowongan-magang-ramadan-2025", "tips-wawancara-magang"} {
		if _, err := s.GetPublishedBlog(ctx, slug); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("%s: %v, want ErrNotFound", slug, err)
		}
	}
	if entries, err := s.BlogSitemap(ctx, domain.BlogSitemapLimit); err != nil || len(entries) != 6 {
		t.Fatalf("sitemap = %d %v", len(entries), err)
	}
}
