import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

// TC-JOB-332 / TC-JOB-331 (U4, design doc §B.8 and §Z "Lamaran terkirim", seeker-13, seeker-17):
// quick apply names the resume it sends; a successful apply shows the "application sent" moment
// (Circle morphing to SoftBurst, a fade under reduced motion) with focus on its heading and a
// "what's next" summary; the cover letter draft survives closing the apply dialog; and "Unggah
// CV" opens the profile's resumes with the way back to this job.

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
vi.mock('svelte-sonner', () => ({
	toast: Object.assign(vi.fn(), { success: vi.fn(), error: vi.fn(), info: vi.fn() })
}));
vi.mock('#lib/session.svelte.js', () => ({
	session: { status: 'authenticated', role: 'seeker', user: { id: 'u1' } }
}));
vi.mock('svelte/motion', async (importOriginal) => ({
	...(await importOriginal<object>()),
	prefersReducedMotion: {
		get current() {
			return fx.reduced;
		}
	}
}));

const fx = vi.hoisted(() => ({
	/** Runs before the "application sent" moment's module is handed over; null: at once. */
	momentGate: null as null | (() => Promise<void>),
	reduced: false,
	resumes: [] as { id: string; file_name: string; is_primary: boolean }[],
	apply: vi.fn<(v: { jobId: string; key: string; body: unknown }) => Promise<{ id: string }>>(
		async () => ({ id: '0192a3b4-0000-7000-8000-0000000000a9' })
	)
}));

vi.mock('./queries', () => ({
	createApply: () => ({ mutateAsync: fx.apply, isPending: false }),
	createApplicationForJobQuery: () => ({ data: null, isPending: false, refetch: vi.fn() })
}));
vi.mock('#lib/features/profile/queries.js', () => ({
	createResumesQuery: () => ({
		get data() {
			return fx.resumes;
		},
		isPending: false,
		isError: false,
		error: null,
		refetch: vi.fn()
	})
}));
// The moment is fetched on demand (NFR-107): its fetch can be held back or fail.
vi.mock('#lib/lazy.svelte.js', async (importOriginal) => {
	const actual = await importOriginal<typeof import('#lib/lazy.svelte.js')>();
	return {
		...actual,
		lazyComponent: <T>(importer: () => Promise<{ default: T }>) =>
			new actual.LazyComponent<T>(async () => {
				const mod = await importer();
				const moment = await import('./AppliedMoment.svelte');
				if (fx.momentGate && (mod.default as unknown) === moment.default) await fx.momentGate();
				return mod;
			})
	};
});
vi.mock('#lib/features/saved/queries.js', () => ({
	createToggleSaved: () => ({ mutateAsync: vi.fn(), isPending: false })
}));

const { default: Providers } = await import('./Providers.testing.svelte');
const { default: ApplyPanel } = await import('./ApplyPanel.svelte');
const { visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { m } = await import('#lib/paraglide/messages.js');

const JOB = {
	jobId: '0192a3b4-0000-7000-8000-000000000001',
	jobTitle: 'Frontend Intern',
	open: true,
	saved: false
};
const PRIMARY = {
	id: '0192a3b4-0000-7000-8000-0000000000c1',
	file_name: 'cv-rina.pdf',
	is_primary: true
};

function renderPanel() {
	return render(Providers, { props: { component: ApplyPanel, props: JOB } });
}

beforeEach(async () => {
	fx.momentGate = null;
	fx.reduced = false;
	fx.resumes = [PRIMARY];
	fx.apply.mockClear();
	visit('/jobs/frontend-intern', '/(public)/jobs/[slug]');
	await browser.viewport(1280, 900);
});

afterEach(() => {
	document.body.style.removeProperty('padding-bottom');
});

describe('TC-JOB-332 quick apply names the resume it sends', () => {
	it('TC-JOB-332 describes the quick apply button with the primary resume', async () => {
		renderPanel();
		const button = browser.getByTestId('quick-apply-button');
		await expect.element(button).toBeVisible();
		await expect
			.element(button)
			.toHaveAccessibleDescription(m.apps_quick_apply_cv({ name: PRIMARY.file_name }));
	});

	it('TC-JOB-332 without a resume it offers the profile resumes with the way back', async () => {
		fx.resumes = [];
		renderPanel();
		await expect.element(browser.getByText(m.apps_quick_apply_no_cv())).toBeVisible();
		await expect
			.element(browser.getByRole('link', { name: m.apps_upload_resume() }).first())
			.toHaveAttribute('href', '/seeker/profile?next=%2Fjobs%2Ffrontend-intern#resumes');
	});
});

describe('TC-JOB-332 the "application sent" moment', () => {
	it('TC-JOB-332 a quick apply shows the moment with focus on its heading', async () => {
		renderPanel();
		await browser.getByTestId('quick-apply-button').click();
		const heading = browser.getByRole('heading', { name: m.apps_sent_title() });
		await expect.element(heading).toBeVisible();
		await expect.poll(() => document.activeElement).toBe(heading.element());
		const moment = browser.getByTestId('applied-moment');
		await expect.element(moment).toHaveAttribute('data-motion', 'morph');
		await expect.element(moment.getByText(m.apps_next_title())).toBeVisible();
		await expect.element(moment.getByText(m.apps_sent_next_review())).toBeVisible();
		await expect
			.element(moment.getByRole('link', { name: m.apps_applied_view() }))
			.toHaveAttribute('href', '/seeker/applications/0192a3b4-0000-7000-8000-0000000000a9');
		await expect.element(browser.getByTestId('applied-state')).toBeInTheDocument();
	});

	it('TC-JOB-332 closing the moment puts focus on the link to the application', async () => {
		renderPanel();
		await browser.getByTestId('quick-apply-button').click();
		const heading = browser.getByRole('heading', { name: m.apps_sent_title() });
		await expect.poll(() => document.activeElement).toBe(heading.element());
		await userEvent.keyboard('{Escape}');
		await expect.element(browser.getByTestId('apply-dialog')).not.toBeInTheDocument();
		await expect.element(browser.getByTestId('applied-link')).toHaveFocus();
	});

	it('TC-JOB-332 under reduced motion the moment fades instead of morphing', async () => {
		fx.reduced = true;
		renderPanel();
		await browser.getByTestId('quick-apply-button').click();
		const moment = browser.getByTestId('applied-moment');
		await expect.element(moment).toHaveAttribute('data-motion', 'fade');
		const heading = browser.getByRole('heading', { name: m.apps_sent_title() });
		await expect.poll(() => document.activeElement).toBe(heading.element());
	});

	it('TC-JOB-331 an apply from the dialog turns the dialog into the moment', async () => {
		renderPanel();
		await browser.getByTestId('apply-button').click();
		const dialog = browser.getByTestId('apply-dialog');
		await dialog.getByTestId('apply-submit').click();
		const heading = dialog.getByRole('heading', { name: m.apps_sent_title() });
		await expect.element(heading).toBeVisible();
		await expect.poll(() => document.activeElement).toBe(heading.element());
		expect(fx.apply).toHaveBeenCalledTimes(1);
	});
});

describe('TC-JOB-332 the "application sent" moment loads on demand', () => {
	it('TC-JOB-332 while it loads the dialog is named after the wait, then focus moves to its heading', async () => {
		let release = () => {};
		fx.momentGate = () => new Promise<void>((resolve) => (release = resolve));
		renderPanel();
		await browser.getByTestId('quick-apply-button').click();
		await expect.element(browser.getByRole('dialog', { name: m.state_loading() })).toBeVisible();
		expect(browser.getByRole('heading', { name: m.apps_sent_title() }).elements()).toEqual([]);
		release();
		const heading = browser.getByRole('heading', { name: m.apps_sent_title() });
		await expect.element(heading).toBeVisible();
		await expect.element(browser.getByTestId('applied-moment')).toBeVisible();
		await expect.poll(() => document.activeElement).toBe(heading.element());
	});

	it('TC-JOB-332 when it cannot load the dialog still says the apply was sent and retries', async () => {
		fx.momentGate = vi
			.fn<() => Promise<void>>()
			.mockRejectedValueOnce(new Error('offline'))
			.mockResolvedValue(undefined);
		renderPanel();
		await browser.getByTestId('quick-apply-button').click();
		const dialog = browser.getByRole('dialog', { name: m.apps_sent_title() });
		await expect.element(dialog).toBeVisible();
		expect(fx.apply).toHaveBeenCalledTimes(1);
		await dialog.getByRole('button', { name: m.state_error_retry() }).click();
		await expect.element(browser.getByTestId('applied-moment')).toBeVisible();
		const heading = browser.getByRole('heading', { name: m.apps_sent_title() });
		await expect.poll(() => document.activeElement).toBe(heading.element());
		expect(fx.apply).toHaveBeenCalledTimes(1);
	});
});

describe('TC-JOB-331 the apply dialog keeps the cover letter draft', () => {
	it('TC-JOB-331 closing and reopening the dialog keeps what was typed', async () => {
		renderPanel();
		await browser.getByTestId('apply-button').click();
		const letter = browser.getByTestId('apply-cover-letter');
		await letter.fill('Saya tertarik dengan posisi ini.');
		await userEvent.keyboard('{Escape}');
		await expect.element(browser.getByTestId('apply-dialog')).not.toBeInTheDocument();
		await browser.getByTestId('apply-button').click();
		await expect
			.element(browser.getByTestId('apply-cover-letter'))
			.toHaveValue('Saya tertarik dengan posisi ini.');
	});

	it('TC-JOB-331 the dialog without a resume links to the profile resumes with the way back', async () => {
		fx.resumes = [];
		renderPanel();
		await browser.getByTestId('apply-button').click();
		await expect
			.element(browser.getByTestId('apply-no-resume').getByRole('link'))
			.toHaveAttribute('href', '/seeker/profile?next=%2Fjobs%2Ffrontend-intern#resumes');
	});
});
