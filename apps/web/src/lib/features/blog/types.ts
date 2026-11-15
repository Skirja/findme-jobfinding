import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type BlogCategory = S['BlogCategory'];
export type BlogPost = S['BlogPost'];
export type BlogPostSummary = S['BlogPostSummary'];
export type PageMeta = S['PageMeta'];

/** A page of the public blog list (FR-1001). */
export interface BlogPage {
	items: BlogPostSummary[];
	meta: PageMeta;
}
