import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import { assessmentErrorMessage, isSessionGone } from './errors';
import { assessmentTitle, attemptsLeft, startState } from './labels';
import { parseSkillFilter, submitBody, submitSchema, unansweredCount } from './schemas';
import {
	answersKey,
	forgetAnswers,
	loadAnswers,
	saveAnswers,
	tabStorage,
	type AnswersStore
} from './storage';
import { formatCountdown, localDeadline, secondsLeft } from './timer';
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
		active_session_remaining_seconds: null,
		duration_seconds: 900,
		question_count: 10,
		pass_score: 70,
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
		const at = Date.parse('2026-11-12T10:00:00Z');
		expect(startState(assessment(), at, at)).toBe('start');
		expect(startState(assessment({ passed: true, attempts_used: 1 }), at, at)).toBe('passed');
		expect(startState(assessment({ attempts_used: 3 }), at, at)).toBe('exhausted');
		const open = assessment({
			attempts_used: 3,
			active_session_expires_at: '2026-11-12T10:05:00Z',
			active_session_remaining_seconds: 300
		});
		expect(startState(open, at, at)).toBe('resume');
		// Still open 4 minutes after the list arrived, closed once its 5 minutes have run out.
		expect(startState(open, at + 240_000, at)).toBe('resume');
		expect(startState(open, at + 300_000, at)).toBe('exhausted');
		expect(startState({ ...open, attempts_used: 1 }, at + 300_000, at)).toBe('start');
	});
	it('ignores the device clock against expires_at', () => {
		const at = Date.parse('2026-11-12T10:00:00Z');
		// The device clock is an hour ahead of the server: expires_at looks past, the server says open.
		const open = assessment({
			attempts_used: 1,
			active_session_expires_at: '2026-11-12T09:05:00Z',
			active_session_remaining_seconds: 300
		});
		expect(startState(open, at + 1000, at)).toBe('resume');
		// The device clock is behind: expires_at looks future, the server says no session is open.
		const closed = assessment({ attempts_used: 1, active_session_expires_at: null });
		expect(startState(closed, at, at)).toBe('start');
	});
});

// TC-AI-632 (web): the countdown and the automatic submission run from the server's
// `remaining_seconds` counted from when the session arrived, so a device clock ahead of or
// behind the server neither shortens nor stretches the session; it never shows more than the
// time limit.
describe('timer', () => {
	it('counts down from remaining_seconds and stops at zero', () => {
		const received = 1_000_000;
		const deadline = localDeadline(900, 15, received);
		expect(deadline).toBe(received + 900_000);
		expect(secondsLeft(deadline, received)).toBe(900);
		expect(secondsLeft(deadline, received + 899_400)).toBe(1);
		expect(secondsLeft(deadline, received + 900_000)).toBe(0);
		expect(secondsLeft(deadline, received + 960_000)).toBe(0);
	});
	it('ignores the offset of the device clock from the server', () => {
		// The server says 600 s are left; one device runs an hour behind, another an hour ahead.
		const behind = Date.parse('2026-11-12T09:00:00Z');
		const ahead = Date.parse('2026-11-12T11:00:00Z');
		const a = localDeadline(600, 15, behind);
		const b = localDeadline(600, 15, ahead);
		expect(secondsLeft(a, behind + 30_000)).toBe(570);
		expect(secondsLeft(b, ahead + 30_000)).toBe(570);
		expect(secondsLeft(a, behind + 600_000)).toBe(0);
		expect(secondsLeft(b, ahead + 600_000)).toBe(0);
	});
	it('caps the remaining time at the limit', () => {
		expect(secondsLeft(localDeadline(3600, 15, 0), 0)).toBe(900);
		expect(secondsLeft(localDeadline(3600, 0, 0), 0)).toBe(0);
	});
	it('counts a negative or missing remaining time as none', () => {
		expect(secondsLeft(localDeadline(-5, 15, 0), 0)).toBe(0);
		expect(secondsLeft(localDeadline(Number.NaN, 15, 0), 0)).toBe(0);
	});
	it('formats minutes and seconds', () => {
		expect(formatCountdown(900)).toBe('15:00');
		expect(formatCountdown(65)).toBe('01:05');
		expect(formatCountdown(0)).toBe('00:00');
	});
});

// TC-AI-632 (web): the answers of an open session survive a reload in the tab's
// sessionStorage (answers only), are restored only for the same session after validation,
// are dropped once the session is submitted or closed, and a failing storage is harmless.
describe('answers storage', () => {
	const questions = [question('q1'), question('q2'), question('q3', 2)];
	const OTHER = '0192a3b4-0000-7000-8000-000000000004';

	function memoryStore(): AnswersStore & { data: Map<string, string> } {
		const data = new Map<string, string>();
		return {
			data,
			getItem: (k) => data.get(k) ?? null,
			setItem: (k, v) => void data.set(k, v),
			removeItem: (k) => void data.delete(k)
		};
	}

	const broken: AnswersStore = {
		getItem: () => {
			throw new Error('SecurityError');
		},
		setItem: () => {
			throw new Error('QuotaExceededError');
		},
		removeItem: () => {
			throw new Error('SecurityError');
		}
	};

	it('keys the answers by session and stores nothing else', () => {
		const store = memoryStore();
		expect(saveAnswers(SESSION, { q1: 2, q2: 0 }, store)).toBe(true);
		expect(answersKey(SESSION)).toBe(`findme:assessment:${SESSION}`);
		expect([...store.data.keys()]).toEqual([`findme:assessment:${SESSION}`]);
		expect(JSON.parse(store.data.get(answersKey(SESSION)) ?? '')).toEqual({ q1: 2, q2: 0 });
	});
	it('restores the answers of the same session only', () => {
		const store = memoryStore();
		saveAnswers(SESSION, { q1: 2, q3: 1 }, store);
		expect(loadAnswers(SESSION, questions, store)).toEqual({ q1: 2, q3: 1 });
		expect(loadAnswers(OTHER, questions, store)).toEqual({});
	});
	it('drops answers of unknown questions or with an option out of range', () => {
		const store = memoryStore();
		store.setItem(answersKey(SESSION), JSON.stringify({ q1: 1, q3: 2, q9: 0 }));
		expect(loadAnswers(SESSION, questions, store)).toEqual({ q1: 1 });
	});
	it('ignores a saved value that is not an answers record', () => {
		const store = memoryStore();
		for (const raw of [
			'not json',
			'null',
			'[1,2]',
			'"q1"',
			'{"q1":-1}',
			'{"q1":0.5}',
			'{"q1":"2"}',
			'{"q1":null}'
		]) {
			store.setItem(answersKey(SESSION), raw);
			expect(loadAnswers(SESSION, questions, store), raw).toEqual({});
		}
	});
	it('forgets the answers once the session is over', () => {
		const store = memoryStore();
		saveAnswers(SESSION, { q1: 2 }, store);
		saveAnswers(OTHER, { q1: 1 }, store);
		expect(forgetAnswers(SESSION, store)).toBe(true);
		expect(loadAnswers(SESSION, questions, store)).toEqual({});
		expect(loadAnswers(OTHER, questions, store)).toEqual({ q1: 1 });
	});
	it('survives a storage that is missing or throws', () => {
		expect(loadAnswers(SESSION, questions, null)).toEqual({});
		expect(saveAnswers(SESSION, { q1: 0 }, null)).toBe(false);
		expect(forgetAnswers(SESSION, null)).toBe(false);
		expect(loadAnswers(SESSION, questions, broken)).toEqual({});
		expect(saveAnswers(SESSION, { q1: 0 }, broken)).toBe(false);
		expect(forgetAnswers(SESSION, broken)).toBe(false);
	});
	it('finds no tab storage when the browser refuses access', () => {
		const original = Object.getOwnPropertyDescriptor(globalThis, 'sessionStorage');
		Object.defineProperty(globalThis, 'sessionStorage', {
			configurable: true,
			get: () => {
				throw new Error('SecurityError');
			}
		});
		try {
			expect(tabStorage()).toBeNull();
			expect(loadAnswers(SESSION, questions)).toEqual({});
			expect(saveAnswers(SESSION, { q1: 0 })).toBe(false);
			expect(forgetAnswers(SESSION)).toBe(false);
		} finally {
			if (original) Object.defineProperty(globalThis, 'sessionStorage', original);
			else Reflect.deleteProperty(globalThis, 'sessionStorage');
		}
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
			m.state_error_rate_limited({ seconds: 5 })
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
