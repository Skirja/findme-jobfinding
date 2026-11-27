import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page as browser, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { flushSync } from 'svelte';
import '../../../routes/layout.css';
import type {
	AdminContent,
	AdminContentSummary,
	ContentStatus,
	CreateContentRequest
} from '#lib/features/admin/types.js';

// TC-UX-605 (U6, H-10, campus-admin-12, design doc §C U6): the CMS editor protects unsaved
// input (in-app navigation asks first, closing the tab gets the browser's prompt), changes the
// status only through its save buttons, so "Simpan & terbitkan" always publishes what is on
// screen in one request, and picks the parent by its title instead of a typed ID.
// TC-UX-606 (U6, T4, campus-admin-05, campus-admin-24): deleting content asks in a dialog with
// "Batal", a destructive confirm button, and focus on "Batal", so Enter never deletes.

type Target = { url: URL; route: { id: string | null }; params: Record<string, string> };
type Nav = {
	type: 'link' | 'goto' | 'popstate' | 'form' | 'leave';
	from: Target | null;
	to: Target | null;
	willUnload: boolean;
	cancel: () => void;
};
type Mutation =
	| { kind: 'create'; body: CreateContentRequest }
	| { kind: 'update'; id: string; body: CreateContentRequest }
	| { kind: 'publish'; id: string };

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
const toast = vi.hoisted(() => ({ success: vi.fn(), error: vi.fn() }));
vi.mock('svelte-sonner', () => ({ toast: Object.assign(vi.fn(), toast) }));

const fx = vi.hoisted(() => ({
	items: new Map<string, AdminContent>(),
	save: vi.fn<(v: Mutation) => Promise<AdminContent>>(),
	remove: vi.fn<(id: string) => Promise<string>>(),
	searched: [] as string[],
	/** The error of a failed (re)fetch per item; the item may still have data. */
	failed: new Map<string, unknown>()
}));

vi.mock('#lib/features/admin/queries.js', async (importOriginal) => {
	const mutation = (fn: (v: never) => Promise<unknown>) => ({
		mutateAsync: fn,
		get isPending() {
			return false;
		}
	});
	return {
		...(await importOriginal<object>()),
		createContentQuery: (id: () => string) => ({
			get data() {
				return fx.items.get(id());
			},
			get isPending() {
				return !fx.items.has(id()) && !fx.failed.has(id());
			},
			get isError() {
				return fx.failed.has(id());
			},
			get error() {
				return fx.failed.get(id()) ?? null;
			},
			refetch: vi.fn()
		}),
		createContentSave: () => mutation(fx.save as never),
		createContentDelete: () => mutation(fx.remove as never)
	};
});
vi.mock('./queries', () => ({
	createParentSearch: (query: () => { q: string } | null) => ({
		get data(): AdminContentSummary[] | undefined {
			const q = query();
			if (!q) return undefined;
			fx.searched.push(q.q);
			return [...fx.items.values()].filter((c) =>
				c.title.toLowerCase().includes(q.q.toLowerCase())
			);
		},
		isPending: false,
		isError: false
	})
}));

const { default: Host } = await import('./Host.testing.svelte');
const { default: ContentEditorPage } = await import('./ContentEditorPage.svelte');
const { fakePage, visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { leavePrompt } = await import('#lib/unsaved.svelte.js');
const { ApiError } = await import('#lib/api/errors.js');
const { m } = await import('#lib/paraglide/messages.js');

const SELF = '0192a3b4-0000-7000-8000-0000000000c1';
const CAREER = '0192a3b4-0000-7000-8000-0000000000c2';
const NEW_ID = '0192a3b4-0000-7000-8000-0000000000c9';
const ORIGIN = 'http://localhost';

function item(over: Partial<AdminContent> = {}): AdminContent {
	return {
		id: SELF,
		slug: 'tentang-kami',
		title: 'Tentang kami',
		body: '# Halo\n\nKami membantu mahasiswa.',
		type: 'page',
		status: 'draft',
		parent_id: null,
		metadata: {},
		author_id: '0192a3b4-0000-7000-8000-00000000aaaa',
		published_at: null,
		created_at: '2026-11-01T00:00:00Z',
		updated_at: '2026-11-02T00:00:00Z',
		...over
	};
}

/** The server's answer to a save: the item with the body applied. */
function saved(v: Mutation): AdminContent {
	if (v.kind === 'publish') return item({ id: v.id, status: 'published' });
	const before = v.kind === 'update' ? (fx.items.get(v.id) ?? item()) : item({ id: NEW_ID });
	const status = (v.body.status ?? 'draft') as ContentStatus;
	const next = {
		...before,
		...v.body,
		status,
		parent_id: v.body.parent_id ?? null,
		metadata: v.body.metadata ?? {}
	};
	fx.items.set(next.id, next);
	return next;
}

function target(path: string, routeId: string | null): Target {
	return { url: new URL(path, ORIGIN), route: { id: routeId }, params: {} };
}

/** Runs the registered beforeNavigate callbacks like SvelteKit; true when one cancelled. */
function navigateAway(): boolean {
	let cancelled = false;
	const nav: Nav = {
		type: 'link',
		from: target(`/admin/cms/${SELF}`, '/admin/cms/[content_id]'),
		to: target('/admin/reports', '/admin/reports'),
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
	visit('/admin/cms/new', '/admin/cms/new');
	return render(Host, { props: { component: ContentEditorPage, props: { contentId: null } } });
}

function renderItem(over: Partial<AdminContent> = {}) {
	const c = item(over);
	fx.items.set(c.id, c);
	visit(`/admin/cms/${c.id}`, '/admin/cms/[content_id]');
	return render(Host, { props: { component: ContentEditorPage, props: { contentId: c.id } } });
}

/** Waits until Superforms has applied the result of a submit to page.form. */
async function saveSettled() {
	await expect.poll(() => fakePage.form).not.toBeNull();
}

beforeEach(async () => {
	Object.assign(fakePage, { form: null, status: 200 });
	kit.goto.mockClear();
	fx.items.clear();
	fx.items.set(CAREER, item({ id: CAREER, slug: 'karier', title: 'Karier', status: 'published' }));
	fx.save.mockReset();
	fx.save.mockImplementation(async (v) => saved(v));
	fx.remove.mockReset();
	fx.remove.mockImplementation(async (id) => id);
	fx.searched = [];
	fx.failed.clear();
	toast.success.mockClear();
	flushSync();
	await browser.viewport(1024, 900);
});

afterEach(() => {
	if (leavePrompt.open) leavePrompt.respond(false);
});

const titleField = () => browser.getByLabelText(m.admin_cms_field_title(), { exact: true });
const saveGroup = () => browser.getByRole('group', { name: m.admin_cms_save_actions() });

describe('TC-UX-605 one way to change the status: the save buttons', () => {
	it('TC-UX-605 a new item offers "Simpan draf | Simpan & terbitkan" and no status field', async () => {
		renderNew();
		await expect
			.element(saveGroup().getByRole('button', { name: m.admin_cms_save_draft() }))
			.toBeVisible();
		await expect
			.element(saveGroup().getByRole('button', { name: m.admin_cms_save_publish() }))
			.toBeVisible();
		await expect
			.element(browser.getByLabelText(m.admin_content_status(), { exact: true }))
			.not.toBeInTheDocument();
		await expect
			.element(browser.getByRole('button', { name: m.admin_cms_more_status() }))
			.not.toBeInTheDocument();
	});

	it('TC-UX-605 "Simpan & terbitkan" saves the edited input and publishes it in one request', async () => {
		renderItem();
		await userEvent.fill(titleField(), 'Tentang FINDME');
		await saveGroup().getByRole('button', { name: m.admin_cms_save_publish() }).click();

		await expect.poll(() => fx.save.mock.calls.length).toBe(1);
		expect(fx.save.mock.calls[0][0]).toMatchObject({
			kind: 'update',
			id: SELF,
			body: { title: 'Tentang FINDME', status: 'published' }
		});
		await expect.poll(() => toast.success.mock.calls.at(-1)?.[0]).toBe(m.admin_cms_published());
		await saveSettled();
	});

	it('TC-UX-605 "Simpan draf" keeps a draft a draft', async () => {
		renderItem();
		await userEvent.fill(titleField(), 'Tentang FINDME');
		await saveGroup().getByRole('button', { name: m.admin_cms_save_draft() }).click();
		await expect.poll(() => fx.save.mock.calls.length).toBe(1);
		expect(fx.save.mock.calls[0][0]).toMatchObject({ body: { status: 'draft' } });
		await expect.poll(() => toast.success.mock.calls.at(-1)?.[0]).toBe(m.admin_cms_saved());
		await saveSettled();
	});

	it('TC-UX-605 a published item only saves; archiving is a save from the menu', async () => {
		renderItem({ status: 'published', published_at: '2026-11-02T00:00:00Z' });
		await expect.element(saveGroup().getByRole('button', { name: m.admin_save() })).toBeVisible();
		await expect
			.element(browser.getByRole('button', { name: m.admin_cms_save_publish() }))
			.not.toBeInTheDocument();

		await browser.getByRole('button', { name: m.admin_cms_more_status() }).click();
		await expect
			.element(browser.getByRole('menuitem', { name: m.admin_cms_save_as_draft() }))
			.toBeVisible();
		await browser.getByRole('menuitem', { name: m.admin_cms_save_archive() }).click();

		await expect.poll(() => fx.save.mock.calls.length).toBe(1);
		expect(fx.save.mock.calls[0][0]).toMatchObject({
			kind: 'update',
			id: SELF,
			body: { status: 'archived' }
		});
		await expect.poll(() => toast.success.mock.calls.at(-1)?.[0]).toBe(m.admin_cms_archived());
		await saveSettled();
	});

	it('TC-UX-605 a new item saved as a draft opens its editor without asking to leave', async () => {
		renderNew();
		await userEvent.fill(titleField(), 'Panduan magang');
		await userEvent.fill(browser.getByLabelText(m.admin_slug(), { exact: true }), 'panduan-magang');
		await userEvent.fill(browser.getByLabelText(m.admin_cms_body()), 'Isi panduan.');
		await saveGroup().getByRole('button', { name: m.admin_cms_save_draft() }).click();

		await expect.poll(() => fx.save.mock.calls.length).toBe(1);
		expect(fx.save.mock.calls[0][0]).toMatchObject({
			kind: 'create',
			body: { title: 'Panduan magang', status: 'draft' }
		});
		await expect.poll(() => kit.goto.mock.calls.at(-1)?.[0]).toBe(`/admin/cms/${NEW_ID}`);
		expect(navigateAway()).toBe(false);
		expect(leavePrompt.open).toBe(false);
		await saveSettled();
	});
});

describe('TC-UX-605 unsaved input asks before leaving', () => {
	it('TC-UX-605 edited input holds an in-app navigation and the tab close', async () => {
		renderItem();
		await expect.element(titleField()).toHaveValue('Tentang kami');
		expect(navigateAway()).toBe(false);
		expect(unloadBlocked()).toBe(false);

		await userEvent.fill(browser.getByLabelText(m.admin_cms_body()), '# Halo lagi');
		expect(navigateAway()).toBe(true);
		await expect.poll(() => leavePrompt.open).toBe(true);
		await expect.element(browser.getByText(m.admin_cms_unsaved())).toBeVisible();
		leavePrompt.respond(false);
		expect(unloadBlocked()).toBe(true);
	});

	it('TC-UX-605 a successful save ends the question', async () => {
		renderItem();
		await userEvent.fill(titleField(), 'Tentang FINDME');
		expect(unloadBlocked()).toBe(true);
		await saveGroup().getByRole('button', { name: m.admin_cms_save_draft() }).click();
		await expect.poll(() => fx.save.mock.calls.length).toBe(1);
		await expect.poll(() => unloadBlocked()).toBe(false);
		expect(navigateAway()).toBe(false);
		await saveSettled();
	});
});

describe('TC-UX-605 the parent is picked by title', () => {
	const parentSearch = () => browser.getByRole('searchbox', { name: m.admin_cms_parent() });

	it('TC-UX-605 a title search offers other content, never the item itself', async () => {
		renderItem();
		await expect.element(parentSearch()).toBeVisible();
		await expect
			.element(browser.getByPlaceholder(m.admin_logs_id_placeholder()))
			.not.toBeInTheDocument();
		await userEvent.fill(parentSearch(), 'a');
		const results = browser.getByRole('list', { name: m.admin_cms_parent_results() });
		await expect.element(results.getByRole('button', { name: /Karier/ })).toBeVisible();
		await expect
			.element(results.getByRole('button', { name: /Tentang kami/ }))
			.not.toBeInTheDocument();
	});

	it('TC-UX-605 choosing a result sets the parent that is saved', async () => {
		renderItem();
		await userEvent.fill(parentSearch(), 'kar');
		await browser
			.getByRole('list', { name: m.admin_cms_parent_results() })
			.getByRole('button', { name: /Karier/ })
			.click();
		await expect
			.element(
				browser.getByRole('button', { name: m.admin_cms_parent_remove({ title: 'Karier' }) })
			)
			.toBeVisible();
		await saveGroup().getByRole('button', { name: m.admin_cms_save_draft() }).click();
		await expect.poll(() => fx.save.mock.calls.length).toBe(1);
		expect(fx.save.mock.calls[0][0]).toMatchObject({ body: { parent_id: CAREER } });
		await saveSettled();
	});

	it('TC-UX-605 Enter in the parent search picks the first result and never submits', async () => {
		renderItem();
		await userEvent.fill(parentSearch(), 'karier');
		await expect
			.element(
				browser
					.getByRole('list', { name: m.admin_cms_parent_results() })
					.getByRole('button', { name: /Karier/ })
			)
			.toBeVisible();
		await userEvent.keyboard('{Enter}');
		await expect
			.element(
				browser.getByRole('button', { name: m.admin_cms_parent_remove({ title: 'Karier' }) })
			)
			.toBeVisible();
		expect(fx.save).not.toHaveBeenCalled();
	});

	it('TC-UX-605 a saved parent shows its title and can be removed', async () => {
		renderItem({ parent_id: CAREER });
		const remove = browser.getByRole('button', {
			name: m.admin_cms_parent_remove({ title: 'Karier' })
		});
		await expect.element(remove).toBeVisible();
		await expect.element(browser.getByText(CAREER)).not.toBeInTheDocument();
		await remove.click();
		await saveGroup().getByRole('button', { name: m.admin_cms_save_draft() }).click();
		await expect.poll(() => fx.save.mock.calls.length).toBe(1);
		expect(fx.save.mock.calls[0][0]).toMatchObject({ body: { parent_id: null } });
		await saveSettled();
	});
});

describe('TC-UX-605 the parent picker speaks to assistive technology', () => {
	const parentSearch = () => browser.getByRole('searchbox', { name: m.admin_cms_parent() });

	it('TC-UX-605 the remove button of a parent still loading has a name', async () => {
		renderItem({ parent_id: '0192a3b4-0000-7000-8000-0000000000cf' });
		await expect.element(browser.getByText(m.admin_cms_parent_loading())).toBeVisible();
		await expect
			.element(
				browser.getByRole('button', { name: m.admin_cms_parent_remove_generic(), exact: true })
			)
			.toBeVisible();
	});

	it('TC-UX-605 choosing and removing a parent is announced', async () => {
		renderItem();
		await userEvent.fill(parentSearch(), 'kar');
		await browser
			.getByRole('list', { name: m.admin_cms_parent_results() })
			.getByRole('button', { name: /Karier/ })
			.click();
		const announced = browser.getByRole('status').filter({
			hasText: m.admin_cms_parent_picked({ title: 'Karier' })
		});
		await expect.element(announced).toBeInTheDocument();
		await browser
			.getByRole('button', { name: m.admin_cms_parent_remove({ title: 'Karier' }) })
			.click();
		await expect
			.element(browser.getByRole('status').filter({ hasText: m.admin_cms_parent_cleared() }))
			.toBeInTheDocument();
	});
});

describe('TC-UX-606 the delete dialog', () => {
	const dialog = () => browser.getByTestId('cms-delete-dialog');

	it('TC-UX-606 it names the item, starts on "Batal" and confirms with a destructive button', async () => {
		renderItem();
		await browser.getByTestId('cms-delete').click();
		await expect.element(dialog()).toBeVisible();
		await expect.element(dialog()).toHaveTextContent('Tentang kami');
		const cancel = dialog().getByRole('button', { name: m.admin_cancel() });
		await expect.element(cancel).toHaveFocus();
		await expect
			.element(dialog().getByTestId('cms-delete-confirm'))
			.toHaveAttribute('data-variant', 'destructive');
		await cancel.click();
		await expect.element(dialog()).not.toBeInTheDocument();
		expect(fx.remove).not.toHaveBeenCalled();
	});

	it('TC-UX-606 Enter right after opening cancels instead of deleting', async () => {
		renderItem();
		await browser.getByTestId('cms-delete').click();
		await expect.element(dialog().getByRole('button', { name: m.admin_cancel() })).toHaveFocus();
		await userEvent.keyboard('{Enter}');
		await expect.element(dialog()).not.toBeInTheDocument();
		expect(fx.remove).not.toHaveBeenCalled();
	});

	it('TC-UX-606 confirming deletes and leaves for the list without the unsaved question', async () => {
		renderItem();
		await userEvent.fill(titleField(), 'Judul yang tidak disimpan');
		await browser.getByTestId('cms-delete').click();
		await dialog().getByTestId('cms-delete-confirm').click();
		await expect.poll(() => fx.remove.mock.calls[0]?.[0]).toBe(SELF);
		await expect.poll(() => kit.goto.mock.calls.at(-1)?.[0]).toBe('/admin/cms');
		expect(navigateAway()).toBe(false);
		expect(leavePrompt.open).toBe(false);
	});

	it('TC-UX-606 an item with children stays, and the dialog says why', async () => {
		fx.remove.mockRejectedValue(
			new ApiError({ status: 409, code: 'INVALID_STATE', message: 'has children' })
		);
		renderItem();
		await browser.getByTestId('cms-delete').click();
		await dialog().getByTestId('cms-delete-confirm').click();
		await expect.element(dialog().getByText(m.admin_cms_delete_has_children())).toBeVisible();
		await expect.element(dialog().getByRole('button', { name: m.admin_cancel() })).toHaveFocus();
		expect(kit.goto).not.toHaveBeenCalled();
	});
});

describe('TC-UX-605 a failed refresh never takes the input away (H-10)', () => {
	it('TC-UX-605 keeps the editor with its input and says the refresh failed when the item is loaded', async () => {
		fx.failed.set(
			SELF,
			new ApiError({ status: 503, code: 'SERVICE_UNAVAILABLE', message: 'down' })
		);
		renderItem({ title: 'Artikel panjang' });
		await expect.element(titleField()).toHaveValue('Artikel panjang');
		await expect.element(browser.getByRole('alert')).toBeVisible();
		await expect
			.element(browser.getByRole('heading', { name: m.state_error_title() }))
			.not.toBeInTheDocument();
	});

	it('TC-UX-605 shows the error state when the item never loaded', async () => {
		fx.failed.set(
			SELF,
			new ApiError({ status: 503, code: 'SERVICE_UNAVAILABLE', message: 'down' })
		);
		visit(`/admin/cms/${SELF}`, '/admin/cms/[content_id]');
		render(Host, { props: { component: ContentEditorPage, props: { contentId: SELF } } });
		await expect
			.element(browser.getByRole('heading', { name: m.state_error_title() }))
			.toBeVisible();
		await expect.element(titleField()).not.toBeInTheDocument();
	});
});
