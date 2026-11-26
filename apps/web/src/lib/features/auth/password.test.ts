import { describe, expect, it } from 'vitest';
import { passwordChecks, passwordRuleIds } from './password';
import { passwordSchema } from './schemas';

// TC-UX-308 (U3, audit auth-comms-05): the live checklist shows the FR-102 rules exactly as
// Auth checks them (services/auth/internal/domain/user.go ValidatePassword): at least 8
// characters (code points), an uppercase letter, a digit, and any character that is neither a
// letter nor a digit as the symbol.

const met = (pw: string) =>
	Object.fromEntries(passwordChecks(pw).map((check) => [check.id, check.met]));

describe('TC-UX-308 password checklist rules', () => {
	it('TC-UX-308 lists the four FR-102 rules in order', () => {
		expect(passwordRuleIds).toEqual(['length', 'upper', 'digit', 'symbol']);
		expect(passwordChecks('').map((check) => check.id)).toEqual(passwordRuleIds);
	});

	it('TC-UX-308 an empty password meets nothing', () => {
		expect(met('')).toEqual({ length: false, upper: false, digit: false, symbol: false });
	});

	it.each([
		['abcdefgh', { length: true, upper: false, digit: false, symbol: false }],
		['Abc', { length: false, upper: true, digit: false, symbol: false }],
		['1234567', { length: false, upper: false, digit: true, symbol: false }],
		['a b', { length: false, upper: false, digit: false, symbol: true }],
		['SecurePass123!', { length: true, upper: true, digit: true, symbol: true }],
		// Non-Latin uppercase and digits count, as in Go's unicode.IsUpper / IsDigit.
		['Ébc١!xyz', { length: true, upper: true, digit: true, symbol: true }],
		// Length counts characters (code points), not UTF-16 units: 4 emoji are 4 characters.
		['A1😀😀😀😀', { length: false, upper: true, digit: true, symbol: true }]
	])('TC-UX-308 %s', (pw, want) => {
		expect(met(pw)).toEqual(want);
	});

	it.each([
		'SecurePass123!',
		'Abcdef1!',
		'Abcde1!',
		'securepass123!',
		'SecurePass!!!',
		'SecurePass123',
		'Ébc١!xyz',
		'A1😀😀😀😀',
		'A1😀😀😀😀😀😀'
	])('TC-UX-308 every rule met equals a valid password for %s', (pw) => {
		const allMet = passwordChecks(pw).every((check) => check.met);
		expect(passwordSchema.safeParse(pw).success).toBe(allMet);
	});
});
