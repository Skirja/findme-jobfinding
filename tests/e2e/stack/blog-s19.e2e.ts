import { expect, test, type Browser, type Page } from '@playwright/test';
import { submitLogin } from '../support/ratelimit';

// S19 (ADR-0031): the public blog. The S1 seed has admin@findme.local; every seeded password
// is DemoPass123!. The articles are created by the test (unique per run) through the CMS of
// S18, so the seeded content stays as it is.
const SEED_PASSWORD = 'DemoPass123!';
const ADMIN = 'admin@findme.local';

function stamp(): string {
	return `${Date.now()}${Math.floor(Math.random() * 1000)}`;
}

async function adminPage(browser: Browser): Promise<Page> {
	const ctx = await browser.newContext();
	const page = await ctx.newPage();
	await page.goto('/login');
	await page.getByLabel('Email').fill(ADMIN);
	await page.getByLabel('Kata sandi').fill(SEED_PASSWORD);
	await submitLogin(page, () => page.getByRole('button', { name: 'Masuk' }).last().click());
	await expect(page).toHaveURL(/\/admin\/dashboard$/);
	return page;
}

/** Creates a blog item in the CMS; returns the editor URL. */
async function createBlogItem(
	admin: Page,
	item: { slug: string; title: string; body: string; category: string; seo?: string }
): Promise<string> {
	await admin.goto('/admin/cms/new');
	await admin.getByTestId('cms-title').fill(item.title);
	await admin.getByTestId('cms-slug').fill(item.slug);
	// FR-1003: the category is offered for blog items only.
	await admin.getByTestId('cms-field-type').selectOption('page');
	await expect(admin.getByTestId('cms-field-category')).toHaveCount(0);
	await admin.getByTestId('cms-field-type').selectOption('blog');
	await admin.getByTestId('cms-field-category').selectOption(item.category);
	await admin.getByTestId('cms-body').fill(item.body);
	if (item.seo) await admin.getByTestId('cms-seo-description').fill(item.seo);
	await admin.getByTestId('cms-save').click();
	await expect(admin.getByText('Konten dibuat.')).toBeVisible();
	await expect(admin).toHaveURL(/\/admin\/cms\/[0-9a-f-]{36}$/);
	await expect(admin.getByTestId('cms-current-status')).toHaveText('Draf');
	// The category is kept in the item metadata.
	await admin.reload();
	await expect(admin.getByTestId('cms-field-category')).toHaveValue(item.category);
	return admin.url();
}

// TC-BLOG-1001 TC-BLOG-1002 TC-BLOG-1003: an article published through the CMS with a
// category is listed on /blog and in its category only, opens at /blog/<slug> with its SEO
// tags and Article JSON-LD, and is in the blog sitemap; a draft stays a 404 and out of both.
test('TC-BLOG-1001 TC-BLOG-1002 TC-BLOG-1003 publish an article and read it publicly', async ({
	browser
}) => {
	test.setTimeout(120_000);
	const tag = stamp();
	const slug = `e2e-wawancara-${tag}`;
	const title = `Tips wawancara ${tag}`;
	const draftSlug = `e2e-draf-${tag}`;
	const draftTitle = `Draf artikel ${tag}`;
	const description = `Panduan wawancara kerja pertama ${tag}.`;

	const admin = await adminPage(browser);
	const publishedEditor = await createBlogItem(admin, {
		slug,
		title,
		body: '# Bersiap\n\nRiset perusahaan **lebih awal**. <script>alert(1)</script>',
		category: 'interview',
		seo: description
	});
	await admin.getByTestId('cms-publish').click();
	await expect(admin.getByText('Konten diterbitkan.')).toBeVisible();
	await expect(admin.getByTestId('cms-current-status')).toHaveText('Terbit');

	const draftEditor = await createBlogItem(admin, {
		slug: draftSlug,
		title: draftTitle,
		body: 'Belum siap.',
		category: 'interview'
	});

	const visitor = await (await browser.newContext()).newPage();

	// FR-1001: the index lists the published article, newest first, and never the draft.
	await visitor.goto('/blog');
	await expect(visitor.getByRole('heading', { level: 1, name: 'Blog karier' })).toBeVisible();
	const card = visitor.getByTestId('blog-card').filter({ hasText: title });
	await expect(card).toHaveCount(1, { timeout: 15_000 });
	await expect(card.getByTestId('blog-card-category')).toHaveText('Wawancara');
	await expect(card).toContainText(description);
	await expect(visitor.getByTestId('blog-card').filter({ hasText: draftTitle })).toHaveCount(0);

	// Category filter in the URL.
	await visitor.getByTestId('blog-chip-interview').click();
	await expect(visitor).toHaveURL(/\/blog\?category=interview$/);
	await expect(visitor.getByTestId('blog-chip-interview')).toHaveAttribute('aria-current', 'page');
	await expect(visitor.getByTestId('blog-card').filter({ hasText: title })).toHaveCount(1);
	await visitor.goto('/blog?category=workplace');
	await expect(visitor.getByTestId('blog-chip-workplace')).toHaveAttribute('aria-current', 'page');
	await expect(visitor.getByTestId('blog-card').filter({ hasText: title })).toHaveCount(0);

	// FR-1002: the article, its SEO tags and its Article JSON-LD.
	await visitor.goto('/blog?category=interview');
	await visitor.getByRole('link', { name: title }).click();
	await expect(visitor).toHaveURL(new RegExp(`/blog/${slug}$`));
	await expect(visitor.getByRole('heading', { level: 1, name: title })).toBeVisible();
	const body = visitor.getByTestId('markdown-preview');
	await expect(body.locator('strong')).toHaveText('lebih awal');
	await expect(body.locator('script')).toHaveCount(0);
	await expect(visitor.locator('link[rel="canonical"]')).toHaveAttribute(
		'href',
		new RegExp(`/blog/${slug}$`)
	);
	await expect(visitor.locator('meta[name="description"]')).toHaveAttribute('content', description);
	await expect(visitor.locator('meta[property="og:type"]')).toHaveAttribute('content', 'article');
	const ld = JSON.parse(
		(await visitor.locator('script[type="application/ld+json"]').textContent()) ?? '{}'
	);
	expect(ld['@type']).toBe('Article');
	expect(ld.headline).toBe(title);
	expect(ld.description).toBe(description);
	expect(ld.publisher.name).toBe('FINDME');
	expect(ld.mainEntityOfPage['@id']).toMatch(new RegExp(`/blog/${slug}$`));
	await visitor.getByTestId('blog-back').click();
	await expect(visitor).toHaveURL(/\/blog$/);

	// The English route.
	await visitor.goto(`/en/blog/${slug}`);
	await expect(visitor.getByRole('heading', { level: 1, name: title })).toBeVisible();
	await expect(visitor.getByTestId('blog-article-category')).toHaveText('Interviews');

	// A draft and an unknown slug are not found.
	await visitor.goto(`/blog/${draftSlug}`);
	await expect(visitor.getByTestId('blog-not-found')).toBeVisible({ timeout: 15_000 });
	await expect(visitor.getByRole('heading', { name: 'Artikel tidak ditemukan' })).toBeVisible();
	await visitor.goto(`/blog/tidak-ada-${tag}`);
	await expect(visitor.getByTestId('blog-not-found')).toBeVisible({ timeout: 15_000 });

	// The blog sitemap lists the published article only.
	const sitemap = await visitor.request.get('/sitemaps/blog.xml');
	expect(sitemap.ok()).toBe(true);
	expect(sitemap.headers()['content-type']).toContain('xml');
	const xml = await sitemap.text();
	expect(xml).toContain(`/blog/${slug}</loc>`);
	expect(xml).not.toContain(`/blog/${draftSlug}</loc>`);

	// FR-1003: deleting the article in the CMS takes it off the public blog. Both test items
	// are deleted, so runs leave no articles behind on the shared stack.
	for (const editor of [publishedEditor, draftEditor]) {
		await admin.goto(editor);
		await admin.getByTestId('cms-delete').click();
		await admin.getByTestId('cms-delete-confirm').click();
		await expect(admin).toHaveURL(/\/admin\/cms$/);
	}
	await admin.context().close();
	await visitor.goto(`/blog/${slug}`);
	await expect(visitor.getByTestId('blog-not-found')).toBeVisible({ timeout: 15_000 });
	await visitor.context().close();
});
