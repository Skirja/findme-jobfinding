/**
 * The FR-102 password policy as Auth checks it (`ValidatePassword` in
 * services/auth/internal/domain/user.go): at least 8 characters counted as code points, an
 * uppercase letter, a digit, and any character that is neither a letter nor a digit as the
 * symbol. bcrypt reads at most 72 bytes of UTF-8, so longer values are refused as too long.
 * The schema and the live checklist both read these predicates, so they cannot drift apart.
 */
export const MIN_PASSWORD_LENGTH = 8;
export const MAX_PASSWORD_BYTES = 72;

export const passwordRuleIds = ['length', 'upper', 'digit', 'symbol'] as const;
export type PasswordRuleId = (typeof passwordRuleIds)[number];

export const passwordRules: Record<PasswordRuleId, (pw: string) => boolean> = {
	length: (pw) => [...pw].length >= MIN_PASSWORD_LENGTH,
	upper: (pw) => /\p{Lu}/u.test(pw),
	digit: (pw) => /\p{Nd}/u.test(pw),
	symbol: (pw) => /[^\p{L}\p{Nd}]/u.test(pw)
};

/** Each rule and whether `pw` meets it, in display order. */
export function passwordChecks(pw: string): { id: PasswordRuleId; met: boolean }[] {
	return passwordRuleIds.map((id) => ({ id, met: passwordRules[id](pw) }));
}

/** Whether `pw` fits in the 72 bytes bcrypt reads. */
export function passwordFits(pw: string): boolean {
	return new TextEncoder().encode(pw).length <= MAX_PASSWORD_BYTES;
}
