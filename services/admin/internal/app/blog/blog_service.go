package blog

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Service runs the public blog use cases. No actor is needed: the blog is
// public (ADR-0031 §3-§5).
type Service struct {
	store Store
}

// New builds a Service.
func New(s Store) *Service { return &Service{store: s} }

// List lists public articles of the category (empty means any), newest
// first, each with its excerpt and without its body (FR-1001).
func (s *Service) List(ctx context.Context, category string, p domain.PageRequest) (domain.Page[domain.BlogPost], error) {
	if category != "" && !slices.Contains(domain.BlogCategories, category) {
		return domain.Page[domain.BlogPost]{}, &domain.FieldError{Field: "category", Code: domain.CodeInvalid}
	}
	p = p.Normalize()
	items, total, err := s.store.ListPublishedBlog(ctx, category, p.Offset(), p.PerPage)
	if err != nil {
		return domain.Page[domain.BlogPost]{}, err
	}
	for i := range items {
		items[i].Excerpt = Excerpt(items[i].Body, items[i].BodyCut, items[i].SEODescription)
		items[i].Body, items[i].BodyCut = "", false
	}
	return domain.Page[domain.BlogPost]{Items: items, Meta: domain.NewPageMeta(p, total)}, nil
}

// Get returns the public article with the slug; anything else is
// domain.ErrNotFound (FR-1002).
func (s *Service) Get(ctx context.Context, slug string) (domain.BlogPost, error) {
	post, err := s.store.GetPublishedBlog(ctx, slug)
	if err != nil {
		return domain.BlogPost{}, err
	}
	post.Excerpt = Excerpt(post.Body, false, post.SEODescription)
	return post, nil
}

// Sitemap returns the sitemap entries of the public articles, at most
// domain.BlogSitemapLimit, newest first (ADR-0031 §5).
func (s *Service) Sitemap(ctx context.Context) ([]domain.BlogSitemapEntry, error) {
	return s.store.BlogSitemap(ctx, domain.BlogSitemapLimit)
}

var (
	fencePattern    = regexp.MustCompile("^(```|~~~)")
	rulePattern     = regexp.MustCompile(`^([-*_])(\s*[-*_]){2,}$`)
	headingPattern  = regexp.MustCompile(`^#{1,3}\s+`)
	quotePattern    = regexp.MustCompile(`^(>\s?)+`)
	bulletPattern   = regexp.MustCompile(`^([-*+]|\d+[.)])\s+`)
	imagePattern    = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	linkPattern     = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	underscorePairs = regexp.MustCompile(`(^|[^\p{L}\p{N}_])_{1,2}([^_\s](?:[^_]*[^_\s])?)_{1,2}($|[^\p{L}\p{N}_])`)
)

// Excerpt is the summary of an article (ADR-0031 §3): the SEO description
// when it is set and not blank, else the first domain.BlogExcerptLen
// characters of the body without markdown markers. A cut text ends with
// "…"; cut tells that body is itself only the start of a longer body.
func Excerpt(body string, cut bool, seoDescription *string) string {
	if seoDescription != nil {
		if d := strings.TrimSpace(*seoDescription); d != "" {
			return d
		}
	}
	text := plainText(body, false)
	if text == "" {
		// A body of headings only still has a summary: its heading text.
		text = plainText(body, true)
	}
	if utf8.RuneCountInString(text) > domain.BlogExcerptLen {
		r := []rune(text)[:domain.BlogExcerptLen]
		return strings.TrimRightFunc(string(r), unicode.IsSpace) + "…"
	}
	if cut && text != "" {
		return text + "…"
	}
	return text
}

// plainText removes the markers of the ADR-0030 §9 markdown subset
// (heading lines, also inside a quote, are left out unless headings is
// set, then only their markers are; emphasis, inline and fenced code, lists, links, blockquotes)
// and joins the text with single spaces.
func plainText(md string, headings bool) string {
	var words []string
	for line := range strings.SplitSeq(md, "\n") {
		line = strings.TrimSpace(line)
		if fencePattern.MatchString(line) || rulePattern.MatchString(line) {
			continue
		}
		line = strings.TrimSpace(quotePattern.ReplaceAllString(line, ""))
		if headingPattern.MatchString(line) {
			if !headings {
				continue
			}
			line = headingPattern.ReplaceAllString(line, "")
		}
		line = bulletPattern.ReplaceAllString(line, "")
		line = imagePattern.ReplaceAllString(line, "$1")
		line = linkPattern.ReplaceAllString(line, "$1")
		line = strings.NewReplacer("**", "", "*", "", "`", "").Replace(line)
		line = underscorePairs.ReplaceAllString(line, "$1$2$3")
		words = append(words, strings.Fields(line)...)
	}
	return strings.Join(words, " ")
}
