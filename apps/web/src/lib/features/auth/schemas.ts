import { z } from 'zod';
import { m } from '#lib/paraglide/messages.js';
import { passwordFits, passwordRules } from './password';

/**
 * Zod schemas mirroring `contracts/openapi/auth` (API §4). The password policy is FR-102 and
 * reads the same predicates as the live checklist (`password.ts`); the server checks it again
 * and answers `422 PASSWORD_TOO_WEAK`. Messages are functions so they follow the active locale.
 */
export const passwordSchema = z
	.string()
	.refine(passwordRules.length, { error: () => m.auth_v_password_too_short() })
	.max(72, { error: () => m.auth_v_password_too_long() })
	// bcrypt reads 72 bytes, so multi-byte characters count more than once (FR-118).
	.refine(passwordFits, { error: () => m.auth_v_password_too_long() })
	.refine(passwordRules.upper, { error: () => m.auth_v_password_needs_upper() })
	.refine(passwordRules.digit, { error: () => m.auth_v_password_needs_digit() })
	.refine(passwordRules.symbol, { error: () => m.auth_v_password_needs_symbol() });

const email = z
	.email({ error: () => m.auth_v_email_invalid() })
	.max(255, { error: () => m.auth_v_email_invalid() });

const required = (max: number) =>
	z
		.string()
		.min(1, { error: () => m.auth_v_required() })
		.max(max, { error: () => m.auth_v_too_long() });

export const selfServiceRoles = ['seeker', 'employer', 'campus'] as const;
export type SelfServiceRole = (typeof selfServiceRoles)[number];

export const registerSchema = z.object({
	email,
	password: passwordSchema,
	role: z.enum(selfServiceRoles, { error: () => m.auth_v_role_required() }),
	full_name: z
		.string()
		.trim()
		.min(1, { error: () => m.auth_v_required() })
		.max(100, { error: () => m.auth_v_too_long() }),
	// Booleans (not literals) so the form starts unchecked; only `true` passes.
	age_confirmed: z.boolean().refine((v) => v, { error: () => m.auth_v_age_required() }),
	terms_accepted: z.boolean().refine((v) => v, { error: () => m.auth_v_terms_required() })
});

export const loginSchema = z.object({ email, password: required(72) });

export const forgotSchema = z.object({ email });

export const resetSchema = z
	.object({ password: passwordSchema, confirm: z.string() })
	.refine((v) => v.password === v.confirm, {
		path: ['confirm'],
		error: () => m.auth_v_password_mismatch()
	});

export const changePasswordSchema = z
	.object({
		current_password: required(72),
		new_password: passwordSchema,
		confirm: z.string()
	})
	.refine((v) => v.new_password === v.confirm, {
		path: ['confirm'],
		error: () => m.auth_v_password_mismatch()
	})
	.refine((v) => v.new_password !== v.current_password, {
		path: ['new_password'],
		error: () => m.auth_v_password_same()
	});
