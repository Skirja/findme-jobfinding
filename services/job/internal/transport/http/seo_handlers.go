package httptransport

import (
	"bytes"
	"context"
	"encoding/xml"
	"net/url"
	"strings"
	"time"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/transport/http/gen"
)

// SEO endpoints at the origin root (API.md §6.14, FR-320, NFR-803,
// NFR-804). Locations are absolute URLs of the public web origin.

const seoCache = "public, max-age=3600"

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

type sitemapIndex struct {
	XMLName  xml.Name     `xml:"sitemapindex"`
	NS       string       `xml:"xmlns,attr"`
	Sitemaps []sitemapURL `xml:"sitemap"`
}

// renderXML encodes v with the XML declaration (encoding/xml escapes the
// text, so a slug or URL can never break the document).
func renderXML(v any) (gen.XmlApplicationxmlResponse, error) {
	var b bytes.Buffer
	b.WriteString(xml.Header)
	if err := xml.NewEncoder(&b).Encode(v); err != nil {
		return gen.XmlApplicationxmlResponse{}, err
	}
	cc := seoCache
	return gen.XmlApplicationxmlResponse{
		Body: bytes.NewReader(b.Bytes()), ContentLength: int64(b.Len()),
		Headers: gen.XmlResponseHeaders{CacheControl: &cc},
	}, nil
}

// pageURL is the absolute URL of a web page of the given section.
func (s *Server) pageURL(section, slug string) string {
	return s.origin + "/" + section + "/" + url.PathEscape(slug)
}

func (s *Server) urlSet(section string, entries []jobs.SitemapEntry) (gen.XmlApplicationxmlResponse, error) {
	set := urlSet{NS: sitemapNS, URLs: make([]sitemapURL, len(entries))}
	for i, e := range entries {
		set.URLs[i] = sitemapURL{Loc: s.pageURL(section, e.Slug), LastMod: e.LastMod.UTC().Format(time.RFC3339)}
	}
	return renderXML(set)
}

// GetSitemapIndex implements gen.StrictServerInterface.
func (s *Server) GetSitemapIndex(context.Context, gen.GetSitemapIndexRequestObject) (gen.GetSitemapIndexResponseObject, error) {
	idx := sitemapIndex{NS: sitemapNS}
	for _, p := range []string{"/sitemaps/jobs.xml", "/sitemaps/organizations.xml", "/sitemaps/blog.xml"} {
		idx.Sitemaps = append(idx.Sitemaps, sitemapURL{Loc: s.origin + p})
	}
	r, err := renderXML(idx)
	if err != nil {
		return nil, err
	}
	return gen.GetSitemapIndex200ApplicationxmlResponse{XmlApplicationxmlResponse: r}, nil
}

// GetJobsSitemap implements gen.StrictServerInterface.
func (s *Server) GetJobsSitemap(ctx context.Context, _ gen.GetJobsSitemapRequestObject) (gen.GetJobsSitemapResponseObject, error) {
	entries, err := s.jobs.SitemapJobs(ctx)
	if err != nil {
		return nil, err
	}
	r, err := s.urlSet("jobs", entries)
	if err != nil {
		return nil, err
	}
	return gen.GetJobsSitemap200ApplicationxmlResponse{XmlApplicationxmlResponse: r}, nil
}

// GetOrganizationsSitemap implements gen.StrictServerInterface.
func (s *Server) GetOrganizationsSitemap(ctx context.Context, _ gen.GetOrganizationsSitemapRequestObject) (gen.GetOrganizationsSitemapResponseObject, error) {
	entries, err := s.jobs.SitemapOrganizations(ctx)
	if err != nil {
		return nil, err
	}
	r, err := s.urlSet("organizations", entries)
	if err != nil {
		return nil, err
	}
	return gen.GetOrganizationsSitemap200ApplicationxmlResponse{XmlApplicationxmlResponse: r}, nil
}

// privateAreas are the authenticated app routes crawlers must skip, in
// both locales (the English UI lives under /en).
var privateAreas = []string{
	"/seeker/", "/employer/", "/campus/", "/admin/", "/account/", "/notifications/", "/invitations/",
	"/login", "/register", "/forgot-password", "/reset-password", "/verify-email", "/oauth/",
}

// GetRobots implements gen.StrictServerInterface.
func (s *Server) GetRobots(context.Context, gen.GetRobotsRequestObject) (gen.GetRobotsResponseObject, error) {
	var b strings.Builder
	b.WriteString("User-agent: *\nAllow: /\nDisallow: /api/\n")
	for _, prefix := range []string{"", "/en"} {
		for _, p := range privateAreas {
			b.WriteString("Disallow: " + prefix + p + "\n")
		}
	}
	b.WriteString("\nSitemap: " + s.origin + "/sitemap.xml\n")
	cc := seoCache
	return gen.GetRobots200TextResponse{Body: b.String(), Headers: gen.GetRobots200ResponseHeaders{CacheControl: &cc}}, nil
}
