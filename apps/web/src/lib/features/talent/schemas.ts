import { z } from 'zod';
import { m } from '#lib/paraglide/messages.js';

/** The message limit of `CandidateInvitationCreate` (contracts/openapi/job/talent.yaml). */
export const MESSAGE_MAX = 1000;

/** Characters as the server counts them (code points; an emoji is one). */
export function charCount(s: string): number {
	return [...s].length;
}

/**
 * The invite form (FR-362), mirroring `CandidateInvitationCreate`: one of the company's jobs
 * (uuid, required) and an optional message of at most 1000 characters after trimming. The
 * server checks both again.
 */
export const inviteSchema = z.object({
	job_id: z.uuid({ error: () => m.talent_v_job_required() }),
	message: z.string().refine((s) => charCount(s.trim()) <= MESSAGE_MAX, {
		error: () => m.talent_v_message_long({ max: MESSAGE_MAX })
	})
});

export type InviteForm = z.infer<typeof inviteSchema>;

/** The message as sent: trimmed, and null when blank. */
export function inviteMessage(f: InviteForm): string | null {
	const t = f.message.trim();
	return t === '' ? null : t;
}
