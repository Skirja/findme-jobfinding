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
 * without using an attempt; otherwise it starts while attempts are left. Whether the session
 * is still open is decided from the server's `active_session_remaining_seconds` counted from
 * `receivedAt` (when the list arrived), never from the device clock against `expires_at`.
 */
export function startState(a: Assessment, now: number, receivedAt: number): StartState {
	if (a.passed) return 'passed';
	const left = a.active_session_remaining_seconds;
	if (left !== null && receivedAt + left * 1000 > now) return 'resume';
	return attemptsLeft(a) > 0 ? 'start' : 'exhausted';
}
