import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type { Assessment, AssessmentQuestion, AssessmentResult, AssessmentSession } from './types';

// TC-UX-405 (U4, design §C U4, audit seeker-01, -02, -10, -11, -12, -20): a timed assessment
// states its duration, question count and pass score before an attempt is used; while it runs,
// leaving asks first, the sticky timer sits under the top bar and never covers the focused
// question at 320 px, the time warnings are text plus a live region (not colour alone), the
// time-up message appears only once the submit has finished, and a failed submit is reported
// next to the Submit button.

vi.mock('$app/navigation', () => ({
	afterNavigate: () => {},
	beforeNavigate: () => {},
	onNavigate: () => {},
	disableScrollHandling: () => {},
	goto: vi.fn(async () => {}),
	invalidate: vi.fn(async () => {}),
	invalidateAll: vi.fn(async () => {}),
	refreshAll: vi.fn(async () => {}),
	preloadCode: vi.fn(async () => {}),
	preloadData: vi.fn(async () => {}),
	pushState: vi.fn(),
	replaceState: vi.fn(),
	snapshot: {}
}));
vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return {
		page: fixture.fakePage,
		navigating: fixture.fakeNavigating,
		updated: { current: false, check: async () => false }
	};
});

const api = vi.hoisted(() => ({
	list: {
		isPending: false,
		isError: false,
		error: null,
		data: [] as unknown[],
		dataUpdatedAt: 0,
		refetch: async () => {}
	},
	start: { isPending: false, mutateAsync: vi.fn<(id: string) => Promise<unknown>>() },
	submit: { isPending: false, mutateAsync: vi.fn<(v: unknown) => Promise<unknown>>() }
}));
vi.mock('./queries', () => ({
	createAssessmentsQuery: () => api.list,
	createStartAssessment: () => api.start,
	createSubmitAssessment: () => api.submit
}));

const { default: AssessmentRunner } = await import('./AssessmentRunner.svelte');
const { confirmLeave, leavePrompt } = await import('#lib/unsaved.svelte.js');
const { ApiError } = await import('#lib/api/errors.js');
const { m } = await import('#lib/paraglide/messages.js');

const ID = '0192a3b4-0000-7000-8000-000000000003';
const SESSION = '0192a3b4-0000-7000-8000-000000000002';

const assessment = {
	id: ID,
	skill: { id: '0192a3b4-0000-7000-8000-000000000001', name: 'Go', category: 'technical' },
	title: 'Go',
	max_attempts: 3,
	attempts_used: 0,
	passed: false,
	best_score: null,
	active_session_expires_at: null,
	active_session_remaining_seconds: null,
	duration_seconds: 900,
	question_count: 10,
	pass_score: 70
} as Assessment;

function questions(n = 10): AssessmentQuestion[] {
	return Array.from({ length: n }, (_, i) => ({
		id: `q${i + 1}`,
		type: 'multiple_choice' as const,
		question: `Pertanyaan nomor ${i + 1} tentang Go yang cukup panjang untuk dibungkus di layar sempit`,
		options: ['Pilihan A', 'Pilihan B', 'Pilihan C', 'Pilihan D']
	}));
}

function session(remaining: number): AssessmentSession {
	const now = Date.now();
	return {
		session_id: SESSION,
		assessment_id: ID,
		questions: questions(),
		time_limit_minutes: 15,
		started_at: new Date(now).toISOString(),
		expires_at: new Date(now + remaining * 1000).toISOString(),
		remaining_seconds: remaining,
		attempts_used: 1,
		max_attempts: 3
	};
}

const graded: AssessmentResult = {
	assessment_id: ID,
	score: 80,
	passed: true,
	pass_score: 70,
	correct_count: 8,
	question_count: 10,
	badge_issued: false,
	badge: null,
	skill_verified: true,
	attempts_used: 1,
	max_attempts: 3
};

/** Whether leaving now asks first; a question that opens is answered as staying. */
async function leavingAsks(): Promise<boolean> {
	const answer = confirmLeave();
	const asked = leavePrompt.open;
	if (asked) leavePrompt.respond(false);
	await answer;
	return asked;
}

function deferred<T>() {
	let resolve!: (v: T) => void;
	let reject!: (e: unknown) => void;
	const promise = new Promise<T>((res, rej) => {
		resolve = res;
		reject = rej;
	});
	return { promise, resolve, reject };
}

/**
 * Picks the first option of every question with a plain DOM click and waits until all ten are
 * chosen. The tests using it are about what follows; ten pointer round trips can outlast the
 * test timeout when the whole suite runs at once.
 */
async function answerAll() {
	const questions = document.querySelectorAll<HTMLElement>('[data-testid="assess-question"]');
	expect(questions.length).toBe(10);
	for (const q of questions) q.querySelector<HTMLElement>('[data-testid="assess-option"]')?.click();
	await expect
		.poll(
			() => document.querySelectorAll('[data-testid="assess-option"][data-state="checked"]').length
		)
		.toBe(10);
}

async function startRun(remaining = 900) {
	api.start.mutateAsync.mockResolvedValue(session(remaining));
	const screen = await render(AssessmentRunner, { assessmentId: ID });
	await screen.getByTestId('assess-start').click();
	await expect.element(screen.getByTestId('assess-timer')).toBeVisible();
	return screen;
}

beforeEach(async () => {
	sessionStorage.clear();
	api.list.data = [assessment];
	api.list.dataUpdatedAt = Date.now();
	api.start.mutateAsync.mockReset();
	api.submit.mutateAsync.mockReset();
	document.documentElement.style.setProperty('--header-h', '64px');
	await page.viewport(1024, 768);
});

afterEach(() => {
	document.documentElement.style.removeProperty('--header-h');
	window.scrollTo(0, 0);
});

describe('TC-UX-405 assessment intro', () => {
	it('TC-UX-405 shows the duration, question count and pass score before starting', async () => {
		const screen = await render(AssessmentRunner, { assessmentId: ID });
		const meta = screen.getByTestId('assess-meta');
		await expect.element(meta).toBeVisible();
		await expect
			.element(meta.getByTestId('assess-meta-duration'))
			.toHaveTextContent(m.assess_meta_duration({ minutes: 15 }));
		await expect.element(meta.getByTestId('assess-meta-questions')).toHaveTextContent('10');
		await expect
			.element(meta.getByTestId('assess-meta-pass'))
			.toHaveTextContent(m.assess_meta_pass({ score: 70 }));
		expect(api.start.mutateAsync).not.toHaveBeenCalled();
	});
});

describe('TC-UX-405 leave guard', () => {
	it('TC-UX-405 leaving asks only while the test is running', async () => {
		api.submit.mutateAsync.mockResolvedValue(graded);
		const screen = await render(AssessmentRunner, { assessmentId: ID });
		await expect.element(screen.getByTestId('assess-start')).toBeVisible();
		expect(await leavingAsks(), 'before starting').toBe(false);

		api.start.mutateAsync.mockResolvedValue(session(900));
		await screen.getByTestId('assess-start').click();
		await expect.element(screen.getByTestId('assess-timer')).toBeVisible();
		expect(await leavingAsks(), 'while running').toBe(true);

		const answer = confirmLeave();
		expect(leavePrompt.message).toBe(m.assess_leave_body());
		leavePrompt.respond(false);
		await answer;

		await answerAll();
		await screen.getByTestId('assess-submit').click();
		await expect.element(screen.getByTestId('assess-result')).toBeVisible();
		expect(await leavingAsks(), 'after the result').toBe(false);
	});
});

describe('TC-UX-405 sticky timer at 320 px', () => {
	it('TC-UX-405 sits under the top bar, fits the width and never covers the focused question', async () => {
		await page.viewport(320, 640);
		const screen = await startRun();
		const bar = screen.getByTestId('assess-bar').element() as HTMLElement;
		expect(getComputedStyle(bar).position).toBe('sticky');
		expect(getComputedStyle(bar).top).toBe('64px');
		expect(bar.scrollWidth).toBeLessThanOrEqual(bar.clientWidth);

		// Scroll so the fourth question starts just under the bar, then focus its first option.
		const items = screen.getByTestId('assess-question').elements() as HTMLElement[];
		const target = items[3];
		window.scrollTo(0, window.scrollY + target.getBoundingClientRect().top - 70);
		await expect.poll(() => bar.getBoundingClientRect().top).toBe(64);
		const option = target.querySelector<HTMLElement>('[data-testid="assess-option"]');
		option?.focus();
		await expect.poll(() => document.activeElement).toBe(option);

		await expect
			.poll(() => option!.getBoundingClientRect().top)
			.toBeGreaterThanOrEqual(bar.getBoundingClientRect().bottom);
		// The question text of the focused option is in view too, not hidden under the bar.
		const legend = target.querySelector('legend') as HTMLElement;
		expect(legend.getBoundingClientRect().top).toBeGreaterThanOrEqual(
			bar.getBoundingClientRect().bottom
		);
	});

	it('TC-UX-701 a tap on a visible option of a question whose top is under the bar picks it', async () => {
		// Found by the 320 px journeys (TC-UX-701): the focus that a tap gives scrolled the page
		// between press and release, so the release landed on another element and no answer was
		// picked. The tapped option is visible, so nothing moves and the answer is chosen.
		await page.viewport(320, 640);
		const screen = await startRun();
		const bar = screen.getByTestId('assess-bar').element() as HTMLElement;
		const items = screen.getByTestId('assess-question').elements() as HTMLElement[];
		const target = items[3];
		window.scrollTo(0, window.scrollY + target.getBoundingClientRect().top - 70);
		await expect.poll(() => bar.getBoundingClientRect().top).toBe(64);
		const option = screen.getByTestId('assess-question').nth(3).getByTestId('assess-option').nth(2);
		const el = option.element() as HTMLElement;
		expect(target.getBoundingClientRect().top).toBeLessThan(bar.getBoundingClientRect().bottom);
		expect(el.getBoundingClientRect().top).toBeGreaterThanOrEqual(
			bar.getBoundingClientRect().bottom
		);
		const before = window.scrollY;

		await option.click();

		await expect.element(option).toHaveAttribute('data-state', 'checked');
		expect(window.scrollY).toBe(before);
	});

	it('TC-UX-701 a touch tap (focus after the pointer is up) on a visible option still picks it', async () => {
		// Review U7: a real touch tap fires pointerdown, pointerup, then mousedown, focus and click.
		// The focus arrives after the pointer is up, and must not scroll the tapped option away.
		await page.viewport(320, 640);
		const screen = await startRun();
		const bar = screen.getByTestId('assess-bar').element() as HTMLElement;
		const items = screen.getByTestId('assess-question').elements() as HTMLElement[];
		const target = items[3];
		window.scrollTo(0, window.scrollY + target.getBoundingClientRect().top - 70);
		await expect.poll(() => bar.getBoundingClientRect().top).toBe(64);
		const option = screen.getByTestId('assess-question').nth(3).getByTestId('assess-option').nth(2);
		const el = option.element() as HTMLElement;
		expect(target.getBoundingClientRect().top).toBeLessThan(bar.getBoundingClientRect().bottom);
		expect(el.getBoundingClientRect().top).toBeGreaterThanOrEqual(
			bar.getBoundingClientRect().bottom
		);
		const before = window.scrollY;
		const touch = {
			bubbles: true,
			cancelable: true,
			composed: true,
			pointerType: 'touch',
			isPrimary: true
		};

		el.dispatchEvent(new PointerEvent('pointerdown', touch));
		el.dispatchEvent(new PointerEvent('pointerup', touch));
		el.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true }));
		el.focus();
		expect(window.scrollY).toBe(before);
		el.dispatchEvent(new MouseEvent('mouseup', { bubbles: true, cancelable: true }));
		el.click();

		await expect.element(option).toHaveAttribute('data-state', 'checked');
		expect(window.scrollY).toBe(before);
	});
});

describe('TC-UX-405 time warnings', () => {
	it('TC-UX-405 no warning with plenty of time left', async () => {
		const screen = await startRun(600);
		expect(screen.getByTestId('assess-time-warning').query()).toBeNull();
		await expect.element(screen.getByTestId('assess-live')).toHaveTextContent('');
	});

	it('TC-UX-405 five minutes left is said in text and announced', async () => {
		const screen = await startRun(299);
		await expect
			.element(screen.getByTestId('assess-time-warning'))
			.toHaveTextContent(m.assess_warn_five());
		const live = screen.getByTestId('assess-live');
		await expect.element(live).toHaveAttribute('aria-live', 'polite');
		await expect.element(live).toHaveTextContent(m.assess_warn_five());
	});

	it('TC-UX-405 the last minute is said in text and announced with the auto-submit', async () => {
		const screen = await startRun(45);
		await expect
			.element(screen.getByTestId('assess-time-warning'))
			.toHaveTextContent(m.assess_warn_last());
		const live = screen.getByTestId('assess-live');
		await expect.element(live).toHaveTextContent(m.assess_warn_last());
		await expect.element(live).toHaveTextContent(m.assess_warn_auto());
	});
});

describe('TC-UX-405 time up (seeker-10)', () => {
	it('TC-UX-405 says the answers were submitted only after the submit finished', async () => {
		const pending = deferred<AssessmentResult>();
		api.submit.mutateAsync.mockReturnValue(pending.promise);
		const screen = await startRun(1);

		await expect.poll(() => api.submit.mutateAsync.mock.calls.length, { timeout: 3000 }).toBe(1);
		await expect
			.element(screen.getByTestId('assess-live'))
			.toHaveTextContent(m.assess_time_up_sending());
		expect(document.body.textContent).not.toContain(m.assess_time_up());

		pending.resolve(graded);
		await expect.element(screen.getByTestId('assess-result')).toBeVisible();
		await expect
			.element(screen.getByTestId('assess-time-up'))
			.toHaveTextContent(m.assess_time_up());
		await expect.element(screen.getByTestId('assess-live')).toHaveTextContent(m.assess_time_up());
	});

	it('TC-UX-405 a failed automatic submit shows the error, not the time-up claim', async () => {
		api.submit.mutateAsync.mockRejectedValue(
			new ApiError({ status: 409, code: 'ASSESSMENT_TIME_EXPIRED', message: 'expired' })
		);
		const screen = await startRun(1);
		await expect
			.element(screen.getByTestId('assess-error'), { timeout: 3000 })
			.toHaveTextContent(m.assess_err_expired());
		expect(document.body.textContent).not.toContain(m.assess_time_up());
		expect(document.body.textContent).not.toContain(m.assess_time_up_sending());
	});
});

describe('TC-UX-405 submit error placement (seeker-11)', () => {
	it('TC-UX-405 a failed submit is reported next to the Submit button', async () => {
		api.submit.mutateAsync.mockRejectedValue(
			new ApiError({ status: 503, code: 'SERVICE_UNAVAILABLE', message: 'down' })
		);
		const screen = await startRun();
		await answerAll();
		await screen.getByTestId('assess-submit').click();
		const error = screen.getByTestId('assess-error');
		await expect.element(error).toBeVisible();
		await expect.element(error.getByRole('alert')).toBeVisible();

		const area = screen.getByTestId('assess-submit-area').element();
		expect(area.contains(error.element())).toBe(true);
		expect(area.contains(screen.getByTestId('assess-submit').element())).toBe(true);
		// Below the last question, not at the top of the page.
		const list = screen.getByTestId('assess-question').last().element();
		expect(
			list.compareDocumentPosition(error.element()) & Node.DOCUMENT_POSITION_FOLLOWING
		).toBeTruthy();
	});
});
