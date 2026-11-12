import { m } from '#lib/paraglide/messages.js';
import type { Assessment } from './types';

/** What the assessment's button does (FR-632, FR-636). */
export type StartState = 'start' | 'resume' | 'passed' | 'exhausted';

/** The localized title: the API's title is the skill name (ADR-0026 §1). */
export function assessmentTitle(skillName: string): string {
	return m.assess_item_title({ skill: skillName });
}

/** Attempts the seeker still has. */
export function attemptsLeft(a: Pick<Assessment, 'max_attempts' | 'attempts_used'>): number {
	return Math.max(a.max_attempts - a.attempts_used, 0);
}

/**
 * A passed assessment never starts again; an open session (not yet expired) is resumed
 * without using an attempt; otherwise it starts while attempts are left.
 */
export function startState(a: Assessment, now: number): StartState {
	if (a.passed) return 'passed';
	const open = a.active_session_expires_at;
	if (open !== null && Date.parse(open) > now) return 'resume';
	return attemptsLeft(a) > 0 ? 'start' : 'exhausted';
}
