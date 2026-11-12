import { createMutation } from '@tanstack/svelte-query';
import { z } from 'zod';
import { api } from '#lib/api/index.js';
import { isApiError } from '#lib/api/errors.js';
import type { components } from '#lib/api/schema.js';
import { aiErrorMessage } from '#lib/features/ai/errors.js';
import type { ErrorMessages } from '#lib/forms/submit.js';
import { m } from '#lib/paraglide/messages.js';
import { getLocale } from '#lib/paraglide/runtime.js';
import { LIMITS } from './schemas';
import type { EmploymentType, ExperienceLevel, PickedSkill } from './types';

/**
 * The "Generate with AI" control of the job editor (FR-641, FR-642, ADR-0027): the employer
 * gives a title and keywords, `POST /ai/generate-job-description` answers a description and
 * requirements draft, and the editor fills both fields for editing.
 */

export type JobDescriptionRequest = components['schemas']['JobDescriptionRequest'];
export type JobDescriptionDraft = components['schemas']['JobDescriptionDraft'];

/** Keyword limits of `JobDescriptionRequest` (after normalizing). */
export const AI_KEYWORDS_MAX = 20;
export const AI_KEYWORD_MAX = 50;

/**
 * True when s has a control character (C0, DEL or C1), as Go's `unicode.IsControl` that the
 * server uses.
 */
const hasControl = (s: string) =>
	[...s].some((c) => {
		const code = c.codePointAt(0) ?? 0;
		return code < 0x20 || (code >= 0x7f && code <= 0x9f);
	});

/** Spaces collapsed and trimmed, as the server normalizes the texts. */
const collapse = (s: string) => s.trim().split(/\s+/).filter(Boolean).join(' ');

/**
 * The keywords typed as one text: split on commas and new lines, spaces collapsed, blanks and
 * case-insensitive duplicates dropped (the server drops duplicates the same way).
 */
export function parseKeywords(text: string): string[] {
	const out: string[] = [];
	const seen = new Set<string>();
	for (const part of text.split(/[,\n]/)) {
		const k = collapse(part);
		if (k === '' || seen.has(k.toLowerCase())) continue;
		seen.add(k.toLowerCase());
		out.push(k);
	}
	return out;
}

const titleLength = (s: string) => [...collapse(s)].length;
const keywordFits = (k: string) =>
	[...k].length <= AI_KEYWORD_MAX && !hasControl(k) && !k.includes(',');

/** The generator form, mirroring `JobDescriptionRequest` (title 5–255, ≤20 keywords ≤50). */
export const aiGenerateSchema = z.object({
	title: z
		.string()
		.refine((s) => !hasControl(s), { error: () => m.jobs_ai_v_invalid() })
		.refine((s) => titleLength(s) >= LIMITS.titleMin, {
			error: () => m.jobs_v_title_min({ min: LIMITS.titleMin })
		})
		.refine((s) => titleLength(s) <= LIMITS.titleMax, { error: () => m.jobs_v_too_long() }),
	keywords: z
		.string()
		.refine((s) => !hasControl(s.replace(/\n/g, ',')), { error: () => m.jobs_ai_v_invalid() })
		.refine(
			(s) => {
				const ks = parseKeywords(s);
				return ks.length <= AI_KEYWORDS_MAX && ks.every((k) => [...k].length <= AI_KEYWORD_MAX);
			},
			{ error: () => m.jobs_ai_v_keywords({ max: AI_KEYWORDS_MAX, length: AI_KEYWORD_MAX }) }
		)
});

export type AiGenerateForm = z.infer<typeof aiGenerateSchema>;

/** The job fields the draft is written for, taken from the editor and the organization. */
export interface AiGenerateContext {
	employment_type: EmploymentType;
	experience_level: ExperienceLevel;
	company_name: string;
}

/**
 * The form's starting values: the editor title and the names of the chosen skills as keywords
 * (at most 20). A name longer than a keyword may be, or with a comma that the comma-separated
 * keywords would split, is left out.
 */
export function aiGenerateInitial(title: string, skills: readonly PickedSkill[]): AiGenerateForm {
	const names = skills.map((s) => collapse(s.name)).filter((n) => n !== '' && keywordFits(n));
	return { title, keywords: parseKeywords(names.join(',')).slice(0, AI_KEYWORDS_MAX).join(', ') };
}

/** `POST /ai/generate-job-description` body; an empty company name is left out. */
export function generateBody(f: AiGenerateForm, ctx: AiGenerateContext): JobDescriptionRequest {
	const company = collapse(ctx.company_name);
	return {
		title: collapse(f.title),
		keywords: parseKeywords(f.keywords),
		employment_type: ctx.employment_type,
		experience_level: ctx.experience_level,
		...(company === '' ? {} : { company_name: company })
	};
}

/** A message for a failed generation: the AI errors of ADR-0024 §3, employer-only 403. */
export function aiGenerateErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.ai_err_generic();
	switch (err.code) {
		case 'ROLE_NOT_ALLOWED':
			return m.jobs_ai_err_role();
		// The seeker tools word these for resumes; nothing here is a resume.
		case 'NOT_FOUND':
		case 'VALIDATION_FAILED':
			return m.ai_err_generic();
		default:
			return aiErrorMessage(err);
	}
}

const FIELD_CODES: Record<string, () => string> = {
	required: m.jobs_v_required,
	too_short: () => m.jobs_v_title_min({ min: LIMITS.titleMin }),
	too_long: m.jobs_v_too_long,
	invalid: m.jobs_ai_v_invalid,
	// Codes of the OpenAPI request validator (the schema keyword that failed).
	minLength: m.jobs_v_required,
	maxLength: m.jobs_v_too_long,
	maxItems: () => m.jobs_ai_v_keywords({ max: AI_KEYWORDS_MAX, length: AI_KEYWORD_MAX })
};

/** Translates a server field error code of the generator. */
export function aiGenerateFieldMessage(code: string, fallback: string): string {
	return Object.hasOwn(FIELD_CODES, code) ? FIELD_CODES[code]() : fallback;
}

/** How the generator form words server errors. */
export const aiGenerateMessages: ErrorMessages = {
	field: aiGenerateFieldMessage,
	request: aiGenerateErrorMessage
};

/** One generation; `signal` cancels it when the dialog closes. */
export interface GenerateRequest {
	body: JobDescriptionRequest;
	signal: AbortSignal;
}

/** `POST /ai/generate-job-description` in the UI language (the draft is written in it). */
export function createGenerateJobDescription() {
	return createMutation(() => ({
		mutationFn: async ({ body, signal }: GenerateRequest): Promise<JobDescriptionDraft> => {
			const res = await api.POST('/ai/generate-job-description', {
				body,
				params: { header: { 'Accept-Language': getLocale() } },
				signal
			});
			if (!res.data) throw new Error('empty AI response');
			return res.data.data;
		}
	}));
}
