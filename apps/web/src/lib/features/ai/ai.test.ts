import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import { aiErrorMessage, careerFormMessages } from './errors';
import { bySeverity, safeUrl, scoreBand } from './labels';
import { analyzeSchema, careerSchema, normalizeRole } from './schemas';
import type { Suggestion } from './types';

const err = (
	code: string,
	status = 422,
	extra: Partial<ConstructorParameters<typeof ApiError>[0]> = {}
) => new ApiError({ status, code, message: code, ...extra });

// TC-AI-621 (web): the target role mirrors TargetRoleRequest (2–100 characters after
// collapsing spaces, no control characters).
describe('careerSchema', () => {
	const ok = (s: string) => careerSchema.safeParse({ target_role: s }).success;
	it('accepts a normal role and normalizes it like the server', () => {
		expect(ok('Frontend Developer')).toBe(true);
		expect(normalizeRole('  Senior   Frontend Developer ')).toBe('Senior Frontend Developer');
	});
	it('refuses empty, too short, too long and control characters', () => {
		expect(ok('   ')).toBe(false);
		expect(ok('A')).toBe(false);
		expect(ok('x'.repeat(101))).toBe(false);
		expect(ok('x'.repeat(100))).toBe(true);
		expect(ok('Dev\u0000ops')).toBe(false);
	});
});

// TC-AI-611 (web): the analyzer needs a resume.
describe('analyzeSchema', () => {
	it('requires a resume id', () => {
		expect(analyzeSchema.safeParse({ resume_id: '' }).success).toBe(false);
		expect(
			analyzeSchema.safeParse({ resume_id: '0192a3b4-0000-7000-8000-000000000001' }).success
		).toBe(true);
	});
});

// TC-AI-617 (web): a provider timeout is a "try again" message with the retry hint; a
// provider error, a rate limit and an unreadable file have their own messages.
describe('aiErrorMessage', () => {
	it('words the AI failures', () => {
		expect(aiErrorMessage(err('SERVICE_UNAVAILABLE', 503, { retryAfter: 30 }))).toBe(
			m.ai_err_busy({ seconds: 30 })
		);
		expect(aiErrorMessage(err('SERVICE_UNAVAILABLE', 503))).toBe(m.ai_err_busy_short());
		expect(aiErrorMessage(err('AI_SERVICE_ERROR', 502))).toBe(m.ai_err_provider());
		expect(aiErrorMessage(err('RATE_LIMITED', 429, { retryAfter: 12 }))).toBe(
			m.state_error_rate_limited({ seconds: 12 })
		);
		expect(aiErrorMessage(err('NOT_FOUND', 404))).toBe(m.ai_err_resume_gone());
		expect(
			aiErrorMessage(
				err('VALIDATION_FAILED', 422, {
					errors: [{ field: 'resume_id', code: 'unreadable', message: 'x' }]
				})
			)
		).toBe(m.ai_err_unreadable());
		expect(aiErrorMessage(new Error('boom'))).toBe(m.ai_err_generic());
	});
	it('translates the target role field codes', () => {
		expect(careerFormMessages.field('too_short', 'x')).toBe(m.ai_v_role_short({ min: 2 }));
		expect(careerFormMessages.field('mystery', 'fallback')).toBe('fallback');
	});
});

// TC-AI-612, TC-AI-613 (web): the gauge band and the suggestions grouped by severity.
describe('labels', () => {
	it('bands the ATS score', () => {
		expect(scoreBand(0)).toBe('low');
		expect(scoreBand(49)).toBe('low');
		expect(scoreBand(50)).toBe('fair');
		expect(scoreBand(74)).toBe('fair');
		expect(scoreBand(75)).toBe('good');
		expect(scoreBand(100)).toBe('good');
	});
	it('groups suggestions high first and leaves out empty groups', () => {
		const s = (severity: Suggestion['severity'], message: string): Suggestion => ({
			type: 'content',
			severity,
			message,
			suggestion: 'x'
		});
		const groups = bySeverity([s('low', 'a'), s('high', 'b'), s('low', 'c')]);
		expect(groups.map((g) => g.severity)).toEqual(['high', 'low']);
		expect(groups[1].items.map((i) => i.message)).toEqual(['a', 'c']);
	});
});

// TC-AI-624 (web): only http(s) resources become links.
describe('safeUrl', () => {
	it('keeps http(s) and drops anything else', () => {
		expect(safeUrl('https://go.dev/doc/')).toBe('https://go.dev/doc/');
		expect(safeUrl('javascript:alert(1)')).toBeNull();
		expect(safeUrl('not a url')).toBeNull();
	});
});

// TC-AI-621 (web): the request validator's codes are translated too.
describe('careerFormMessages validator codes', () => {
	it('words maxLength and minLength', () => {
		expect(careerFormMessages.field('maxLength', 'x')).toBe(m.ai_v_role_long({ max: 100 }));
		expect(careerFormMessages.field('minLength', 'x')).toBe(m.ai_v_role_required());
	});
});
