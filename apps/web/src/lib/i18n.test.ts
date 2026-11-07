import { describe, expect, it } from 'vitest';
import { localeFromUrl, localeRedirectTarget } from './i18n';

const url = (path: string) => new URL(`http://x.test${path}`);

describe('locale routing', () => {
	it('reads the locale from the URL prefix', () => {
		expect(localeFromUrl(url('/about'))).toBe('id');
		expect(localeFromUrl(url('/en/about'))).toBe('en');
		expect(localeFromUrl(url('/en'))).toBe('en');
	});

	it('redirects an unprefixed URL to the remembered English choice, keeping query and hash', () => {
		expect(localeRedirectTarget(url('/help?q=1#faq'), 'en')).toBe('/en/help?q=1#faq');
		expect(localeRedirectTarget(url('/'), 'en')).toBe('/en');
	});

	it('never overrides an explicit /en URL or a matching choice', () => {
		expect(localeRedirectTarget(url('/en/help'), 'id')).toBeNull();
		expect(localeRedirectTarget(url('/help'), 'id')).toBeNull();
		expect(localeRedirectTarget(url('/help'), null)).toBeNull();
	});
});
