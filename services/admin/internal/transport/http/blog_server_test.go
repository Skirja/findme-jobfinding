package httptransport_test

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

const webOrigin = "https://findme.example"

var blogBase = time.Date(2026, 11, 1, 8, 0, 0, 0, time.UTC)

func sp(s string) *string { return &s }

// putBlog stores an item directly in the content table; age is the number
// of days before blogBase it was published.
func (e *env) putBlog(slug, typ, status string, age int, meta domain.ContentMetadata) uuid.UUID {
	id := uuid.Must(uuid.NewV7())
	at := blogBase.AddDate(0, 0, -age)
	c := domain.Content{
		ID: id, Slug: slug, Title: "Judul " + slug, Body: "## " + slug + "\n\nIsi **artikel**.", Type: typ, Status: status,
		Metadata: meta, AuthorID: e.admin, CreatedAt: at, UpdatedAt: at.Add(2 * time.Hour),
	}
	if status != domain.ContentDraft {
		c.PublishedAt = &at
	}
	e.content.Items[id] = c
	return id
}

// blogFixture stores two public articles (interview newest) and one item
// of every non-public kind.
func blogFixture(e *env) {
	e.putBlog("tips-cv", "blog", domain.ContentPublished, 4, domain.ContentMetadata{
		Category: sp("cv_resume"), SEODescription: sp("Ringkasan CV."), OGImage: sp("https://cdn.example/cv.png"), SEOTitle: sp("Tips CV"),
	})
	e.putBlog("wawancara", "blog", domain.ContentPublished, 1, domain.ContentMetadata{Category: sp("interview")})
	e.putBlog("draf", "blog", domain.ContentDraft, 0, domain.ContentMetadata{Category: sp("interview")})
	e.putBlog("arsip", "blog", domain.ContentArchived, 0, domain.ContentMetadata{Category: sp("interview")})
	gone := e.putBlog("dihapus", "blog", domain.ContentPublished, 0, domain.ContentMetadata{Category: sp("interview")})
	e.content.Deleted[gone] = true
	e.putBlog("tentang", "page", domain.ContentPublished, 0, domain.ContentMetadata{Category: sp("interview")})
}

func slugsOf(t *testing.T, r reply) []string {
	t.Helper()
	var out []string
	for _, row := range decode[[]map[string]any](t, r.Data) {
		out = append(out, row["slug"].(string))
	}
	return out
}

// TestTC_BLOG_1001_ListPublicHTTP: GET /content/blog needs no token and
// lists only published, live blog items newest first with the exact row
// shape (no author, no body) and page meta.
func TestTC_BLOG_1001_ListPublicHTTP(t *testing.T) {
	e := newEnv(t)
	blogFixture(e)
	code, r := e.do(t, http.MethodGet, "/content/blog", "", "")
	if code != http.StatusOK || !r.Success {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	rows := decode[[]map[string]any](t, r.Data)
	if got := slugsOf(t, r); !slices.Equal(got, []string{"wawancara", "tips-cv"}) {
		t.Fatalf("slugs = %v", got)
	}
	keys := make([]string, 0, len(rows[1]))
	for k := range rows[1] {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if !slices.Equal(keys, []string{"category", "excerpt", "og_image", "published_at", "slug", "title", "updated_at"}) {
		t.Fatalf("row keys = %v", keys)
	}
	cv := rows[1]
	if cv["category"] != "cv_resume" || cv["excerpt"] != "Ringkasan CV." || cv["og_image"] != "https://cdn.example/cv.png" ||
		cv["title"] != "Judul tips-cv" || cv["published_at"] != "2026-10-28T08:00:00Z" || cv["updated_at"] != "2026-10-28T10:00:00Z" {
		t.Fatalf("cv row = %v", cv)
	}
	if rows[0]["excerpt"] != "wawancara Isi artikel." || rows[0]["og_image"] != nil {
		t.Fatalf("interview row = %v", rows[0])
	}
	m := decode[map[string]any](t, r.Meta)
	if m["page"] != float64(1) || m["per_page"] != float64(20) || m["total"] != float64(2) || m["total_pages"] != float64(1) {
		t.Fatalf("meta = %v", m)
	}
	// Any signed-in role may read it too.
	if code, _ := e.do(t, http.MethodGet, "/content/blog", e.token("seeker", e.seeker), ""); code != http.StatusOK {
		t.Fatalf("with a token = %d", code)
	}
}

// TestTC_BLOG_1001_CategoryAndPaginationHTTP: the category filter, the
// page window, and 422 for an unknown category or a bad page size.
func TestTC_BLOG_1001_CategoryAndPaginationHTTP(t *testing.T) {
	e := newEnv(t)
	blogFixture(e)
	code, r := e.do(t, http.MethodGet, "/content/blog?category=interview", "", "")
	if code != http.StatusOK || !slices.Equal(slugsOf(t, r), []string{"wawancara"}) {
		t.Fatalf("interview = %d %s", code, r.Data)
	}
	code, r = e.do(t, http.MethodGet, "/content/blog?category=internship", "", "")
	if code != http.StatusOK || string(r.Data) != "[]" || decode[map[string]any](t, r.Meta)["total"] != float64(0) {
		t.Fatalf("internship = %d %s %s", code, r.Data, r.Meta)
	}
	code, r = e.do(t, http.MethodGet, "/content/blog?page=2&per_page=1", "", "")
	m := decode[map[string]any](t, r.Meta)
	if code != http.StatusOK || !slices.Equal(slugsOf(t, r), []string{"tips-cv"}) || m["page"] != float64(2) || m["per_page"] != float64(1) ||
		m["total"] != float64(2) || m["total_pages"] != float64(2) {
		t.Fatalf("page 2 = %d %s %v", code, r.Data, m)
	}
	for _, q := range []string{"?category=recipes", "?per_page=101", "?page=0"} {
		code, r := e.do(t, http.MethodGet, "/content/blog"+q, "", "")
		if code != http.StatusUnprocessableEntity {
			t.Errorf("%s = %d %s, want 422", q, code, r.Error.Code)
		}
	}
	code, r = e.do(t, http.MethodGet, "/content/blog?category=recipes", "", "")
	wantError(t, code, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED")
}

// TestTC_BLOG_1002_DetailHTTP: the article by slug without a token, and
// 404 NOT_FOUND for drafts, archived, deleted, non-blog and unknown slugs.
func TestTC_BLOG_1002_DetailHTTP(t *testing.T) {
	e := newEnv(t)
	blogFixture(e)
	code, r := e.do(t, http.MethodGet, "/content/blog/tips-cv", "", "")
	if code != http.StatusOK || !r.Success {
		t.Fatalf("= %d %s", code, r.Error.Code)
	}
	got := decode[map[string]any](t, r.Data)
	want := map[string]any{
		"slug": "tips-cv", "title": "Judul tips-cv", "body": "## tips-cv\n\nIsi **artikel**.", "excerpt": "Ringkasan CV.",
		"category": "cv_resume", "seo_title": "Tips CV", "seo_description": "Ringkasan CV.", "og_image": "https://cdn.example/cv.png",
		"published_at": "2026-10-28T08:00:00Z", "updated_at": "2026-10-28T10:00:00Z",
	}
	if len(got) != len(want) {
		t.Fatalf("data = %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("%s = %v, want %v", k, got[k], v)
		}
	}
	code, r = e.do(t, http.MethodGet, "/content/blog/wawancara", "", "")
	got = decode[map[string]any](t, r.Data)
	if code != http.StatusOK || got["seo_title"] != nil || got["seo_description"] != nil || got["og_image"] != nil || got["excerpt"] != "wawancara Isi artikel." {
		t.Fatalf("no seo = %d %v", code, got)
	}
	for _, slug := range []string{"draf", "arsip", "dihapus", "tentang", "tidak-ada"} {
		code, r := e.do(t, http.MethodGet, "/content/blog/"+slug, "", "")
		wantError(t, code, r, http.StatusNotFound, "NOT_FOUND")
	}
}

type blogURLSet struct {
	XMLName xml.Name `xml:"urlset"`
	NS      string   `xml:"xmlns,attr"`
	URLs    []struct {
		Loc     string `xml:"loc"`
		LastMod string `xml:"lastmod"`
	} `xml:"url"`
}

// TestTC_BLOG_1002_SitemapHTTP: /sitemaps/blog.xml at the origin root, no
// token, application/xml, cached an hour, absolute /blog/{slug} URLs of
// public articles only, newest first, lastmod = updated_at in RFC 3339.
func TestTC_BLOG_1002_SitemapHTTP(t *testing.T) {
	e := newEnv(t)
	blogFixture(e)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/sitemaps/blog.xml", nil)
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("= %d %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/xml") {
		t.Fatalf("content type = %q", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "public, max-age=3600" {
		t.Fatalf("cache control = %q", cc)
	}
	body := rec.Body.String()
	if !strings.HasPrefix(body, xml.Header) || strings.Contains(body, `"success"`) {
		t.Fatalf("body = %s", body)
	}
	var set blogURLSet
	if err := xml.Unmarshal(rec.Body.Bytes(), &set); err != nil {
		t.Fatal(err)
	}
	if set.NS != "http://www.sitemaps.org/schemas/sitemap/0.9" || len(set.URLs) != 2 {
		t.Fatalf("set = %+v", set)
	}
	if set.URLs[0].Loc != webOrigin+"/blog/wawancara" || set.URLs[0].LastMod != "2026-10-31T10:00:00Z" ||
		set.URLs[1].Loc != webOrigin+"/blog/tips-cv" || set.URLs[1].LastMod != "2026-10-28T10:00:00Z" {
		t.Fatalf("urls = %+v", set.URLs)
	}
}

// TestTC_BLOG_1003_CMSPublishedAppearsPublicly: a blog article created as
// a draft through the CMS with a category is not public; once published
// it is listed, readable and in the sitemap with its category; archived
// it disappears again.
func TestTC_BLOG_1003_CMSPublishedAppearsPublicly(t *testing.T) {
	e := newEnv(t)
	tok := e.adminToken()
	code, r := e.do(t, http.MethodPost, "/admin/content", tok,
		`{"slug":"magang-pertama","title":"Magang Pertama","body":"# Magang\n\nSiapkan diri.","type":"blog","metadata":{"category":"internship"}}`)
	if code != http.StatusCreated {
		t.Fatalf("create = %d %s %+v", code, r.Error.Code, r.Errors)
	}
	created := decode[map[string]any](t, r.Data)
	id := created["id"].(string)
	if created["metadata"].(map[string]any)["category"] != "internship" {
		t.Fatalf("created metadata = %v", created["metadata"])
	}
	code, r = e.do(t, http.MethodGet, "/admin/content/"+id, tok, "")
	if code != http.StatusOK || decode[map[string]any](t, r.Data)["metadata"].(map[string]any)["category"] != "internship" {
		t.Fatalf("admin get = %d %s", code, r.Data)
	}
	code, r = e.do(t, http.MethodGet, "/admin/content?type=blog", tok, "")
	rows := decode[[]map[string]any](t, r.Data)
	if code != http.StatusOK || len(rows) != 1 || rows[0]["metadata"].(map[string]any)["category"] != "internship" {
		t.Fatalf("admin list = %d %v", code, rows)
	}
	code, r = e.do(t, http.MethodGet, "/content/blog", "", "")
	if code != http.StatusOK || string(r.Data) != "[]" {
		t.Fatalf("draft listed: %d %s", code, r.Data)
	}
	code, r = e.do(t, http.MethodGet, "/content/blog/magang-pertama", "", "")
	wantError(t, code, r, http.StatusNotFound, "NOT_FOUND")

	if code, r := e.do(t, http.MethodPost, "/admin/content/"+id+"/publish", tok, ""); code != http.StatusOK {
		t.Fatalf("publish = %d %s", code, r.Error.Code)
	}
	code, r = e.do(t, http.MethodGet, "/content/blog?category=internship", "", "")
	list := decode[[]map[string]any](t, r.Data)
	if code != http.StatusOK || len(list) != 1 || list[0]["slug"] != "magang-pertama" || list[0]["category"] != "internship" ||
		list[0]["excerpt"] != "Magang Siapkan diri." || list[0]["published_at"] == nil {
		t.Fatalf("public list = %d %v", code, list)
	}
	code, r = e.do(t, http.MethodGet, "/content/blog/magang-pertama", "", "")
	if code != http.StatusOK || decode[map[string]any](t, r.Data)["body"] != "# Magang\n\nSiapkan diri." {
		t.Fatalf("public detail = %d %s", code, r.Data)
	}
	if code := e.status(t, http.MethodGet, "/content/blog", ""); code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}

	code, r = e.do(t, http.MethodPatch, "/admin/content/"+id, tok, `{"metadata":{"category":"recipes"}}`)
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("unknown category = %d %s", code, r.Error.Code)
	}
	if code, r := e.do(t, http.MethodPatch, "/admin/content/"+id, tok, `{"status":"archived"}`); code != http.StatusOK {
		t.Fatalf("archive = %d %s", code, r.Error.Code)
	}
	code, r = e.do(t, http.MethodGet, "/content/blog", "", "")
	if code != http.StatusOK || string(r.Data) != "[]" {
		t.Fatalf("archived listed: %d %s", code, r.Data)
	}
	code, r = e.do(t, http.MethodGet, "/content/blog/magang-pertama", "", "")
	wantError(t, code, r, http.StatusNotFound, "NOT_FOUND")
}
