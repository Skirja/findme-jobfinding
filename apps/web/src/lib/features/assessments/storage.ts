import { answersSchema, keepAnswers } from './schemas';
import type { Answers, AssessmentQuestion } from './types';

/**
 * The answers chosen in an open session are kept in the tab's `sessionStorage`, so a reload
 * that resumes the same session (FR-632) does not lose them. Only the answers are stored, never
 * a token, and every access is guarded: storage can be blocked or full.
 */
export type AnswersStore = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>;

const KEY_PREFIX = 'findme:assessment:';

/** The storage key of a session's answers. */
export function answersKey(sessionId: string): string {
	return `${KEY_PREFIX}${sessionId}`;
}

/** The tab's `sessionStorage`, or null where it cannot be used. */
export function tabStorage(): AnswersStore | null {
	try {
		return globalThis.sessionStorage ?? null;
	} catch {
		return null;
	}
}

/**
 * The saved answers of a session, limited to its questions with an option in range; none when
 * nothing is saved, the storage fails or the saved value is not an answers record.
 */
export function loadAnswers(
	sessionId: string,
	questions: AssessmentQuestion[],
	store: AnswersStore | null = tabStorage()
): Answers {
	if (!store) return {};
	try {
		const raw = store.getItem(answersKey(sessionId));
		if (raw === null) return {};
		const parsed = answersSchema.safeParse(JSON.parse(raw));
		return parsed.success ? keepAnswers(parsed.data, questions) : {};
	} catch {
		return {};
	}
}

/** Saves a session's answers; false when the storage cannot hold them. */
export function saveAnswers(
	sessionId: string,
	answers: Answers,
	store: AnswersStore | null = tabStorage()
): boolean {
	if (!store) return false;
	try {
		store.setItem(answersKey(sessionId), JSON.stringify(answers));
		return true;
	} catch {
		return false;
	}
}

/** Drops a session's answers once it is submitted or closed; false when the storage fails. */
export function forgetAnswers(
	sessionId: string,
	store: AnswersStore | null = tabStorage()
): boolean {
	if (!store) return false;
	try {
		store.removeItem(answersKey(sessionId));
		return true;
	} catch {
		return false;
	}
}
