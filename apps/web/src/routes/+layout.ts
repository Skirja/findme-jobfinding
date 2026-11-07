import { redirect } from '@sveltejs/kit';
import { preferredLocaleRedirect } from '#lib/i18n.js';
import type { LayoutLoad } from './$types';

// Everything is a client-rendered SPA except the (marketing) group (TDD §7.1).
export const ssr = false;
export const prerender = false;

let firstLoad = true;

export const load: LayoutLoad = ({ url }) => {
	if (firstLoad) {
		firstLoad = false;
		const target = preferredLocaleRedirect(url);
		if (target) redirect(307, target);
	}
};
