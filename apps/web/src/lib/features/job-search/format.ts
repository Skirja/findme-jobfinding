import { formatIDR } from '#lib/features/billing/format.js';

import { m } from '#lib/paraglide/messages.js';

function money(v: number, currency: string, locale: string): string {
	return currency === 'IDR' ? formatIDR(v, locale) : `${currency} ${v}`;
}

/** "Rp 3.000.000 – Rp 5.000.000", "From …", "Up to …" or null without a salary. */
export function salaryRange(
	min: number | null,
	max: number | null,
	currency: string,
	locale: string
): string | null {
	if (min !== null && max !== null) {
		return min === max
			? money(min, currency, locale)
			: `${money(min, currency, locale)} – ${money(max, currency, locale)}`;
	}
	if (min !== null) return m.search_salary_from({ amount: money(min, currency, locale) });
	if (max !== null) return m.search_salary_up_to({ amount: money(max, currency, locale) });
	return null;
}

/** "Jakarta, DKI Jakarta", with "Remote" added; null when nothing is known. */
export function placeLabel(
	city: string | null | undefined,
	province: string | null | undefined,
	remote: boolean
): string | null {
	const parts = [city, province].filter(Boolean) as string[];
	if (remote) parts.push(m.jobs_remote());
	return parts.length ? parts.join(' · ') : null;
}

/** "3 days ago" style age of a timestamp, in the UI language. */
export function ago(iso: string, locale: string, now = Date.now()): string {
	const days = Math.floor((now - new Date(iso).getTime()) / 86_400_000);
	const rtf = new Intl.RelativeTimeFormat(locale === 'en' ? 'en' : 'id', { numeric: 'auto' });
	if (days < 1) return rtf.format(0, 'day');
	if (days < 30) return rtf.format(-days, 'day');
	if (days < 365) return rtf.format(-Math.floor(days / 30), 'month');
	return rtf.format(-Math.floor(days / 365), 'year');
}
