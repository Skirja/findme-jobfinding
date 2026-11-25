import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

// TC-REVIEW-1101 (U3, public-13, ADR-0032 §1, §7): the review form states who may review
// before anything is sent; when the server refuses (not eligible, already reviewed) the
// refusal replaces the form but the text the seeker wrote stays on screen, ready to copy;
// and the submit button says what it is doing while the review is sent.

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
vi.mock('$app/forms', async (importOriginal) => ({
	...(await importOriginal<object>()),
	applyAction: async (result: { type: string; status?: number; data?: unknown }) => {
		const { fakePage } = await import('#lib/components/shell/app-shell.testing.svelte.js');
		if (result.type !== 'success' && result.type !== 'failure') return;
		Object.assign(fakePage, {
			form: Object.freeze(result.data ?? null),
			status: result.status ?? 200
		});
	}
}));

const api = vi.hoisted(() => ({
	mutateAsync: vi.fn<(body: unknown) => Promise<unknown>>(async () => ({}))
}));
vi.mock('./queries', () => ({ createSubmitReview: () => api }));

const { default: ReviewForm } = await import('./ReviewForm.svelte');
const { ApiError } = await import('#lib/api/errors.js');
const { m } = await import('#lib/paraglide/messages.js');

const ORG = '0192a3b4-0000-7000-8000-0000000000aa';
const TITLE = 'Tempat belajar yang seru';
const BODY = 'Mentor sabar, tugas jelas, dan banyak belajar hal baru setiap minggu.';

async function fillReview() {
	for (const key of [
		'rating_overall',
		'rating_culture',
		'rating_compensation',
		'rating_work_life_balance'
	]) {
		await page.getByTestId(`review-star-${key}-4`).click();
	}
	// One input event per field: a key-by-key type is one browser round trip per character and
	// timed out when the whole suite loads the test runner.
	await userEvent.fill(page.getByTestId('review-title-input'), TITLE);
	await userEvent.fill(page.getByTestId('review-body-input'), BODY);
}

beforeEach(async () => {
	api.mutateAsync.mockReset();
	const { fakePage } = await import('#lib/components/shell/app-shell.testing.svelte.js');
	Object.assign(fakePage, { form: null, status: 200 });
});

describe('TC-REVIEW-1101 review form eligibility and kept input', () => {
	it('TC-REVIEW-1101 states who may review before anything is sent', async () => {
		render(ReviewForm, { organizationId: ORG });
		await expect.element(page.getByTestId('review-form')).toBeVisible();
		await expect.element(page.getByText(m.review_form_eligibility())).toBeVisible();
		expect(api.mutateAsync).not.toHaveBeenCalled();
	});

	it('TC-REVIEW-1101 a 403 refusal replaces the form but keeps the written text', async () => {
		api.mutateAsync.mockRejectedValue(
			new ApiError({ status: 403, code: 'FORBIDDEN', message: 'Only people who interned' })
		);
		render(ReviewForm, { organizationId: ORG });
		await fillReview();
		await page.getByTestId('review-submit').click();

		const blocked = page.getByTestId('review-blocked');
		await expect.element(blocked).toHaveAttribute('data-reason', 'not_eligible');
		await expect.element(page.getByTestId('review-form')).not.toBeInTheDocument();
		await expect.element(page.getByText(m.review_blocked_not_eligible())).toBeVisible();
		await expect.element(page.getByTestId('review-kept-body')).toHaveValue(BODY);
		await expect.element(page.getByTestId('review-kept-title')).toHaveTextContent(TITLE);
		await expect.element(page.getByRole('button', { name: m.review_kept_copy() })).toBeVisible();
	});

	it('TC-REVIEW-1101 a 409 refusal also keeps the written text', async () => {
		api.mutateAsync.mockRejectedValue(
			new ApiError({ status: 409, code: 'DUPLICATE_RESOURCE', message: 'duplicate' })
		);
		render(ReviewForm, { organizationId: ORG });
		await fillReview();
		await page.getByTestId('review-submit').click();
		await expect
			.element(page.getByTestId('review-blocked'))
			.toHaveAttribute('data-reason', 'duplicate');
		await expect.element(page.getByTestId('review-kept-body')).toHaveValue(BODY);
	});

	it('TC-REVIEW-1101 the submit button says "sending" while the review is sent', async () => {
		let release: (value: unknown) => void = () => {};
		api.mutateAsync.mockImplementation(() => new Promise((r) => (release = r)));
		render(ReviewForm, { organizationId: ORG });
		await fillReview();
		await page.getByTestId('review-submit').click();
		await expect.element(page.getByTestId('review-submit')).toHaveTextContent(m.common_sending());
		await expect.element(page.getByTestId('review-submit')).toBeDisabled();
		release({});
		await expect.element(page.getByTestId('review-sent')).toBeVisible();
	});
});

// TC-UX-311 (U3, public-13): the refusal or the confirmation replaces the form and the focused
// submit button with it, so focus moves to the section heading instead of falling to the body.
describe('TC-UX-311 review form keeps keyboard focus when it is replaced', () => {
	it('TC-UX-311 a refusal moves focus to the form heading', async () => {
		api.mutateAsync.mockRejectedValue(
			new ApiError({ status: 403, code: 'FORBIDDEN', message: 'Only people who interned' })
		);
		render(ReviewForm, { organizationId: ORG });
		await fillReview();
		await page.getByTestId('review-submit').click();
		await expect.element(page.getByTestId('review-blocked')).toBeVisible();
		await expect.element(page.getByRole('heading', { name: m.review_form_title() })).toHaveFocus();
	});

	it('TC-UX-311 a sent review moves focus to the form heading', async () => {
		api.mutateAsync.mockResolvedValue({});
		render(ReviewForm, { organizationId: ORG });
		await fillReview();
		await page.getByTestId('review-submit').click();
		await expect.element(page.getByTestId('review-sent')).toBeVisible();
		await expect.element(page.getByRole('heading', { name: m.review_form_title() })).toHaveFocus();
	});
});
