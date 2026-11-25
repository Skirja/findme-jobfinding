import { m } from '#lib/paraglide/messages.js';

/**
 * When each stage of an AI request starts, in ms after the request was sent (audit seeker-14).
 * The server reports no progress, so the stages are an estimate on a fixed schedule; the last
 * stage stays until the answer arrives (the AI can take up to 30 seconds, ADR-0024).
 */
export const STAGE_SCHEDULE: readonly number[] = [0, 4_000, 12_000];

/** The index of the stage `elapsedMs` into a request, by the start times in `schedule`. */
export function stageAt(elapsedMs: number, schedule: readonly number[] = STAGE_SCHEDULE): number {
	if (!Number.isFinite(elapsedMs) || elapsedMs <= 0) return 0;
	let stage = 0;
	for (let i = 1; i < schedule.length; i++) {
		if (elapsedMs >= schedule[i]) stage = i;
	}
	return stage;
}

/** The stages of a resume analysis (FR-611–FR-615). */
export function resumeStages(): string[] {
	return [m.ai_progress_resume_read(), m.ai_progress_resume_check(), m.ai_progress_resume_write()];
}

/** The stages of a career guide for `role` (FR-621–FR-624). */
export function careerStages(role: string): string[] {
	return [
		m.ai_progress_career_read(),
		m.ai_progress_career_compare({ role }),
		m.ai_progress_career_write()
	];
}
