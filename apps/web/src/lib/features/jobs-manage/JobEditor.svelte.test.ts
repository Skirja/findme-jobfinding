import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { cdp, page as browser, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { flushSync } from 'svelte';
import '../../../routes/layout.css';
import type { Job, JobCreate, JobUpdate } from './types';

// TC-UX-504 (U5, H-09, employer-05, employer-07, design doc §B.11): once the job form holds
// unsaved changes, publishing a draft goes through "Simpan & terbitkan" (save first, then the
// publish confirmation), so an older saved version is never published; the plain "Terbitkan"
// only shows for a saved draft. While the input is unsaved, leaving the page asks first
// (in-app navigation) or gets the browser's prompt (closing the tab). A failed save reports
// "n isian perlu diperbaiki" next to the buttons and moves focus to the first invalid field,
// on whichever step it is.
// TC-UX-505 (U5, employer-06): Enter in the skill search and in the campus search never
// submits the job form.

type Target = { url: URL; route: { id: string | null }; params: Record<string, string> };
type Nav = {
	type: 'link' | 'goto' | 'popstate' | 'form' | 'leave';
	from: Target | null;
	to: Target | null;
	willUnload: boolean;
	cancel: () => void;
};

const kit = vi.hoisted(() => ({
	callbacks: new Set<(nav: Nav) => void>(),
	goto: vi.fn<(href: string, opts?: unknown) => Promise<void>>(async () => {})
}));

vi.mock('$app/navigation', async () => {
	const { onMount } = await import('svelte');
	return {
		afterNavigate: () => {},
		beforeNavigate: (cb: (nav: Nav) => void) =>
			onMount(() => {
				kit.callbacks.add(cb);
				return () => kit.callbacks.delete(cb);
			}),
		onNavigate: () => {},
		disableScrollHandling: () => {},
		goto: kit.goto,
		invalidate: vi.fn(async () => {}),
		invalidateAll: vi.fn(async () => {}),
		refreshAll: vi.fn(async () => {}),
		preloadCode: vi.fn(async () => {}),
		preloadData: vi.fn(async () => {}),
		pushState: vi.fn(),
		replaceState: vi.fn(),
		snapshot: {}
	};
});
vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return {
		page: fixture.fakePage,
		navigating: fixture.fakeNavigating,
		updated: { current: false, check: async () => false }
	};
});
// Like SvelteKit's applyAction: the result becomes `page.form`, which is how Superforms learns
// the outcome of a submit.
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
	toast: Object.assign(vi.fn(), { error: vi.fn(), success: vi.fn() })
}));

const fx = vi.hoisted(() => ({
	job: null as Job | null,
	create: vi.fn<(body: JobCreate) => Promise<Job>>(),
	update: vi.fn<(v: { id: string; body: JobUpdate }) => Promise<Job>>(),
	publish: vi.fn<(id: string) => Promise<Job>>()
}));

vi.mock('./queries', async () => {
	const { entitlementsFixture } = await import('./fixtures.testing');
	const mutation = (fn: (v: never) => Promise<unknown>) => ({
		mutateAsync: fn,
		get isPending() {
			return false;
		}
	});
	return {
		createJobQuery: () => ({
			get data() {
				return fx.job ?? undefined;
			},
			isPending: false,
			isError: false,
			error: null,
			refetch: vi.fn()
		}),
		createCategoriesQuery: () => ({ data: [], isPending: false, isError: false }),
		createEntitlementsQuery: () => ({
			data: entitlementsFixture(),
			isPending: false,
			isError: false,
			isSuccess: true,
			refetch: vi.fn()
		}),
		createCreateJob: () => mutation(fx.create as never),
		createUpdateJob: () => mutation(fx.update as never),
		createPublishJob: () => mutation(fx.publish as never),
		createCloseJob: () => mutation(vi.fn() as never),
		createDuplicateJob: () => mutation(vi.fn() as never),
		createDeleteJob: () => mutation(vi.fn() as never)
	};
});
vi.mock('#lib/features/organization/queries.js', async (importOriginal) => {
	const { orgFixture } = await import('./fixtures.testing');
	return {
		...(await importOriginal<object>()),
		createMyOrganizationQuery: () => ({
			data: orgFixture,
			isPending: false,
			isError: false,
			isSuccess: true,
			error: null,
			refetch: vi.fn()
		}),
		isNoOrganization: () => false
	};
});
vi.mock('#lib/features/profile/queries.js', async (importOriginal) => ({
	...(await importOriginal<object>()),
	createSkillSearch: () => ({
		data: [{ id: '0192a3b4-0000-7000-8000-0000000000c1', name: 'Svelte' }],
		isPending: false,
		isError: false
	})
}));
vi.mock('#lib/features/campus/queries', async (importOriginal) => ({
	...(await importOriginal<object>()),
	createCampusDirectoryQuery: () => ({
		data: {
			items: [
				{
					id: '0192a3b4-0000-7000-8000-0000000000d1',
					name: 'Universitas Contoh',
					verification_status: 'verified'
				}
			]
		},
		isPending: false,
		isError: false
	})
}));

const { default: Host } = await import('./Host.testing.svelte');
const { default: JobEditPage } = await import('./JobEditPage.svelte');
const { jobFixture } = await import('./fixtures.testing');
const { fakePage, visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { leavePrompt } = await import('#lib/unsaved.svelte.js');
const { session } = await import('#lib/session.svelte.js');
const { m } = await import('#lib/paraglide/messages.js');
const { REDUCED_MOTION_MAX_MS } = await import('#lib/design/motion.js');

const DRAFT_ID = '0192a3b4-0000-7000-8000-0000000000b1';
const ORIGIN = 'http://localhost';

function target(path: string, routeId: string | null): Target {
	return { url: new URL(path, ORIGIN), route: { id: routeId }, params: {} };
}

/** Runs the registered beforeNavigate callbacks like SvelteKit; true when one cancelled. */
function navigateAway(): boolean {
	let cancelled = false;
	const nav: Nav = {
		type: 'link',
		from: target('/employer/jobs/new', '/employer/jobs/new'),
		to: target('/employer', '/employer'),
		willUnload: false,
		cancel: () => {
			cancelled = true;
		}
	};
	for (const cb of [...kit.callbacks]) cb(nav);
	return cancelled;
}

/** Whether closing the tab now gets the browser's prompt. */
function unloadBlocked(): boolean {
	const event = new Event('beforeunload', { cancelable: true });
	window.dispatchEvent(event);
	return event.defaultPrevented;
}

function renderNew() {
	visit('/employer/jobs/new', '/employer/jobs/new');
	fx.job = null;
	return render(Host, { props: { component: JobEditPage, props: {} } });
}

function renderDraft(over: Partial<Job> = {}) {
	visit(`/employer/jobs/${DRAFT_ID}`, '/employer/jobs/[job_id]');
	fx.job = jobFixture({ id: DRAFT_ID, ...over });
	return render(Host, { props: { component: JobEditPage, props: { jobId: DRAFT_ID } } });
}

/**
 * Waits until Superforms has finished a submit (its result is applied to page.form after
 * onUpdate), so a late result never seeds the next test's form.
 */
async function saveSettled() {
	await expect.poll(() => fakePage.form).not.toBeNull();
	await expect
		.poll(() => document.querySelector('[data-testid="job-editor-actions"] .sr-only'))
		.toBeNull();
}

const DESCRIPTION = 'Membangun antarmuka web dengan Svelte bersama tim produk setiap minggu.';

beforeEach(async () => {
	// A fresh page: no form result of an earlier test (Superforms reads page.form on start).
	Object.assign(fakePage, { form: null, status: 200 });
	kit.goto.mockClear();
	fx.create.mockReset();
	fx.update.mockReset();
	fx.publish.mockReset();
	session.user = { id: 'u-1', email: 'hr@example.com', role: 'employer', email_verified: true };
	session.status = 'authenticated';
	flushSync();
	await browser.viewport(1024, 900);
});

afterEach(() => {
	if (leavePrompt.open) leavePrompt.respond(false);
});

describe('TC-UX-504 "Simpan & terbitkan" while the job has unsaved changes', () => {
	it('TC-UX-504 a new job offers "Simpan & terbitkan" once something is typed', async () => {
		const screen = renderNew();
		await expect
			.element(screen.getByRole('button', { name: m.jobs_create_submit() }))
			.toBeVisible();
		await expect
			.element(screen.getByRole('button', { name: m.jobs_save_publish() }))
			.not.toBeInTheDocument();
		await userEvent.fill(screen.getByLabelText(m.jobs_field_title()), 'Frontend Intern');
		await expect.element(screen.getByRole('button', { name: m.jobs_save_publish() })).toBeVisible();
		await expect
			.element(screen.getByRole('button', { name: m.jobs_create_submit() }))
			.toBeVisible();
	});

	it('TC-UX-504 a saved draft shows "Terbitkan"; an edited one only "Simpan & terbitkan"', async () => {
		const screen = renderDraft();
		const publish = screen.getByRole('button', { name: m.jobs_publish(), exact: true });
		await expect.element(publish).toBeVisible();
		await expect
			.element(screen.getByRole('button', { name: m.jobs_save_publish() }))
			.not.toBeInTheDocument();

		await userEvent.fill(screen.getByLabelText(m.jobs_field_title()), 'Frontend Intern Baru');
		await expect.element(screen.getByRole('button', { name: m.jobs_save_publish() })).toBeVisible();
		await expect.element(publish).not.toBeInTheDocument();
	});

	it('TC-UX-504 "Simpan & terbitkan" saves the input before the publish confirmation', async () => {
		fx.update.mockImplementation(async ({ body }) =>
			jobFixture({ id: DRAFT_ID, title: body.title ?? 'x' })
		);
		const screen = renderDraft();
		await userEvent.fill(screen.getByLabelText(m.jobs_field_title()), 'Frontend Intern Baru');
		await screen.getByRole('button', { name: m.jobs_save_publish() }).click();

		await expect.poll(() => fx.update.mock.calls.length).toBe(1);
		expect(fx.update.mock.calls[0][0]).toMatchObject({
			id: DRAFT_ID,
			body: { title: 'Frontend Intern Baru' }
		});
		const dialog = screen.getByRole('dialog');
		await expect.element(dialog.getByText(m.jobs_publish_title())).toBeVisible();
		await expect
			.element(dialog.getByText(m.jobs_publish_body({ title: 'Frontend Intern Baru' })))
			.toBeVisible();
		expect(fx.publish).not.toHaveBeenCalled();
		await saveSettled();
	});

	it('TC-UX-504 a new job saved with "Simpan & terbitkan" asks to publish, then opens the draft', async () => {
		fx.create.mockImplementation(async (body) => jobFixture({ id: DRAFT_ID, title: body.title }));
		const screen = renderNew();
		await userEvent.fill(screen.getByLabelText(m.jobs_field_title()), 'Frontend Intern');
		await userEvent.fill(screen.getByLabelText(m.jobs_field_description()), DESCRIPTION);
		await screen.getByRole('button', { name: m.jobs_save_publish() }).click();

		await expect.poll(() => fx.create.mock.calls.length).toBe(1);
		const dialog = screen.getByRole('dialog');
		await expect.element(dialog.getByText(m.jobs_publish_title())).toBeVisible();
		await dialog.getByRole('button', { name: m.jobs_cancel() }).click();
		await expect.poll(() => kit.goto.mock.calls.at(-1)?.[0]).toBe(`/employer/jobs/${DRAFT_ID}`);
		await saveSettled();
	});

	it('TC-UX-504 unsaved input holds an in-app navigation and the tab close', async () => {
		const screen = renderNew();
		await expect.element(screen.getByLabelText(m.jobs_field_title())).toBeVisible();
		expect(navigateAway()).toBe(false);
		expect(unloadBlocked()).toBe(false);

		await userEvent.fill(screen.getByLabelText(m.jobs_field_title()), 'Frontend Intern');
		expect(navigateAway()).toBe(true);
		await expect.poll(() => leavePrompt.open).toBe(true);
		leavePrompt.respond(false);
		expect(unloadBlocked()).toBe(true);
	});

	it('TC-UX-504 a successful save ends the question', async () => {
		fx.update.mockImplementation(async ({ body }) =>
			jobFixture({ id: DRAFT_ID, title: body.title ?? 'x' })
		);
		const screen = renderDraft();
		await userEvent.fill(screen.getByLabelText(m.jobs_field_title()), 'Frontend Intern Baru');
		expect(unloadBlocked()).toBe(true);
		await screen.getByRole('button', { name: m.jobs_create_submit() }).click();
		await expect.poll(() => fx.update.mock.calls.length).toBe(1);
		await expect.poll(() => unloadBlocked()).toBe(false);
		expect(navigateAway()).toBe(false);
		await saveSettled();
	});

	it('TC-UX-504 a failed save counts the fields to fix and focuses the first one', async () => {
		const screen = renderNew();
		await userEvent.fill(screen.getByLabelText(m.jobs_field_title()), 'Dev');
		await screen.getByRole('button', { name: m.jobs_create_submit() }).click();
		await expect.element(screen.getByText(m.jobs_errors_count({ count: 2 }))).toBeVisible();
		await expect.element(screen.getByLabelText(m.jobs_field_title())).toHaveFocus();
		expect(fx.create).not.toHaveBeenCalled();
	});

	it('TC-UX-504 a step opens once the steps before it are valid', async () => {
		const screen = renderNew();
		const steps = screen.getByRole('navigation', { name: m.jobs_stepper_label() });
		const details = steps.getByRole('button', { name: new RegExp(m.jobs_step_details()) });
		await expect.element(details).toBeDisabled();
		await userEvent.fill(screen.getByLabelText(m.jobs_field_title()), 'Frontend Intern');
		await userEvent.fill(screen.getByLabelText(m.jobs_field_description()), DESCRIPTION);
		await expect.element(details).toBeEnabled();
		await details.click();
		await expect
			.element(screen.getByRole('heading', { name: m.jobs_step_details(), level: 2 }))
			.toBeVisible();
	});

	it('TC-UX-504 the duration is asked for internships only and the currency defaults to IDR', async () => {
		const screen = renderDraft({ employment_type: 'internship' });
		const steps = screen.getByRole('navigation', { name: m.jobs_stepper_label() });
		await steps.getByRole('button', { name: new RegExp(m.jobs_step_compensation()) }).click();
		await expect.element(screen.getByLabelText(m.jobs_field_duration())).toBeVisible();
		await expect
			.element(screen.getByRole('combobox', { name: m.jobs_field_currency() }))
			.toHaveValue('IDR');
		screen.unmount();

		const other = renderDraft({ employment_type: 'full_time', experience_level: 'entry_level' });
		await other
			.getByRole('navigation', { name: m.jobs_stepper_label() })
			.getByRole('button', { name: new RegExp(m.jobs_step_compensation()) })
			.click();
		await expect.element(other.getByLabelText(m.jobs_field_salary_min())).toBeVisible();
		await expect.element(other.getByLabelText(m.jobs_field_duration())).not.toBeInTheDocument();
	});

	it('TC-UX-504 on a compact screen the sticky action bar is only as tall as its buttons until a message shows', async () => {
		await browser.viewport(320, 640);
		const screen = renderNew();
		const bar = screen.getByTestId('job-editor-actions');
		const save = screen.getByRole('button', { name: m.jobs_create_submit() });
		await expect.element(save).toBeVisible();
		const barBox = bar.element().getBoundingClientRect();
		const saveBox = save.element().getBoundingClientRect();
		// The buttons, the bar's 12px padding on each side and its 1px border: no empty row.
		expect(barBox.height).toBeLessThanOrEqual(saveBox.height + 2 * 12 + 2);

		await save.click();
		await expect.element(screen.getByText(m.jobs_errors_count({ count: 2 }))).toBeVisible();
		expect(bar.element().getBoundingClientRect().height).toBeGreaterThan(barBox.height);
	});

	it('TC-UX-504 a duration left invalid on an internship never blocks a job of another type', async () => {
		fx.update.mockImplementation(async ({ body }) =>
			jobFixture({ id: DRAFT_ID, title: body.title ?? 'x' })
		);
		const screen = renderDraft({ employment_type: 'internship' });
		const steps = screen.getByRole('navigation', { name: m.jobs_stepper_label() });
		await steps.getByRole('button', { name: new RegExp(m.jobs_step_compensation()) }).click();
		await userEvent.fill(screen.getByLabelText(m.jobs_field_duration()), '99');
		await screen
			.getByRole('button', { name: m.jobs_step_next({ step: m.jobs_step_target() }) })
			.click();
		await expect.element(screen.getByText(m.jobs_v_duration())).toBeVisible();

		await steps.getByRole('button', { name: new RegExp(m.jobs_step_basics()) }).click();
		await screen
			.getByRole('combobox', { name: m.jobs_field_employment_type() })
			.selectOptions('full_time');
		await screen.getByRole('button', { name: m.jobs_create_submit() }).click();
		await expect.poll(() => fx.update.mock.calls.length).toBe(1);
		expect(fx.update.mock.calls[0][0].body).toMatchObject({
			employment_type: 'full_time',
			duration_months: null
		});
		await saveSettled();
	});
});

describe('TC-UX-505 Enter in a picker never submits the job form', () => {
	it('TC-UX-505 Enter in the skill search does not save the job', async () => {
		const screen = renderDraft();
		await screen
			.getByRole('navigation', { name: m.jobs_stepper_label() })
			.getByRole('button', { name: new RegExp(m.jobs_step_details()) })
			.click();
		const search = screen.getByLabelText(m.jobs_field_required_skills());
		await userEvent.click(search);
		await userEvent.keyboard('Sve{Enter}');
		await new Promise((r) => setTimeout(r, 300));
		expect(fx.update).not.toHaveBeenCalled();
		await expect
			.element(screen.getByRole('heading', { name: m.jobs_step_details(), level: 2 }))
			.toBeVisible();
	});

	it('TC-UX-505 Enter in the campus search does not create the job', async () => {
		const screen = renderNew();
		await userEvent.fill(screen.getByLabelText(m.jobs_field_title()), 'Frontend Intern');
		await userEvent.fill(screen.getByLabelText(m.jobs_field_description()), DESCRIPTION);
		await screen
			.getByRole('navigation', { name: m.jobs_stepper_label() })
			.getByRole('button', { name: new RegExp(m.jobs_step_target()) })
			.click();
		await userEvent.selectOptions(
			screen.getByRole('combobox', { name: m.jobs_field_visibility() }),
			'campus_only'
		);
		const search = screen.getByLabelText(m.jobs_field_audience(), { exact: true });
		await userEvent.click(search);
		await userEvent.keyboard('Univ{Enter}');
		await new Promise((r) => setTimeout(r, 300));
		expect(fx.create).not.toHaveBeenCalled();
	});
});

// employer-23 (design doc §B.11): from 1280px the live preview beside the form shows the job as
// job seekers will see it. It is a picture of the page, so its title and section headings stay
// out of the accessibility tree and never repeat the editor's own heading.
describe('TC-UX-504 the live preview', () => {
	it('TC-UX-504 from 1280px the preview follows the form and is hidden from assistive tech', async () => {
		await browser.viewport(1280, 900);
		const screen = renderDraft();
		const preview = screen.getByTestId('job-live-preview');
		await expect.element(preview.getByText('Frontend Intern', { exact: true })).toBeVisible();
		await expect.element(screen.getByRole('heading', { name: 'Frontend Intern' })).toBeVisible();
		expect(screen.getByRole('heading', { name: 'Frontend Intern' }).elements()).toHaveLength(1);

		await userEvent.fill(screen.getByLabelText(m.jobs_field_title()), 'Frontend Intern Baru');
		await expect.element(preview.getByText('Frontend Intern Baru', { exact: true })).toBeVisible();
	});

	it('TC-NFR-302 the preview pane scrolls on its own, so the keyboard can focus it (WCAG 2.1.1)', async () => {
		await browser.viewport(1280, 900);
		const screen = renderDraft();
		const pane = screen.getByRole('complementary', { name: m.jobs_preview_label() });
		await expect.element(pane).toBeVisible();
		// The preview inside is inert, so the pane has no focusable content of its own
		// (axe scrollable-region-focusable).
		expect(getComputedStyle(pane.element()).overflowY).toBe('auto');
		expect((pane.element() as HTMLElement).tabIndex).toBe(0);
	});
});

// FR-802 (campus routes share the editor): a campus's own job is fixed to its students, which is
// context for every step, so the editor says so above the steps from the start.
describe('TC-UX-504 the fixed campus audience', () => {
	it('TC-UX-504 a new campus job names its campus above the first step', async () => {
		visit('/campus/jobs/new', '/campus/jobs/new');
		fx.job = null;
		const screen = render(Host, { props: { component: JobEditPage, props: { area: 'campus' } } });
		await expect
			.element(screen.getByTestId('job-audience'))
			.toHaveTextContent(m.jobs_audience_fixed({ campus: 'PT Contoh' }));
		await expect.element(screen.getByLabelText(m.jobs_field_title())).toBeVisible();
	});
});

describe('TC-UX-504 focus and the leave guard around saving, publishing and deleting', () => {
	it('TC-UX-504 closing the publish confirmation after "Simpan & terbitkan" returns focus to the action bar', async () => {
		fx.update.mockImplementation(async ({ body }) =>
			jobFixture({ id: DRAFT_ID, title: body.title ?? 'x' })
		);
		const screen = renderDraft();
		await userEvent.fill(screen.getByLabelText(m.jobs_field_title()), 'Frontend Intern Baru');
		await screen.getByRole('button', { name: m.jobs_save_publish() }).click();
		const dialog = screen.getByRole('dialog');
		await expect.element(dialog.getByText(m.jobs_publish_title())).toBeVisible();
		await dialog.getByRole('button', { name: m.jobs_cancel() }).click();
		await expect.element(dialog).not.toBeInTheDocument();
		await expect
			.element(screen.getByRole('button', { name: m.jobs_publish(), exact: true }))
			.toHaveFocus();
		await saveSettled();
	});

	it('TC-UX-504 a confirmed delete leaves the editor without asking about the unsaved input', async () => {
		let blocked: boolean | null = null;
		kit.goto.mockImplementationOnce(async () => {
			blocked = navigateAway();
		});
		const screen = renderDraft();
		await userEvent.fill(screen.getByLabelText(m.jobs_field_title()), 'Frontend Intern Baru');
		await screen
			.getByRole('button', { name: m.jobs_actions_for({ title: 'Frontend Intern' }) })
			.click();
		await browser.getByRole('menuitem', { name: m.jobs_delete() }).click();
		await browser.getByRole('dialog').getByRole('button', { name: m.jobs_delete() }).click();
		await expect.poll(() => kit.goto.mock.calls.length).toBe(1);
		expect(blocked).toBe(false);
		expect(leavePrompt.open).toBe(false);
	});

	it('TC-UX-504 salary text that is not an amount counts as unsaved input', async () => {
		const screen = renderDraft({ employment_type: 'full_time', experience_level: 'entry_level' });
		await screen
			.getByRole('navigation', { name: m.jobs_stepper_label() })
			.getByRole('button', { name: new RegExp(m.jobs_step_compensation()) })
			.click();
		await expect
			.element(screen.getByRole('button', { name: m.jobs_publish(), exact: true }))
			.toBeVisible();
		await userEvent.fill(screen.getByLabelText(m.jobs_field_salary_min()), 'abc');
		await expect.element(screen.getByRole('button', { name: m.jobs_save_publish() })).toBeVisible();
		expect(unloadBlocked()).toBe(true);
	});
});

describe('TC-UX-505 the skill picker keeps keyboard focus', () => {
	async function openDetails(screen: ReturnType<typeof renderDraft>) {
		await screen
			.getByRole('navigation', { name: m.jobs_stepper_label() })
			.getByRole('button', { name: new RegExp(m.jobs_step_details()) })
			.click();
		return screen.getByRole('searchbox', { name: m.jobs_field_required_skills() });
	}

	it('TC-UX-505 adding a result moves focus back to the search', async () => {
		const screen = renderDraft();
		const search = await openDetails(screen);
		await userEvent.fill(search, 'Sve');
		await screen.getByRole('button', { name: '+ Svelte' }).click();
		await expect
			.element(screen.getByRole('button', { name: m.jobs_skill_remove({ skill: 'Svelte' }) }))
			.toBeVisible();
		await expect.element(search).toHaveFocus();
	});

	it('TC-UX-505 removing a chip moves focus to the next chip', async () => {
		const screen = renderDraft({
			required_skills: [
				{ id: 'sk-1', name: 'Go' },
				{ id: 'sk-2', name: 'SQL' }
			]
		} as Partial<Job>);
		await openDetails(screen);
		await screen.getByRole('button', { name: m.jobs_skill_remove({ skill: 'Go' }) }).click();
		await expect
			.element(screen.getByRole('button', { name: m.jobs_skill_remove({ skill: 'SQL' }) }))
			.toHaveFocus();
	});

	it('TC-UX-505 removing the last chip moves focus to the search', async () => {
		const screen = renderDraft({ required_skills: [{ id: 'sk-1', name: 'Go' }] } as Partial<Job>);
		const search = await openDetails(screen);
		await screen.getByRole('button', { name: m.jobs_skill_remove({ skill: 'Go' }) }).click();
		await expect
			.element(screen.getByRole('button', { name: m.jobs_skill_remove({ skill: 'Go' }) }))
			.not.toBeInTheDocument();
		await expect.element(search).toHaveFocus();
	});
});

// TC-UX-504 (design doc §A.6, WCAG 2.3.3): a step slides in along the shared axis; under
// prefers-reduced-motion it only fades, within 200 ms, without travel.
describe('TC-UX-504 the step motion under reduced motion', () => {
	afterEach(async () => {
		await cdp().send('Emulation.setEmulatedMedia', { features: [] });
	});

	/** The entrance animation of the step panel that opens after a click on `stepName`. */
	async function stepEntrance(stepName: string) {
		const screen = renderDraft();
		await screen
			.getByRole('navigation', { name: m.jobs_stepper_label() })
			.getByRole('button', { name: new RegExp(stepName) })
			.click();
		const heading = screen.getByRole('heading', { name: stepName, level: 2 });
		await expect.element(heading).toBeInTheDocument();
		const panel = heading.element().closest('section');
		const animation = panel?.getAnimations()[0];
		if (!animation) throw new Error('the step panel did not animate');
		const timing = animation.effect?.getComputedTiming();
		const frames = (animation.effect as KeyframeEffect).getKeyframes();
		return { duration: Number(timing?.duration ?? 0), frames };
	}

	it('TC-UX-504 a step slides in from the side by default', async () => {
		const { frames } = await stepEntrance(m.jobs_step_details());
		expect(String(frames[0].transform)).toMatch(/translate\(/);
		expect(String(frames[0].transform)).not.toMatch(/translate\(0px, 0px\)/);
	});

	it('TC-UX-504 under reduced motion a step only fades in, within 200 ms', async () => {
		await cdp().send('Emulation.setEmulatedMedia', {
			features: [{ name: 'prefers-reduced-motion', value: 'reduce' }]
		});
		expect(window.matchMedia('(prefers-reduced-motion: reduce)').matches).toBe(true);
		const { duration, frames } = await stepEntrance(m.jobs_step_details());
		expect(duration).toBeLessThanOrEqual(REDUCED_MOTION_MAX_MS);
		for (const frame of frames) expect(String(frame.transform)).toMatch(/translate\(0px, 0px\)/);
	});
});
