package jobs

// Sitemap sources (FR-320, NFR-803, API.md §6.14, slice S7). The transport
// renders the XML with the public web origin.

import (
	"context"
	"time"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// MaxSitemapURLs is the sitemaps.org limit of one sitemap file.
const MaxSitemapURLs = 50000

// SitemapEntry is one page of a sitemap: the slug of the page and its last
// change.
type SitemapEntry struct {
	Slug    string
	LastMod time.Time
}

// SitemapJobs lists the searchable public jobs, newest first.
func (s *Service) SitemapJobs(ctx context.Context) ([]SitemapEntry, error) {
	return s.d.Search.SitemapJobs(ctx, domain.JobToday(s.now()), MaxSitemapURLs)
}

// SitemapOrganizations lists the public organization profiles.
func (s *Service) SitemapOrganizations(ctx context.Context) ([]SitemapEntry, error) {
	return s.d.Search.SitemapOrganizations(ctx, MaxSitemapURLs)
}
