import { describe, expect, it } from 'vitest';
import { maskEmail } from './check-email';

// TC-UX-309 (U3, audit auth-comms-04): the "check your email" screen shows the address it
// sent to, masked: enough to spot a typo, without the full mailbox name on screen.
describe('TC-UX-309 maskEmail', () => {
	it.each([
		['budi.santoso@example.com', 'b•••o@example.com'],
		['sari@kampus.ac.id', 's•••i@kampus.ac.id'],
		['ab@x.co', 'a•••@x.co'],
		['a@x.co', 'a•••@x.co']
	])('TC-UX-309 masks %s as %s', (email, masked) => {
		expect(maskEmail(email)).toBe(masked);
	});

	it('TC-UX-309 hides the length of the mailbox name', () => {
		expect(maskEmail('abc@x.co')).toBe(maskEmail('abbbbbbbbbbc@x.co'));
	});

	it('TC-UX-309 keeps the domain so a typo there is visible', () => {
		expect(maskEmail('budi@gmial.com')).toMatch(/@gmial\.com$/);
	});

	it('TC-UX-309 reveals nothing of a value that is not an address', () => {
		expect(maskEmail('not-an-email')).toBe('•••');
	});
});
