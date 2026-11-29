import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import {
	AI_KEYWORD_MAX,
	AI_KEYWORDS_MAX,
	aiGenerateErrorMessage,
	aiGenerateFieldMessage,
	aiGenerateInitial,
	aiGenerateSchema,
	generateBody,
	parseKeywords
} from './ai-generate';

const err = (code: string, status = 422, extra: { retryAfter?: number | null } = {}) =>
	new ApiError({ status, code, message: code, ...extra });

const valid = { title: 'Frontend Intern', keywords: 'Svelte, TypeScript' };
const fieldsOf = (v: unknown) => {
	const r = aiGenerateSchema.safeParse(v);
	return r.success ? [] : r.error.issues.map((i) => String(i.path[0]));
};

// TC-AI-641 (web): the generator form mirrors JobDescriptionRequest.
describe('aiGenerateSchema', () => {
	it('accepts a title of 5–255 characters after collapsing spaces', () => {
		expect(fieldsOf(valid)).toEqual([]);
		expect(fieldsOf({ ...valid, title: '  Devop  ' })).toEqual([]);
		expect(fieldsOf({ ...valid, title: ' De   v ' })).toContain('title');
		expect(fieldsOf({ ...valid, title: '   ' })).toContain('title');
		expect(fieldsOf({ ...valid, title: 'x'.repeat(255) })).toEqual([]);
		expect(fieldsOf({ ...valid, title: 'x'.repeat(256) })).toContain('title');
		expect(fieldsOf({ ...valid, title: 'Front\u0007end Intern' })).toContain('title');
		// C1 controls too, as Go's unicode.IsControl on the server.
		expect(fieldsOf({ ...valid, title: 'Frontend\u0085 Intern' })).toContain('title');
		expect(fieldsOf({ ...valid, keywords: 'Go\u0096lang' })).toContain('keywords');
	});

	it('limits the keywords to 20 of at most 50 characters', () => {
		expect(fieldsOf({ ...valid, keywords: '' })).toEqual([]);
		const twenty = Array.from({ length: AI_KEYWORDS_MAX }, (_, i) => `k${i}`).join(',');
		expect(fieldsOf({ ...valid, keywords: twenty })).toEqual([]);
		expect(fieldsOf({ ...valid, keywords: `${twenty},extra` })).toContain('keywords');
		expect(fieldsOf({ ...valid, keywords: 'x'.repeat(AI_KEYWORD_MAX) })).toEqual([]);
		expect(fieldsOf({ ...valid, keywords: 'x'.repeat(AI_KEYWORD_MAX + 1) })).toContain('keywords');
	});
});

describe('parseKeywords', () => {
	it('splits on commas and new lines, trims, drops blanks and case duplicates', () => {
		expect(parseKeywords(' Svelte ,\nTypeScript,, svelte ,  Tailwind  CSS ')).toEqual([
			'Svelte',
			'TypeScript',
			'Tailwind CSS'
		]);
		expect(parseKeywords('  ')).toEqual([]);
	});
});

describe('generateBody', () => {
	it('sends the normalized title, keywords and the job context, without an empty company', () => {
		expect(
			generateBody(
				{ title: '  Frontend   Intern ', keywords: 'Svelte, svelte, Go' },
				{ employment_type: 'internship', experience_level: 'entry_level', company_name: '  ' }
			)
		).toEqual({
			title: 'Frontend Intern',
			keywords: ['Svelte', 'Go'],
			employment_type: 'internship',
			experience_level: 'entry_level'
		});
		expect(
			generateBody(
				{ title: 'Frontend Intern', keywords: '' },
				{ employment_type: 'full_time', experience_level: 'internship', company_name: ' PT Maju ' }
			).company_name
		).toBe('PT Maju');
	});
});

describe('aiGenerateInitial', () => {
	it('starts from the editor title and the named skills, at most 20', () => {
		const skills = Array.from({ length: 25 }, (_, i) => ({ id: `${i}`, name: `S${i}` }));
		const init = aiGenerateInitial('Data Analyst', [...skills, { id: 'x', name: '' }]);
		expect(init.title).toBe('Data Analyst');
		expect(parseKeywords(init.keywords)).toHaveLength(AI_KEYWORDS_MAX);
		expect(init.keywords.startsWith('S0, S1')).toBe(true);
	});

	it('leaves out skill names longer than a keyword, so the form opens valid', () => {
		const long = { id: 'l', name: 'x'.repeat(AI_KEYWORD_MAX + 1) };
		const init = aiGenerateInitial('Data Analyst', [long, { id: 'g', name: 'Go' }]);
		expect(init.keywords).toBe('Go');
		expect(fieldsOf(init)).toEqual([]);
	});

	it('leaves out skill names with a comma, which the comma-separated keywords would split', () => {
		const office = { id: 'o', name: 'Microsoft Office (Word, Excel)' };
		const init = aiGenerateInitial('Data Analyst', [office, { id: 'g', name: 'Go' }]);
		expect(init.keywords).toBe('Go');
	});
});

// TC-AI-641 (web): failures read as the AI errors of ADR-0027.
describe('aiGenerateErrorMessage', () => {
	it('words the role, rate limit, busy and provider failures', () => {
		expect(aiGenerateErrorMessage(err('ROLE_NOT_ALLOWED', 403))).toBe(m.jobs_ai_err_role());
		expect(aiGenerateErrorMessage(err('RATE_LIMITED', 429, { retryAfter: 12 }))).toBe(
			m.state_error_rate_limited({ seconds: 12 })
		);
		expect(aiGenerateErrorMessage(err('SERVICE_UNAVAILABLE', 503, { retryAfter: 30 }))).toBe(
			m.ai_err_busy({ seconds: 30 })
		);
		expect(aiGenerateErrorMessage(err('AI_SERVICE_ERROR', 502))).toBe(m.ai_err_provider());
		expect(aiGenerateErrorMessage(new Error('x'))).toBe(m.ai_err_generic());
		// Nothing here is a resume: no resume wording for 404 or 422.
		expect(aiGenerateErrorMessage(err('NOT_FOUND', 404))).toBe(m.ai_err_generic());
		expect(aiGenerateErrorMessage(err('VALIDATION_FAILED'))).toBe(m.ai_err_generic());
	});

	it('translates the field codes of the server', () => {
		expect(aiGenerateFieldMessage('too_short', 'Too short')).toBe(m.jobs_v_title_min({ min: 5 }));
		expect(aiGenerateFieldMessage('maxItems', 'Too many')).toBe(
			m.jobs_ai_v_keywords({ max: AI_KEYWORDS_MAX, length: AI_KEYWORD_MAX })
		);
		expect(aiGenerateFieldMessage('invalid', 'Invalid')).toBe(m.jobs_ai_v_invalid());
		expect(aiGenerateFieldMessage('odd', 'Server text')).toBe('Server text');
	});
});
