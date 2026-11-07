import { syncRenderLocale } from '#lib/i18n.js';
import type { LayoutLoad } from './$types';

// Static marketing pages are prerendered to full HTML (TDD §7.1, ADR-0004).
// They must not fetch authenticated data at build time.
export const ssr = true;
export const prerender = true;

export const load: LayoutLoad = ({ url }) => {
	syncRenderLocale(url);
};
