package blog_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/blog"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation/moderationtest"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

var base = time.Date(2026, 11, 1, 8, 0, 0, 0, time.UTC)

func ptr[T any](v T) *T { return &v }

// put stores an item directly; age is the number of days before base it
// was published.
func put(s *moderationtest.Content, slug, typ, status string, age int, category *string) uuid.UUID {
	id := uuid.Must(uuid.NewV7())
	at := base.AddDate(0, 0, -age)
	c := domain.Content{
		ID: id, Slug: slug, Title: "Title " + slug, Body: "Body of " + slug, Type: typ, Status: status,
		Metadata: domain.ContentMetadata{Category: category}, CreatedAt: at, UpdatedAt: at.Add(time.Hour),
	}
	if status != domain.ContentDraft {
		c.PublishedAt = &at
	}
	s.Items[id] = c
	return id
}

// TestTC_BLOG_1001_ListOnlyPublishedBlog: drafts, archived, deleted and
// non-blog items are left out; newest published first; the category
// filter; page meta; the excerpt is filled and the body is not returned.
func TestTC_BLOG_1001_ListOnlyPublishedBlog(t *testing.T) {
	s := moderationtest.NewContent()
	put(s, "old", "blog", domain.ContentPublished, 5, ptr("career_tips"))
	put(s, "new", "blog", domain.ContentPublished, 1, ptr("interview"))
	put(s, "no-category", "blog", domain.ContentPublished, 3, nil)
	put(s, "draft", "blog", domain.ContentDraft, 0, ptr("interview"))
	put(s, "archived", "blog", domain.ContentArchived, 0, ptr("interview"))
	gone := put(s, "deleted", "blog", domain.ContentPublished, 0, ptr("interview"))
	s.Deleted[gone] = true
	put(s, "a-page", "page", domain.ContentPublished, 0, ptr("interview"))
	svc := blog.New(s)
	ctx := context.Background()

	res, err := svc.List(ctx, "", domain.PageRequest{})
	if err != nil {
		t.Fatal(err)
	}
	var slugs []string
	for _, p := range res.Items {
		slugs = append(slugs, p.Slug)
		if p.Excerpt != "Body of "+p.Slug || p.Body != "" {
			t.Fatalf("row %s: excerpt %q body %q", p.Slug, p.Excerpt, p.Body)
		}
	}
	if strings.Join(slugs, ",") != "new,no-category,old" {
		t.Fatalf("slugs = %v, want new,no-category,old", slugs)
	}
	if res.Meta != (domain.PageMeta{Page: 1, PerPage: domain.DefaultPerPage, Total: 3, TotalPages: 1}) {
		t.Fatalf("meta = %+v", res.Meta)
	}

	res, err = svc.List(ctx, "interview", domain.PageRequest{})
	if err != nil || len(res.Items) != 1 || res.Items[0].Slug != "new" || *res.Items[0].Category != "interview" || res.Meta.Total != 1 {
		t.Fatalf("interview = %+v %v", res, err)
	}
	res, err = svc.List(ctx, "", domain.PageRequest{Page: 2, PerPage: 2})
	if err != nil || len(res.Items) != 1 || res.Items[0].Slug != "old" || res.Meta.TotalPages != 2 || res.Meta.Page != 2 {
		t.Fatalf("page 2 = %+v %v", res, err)
	}
	res, err = svc.List(ctx, "", domain.PageRequest{Page: 9, PerPage: 2})
	if err != nil || len(res.Items) != 0 || res.Meta.Total != 3 {
		t.Fatalf("past the end = %+v %v", res, err)
	}
}

// TestTC_BLOG_1001_UnknownCategoryIsInvalid: a category outside the list
// is a field error (422).
func TestTC_BLOG_1001_UnknownCategoryIsInvalid(t *testing.T) {
	svc := blog.New(moderationtest.NewContent())
	_, err := svc.List(context.Background(), "recipes", domain.PageRequest{})
	var fe *domain.FieldError
	if !errors.As(err, &fe) || fe.Field != "category" || fe.Code != domain.CodeInvalid {
		t.Fatalf("err = %v, want category/invalid", err)
	}
	for _, c := range domain.BlogCategories {
		if _, err := svc.List(context.Background(), c, domain.PageRequest{}); err != nil {
			t.Fatalf("%s: %v", c, err)
		}
	}
}

// TestTC_BLOG_1001_Excerpt: seo_description when set; else the body
// without markdown markers, cut at 200 characters with "…".
func TestTC_BLOG_1001_Excerpt(t *testing.T) {
	md := "# Judul Utama\n\nTeks **tebal** dan *miring* dengan `kode` dan [tautan](https://findme.id/a).\n\n" +
		"- satu\n* dua\n1. tiga\n> kutipan __penting__ dan _miring_\n\n```go\nfmt.Println(1)\n```\n---\n## Akhir"
	want := "Teks tebal dan miring dengan kode dan tautan. satu dua tiga kutipan penting dan miring fmt.Println(1)"
	for _, c := range []struct {
		name string
		body string
		cut  bool
		seo  *string
		want string
	}{
		{"seo description wins", md, false, ptr("  Ringkasan artikel.  "), "Ringkasan artikel."},
		{"blank seo description falls back", md, false, ptr("   "), want},
		{"markdown stripped", md, false, nil, want},
		{"snake_case kept", "nilai career_tips tetap", false, nil, "nilai career_tips tetap"},
		{"exactly 200", strings.Repeat("é", 200), false, nil, strings.Repeat("é", 200)},
		{"cut at 200 runes", strings.Repeat("é", 250), false, nil, strings.Repeat("é", 200) + "…"},
		{"cut body source", "Pendek", true, nil, "Pendek…"},
		{"quoted heading left out", "> ## Catatan\n> isi kutipan", false, nil, "isi kutipan"},
		{"headings only use their text", "# Judul\n\n## Bagian", false, nil, "Judul Bagian"},
		{"level 4 is not a heading of the subset", "#### teks", false, nil, "#### teks"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := blog.Excerpt(c.body, c.cut, c.seo)
			if got != c.want {
				t.Fatalf("= %q, want %q", got, c.want)
			}
			if c.seo == nil && utf8.RuneCountInString(got) > domain.BlogExcerptLen+1 {
				t.Fatalf("excerpt has %d characters", utf8.RuneCountInString(got))
			}
		})
	}
}

// TestTC_BLOG_1002_GetBySlug: the public article with its body; drafts,
// archived, deleted, non-blog items and unknown slugs are ErrNotFound.
func TestTC_BLOG_1002_GetBySlug(t *testing.T) {
	s := moderationtest.NewContent()
	put(s, "live", "blog", domain.ContentPublished, 1, ptr("workplace"))
	put(s, "draft", "blog", domain.ContentDraft, 0, nil)
	put(s, "archived", "blog", domain.ContentArchived, 0, nil)
	gone := put(s, "deleted", "blog", domain.ContentPublished, 0, nil)
	s.Deleted[gone] = true
	put(s, "about", "page", domain.ContentPublished, 0, nil)
	svc := blog.New(s)
	ctx := context.Background()
	p, err := svc.Get(ctx, "live")
	if err != nil {
		t.Fatal(err)
	}
	if p.Body != "Body of live" || p.Excerpt != "Body of live" || *p.Category != "workplace" || !p.PublishedAt.Equal(base.AddDate(0, 0, -1)) {
		t.Fatalf("post = %+v", p)
	}
	for _, slug := range []string{"draft", "archived", "deleted", "about", "missing"} {
		if _, err := svc.Get(ctx, slug); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("%s: %v, want ErrNotFound", slug, err)
		}
	}
}

// TestTC_BLOG_1002_Sitemap: only public articles, newest first, lastmod
// is updated_at.
func TestTC_BLOG_1002_Sitemap(t *testing.T) {
	s := moderationtest.NewContent()
	put(s, "old", "blog", domain.ContentPublished, 5, nil)
	put(s, "new", "blog", domain.ContentPublished, 1, nil)
	put(s, "draft", "blog", domain.ContentDraft, 0, nil)
	put(s, "faq", "faq", domain.ContentPublished, 0, nil)
	entries, err := blog.New(s).Sitemap(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Slug != "new" || entries[1].Slug != "old" ||
		!entries[0].LastMod.Equal(base.AddDate(0, 0, -1).Add(time.Hour)) {
		t.Fatalf("entries = %+v", entries)
	}
}

// TestTC_BLOG_1002_StoreErrorPropagates: a store failure is returned.
func TestTC_BLOG_1002_StoreErrorPropagates(t *testing.T) {
	s := moderationtest.NewContent()
	s.Err = errors.New("db down")
	svc := blog.New(s)
	ctx := context.Background()
	if _, err := svc.List(ctx, "", domain.PageRequest{}); !errors.Is(err, s.Err) {
		t.Fatalf("list: %v", err)
	}
	if _, err := svc.Get(ctx, "x"); !errors.Is(err, s.Err) {
		t.Fatalf("get: %v", err)
	}
	if _, err := svc.Sitemap(ctx); !errors.Is(err, s.Err) {
		t.Fatalf("sitemap: %v", err)
	}
}
