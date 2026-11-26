import { describe, expect, it } from 'vitest';
import { guestLinks } from './guest-links';

// TC-UX-302 (H-03, design doc §B.5): a visitor's apply and save actions lead to sign-up as a
// job seeker or to log in, and both carry the job page as `next`, so the visitor lands back on
// the job afterwards. The encoding and the safety of `next` are `authLink`'s (next.test.ts).
describe('guestLinks', () => {
	it('TC-UX-302 signs up as a job seeker and logs in, both back to the job page', () => {
		expect(guestLinks('/jobs/analis-data-magang-0192')).toEqual({
			register: '/register?role=seeker&next=%2Fjobs%2Fanalis-data-magang-0192',
			login: '/login?next=%2Fjobs%2Fanalis-data-magang-0192'
		});
	});

	it('TC-UX-302 keeps the locale prefix of the page in next', () => {
		const { register, login } = guestLinks('/en/jobs/analis-data-magang-0192');
		expect(new URL(register, 'http://x.test').searchParams.get('next')).toBe(
			'/en/jobs/analis-data-magang-0192'
		);
		expect(new URL(login, 'http://x.test').searchParams.get('next')).toBe(
			'/en/jobs/analis-data-magang-0192'
		);
	});
});
