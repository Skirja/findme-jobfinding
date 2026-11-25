import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import { canReport, reportErrorMessage, reportFieldMessage } from './errors';
import { reasonLabel, REASONS, targetLabel } from './labels';
import { DESCRIPTION_MAX, emptyReport, reportBody, reportSchema } from './schemas';

const ID = '0192a3b4-0000-7000-8000-000000000001';
const ME = '0192a3b4-0000-7000-8000-0000000000ad';
const MY_ORG = '0192a3b4-0000-7000-8000-0000000000aa';

// TC-ADMIN-714 (ADR-0030 §1): the report dialog mirrors CreateReportRequest.
describe('TC-ADMIN-714 report form', () => {
	it('takes one of the four reasons and an optional description of at most 1000', () => {
		expect(REASONS).toEqual(['spam', 'inappropriate', 'fraud', 'other']);
		for (const reason of REASONS) {
			expect(reportSchema.safeParse({ reason, description: '' }).success).toBe(true);
		}
		expect(reportSchema.safeParse({ reason: 'rude', description: '' }).success).toBe(false);
		expect(reportSchema.safeParse({ reason: '', description: '' }).success).toBe(false);
		expect(
			reportSchema.safeParse({ reason: 'spam', description: 'x'.repeat(DESCRIPTION_MAX) }).success
		).toBe(true);
		expect(
			reportSchema.safeParse({ reason: 'spam', description: 'x'.repeat(DESCRIPTION_MAX + 1) })
				.success
		).toBe(false);
	});

	it('sends the target, the reason and the description trimmed (left out when blank)', () => {
		expect(reportBody({ type: 'job', id: ID }, { reason: 'fraud', description: '  ' })).toEqual({
			target_type: 'job',
			target_id: ID,
			reason: 'fraud'
		});
		expect(
			reportBody({ type: 'user', id: ID }, { reason: 'other', description: ' Akun palsu ' })
		).toEqual({ target_type: 'user', target_id: ID, reason: 'other', description: 'Akun palsu' });
	});

	// U3 (public-16): no reason is chosen for the reporter.
	it('TC-ADMIN-714 starts without a reason and refuses to send until one is chosen', () => {
		expect(emptyReport()).toEqual({ reason: '', description: '' });
		const res = reportSchema.safeParse(emptyReport());
		expect(res.success).toBe(false);
		expect(res.error?.issues[0]?.message).toBe(m.report_v_reason());
	});

	it('labels reasons and targets', () => {
		expect(reasonLabel('fraud')).toBe(m.report_reason_fraud());
		expect(targetLabel('company_review')).toBe(m.report_target_company_review());
	});
});

// TC-ADMIN-714 (ADR-0030 §10): signed-in users other than the owner see the action.
describe('TC-ADMIN-714 who may report', () => {
	const viewer = { signedIn: true, userId: ME, organizationId: MY_ORG };

	it('hides it from visitors', () => {
		expect(
			canReport({ signedIn: false, userId: null, organizationId: null }, { type: 'user', id: ID })
		).toBe(false);
	});

	it('hides it on the caller itself, its organization and its jobs', () => {
		expect(canReport(viewer, { type: 'user', id: ME })).toBe(false);
		expect(canReport(viewer, { type: 'organization', id: MY_ORG })).toBe(false);
		expect(canReport(viewer, { type: 'job', id: ID, organizationId: MY_ORG })).toBe(false);
	});

	it('shows it on anyone else', () => {
		expect(canReport(viewer, { type: 'user', id: ID })).toBe(true);
		expect(canReport(viewer, { type: 'organization', id: ID })).toBe(true);
		expect(canReport(viewer, { type: 'job', id: ID, organizationId: ID })).toBe(true);
		expect(
			canReport({ ...viewer, organizationId: null }, { type: 'job', id: ID, organizationId: ID })
		).toBe(true);
	});
});

describe('TC-ADMIN-714 report errors', () => {
	it('words ALREADY_REPORTED, the rate limit and a self report', () => {
		expect(
			reportErrorMessage(new ApiError({ status: 409, code: 'ALREADY_REPORTED', message: 'x' }))
		).toBe(m.report_err_already());
		expect(
			reportErrorMessage(
				new ApiError({ status: 429, code: 'RATE_LIMITED', message: 'x', retryAfter: 120 })
			)
		).toBe(m.report_err_rate_limited({ seconds: 120 }));
		expect(
			reportErrorMessage(
				new ApiError({
					status: 422,
					code: 'VALIDATION_FAILED',
					message: 'x',
					errors: [{ field: 'target_id', code: 'invalid', message: 'x' }]
				})
			)
		).toBe(m.report_err_self());
		expect(reportErrorMessage(new Error('boom'))).toBe(m.report_err_generic());
		expect(reportFieldMessage('description', 'too_long', 'x')).toBe(
			m.report_v_description({ max: DESCRIPTION_MAX })
		);
		expect(reportFieldMessage('reason', 'weird', 'server')).toBe('server');
	});
});
