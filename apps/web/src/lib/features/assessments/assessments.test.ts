import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import { assessmentErrorMessage, isSessionGone } from './errors';
import { assessmentTitle, attemptsLeft, startState } from './labels';
import { parseSkillFilter, submitBody, submitSchema, unansweredCount } from './schemas';
import { formatCountdown, remainingSeconds } from './timer';
import type { Assessment, AssessmentQuestion } from './types';

const err = (
	code: string,
	status = 409,
	extra: Partial<ConstructorParameters<typeof ApiError>[0]> = {}
) => new ApiError({ status, code, message: code, ...extra });

const SKILL = '0192a3b4-0000-7000-8000-000000000001';
const SESSION = '0192a3b4-0000-7000-8000-000000000002';

function assessment(over: Partial<Assessment> = {}): Assessment {
	return {
		id: '0192a3b4-0000-7000-8000-000000000003',
		skill: { id: SKILL, name: 'Go', category: 'technical' },
		title: 'Go',
		max_attempts: 3,
		attempts_used: 0,
		passed: false,
		best_score: null,
		active_session_expires_at: null,
		...over
	};
}

function question(id: string, options = 4): AssessmentQuestion {
	return {
		id,
		type: 'multiple_choice',
		question: `Question ${id}`,
		options: Array.from({ length: options }, (_, i) => `Option ${i}`)
	};
}

// TC-AI-631 (web): the list is narrowed by one skill of the profile (`skill_id`, a uuid) and
// each assessment is titled after its skill in the UI language.
describe('assessment list', () => {
	it('reads the skill filter from the URL only when it is a uuid', () => {
		expect(parseSkillFilter(SKILL)).toBe(SKILL);
		expect(parseSkillFilter(null)).toBeNull();
		expect(parseSkillFilter('')).toBeNull();
		expect(parseSkillFilter('go')).toBeNull();
	});
	it('titles an assessment with the localized label', () => {
		expect(assessmentTitle('Go')).toBe(m.assess_item_title({ skill: 'Go' }));
	});
});

// TC-AI-636 (web): at most 3 attempts; a passed assessment or one without attempts left
// cannot start, and an open session is resumed instead of starting a new attempt.
describe('startState', () => {
	it('counts the attempts left', () => {
		expect(attemptsLeft(assessment())).toBe(3);
		expect(attemptsLeft(assessment({ attempts_used: 3 }))).toBe(0);
		expect(attemptsLeft(assessment({ attempts_used: 5 }))).toBe(0);
	});
	it('starts, resumes or refuses', () => {
		const now = Date.parse('2026-11-12T10:00:00Z');
		expect(startState(assessment(), now)).toBe('start');
		expect(startState(assessment({ passed: true, attempts_used: 1 }), now)).toBe('passed');
		expect(startState(assessment({ attempts_used: 3 }), now)).toBe('exhausted');
		expect(
			startState(
				assessment({ attempts_used: 3, active_session_expires_at: '2026-11-12T10:05:00Z' }),
				now
			)
		).toBe('resume');
		// An expired session is not resumable.
		expect(
			startState(
				assessment({ attempts_used: 1, active_session_expires_at: '2026-11-12T09:55:00Z' }),
				now
			)
		).toBe('start');
	});
});

// TC-AI-632 (web): the countdown follows the server's `expires_at` and never shows more than
// the time limit, so a client clock behind the server cannot add time.
describe('timer', () => {
	it('counts down to expires_at and stops at zero', () => {
		const expires = '2026-11-12T10:15:00Z';
		expect(remainingSeconds(expires, Date.parse('2026-11-12T10:00:00Z'), 15)).toBe(900);
		expect(remainingSeconds(expires, Date.parse('2026-11-12T10:14:59.400Z'), 15)).toBe(1);
		expect(remainingSeconds(expires, Date.parse('2026-11-12T10:16:00Z'), 15)).toBe(0);
	});
	it('caps the remaining time at the limit', () => {
		expect(remainingSeconds('2026-11-12T10:15:00Z', Date.parse('2026-11-12T09:00:00Z'), 15)).toBe(
			900
		);
	});
	it('formats minutes and seconds', () => {
		expect(formatCountdown(900)).toBe('15:00');
		expect(formatCountdown(65)).toBe('01:05');
		expect(formatCountdown(0)).toBe('00:00');
	});
});

// TC-AI-633 (web): the submission mirrors `SubmitAssessmentRequest`: the open session id and
// question id → option index; an unanswered question is left out (graded wrong).
describe('submit', () => {
	const questions = [question('q1'), question('q2'), question('q3', 2)];
	it('sends only answers of known questions with an index in range', () => {
		expect(submitBody(SESSION, { q1: 2, q3: 1, q9: 0 }, questions)).toEqual({
			session_id: SESSION,
			answers: { q1: 2, q3: 1 }
		});
		expect(submitBody(SESSION, { q3: 2 }, questions)).toEqual({
			session_id: SESSION,
			answers: {}
		});
	});
	it('counts the unanswered questions', () => {
		expect(unansweredCount({ q1: 0 }, questions)).toBe(2);
		expect(unansweredCount({ q1: 0, q2: 1, q3: 0 }, questions)).toBe(0);
	});
	it('mirrors the contract constraints', () => {
		expect(submitSchema.safeParse({ session_id: SESSION, answers: { q1: 0 } }).success).toBe(true);
		expect(submitSchema.safeParse({ session_id: 'x', answers: {} }).success).toBe(false);
		expect(submitSchema.safeParse({ session_id: SESSION, answers: { q1: -1 } }).success).toBe(
			false
		);
		expect(submitSchema.safeParse({ session_id: SESSION, answers: { q1: 0.5 } }).success).toBe(
			false
		);
		const many = Object.fromEntries(Array.from({ length: 51 }, (_, i) => [`q${i}`, 0]));
		expect(submitSchema.safeParse({ session_id: SESSION, answers: many }).success).toBe(false);
	});
});

// TC-AI-636 (web): the conflict codes and the AI failures have their own messages.
describe('assessmentErrorMessage', () => {
	it('words the conflicts', () => {
		expect(assessmentErrorMessage(err('ASSESSMENT_ALREADY_PASSED'))).toBe(
			m.assess_err_already_passed()
		);
		expect(assessmentErrorMessage(err('MAX_ATTEMPTS_REACHED'))).toBe(m.assess_err_max_attempts());
		expect(assessmentErrorMessage(err('SESSION_NOT_ACTIVE'))).toBe(m.assess_err_session());
		expect(assessmentErrorMessage(err('ASSESSMENT_TIME_EXPIRED'))).toBe(m.assess_err_expired());
	});
	it('words the AI and transport failures', () => {
		expect(assessmentErrorMessage(err('AI_SERVICE_ERROR', 502))).toBe(m.assess_err_provider());
		expect(assessmentErrorMessage(err('SERVICE_UNAVAILABLE', 503, { retryAfter: 20 }))).toBe(
			m.assess_err_busy({ seconds: 20 })
		);
		expect(assessmentErrorMessage(err('SERVICE_UNAVAILABLE', 503))).toBe(m.assess_err_busy_short());
		expect(assessmentErrorMessage(err('RATE_LIMITED', 429, { retryAfter: 5 }))).toBe(
			m.assess_err_rate_limited({ seconds: 5 })
		);
		expect(assessmentErrorMessage(err('NOT_FOUND', 404))).toBe(m.assess_err_not_found());
		expect(assessmentErrorMessage(err('VALIDATION_FAILED', 422))).toBe(m.assess_err_invalid());
		expect(assessmentErrorMessage(err('ROLE_NOT_ALLOWED', 403))).toBe(m.assess_err_role());
		expect(assessmentErrorMessage(new Error('boom'))).toBe(m.assess_err_generic());
	});
	it('knows when the session is over', () => {
		expect(isSessionGone(err('SESSION_NOT_ACTIVE'))).toBe(true);
		expect(isSessionGone(err('ASSESSMENT_TIME_EXPIRED'))).toBe(true);
		expect(isSessionGone(err('AI_SERVICE_ERROR', 502))).toBe(false);
	});
});
