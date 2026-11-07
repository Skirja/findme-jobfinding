import { redirect } from '@sveltejs/kit';
import { browser } from '$app/env';
import { localeRedirectTarget, readRememberedLocale } from '#lib/i18n.js';
import type { LayoutLoad } from './$types';

// Everything is a client-rendered SPA except the (marketing) group (TDD §7.1).
export const ssr = false;
export const prerender = false;

let firstLoad = true;

export const load: LayoutLoad = ({ url }) => {
	if (!browser || !firstLoad) return;
	firstLoad = false;
	const target = localeRedirectTarget(url, readRememberedLocale());
	if (target) redirect(307, target);
};
