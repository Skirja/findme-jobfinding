import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import BlogArticleHarness from './BlogArticleHarness.testing.svelte';
import BlogCard from './BlogCard.svelte';
import type { BlogPost } from './types';

// TC-BLOG-1001 / TC-BLOG-1002 (audit publik-11): an article image that cannot be loaded (an
// unreachable host, a deleted object) steps aside instead of leaving the browser's broken-image
// box at the top of the card or the article. An image that loads is still shown.

/** A URL the browser can never decode, so the image fails at once and offline. */
const BROKEN = 'data:image/png;base64,AAAA';
/** A 1x1 transparent GIF, which always loads. */
const WORKING = 'data:image/gif;base64,R0lGODlhAQABAAAAACH5BAEKAAEALAAAAAABAAEAAAICTAEAOw==';

function post(og_image: string | null): BlogPost {
	return {
		slug: 'minggu-pertama',
		title: 'Adaptasi di Minggu Pertama Kerja',
		body: 'Isi artikel.',
		excerpt: 'Ringkasan artikel.',
		category: null,
		seo_title: null,
		seo_description: null,
		og_image,
		published_at: '2026-11-01T00:00:00Z',
		updated_at: '2026-11-01T00:00:00Z'
	};
}

describe('TC-BLOG-1001 BlogCard image', () => {
	it('TC-BLOG-1001 an image that fails to load leaves no broken box on the card', async () => {
		const screen = await render(BlogCard, { post: post(BROKEN) });
		await vi.waitFor(() => expect(screen.container.querySelector('img')).toBeNull());
		await expect.element(screen.getByRole('link', { name: post(null).title })).toBeVisible();
	});

	it('TC-BLOG-1001 an image that loads is shown', async () => {
		const screen = await render(BlogCard, { post: post(WORKING) });
		await vi.waitFor(() => expect(screen.container.querySelector('img')?.complete).toBe(true));
		expect(screen.container.querySelector('img')?.getAttribute('src')).toBe(WORKING);
	});
});

describe('TC-BLOG-1002 BlogArticleView image', () => {
	it('TC-BLOG-1002 an image that fails to load leaves no broken box in the article', async () => {
		const screen = await render(BlogArticleHarness, { post: post(BROKEN) });
		await expect.element(screen.getByRole('heading', { level: 1 })).toBeVisible();
		await vi.waitFor(() => expect(screen.container.querySelector('img')).toBeNull());
	});

	it('TC-BLOG-1002 an image that loads is shown', async () => {
		const screen = await render(BlogArticleHarness, { post: post(WORKING) });
		await vi.waitFor(() => expect(screen.container.querySelector('img')?.complete).toBe(true));
		expect(screen.container.querySelector('img')?.getAttribute('src')).toBe(WORKING);
	});
});
