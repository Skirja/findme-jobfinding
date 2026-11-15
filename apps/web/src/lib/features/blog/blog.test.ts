import { describe, expect, it } from 'vitest';
import { defaults } from 'sveltekit-superforms';
import { zod4 } from 'sveltekit-superforms/adapters';
import {
	contentBody,
	contentForm,
	contentHasCategory,
	contentSchema
} from '#lib/features/admin/schemas.js';
import type { AdminContent, ContentForm } from '#lib/features/admin/types.js';
import { renderMarkdown } from '#lib/features/cms/markdown.js';
import { m } from '#lib/paraglide/messages.js';
import { articleDescription, articleJsonLd, articleTitle } from './jsonld';
import { blogCategoryLabel } from './labels';
import {
	BLOG_CATEGORIES,
	BLOG_PER_PAGE,
	blogApiQuery,
	blogParamsSchema,
	blogSearch,
	pageItems,
	parseBlogParams
} from './params';
import type { BlogPost } from './types';

const sp = (q: string) => new URLSearchParams(q);

describe('blog index state in the URL (TC-BLOG-1001)', () => {
	it('mirrors the BlogCategory enum of the contract', () => {
		expect(BLOG_CATEGORIES).toEqual([
			'career_tips',
			'cv_resume',
			'interview',
			'internship',
			'workplace'
		]);
		for (const c of BLOG_CATEGORIES) {
			expect(blogParamsSchema.shape.category.safeParse(c).success).toBe(true);
		}
		expect(blogParamsSchema.shape.category.safeParse('news').success).toBe(false);
		expect(blogParamsSchema.shape.category.safeParse(null).success).toBe(true);
	});

	it('reads the category and the page', () => {
		expect(parseBlogParams(sp('category=interview&page=3'))).toEqual({
			category: 'interview',
			page: 3
		});
	});

	it('defaults to all categories on the first page', () => {
		expect(parseBlogParams(sp(''))).toEqual({ category: null, page: 1 });
	});

	it('drops a value the API would refuse, so a stale link still lists articles', () => {
		expect(parseBlogParams(sp('category=news&page=0'))).toEqual({ category: null, page: 1 });
		expect(parseBlogParams(sp('category=Interview&page=-2'))).toEqual({
			category: null,
			page: 1
		});
		expect(parseBlogParams(sp('page=abc'))).toEqual({ category: null, page: 1 });
		expect(parseBlogParams(sp('page=99999999999'))).toEqual({ category: null, page: 1 });
	});

	it('writes the state back to a short query', () => {
		expect(blogSearch({ category: null, page: 1 })).toBe('');
		expect(blogSearch({ category: 'cv_resume', page: 1 })).toBe('?category=cv_resume');
		expect(blogSearch({ category: null, page: 2 })).toBe('?page=2');
		expect(blogSearch({ category: 'workplace', page: 4 })).toBe('?category=workplace&page=4');
	});

	it('builds the GET /content/blog query within the page size limits', () => {
		expect(blogApiQuery({ category: null, page: 1 })).toEqual({
			page: 1,
			per_page: BLOG_PER_PAGE
		});
		expect(blogApiQuery({ category: 'internship', page: 2 })).toEqual({
			category: 'internship',
			page: 2,
			per_page: BLOG_PER_PAGE
		});
		expect(BLOG_PER_PAGE).toBeGreaterThanOrEqual(1);
		expect(BLOG_PER_PAGE).toBeLessThanOrEqual(100);
	});

	it('numbers the pages with gaps around the current one', () => {
		expect(pageItems(1, 1)).toEqual([1]);
		expect(pageItems(2, 5)).toEqual([1, 2, 3, 4, 5]);
		expect(pageItems(1, 10)).toEqual([1, 2, 'gap', 10]);
		expect(pageItems(5, 10)).toEqual([1, 'gap', 4, 5, 6, 'gap', 10]);
		expect(pageItems(10, 10)).toEqual([1, 'gap', 9, 10]);
		expect(pageItems(3, 10)).toEqual([1, 2, 3, 4, 'gap', 10]);
	});

	it('labels every category', () => {
		for (const c of BLOG_CATEGORIES) {
			expect(blogCategoryLabel(c)).not.toBe('');
		}
		expect(blogCategoryLabel('interview')).toBe(m.blog_category_interview());
	});
});

function post(over: Partial<BlogPost> = {}): BlogPost {
	return {
		slug: 'tips-wawancara',
		title: 'Tips wawancara',
		body: '# Tips\n\nBersiap **lebih awal**.',
		excerpt: 'Bersiap lebih awal.',
		category: 'interview',
		seo_title: null,
		seo_description: null,
		og_image: null,
		published_at: '2026-11-01T03:00:00Z',
		updated_at: '2026-11-02T04:00:00Z',
		...over
	};
}

describe('article SEO and Article JSON-LD (TC-BLOG-1002)', () => {
	const url = 'https://findme.example/blog/tips-wawancara';
	const origin = 'https://findme.example';

	it('describes the article by its SEO description, else its excerpt', () => {
		expect(articleDescription(post())).toBe('Bersiap lebih awal.');
		expect(articleDescription(post({ seo_description: 'Panduan wawancara.' }))).toBe(
			'Panduan wawancara.'
		);
	});

	it('titles the article by its SEO title, else its title', () => {
		expect(articleTitle(post())).toBe('Tips wawancara');
		expect(articleTitle(post({ seo_title: 'Tips wawancara kerja' }))).toBe('Tips wawancara kerja');
	});

	it('is a schema.org Article with the required fields', () => {
		const ld = JSON.parse(
			articleJsonLd(post({ og_image: 'https://cdn.example/a.png' }), url, origin)
		);
		expect(ld).toEqual({
			'@context': 'https://schema.org',
			'@type': 'Article',
			headline: 'Tips wawancara',
			description: 'Bersiap lebih awal.',
			datePublished: '2026-11-01T03:00:00Z',
			dateModified: '2026-11-02T04:00:00Z',
			image: 'https://cdn.example/a.png',
			mainEntityOfPage: { '@type': 'WebPage', '@id': url },
			publisher: { '@type': 'Organization', name: 'FINDME', url: origin }
		});
	});

	it('leaves the image out when there is none', () => {
		const ld = JSON.parse(articleJsonLd(post(), url, origin));
		expect(ld).not.toHaveProperty('image');
		expect(ld.description).toBe('Bersiap lebih awal.');
	});

	it('can never close its script element', () => {
		const out = articleJsonLd(post({ title: '</script><script>alert(1)</script>' }), url, origin);
		expect(out).not.toContain('<');
		expect(JSON.parse(out).headline).toBe('</script><script>alert(1)</script>');
	});
});

function content(over: Partial<AdminContent> = {}): AdminContent {
	return {
		id: '01990000-0000-7000-8000-000000001001',
		slug: 'tips-cv',
		title: 'Tips CV',
		body: 'Isi',
		type: 'blog',
		status: 'draft',
		parent_id: null,
		metadata: {},
		author_id: '01990000-0000-7000-8000-000000000001',
		published_at: null,
		created_at: '2026-11-01T00:00:00Z',
		updated_at: '2026-11-01T00:00:00Z',
		...over
	} as AdminContent;
}

describe('blog category in the CMS editor (TC-BLOG-1003)', () => {
	it('is offered for blog items only', () => {
		expect(contentHasCategory('blog')).toBe(true);
		for (const t of ['page', 'faq', 'terms', 'privacy'] as const) {
			expect(contentHasCategory(t)).toBe(false);
		}
	});

	it('builds the editor form with Superforms (no empty category crash)', () => {
		const form = defaults(contentForm(null), zod4(contentSchema));
		expect(form.data.category).toBe('');
	});

	it('starts from the item metadata', () => {
		expect(contentForm(content({ metadata: { category: 'cv_resume' } })).category).toBe(
			'cv_resume'
		);
		expect(contentForm(content()).category).toBe('');
		expect(contentForm(null).category).toBe('');
	});

	it('accepts a category of the enum or none, and refuses any other value', () => {
		const base = contentForm(content());
		expect(contentSchema.safeParse({ ...base, category: 'interview' }).success).toBe(true);
		expect(contentSchema.safeParse({ ...base, category: '' }).success).toBe(true);
		expect(contentSchema.safeParse({ ...base, category: 'news' }).success).toBe(false);
	});

	it('sends the category in the metadata of a blog item', () => {
		const f: ContentForm = { ...contentForm(content()), category: 'internship', seo_title: 'SEO' };
		expect(contentBody(f).metadata).toEqual({ seo_title: 'SEO', category: 'internship' });
	});

	it('sends no category when none is chosen or the item is not a blog article', () => {
		const f: ContentForm = contentForm(content());
		expect(contentBody({ ...f, category: '' }).metadata).toEqual({});
		expect(contentBody({ ...f, type: 'page', category: 'interview' }).metadata).toEqual({});
	});
});

describe('article body keeps a single h1 (TC-BLOG-1002)', () => {
	it('moves markdown headings one level down', () => {
		const html = renderMarkdown('# Judul\n\n## Bagian\n\nTeks', 1);
		expect(html).toContain('<h2>Judul</h2>');
		expect(html).toContain('<h3>Bagian</h3>');
		expect(html).not.toContain('<h1>');
	});

	it('leaves headings as they are without a shift', () => {
		expect(renderMarkdown('# Judul')).toBe('<h1>Judul</h1>');
	});
});
