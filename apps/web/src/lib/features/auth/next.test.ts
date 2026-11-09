import { describe, expect, it } from 'vitest';
import { homeFor, safeNext } from './next';

// TC-AUTH-109 (web): `next` is only ever a same-origin path, so login and the
// OAuth callback can never redirect off-site.
describe('safeNext', () => {
	it.each([
		['/seeker/profile?tab=1', '/seeker/profile?tab=1'],
		['/en/employer', '/en/employer']
	])('keeps the same-origin path %s', (input, want) => {
		expect(safeNext(input)).toBe(want);
	});

	it.each([
		'//evil.example/',
		String.raw`/\evil.example`,
		'https://evil.example',
		'javascript:alert(1)',
		'seeker',
		'',
		null,
		'/a\nb',
		'/login',
		'/en/login?next=/x'
	])('rejects %s', (input) => {
		expect(safeNext(input)).toBeNull();
	});
});

describe('homeFor', () => {
	it.each([
		['seeker', '/seeker'],
		['employer', '/employer'],
		['campus', '/campus'],
		['admin', '/admin']
	] as const)('sends %s to %s', (role, path) => {
		expect(homeFor(role)).toBe(path);
	});
});
