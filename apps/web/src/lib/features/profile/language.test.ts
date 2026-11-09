import { describe, expect, it } from 'vitest';
import { profileLocaleTarget } from './language';

// TC-UI-1202: after sign-in the profile's language applies only when the browser has no
// explicit choice; an explicit choice always wins.
describe('profileLocaleTarget', () => {
	it('switches to the profile language without an explicit choice', () => {
		expect(profileLocaleTarget('en', 'id', null)).toBe('en');
	});
	it('stays when already in that language', () => {
		expect(profileLocaleTarget('id', 'id', null)).toBeNull();
	});
	it('keeps an explicit browser choice', () => {
		expect(profileLocaleTarget('en', 'id', 'id')).toBeNull();
	});
	it('keeps an explicit /en URL even when the profile says id', () => {
		expect(profileLocaleTarget('id', 'en', null)).toBeNull();
	});
	it('keeps an explicit /en URL even when the profile says id', () => {
		expect(profileLocaleTarget('id', 'en', null)).toBeNull();
	});
	it('ignores an unknown language', () => {
		expect(profileLocaleTarget('fr', 'id', null)).toBeNull();
	});
});
