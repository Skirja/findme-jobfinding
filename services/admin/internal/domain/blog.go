package domain

import "time"

// ContentTypeBlog is the content type of blog articles (ADR-0031 §1).
const ContentTypeBlog = "blog"

// Public blog limits (ADR-0031 §3, §5).
const (
	// BlogExcerptLen is the number of characters of a body excerpt; a
	// longer text is cut and ends with "…".
	BlogExcerptLen = 200
	// BlogBodyPrefixLen is how many body characters a list row reads to
	// build the excerpt, so a page of long articles stays small.
	BlogBodyPrefixLen = 2000
	// BlogSitemapLimit is the maximum number of URLs of the blog sitemap.
	BlogSitemapLimit = 50_000
)

// BlogCategories are the values of metadata.category (ADR-0031 §2).
var BlogCategories = []string{"career_tips", "cv_resume", "interview", "internship", "workplace"}

// BlogPost is a public blog article: a live, published blog content item
// (ADR-0031 §1). The author is never exposed.
type BlogPost struct {
	Slug           string
	Title          string
	Body           string
	Excerpt        string
	Category       *string
	SEOTitle       *string
	SEODescription *string
	OGImage        *string
	PublishedAt    time.Time
	UpdatedAt      time.Time
	// BodyCut is set on list rows read by a store: Body holds only the
	// first BlogBodyPrefixLen characters and the body is longer.
	BodyCut bool
}

// BlogSitemapEntry is one URL of the blog sitemap.
type BlogSitemapEntry struct {
	Slug    string
	LastMod time.Time
}
