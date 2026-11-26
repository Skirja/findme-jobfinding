import { createQuery } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import { blogApiQuery, type BlogParams } from './params';
import type { BlogPage, BlogPost } from './types';

export const blogKeys = {
	all: ['blog'] as const,
	list: (p: BlogParams) => ['blog', 'list', p] as const,
	detail: (slug: string) => ['blog', 'detail', slug] as const
};

/**
 * `GET /content/blog` (FR-1001): one page of articles; the previous page stays while paging.
 * `enabled` defers the request until it is true (the related articles of an article).
 */
export function createBlogListQuery(params: () => BlogParams, enabled: () => boolean = () => true) {
	return createQuery(() => {
		const p = params();
		return {
			queryKey: blogKeys.list(p),
			enabled: enabled(),
			queryFn: async (): Promise<BlogPage> => {
				const res = await api.GET('/content/blog', { params: { query: blogApiQuery(p) } });
				if (!res.data) throw new Error('empty blog response');
				return { items: res.data.data, meta: res.data.meta };
			},
			placeholderData: (prev: BlogPage | undefined) => prev
		};
	});
}

/** `GET /content/blog/{slug}` (FR-1002). */
export function createBlogPostQuery(slug: () => string) {
	return createQuery(() => {
		// The slug of this key, so a refetch of an older key never reads a newer slug.
		const s = slug();
		return {
			queryKey: blogKeys.detail(s),
			queryFn: async (): Promise<BlogPost> => {
				const res = await api.GET('/content/blog/{slug}', { params: { path: { slug: s } } });
				if (!res.data) throw new Error('empty blog article response');
				return res.data.data;
			}
		};
	});
}
