import { describe, expect, it } from 'vitest';
import { authLink, homeFor, roleParam, safeNext } from './next';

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

// TC-UX-302 (U3, H-03): the guest funnel keeps `next` between job detail, login and
// register. Only a same-origin path survives; everything else is dropped.
describe('TC-UX-302 next survives the funnel', () => {
	it('TC-UX-302 keeps a job path', () => {
		expect(safeNext('/jobs/x')).toBe('/jobs/x');
	});

	it.each(['//evil', 'https://x', 'javascript:'])('TC-UX-302 rejects %s', (input) => {
		expect(safeNext(input)).toBeNull();
	});

	it('TC-UX-302 builds the register link with role and next', () => {
		expect(authLink('/register', { next: '/jobs/x', role: 'seeker' })).toBe(
			'/register?role=seeker&next=%2Fjobs%2Fx'
		);
	});

	it('TC-UX-302 builds the login link with next only', () => {
		expect(authLink('/en/login', { next: '/en/jobs/x?tab=1' })).toBe(
			'/en/login?next=%2Fen%2Fjobs%2Fx%3Ftab%3D1'
		);
	});

	it('TC-UX-302 drops an unsafe next and an unknown role', () => {
		expect(authLink('/login', { next: '//evil', role: 'admin' })).toBe('/login');
		expect(authLink('/register', { next: 'https://x', role: null })).toBe('/register');
	});
});

// TC-UX-303 (U3, T6): `register?role=` preselects a self-service role and nothing else.
describe('TC-UX-303 role from the query', () => {
	it.each(['seeker', 'employer', 'campus'] as const)('TC-UX-303 accepts %s', (role) => {
		expect(roleParam(role)).toBe(role);
	});

	it.each(['admin', 'Employer', '', null, undefined])('TC-UX-303 ignores %s', (raw) => {
		expect(roleParam(raw)).toBeNull();
	});
});
