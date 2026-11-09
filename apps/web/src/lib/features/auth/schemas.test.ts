import { describe, expect, it } from 'vitest';
import { changePasswordSchema, loginSchema, passwordSchema, registerSchema } from './schemas';

// TC-AUTH-102 (web): the client checks the same password policy as the
// server: 8+ characters with an uppercase letter, a digit and a symbol.
describe('passwordSchema', () => {
	it.each(['SecurePass123!', 'Abcdef1!'])('accepts %s', (pw) => {
		expect(passwordSchema.safeParse(pw).success).toBe(true);
	});
	it.each([
		'Abcde1!',
		'securepass123!',
		'SecurePass!!!',
		'SecurePass123',
		'A1!' + 'a'.repeat(70),
		'Aa1!' + '\u00e9'.repeat(35)
	])('rejects %s', (pw) => {
		expect(passwordSchema.safeParse(pw).success).toBe(false);
	});
});

// TC-AUTH-101 (web): registration needs a self-service role, age
// confirmation and terms acceptance.
describe('registerSchema', () => {
	const valid = {
		email: 'budi@example.com',
		password: 'SecurePass123!',
		role: 'seeker',
		full_name: 'Budi Santoso',
		age_confirmed: true,
		terms_accepted: true
	};
	it('accepts a valid registration', () => {
		expect(registerSchema.safeParse(valid).success).toBe(true);
	});
	it.each([
		['admin role', { role: 'admin' }],
		['no age confirmation', { age_confirmed: false }],
		['terms refused', { terms_accepted: false }],
		['bad email', { email: 'nope' }],
		['empty name', { full_name: '' }],
		['long name', { full_name: 'x'.repeat(101) }]
	])('rejects %s', (_, patch) => {
		expect(registerSchema.safeParse({ ...valid, ...patch }).success).toBe(false);
	});
});

describe('loginSchema and changePasswordSchema', () => {
	it('needs an email and a password', () => {
		expect(loginSchema.safeParse({ email: 'a@b.co', password: 'x' }).success).toBe(true);
		expect(loginSchema.safeParse({ email: 'a@b.co', password: '' }).success).toBe(false);
	});
	it('needs the new password to differ and match the confirmation', () => {
		const base = {
			current_password: 'OldPass123!',
			new_password: 'NewPass123!',
			confirm: 'NewPass123!'
		};
		expect(changePasswordSchema.safeParse(base).success).toBe(true);
		expect(changePasswordSchema.safeParse({ ...base, confirm: 'Other123!' }).success).toBe(false);
		expect(
			changePasswordSchema.safeParse({
				...base,
				new_password: 'OldPass123!',
				confirm: 'OldPass123!'
			}).success
		).toBe(false);
	});
});
