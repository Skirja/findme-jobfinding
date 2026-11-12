import { z } from 'zod';
import type { Answers, AssessmentQuestion, SubmitAssessmentRequest } from './types';

/** `SubmitAssessmentRequest.answers` holds at most this many answers. */
export const ANSWERS_MAX = 50;

/** Question id → option index, a whole number from 0. */
export const answersSchema = z.record(z.string(), z.number().int().min(0));

/**
 * The submission (FR-633), mirroring `SubmitAssessmentRequest`: the open session id and
 * question id → option index (a whole number from 0), at most 50 answers.
 */
export const submitSchema = z.object({
	session_id: z.uuid(),
	answers: answersSchema.refine((a) => Object.keys(a).length <= ANSWERS_MAX)
});

/** The `skill_id` filter of the list (FR-631) when the URL holds a uuid, else no filter. */
export function parseSkillFilter(raw: string | null): string | null {
	if (raw === null) return null;
	return z.uuid().safeParse(raw).success ? raw : null;
}

/** Only the answers of these questions with an option in range. */
export function keepAnswers(answers: Answers, questions: AssessmentQuestion[]): Answers {
	const kept: Answers = {};
	for (const q of questions) {
		const a = answers[q.id];
		if (Number.isInteger(a) && a >= 0 && a < q.options.length) kept[q.id] = a;
	}
	return kept;
}

/**
 * The request body: only answers of the session's questions with an option in range, so the
 * server never sees a stale or impossible answer. A question left out is graded wrong.
 */
export function submitBody(
	sessionId: string,
	answers: Answers,
	questions: AssessmentQuestion[]
): SubmitAssessmentRequest {
	return { session_id: sessionId, answers: keepAnswers(answers, questions) };
}

/** How many questions still have no answer. */
export function unansweredCount(answers: Answers, questions: AssessmentQuestion[]): number {
	return questions.filter((q) => answers[q.id] === undefined).length;
}
