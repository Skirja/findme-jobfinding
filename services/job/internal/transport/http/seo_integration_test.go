//go:build integration

package httptransport_test

import (
	"encoding/json"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type rawResponse struct {
	status int
	header http.Header
	body   string
}

// raw sends a GET from the client IP ip (empty: the httptest default) and
// returns the body as text.
func (e *searchEnv) raw(t *testing.T, path, ip string) rawResponse {
	t.Helper()
	rec := e.get(t, path, ip, "")
	return rawResponse{status: rec.Code, header: rec.Header(), body: rec.Body.String()}
}

// rawJSON is a GET from client IP ip with an optional bearer token.
func (e *searchEnv) rawJSON(t *testing.T, path, ip, token string) response {
	t.Helper()
	rec := e.get(t, path, ip, token)
	out := response{Status: rec.Code, Header: rec.Header()}
	if err := json.Unmarshal(rec.Body.Bytes(), &out.Body); err != nil {
		t.Fatalf("GET %s: body is not JSON: %q", path, rec.Body.String())
	}
	return out
}

func (e *searchEnv) get(t *testing.T, path, ip, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	if ip != "" {
		req.RemoteAddr = ip + ":40000"
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

const sitemapNS = "http://www.sitemaps.org/schemas/sitemap/0.9"

// The sitemaps.org 0.9 schema (sitemap.xsd, siteindex.xsd): a urlset of url
// or a sitemapindex of sitemap, each with a required absolute loc of at most
// 2,048 characters and an optional W3C datetime lastmod; at most 50,000
// entries.
type urlset struct {
	XMLName xml.Name `xml:"urlset"`
	URLs    []entry  `xml:"url"`
}

type sitemapIndex struct {
	XMLName  xml.Name `xml:"sitemapindex"`
	Sitemaps []entry  `xml:"sitemap"`
}

type entry struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod"`
	Extra   []any  `xml:",any"`
}

// validateSitemap checks a document against the sitemaps.org schema rules
// and returns its locations.
func validateSitemap(t *testing.T, r rawResponse, index bool) []string {
	t.Helper()
	if r.status != 200 {
		t.Fatalf("status %d: %s", r.status, r.body)
	}
	if ct := r.header.Get("Content-Type"); !strings.HasPrefix(ct, "application/xml") {
		t.Fatalf("content type %q", ct)
	}
	if !strings.HasPrefix(r.body, xml.Header[:len(xml.Header)-1]) {
		t.Fatalf("missing XML declaration: %q", r.body[:min(80, len(r.body))])
	}
	var entries []entry
	var root xml.Name
	if index {
		var d sitemapIndex
		if err := xml.Unmarshal([]byte(r.body), &d); err != nil {
			t.Fatalf("not a sitemap index: %v\n%s", err, r.body)
		}
		entries, root = d.Sitemaps, d.XMLName
	} else {
		var d urlset
		if err := xml.Unmarshal([]byte(r.body), &d); err != nil {
			t.Fatalf("not a urlset: %v\n%s", err, r.body)
		}
		entries, root = d.URLs, d.XMLName
	}
	if root.Space != sitemapNS {
		t.Fatalf("namespace %q", root.Space)
	}
	if len(entries) > 50000 {
		t.Fatalf("%d entries", len(entries))
	}
	locs := make([]string, len(entries))
	for i, en := range entries {
		u, err := url.Parse(en.Loc)
		if err != nil || !u.IsAbs() || len(en.Loc) > 2048 || u.Host != "findme.test" {
			t.Fatalf("bad loc %q", en.Loc)
		}
		if en.LastMod != "" {
			if _, err := time.Parse(time.RFC3339, en.LastMod); err != nil {
				t.Fatalf("lastmod %q is not a W3C datetime", en.LastMod)
			}
		}
		if len(en.Extra) > 0 {
			t.Fatalf("unknown elements in %v", en)
		}
		locs[i] = en.Loc
	}
	return locs
}

// TC-JOB-320: the sitemap index, the job and organization sitemaps and
// robots.txt, served by Job at the origin root.
func TestTC_JOB_320_SitemapsAndRobots(t *testing.T) {
	e := newSearchEnv(t)
	_, tok := e.employer(t, "Sitemap Co")
	_, slug := e.post(t, tok, map[string]any{"title": "Mapped Job", "description": longDesc})
	e.post(t, tok, map[string]any{"title": "Mapped & <Escaped> Job", "description": longDesc})

	idx := validateSitemap(t, e.raw(t, "/sitemap.xml", ""), true)
	wantIdx := []string{testOrigin + "/sitemaps/jobs.xml", testOrigin + "/sitemaps/organizations.xml", testOrigin + "/sitemaps/blog.xml"}
	if !sameSet(idx, wantIdx) {
		t.Fatalf("index = %v", idx)
	}

	jobsMap := e.raw(t, "/sitemaps/jobs.xml", "")
	locs := validateSitemap(t, jobsMap, false)
	if len(locs) != 2 || !strings.Contains(strings.Join(locs, " "), testOrigin+"/jobs/"+slug) {
		t.Fatalf("jobs sitemap = %v", locs)
	}
	if cc := jobsMap.header.Get("Cache-Control"); cc != "public, max-age=3600" {
		t.Fatalf("cache control %q", cc)
	}

	orgs := validateSitemap(t, e.raw(t, "/sitemaps/organizations.xml", ""), false)
	if !sameSet(orgs, []string{testOrigin + "/organizations/sitemap-co"}) {
		t.Fatalf("organizations sitemap = %v", orgs)
	}

	r := e.raw(t, "/robots.txt", "")
	if r.status != 200 || !strings.HasPrefix(r.header.Get("Content-Type"), "text/plain") {
		t.Fatalf("robots: %d %s", r.status, r.header.Get("Content-Type"))
	}
	for _, line := range []string{"User-agent: *", "Allow: /", "Disallow: /api/", "Disallow: /seeker/", "Disallow: /employer/",
		"Disallow: /campus/", "Disallow: /admin/", "Disallow: /en/seeker/", "Sitemap: " + testOrigin + "/sitemap.xml"} {
		if !strings.Contains(r.body, line+"\n") {
			t.Fatalf("robots.txt lacks %q:\n%s", line, r.body)
		}
	}

	t.Run("only GET", func(t *testing.T) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/sitemap.xml", strings.NewReader(""))
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusNotFound {
			t.Fatalf("POST sitemap = %d", rec.Code)
		}
	})
}
