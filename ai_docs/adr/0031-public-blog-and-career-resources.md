# ADR-0031: Public blog and career resources

- **Status:** Proposed (agent decision under the `impl-todo` delegation; the owner may revert any point at PR review)
- **Date:** 2026-11-15
- **Deciders:** agent (S19), pending owner review

## Context
S19 (FR-1001–FR-1003) publishes the CMS blog articles of S18 (ADR-0030 §8) on public pages. API.md §10.9 lists `GET /content/blog`, `GET /content/blog/{slug}` and `GET /sitemaps/blog.xml`, but leaves these points open:
- which content is "blog articles and career resources": `admin.cms_content.type` has `page|blog|faq|terms|privacy` and no career-resource type;
- the TODO asks for categories on the blog index, but `admin.cms_content` has no category column and the CMS metadata has no category field;
- the shape of a list row and of the detail (excerpt, author, SEO fields);
- the sitemap rules (URL form, `lastmod`, size, cache);
- how the public page renders the markdown body (no markdown library is allowed without the owner, ADR-0030 §9).

## Options considered
1. **Career resources:** (a) a new content type `resource` (migration on the CHECK, CMS contract change); (b) career resources are `blog` articles grouped by category. Chosen: (b); FR-1001 calls the blog "career tips articles", so one type is enough.
2. **Categories:** (a) a new `category` column (migration); (b) parent items as categories (`parent_id` → a `page`; conflates the page tree with taxonomy and needs a lookup per row); (c) an optional `metadata.category` from a fixed list, labelled in `id`/`en` by the web app. Chosen: (c); `metadata` is JSONB already, no migration, and a fixed list keeps labels translatable and filter URLs stable.
3. **Markdown:** (a) a library (new category, needs the owner); (b) reuse the in-house renderer of ADR-0030 §9 that escapes all HTML first. Chosen: (b).

## Decision
1. **Public content.** A public article is a `cms_content` row with `type = 'blog'`, `status = 'published'`, `deleted_at IS NULL`. Drafts, archived, deleted and non-blog items are never public: the detail answers `404 NOT_FOUND`, the list and the sitemap leave them out.
2. **Category.** `ContentMetadata` gains an optional `category` with the values `career_tips`, `cv_resume`, `interview`, `internship`, `workplace`. The CMS editor (S18) shows it for blog items. An article without a category is listed only without a category filter.
3. **List.** `GET /content/blog` (public, no token needed): `category` (one of the values above, else `422`), `page`, `per_page` (§1.6, default 20, max 100). Order `published_at DESC, id DESC`. A row is `{slug, title, excerpt, category, og_image, published_at, updated_at}`. `excerpt` is `metadata.seo_description` when set, else the first 200 characters of the body as plain text: heading lines of the subset (`#`–`###`, also inside a quote) are left out (the first one usually repeats the title) and the other markdown markers removed; a body of headings only uses the heading text (a cut ends with `…`). The author is not exposed.
4. **Detail.** `GET /content/blog/{slug}`: `{slug, title, body, excerpt, category, seo_title, seo_description, og_image, published_at, updated_at}`. An unknown or non-public slug is `404 NOT_FOUND`.
5. **Sitemap.** `GET /sitemaps/blog.xml` (absolute, no envelope, `application/xml`): absolute `FINDME_WEB_ORIGIN/blog/{slug}` URLs of public articles, `lastmod` = `updated_at` (RFC 3339), newest first, at most 50,000 URLs, `Cache-Control: public, max-age=3600`, same format as the Job sitemaps (API §6.14).
6. **Web.** `/blog` (index with category chips and numbered pagination; `?category=&page=` in the URL) and `/blog/[slug]` (article) are SPA routes in `(public)`, also under `/en`. The article page sets `<title>`, meta description, canonical URL of the page's locale (`/blog/{slug}`, or `/en/blog/{slug}` under `/en`, with `hreflang` alternates, the same rule as the shared `Meta` component, NFR-805), Open Graph (`og:type=article`, title, description, url, image) and `Article` JSON-LD (`headline`, `description`, `datePublished`, `dateModified`, `image`, `mainEntityOfPage`, `publisher` FINDME) through `<svelte:head>` (TDD §7, NFR-8xx). The body is rendered with the ADR-0030 §9 renderer, its headings moved one level down (`#` → `h2`) so the page keeps a single `h1`, the article title. The index requests 12 articles per page (a grid of 1–3 columns).
7. **FR-1003** is the S18 CMS CRUD; S19 adds only the category field and the test `TC-BLOG-1003` (an article published through the CMS appears on the public list, an unpublished one does not).

## Consequences
- Positive: no migration, no new dependency, no new service or RPC; the public endpoints read only `admin.cms_content`.
- Negative / costs: categories are a fixed list; a new category needs a contract change. The markdown subset stays limited.
- Follow-ups: the owner may replace the renderer with a library later, or promote `category` to a column if editors need free categories.

## Alternatives considered
| Option | Why not chosen |
|---|---|
| New `resource` content type | FR-1001 treats career tips as blog articles; a second type adds a migration for no behaviour |
| `category` column | Needs a migration while JSONB metadata already exists |
| Parent pages as categories | Mixes the page tree with taxonomy; costs a lookup per row |
