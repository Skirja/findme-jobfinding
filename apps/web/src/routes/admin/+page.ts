import { redirect } from '@sveltejs/kit';
import { localeFromUrl } from '#lib/i18n.js';
import { localizeHref } from '#lib/paraglide/runtime.js';
import type { PageLoad } from './$types';

/** The admin landing page is the dashboard (S17). */
export const load: PageLoad = async ({ parent, url }) => {
	await parent();
	redirect(307, localizeHref('/admin/dashboard', { locale: localeFromUrl(url) }));
};
