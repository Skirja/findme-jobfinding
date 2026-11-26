import { z } from 'zod';
import { m } from '#lib/paraglide/messages.js';

/** Target role limits after normalizing (contract `TargetRoleRequest`, ADR-0024 §7). */
export const ROLE_MIN = 2;
export const ROLE_MAX = 100;

/** True when s has a C0 control character or DEL. */
const hasControl = (s: string) =>
	[...s].some((c) => {
		const code = c.codePointAt(0) ?? 0;
		return code < 0x20 || code === 0x7f;
	});

/** Spaces collapsed and trimmed, as the server normalizes the target role. */
export function normalizeRole(s: string): string {
	return s.trim().split(/\s+/).filter(Boolean).join(' ');
}

const roleLength = (s: string) => [...normalizeRole(s)].length;

/**
 * The career guide form (FR-621), mirroring `TargetRoleRequest`: 2–100 characters once the
 * spaces are collapsed, without control characters. The value is sent normalized.
 */
export const careerSchema = z.object({
	target_role: z
		.string()
		.refine((s) => !hasControl(s), { error: () => m.ai_v_role_invalid() })
		.refine((s) => roleLength(s) > 0, { error: () => m.ai_v_role_required() })
		.refine((s) => roleLength(s) === 0 || roleLength(s) >= ROLE_MIN, {
			error: () => m.ai_v_role_short({ min: ROLE_MIN })
		})
		.refine((s) => roleLength(s) <= ROLE_MAX, { error: () => m.ai_v_role_long({ max: ROLE_MAX }) })
});

export type CareerForm = z.infer<typeof careerSchema>;

/** The analyzer form (FR-611): the resume to analyze. */
export const analyzeSchema = z.object({
	resume_id: z.uuid({ error: () => m.ai_v_resume_required() })
});

export type AnalyzeForm = z.infer<typeof analyzeSchema>;

/** The id of an analysis or career path in the URL (`?analysis=`, `?path=`): a UUID. */
export const HISTORY_ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
