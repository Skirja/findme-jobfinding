import { z } from 'zod';
import { m } from '#lib/paraglide/messages.js';
import type { ApplyRequest } from './types';

/** The cover letter limit of `ApplyRequest` (contracts/openapi/job/applications.yaml). */
export const COVER_LETTER_MAX = 5000;

/** Characters as the server counts them (code points; an emoji is one). */
export function charCount(s: string): number {
	return [...s].length;
}

/**
 * The apply form (FR-331), mirroring `ApplyRequest`: a chosen resume (uuid, required) and an
 * optional cover letter of at most 5000 characters. The server checks both again.
 */
export const applySchema = z.object({
	resume_id: z.uuid({ error: () => m.apps_v_resume_required() }),
	cover_letter: z.string().refine((s) => charCount(s) <= COVER_LETTER_MAX, {
		error: () => m.apps_v_cover_letter_long({ max: COVER_LETTER_MAX })
	})
});

export type ApplyForm = z.infer<typeof applySchema>;

/** The request body of the form: a blank cover letter is sent as null. */
export function applyBody(f: ApplyForm): ApplyRequest {
	const letter = f.cover_letter.trim();
	return { resume_id: f.resume_id, cover_letter: letter === '' ? null : f.cover_letter };
}
