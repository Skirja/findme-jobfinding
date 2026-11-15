package httptransport

import (
	"bytes"
	"context"
	"encoding/xml"
	"net/url"
	"time"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/transport/http/gen"
)

// Public blog endpoints of S19 (FR-1001, FR-1002, ADR-0031). They need no
// token; the contract marks them `security: []`.

// blogSitemapCache is the Cache-Control of the blog sitemap (ADR-0031 §5),
// as for the Job sitemaps (API.md §6.14).
const blogSitemapCache = "public, max-age=3600"

const sitemapNS = "http://www.sitemaps.org/schemas/sitemap/0.9"

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

type urlSet struct {
	XMLName xml.Name     `xml:"urlset"`
	NS      string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

// ListBlogPosts implements FR-1001.
func (s *Server) ListBlogPosts(ctx context.Context, req gen.ListBlogPostsRequestObject) (gen.ListBlogPostsResponseObject, error) {
	p := req.Params
	res, err := s.blog.List(ctx, str(p.Category), page(p.Page, p.PerPage))
	if err != nil {
		return nil, mapErr(err)
	}
	data := make([]gen.BlogPostSummary, len(res.Items))
	for i, b := range res.Items {
		data[i] = gen.BlogPostSummary{
			Slug: b.Slug, Title: b.Title, Excerpt: b.Excerpt, Category: category(b.Category), OgImage: b.OGImage,
			PublishedAt: b.PublishedAt, UpdatedAt: b.UpdatedAt,
		}
	}
	return gen.ListBlogPosts200JSONResponse{Success: true, Data: data, Meta: meta(res.Meta)}, nil
}

// GetBlogPost implements FR-1002: anything but a public article is 404.
func (s *Server) GetBlogPost(ctx context.Context, req gen.GetBlogPostRequestObject) (gen.GetBlogPostResponseObject, error) {
	b, err := s.blog.Get(ctx, req.Slug)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.GetBlogPost200JSONResponse{Success: true, Data: gen.BlogPost{
		Slug: b.Slug, Title: b.Title, Body: b.Body, Excerpt: b.Excerpt, Category: category(b.Category),
		SeoTitle: b.SEOTitle, SeoDescription: b.SEODescription, OgImage: b.OGImage,
		PublishedAt: b.PublishedAt, UpdatedAt: b.UpdatedAt,
	}}, nil
}

// GetBlogSitemap implements the blog sitemap (FR-1002, NFR-803, ADR-0031
// §5): absolute /blog/{slug} URLs of the web origin, no envelope.
func (s *Server) GetBlogSitemap(ctx context.Context, _ gen.GetBlogSitemapRequestObject) (gen.GetBlogSitemapResponseObject, error) {
	entries, err := s.blog.Sitemap(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	set := urlSet{NS: sitemapNS, URLs: make([]sitemapURL, len(entries))}
	for i, e := range entries {
		set.URLs[i] = sitemapURL{Loc: s.origin + "/blog/" + url.PathEscape(e.Slug), LastMod: e.LastMod.UTC().Format(time.RFC3339)}
	}
	// encoding/xml escapes the text, so a slug can never break the document.
	var b bytes.Buffer
	b.WriteString(xml.Header)
	if err := xml.NewEncoder(&b).Encode(set); err != nil {
		return nil, err
	}
	cc := blogSitemapCache
	return gen.GetBlogSitemap200ApplicationxmlResponse{XmlApplicationxmlResponse: gen.XmlApplicationxmlResponse{
		Body: bytes.NewReader(b.Bytes()), ContentLength: int64(b.Len()),
		Headers: gen.XmlResponseHeaders{CacheControl: &cc},
	}}, nil
}

// category is the contract form of a stored category; a value outside
// the list (never written by the CMS) is left out.
func category(c *string) *gen.BlogCategory {
	if c == nil {
		return nil
	}
	v := gen.BlogCategory(*c)
	if !v.Valid() {
		return nil
	}
	return &v
}
