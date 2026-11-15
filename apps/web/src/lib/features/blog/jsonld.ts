import type { BlogPost } from './types';

/** The meta description of an article: its SEO description, else its excerpt (ADR-0031 §6). */
export function articleDescription(p: BlogPost): string {
	return p.seo_description || p.excerpt;
}

/** The document title of an article: its SEO title, else its title. */
export function articleTitle(p: BlogPost): string {
	return p.seo_title || p.title;
}

/**
 * schema.org `Article` JSON-LD of a public blog article (FR-1002, ADR-0031 §6), rendered
 * client-side. `<` is escaped so the JSON can never close its script element.
 */
export function articleJsonLd(p: BlogPost, url: string, origin: string): string {
	const data: Record<string, unknown> = {
		'@context': 'https://schema.org',
		'@type': 'Article',
		headline: p.title,
		description: articleDescription(p),
		datePublished: p.published_at,
		dateModified: p.updated_at
	};
	if (p.og_image) data.image = p.og_image;
	data.mainEntityOfPage = { '@type': 'WebPage', '@id': url };
	data.publisher = { '@type': 'Organization', name: 'FINDME', url: origin };
	return JSON.stringify(data).replace(/</g, '\\u003c');
}
