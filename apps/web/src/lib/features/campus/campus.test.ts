import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { createBody, jobInitial, jobSchema } from '#lib/features/jobs-manage/schemas.js';
import { m } from '#lib/paraglide/messages.js';
import { affiliationErrorMessage, decisionErrorMessage, evidenceProblemMessage } from './errors';
import { statusTone } from '#lib/design/status-tone.js';
import { statusLabel, STATUSES } from './labels';
import { affiliationBody, affiliationInitial, affiliationSchema, rejectSchema } from './schemas';
import { checkEvidence, EVIDENCE_MAX_BYTES } from './upload';

const err = (code: string, status = 422) => new ApiError({ status, code, message: code });

function fieldsOf(schema: typeof affiliationSchema | typeof rejectSchema, input: unknown) {
	const r = schema.safeParse(input);
	return r.success ? [] : r.error.issues.map((i) => String(i.path[0]));
}

const form = () => ({
	...affiliationInitial,
	campus_organization_id: '0192a3b4-0000-7000-8000-000000000001',
	student_number: '2106123456'
});

// TC-CAMPUS-803 (web): the request form mirrors the contract.
describe('affiliationSchema (TC-CAMPUS-803)', () => {
	it('accepts a campus, a student number and an optional email', () => {
		expect(fieldsOf(affiliationSchema, form())).toEqual([]);
		expect(fieldsOf(affiliationSchema, { ...form(), academic_email: 'sari@ui.ac.id' })).toEqual([]);
		expect(fieldsOf(affiliationSchema, { ...form(), student_number: '21.06/123-4' })).toEqual([]);
	});

	it('refuses a missing campus, a bad number and a bad email', () => {
		expect(fieldsOf(affiliationSchema, { ...form(), campus_organization_id: '' })).toContain(
			'campus_organization_id'
		);
		expect(fieldsOf(affiliationSchema, { ...form(), student_number: '  ' })).toContain(
			'student_number'
		);
		expect(fieldsOf(affiliationSchema, { ...form(), student_number: '12' })).toContain(
			'student_number'
		);
		expect(fieldsOf(affiliationSchema, { ...form(), student_number: 'x'.repeat(51) })).toContain(
			'student_number'
		);
		expect(fieldsOf(affiliationSchema, { ...form(), student_number: '21 06' })).toContain(
			'student_number'
		);
		expect(fieldsOf(affiliationSchema, { ...form(), academic_email: 'nope' })).toContain(
			'academic_email'
		);
	});

	it('builds the body: trimmed number, null or lower-cased email', () => {
		expect(affiliationBody({ ...form(), student_number: ' 2106 '.trim() }, 'k')).toEqual({
			campus_organization_id: form().campus_organization_id,
			student_number: '2106',
			academic_email: null,
			evidence_object_key: 'k'
		});
		expect(
			affiliationBody({ ...form(), academic_email: ' Sari@UI.ac.id ' }, 'k').academic_email
		).toBe('sari@ui.ac.id');
	});

	it('needs a 5–500 character rejection reason', () => {
		expect(fieldsOf(rejectSchema, { reason: '   ' })).toContain('reason');
		expect(fieldsOf(rejectSchema, { reason: 'abcd' })).toContain('reason');
		expect(fieldsOf(rejectSchema, { reason: 'x'.repeat(501) })).toContain('reason');
		expect(fieldsOf(rejectSchema, { reason: 'Foto KTM buram' })).toEqual([]);
	});
});

describe('checkEvidence (TC-CAMPUS-803)', () => {
	it('allows JPG, PNG, WebP and PDF up to 5 MB', () => {
		expect(checkEvidence({ type: 'image/png', size: 10 })).toBeNull();
		expect(checkEvidence({ type: 'application/pdf', size: EVIDENCE_MAX_BYTES })).toBeNull();
		expect(checkEvidence({ type: '', size: 10, name: 'ktm.JPG' })).toBeNull();
	});

	it('refuses other types, big and empty files', () => {
		expect(checkEvidence({ type: 'image/gif', size: 10 })).toBe('type');
		expect(checkEvidence({ type: 'image/png', size: EVIDENCE_MAX_BYTES + 1 })).toBe('size');
		expect(checkEvidence({ type: 'image/png', size: 0 })).toBe('empty');
		expect(evidenceProblemMessage('size')).toBe(m.campus_evidence_too_big({ mb: 5 }));
	});
});

describe('error messages (TC-CAMPUS-803)', () => {
	it('words the request and decision failures', () => {
		expect(affiliationErrorMessage(err('DUPLICATE_RESOURCE', 409))).toBe(m.campus_err_duplicate());
		expect(affiliationErrorMessage(err('INVALID_FILE'))).toBe(m.campus_err_evidence());
		expect(affiliationErrorMessage(err('SERVICE_UNAVAILABLE', 503))).toBe(
			m.campus_err_unavailable()
		);
		expect(affiliationErrorMessage(new Error('x'))).toBe(m.campus_err_generic());
		expect(decisionErrorMessage(err('INVALID_STATE', 409))).toBe(m.campus_err_decided());
		expect(decisionErrorMessage(err('NOT_FOUND', 404))).toBe(m.campus_err_not_found());
	});

	it('labels every status', () => {
		expect(STATUSES.map(statusLabel)).toEqual([
			m.campus_status_pending(),
			m.campus_status_verified(),
			m.campus_status_rejected()
		]);
		// Badge tones come from the shared map (design doc §A.2, campus-admin-17).
		expect(statusTone('affiliation', 'verified')).toBe('success');
		expect(statusTone('affiliation', 'rejected')).toBe('destructive');
		expect(statusTone('affiliation', 'pending')).toBe('warning');
	});
});

// TC-CAMPUS-802 (web): the job editor posts campus_only jobs with their audience.
describe('campus-only job bodies (TC-CAMPUS-802)', () => {
	const base = { ...jobInitial(), title: 'Asisten Lab', description: 'x'.repeat(50) };

	it('fixes a campus organization to campus_only for itself', () => {
		const f = {
			...jobInitial(undefined, { id: 'campus-1', name: 'UI' }),
			title: 'Asisten Lab',
			description: 'x'.repeat(50)
		};
		expect(f.visibility).toBe('campus_only');
		expect(createBody(f)).toMatchObject({
			visibility: 'campus_only',
			audience_organization_id: 'campus-1'
		});
	});

	it('needs a campus for a campus_only job of a company', () => {
		const r = jobSchema.safeParse({ ...base, visibility: 'campus_only' });
		expect(r.success).toBe(false);
		expect(r.error?.issues.map((i) => String(i.path[0]))).toContain('audience_organization_id');
		const ok = {
			...base,
			visibility: 'campus_only' as const,
			audience_organization_id: 'c',
			audience_name: 'UI'
		};
		expect(jobSchema.safeParse(ok).success).toBe(true);
		expect(createBody(ok)).toMatchObject({
			visibility: 'campus_only',
			audience_organization_id: 'c'
		});
	});

	it('sends no audience for a public job', () => {
		expect(createBody(base)).not.toHaveProperty('audience_organization_id');
	});
});
