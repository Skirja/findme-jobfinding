import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { completenessItems } from './completeness.testing';
import type { Profile } from './types';

// TC-UX-206 (U2, T3, ADR-0037 decision 8): the profile basics form keeps its unsaved-changes
// guard until the input has been saved. A failed save (409, 422, network) leaves the input
// unsaved, so leaving the page still asks; only a successful save ends the question.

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
// Like SvelteKit's applyAction: a success or failure result becomes `page.form`, which is how
// Superforms learns the outcome of a submit (and clears its tainted state).
vi.mock('$app/forms', async (importOriginal) => ({
	...(await importOriginal<object>()),
	applyAction: async (result: { type: string; status?: number; data?: unknown }) => {
		const { fakePage } = await import('#lib/components/shell/app-shell.testing.svelte.js');
		if (result.type !== 'success' && result.type !== 'failure') return;
		// Frozen, so the reactive fixture keeps it as is (Superforms structured-clones it).
		Object.assign(fakePage, {
			form: Object.freeze(result.data ?? null),
			status: result.status ?? 200
		});
	}
}));
vi.mock('svelte-sonner', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));

const api = vi.hoisted(() => ({
	mutateAsync: vi.fn<(body: unknown) => Promise<unknown>>(async () => ({}))
}));
vi.mock('./queries', () => ({ createUpdateProfile: () => api }));

const { default: BasicsForm } = await import('./BasicsForm.svelte');
const { confirmLeave, leavePrompt } = await import('#lib/unsaved.svelte.js');
const { m } = await import('#lib/paraglide/messages.js');

const profile: Profile = {
	id: 'p',
	user_id: 'u',
	full_name: 'Budi',
	phone: null,
	bio: null,
	location_city: null,
	location_province: null,
	avatar_url: null,
	headline: null,
	language: 'id',
	profile_completeness: 50,
	// Only the name is filled in; the other 40 points come from the lists (FR-203).
	profile_completeness_items: completenessItems(['full_name', 'education', 'skills', 'resume']),
	social_links: {},
	preferences: {},
	verified_campuses: [],
	created_at: '2026-11-09T00:00:00Z',
	updated_at: '2026-11-09T00:00:00Z'
};

/** Whether leaving now asks first; a question that opens is answered as staying. */
async function leavingAsks(): Promise<boolean> {
	const answer = confirmLeave();
	const asked = leavePrompt.open;
	if (asked) leavePrompt.respond(false);
	await answer;
	return asked;
}

async function editName(value: string) {
	const name = page.getByLabelText(m.profile_field_full_name());
	await userEvent.clear(name);
	await userEvent.type(name, value);
}

beforeEach(async () => {
	api.mutateAsync.mockReset();
	const { fakePage } = await import('#lib/components/shell/app-shell.testing.svelte.js');
	Object.assign(fakePage, { form: null, status: 200 });
});

afterEach(() => {
	if (leavePrompt.open) leavePrompt.respond(false);
});

describe('TC-UX-206 BasicsForm unsaved guard', () => {
	it('TC-UX-206 a clean form leaves without asking; typed input asks', async () => {
		render(BasicsForm, { profile });
		await expect.element(page.getByLabelText(m.profile_field_full_name())).toHaveValue('Budi');
		expect(await leavingAsks()).toBe(false);
		await editName('Budi Santoso');
		expect(await leavingAsks()).toBe(true);
	});

	it('TC-UX-206 the guard keeps asking after a failed save', async () => {
		api.mutateAsync.mockRejectedValue(new Error('network down'));
		render(BasicsForm, { profile });
		await editName('Budi Santoso');
		await page.getByRole('button', { name: m.profile_save() }).click();
		await expect.poll(() => api.mutateAsync.mock.calls.length).toBe(1);
		await expect.element(page.getByRole('button', { name: m.profile_save() })).toBeEnabled();
		expect(await leavingAsks()).toBe(true);
	});

	it('TC-UX-206 the guard stops asking once the input has saved, and asks again on new input', async () => {
		api.mutateAsync.mockResolvedValue({});
		render(BasicsForm, { profile });
		await editName('Budi Santoso');
		await page.getByRole('button', { name: m.profile_save() }).click();
		await expect.poll(() => api.mutateAsync.mock.calls.length).toBe(1);
		await expect.element(page.getByRole('button', { name: m.profile_save() })).toBeEnabled();
		expect(await leavingAsks()).toBe(false);
		await editName('Budi S.');
		expect(await leavingAsks()).toBe(true);
	});
});

// seeker-23 (U7): the website field is a URL field (URL keyboard, autofill), while GitHub,
// LinkedIn and X stay text fields, since the contract accepts a handle or a URL for them.
describe('seeker-23 social link input types', () => {
	it('seeker-23 website is type=url with URL autofill; github stays text', async () => {
		render(BasicsForm, { profile });
		const website = page.getByLabelText(m.profile_field_website(), { exact: true });
		await expect.element(website).toHaveAttribute('type', 'url');
		await expect.element(website).toHaveAttribute('inputmode', 'url');
		await expect.element(website).toHaveAttribute('autocomplete', 'url');
		const github = page.getByLabelText(m.profile_field_github(), { exact: true });
		expect((github.element() as HTMLInputElement).type).toBe('text');
	});
});
