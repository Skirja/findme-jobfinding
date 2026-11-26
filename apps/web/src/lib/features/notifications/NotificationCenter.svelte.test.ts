import { flushSync } from 'svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type { Notification, NotificationListParams, NotificationPage } from './types';

// TC-UX-404 (U4, T2, TDD §7.5, audit auth-comms-09): the read filter, the type and the page of
// the notification center live in the URL, with defaults left out and invalid values read as the
// default; a change adds a history entry so Back walks it.
// TC-UX-407 (U4, T4, audit auth-comms-18): deleting a notification hides it at once and offers
// "Urungkan"; nothing is deleted until the undo window ends, and undo brings it back.
// auth-comms-10: opening a notification is a link to its target; marking it read happens on the
// side and never holds the navigation back.

const app = vi.hoisted(() => ({ goto: vi.fn() }));
vi.mock('$app/navigation', () => ({
	afterNavigate: () => {},
	beforeNavigate: () => {},
	onNavigate: () => {},
	disableScrollHandling: () => {},
	goto: app.goto,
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

type ToastOptions = {
	action?: { label: string; onClick: () => void };
	onAutoClose?: () => void;
	onDismiss?: () => void;
};
const sonner = vi.hoisted(() => ({
	toast: Object.assign(
		vi.fn<(message: string, options?: unknown) => string>(() => 'toast'),
		{ success: vi.fn(), error: vi.fn(), dismiss: vi.fn() }
	)
}));
vi.mock('svelte-sonner', () => sonner);
vi.mock('#lib/session.svelte.js', () => ({
	session: {
		status: 'authenticated',
		role: 'seeker',
		user: { id: '0192a3b4-0000-7000-8000-0000000000aa' },
		hasRole: () => true
	}
}));

const APP_ID = '0192a3b4-0000-7000-8000-00000000a001';

function note(id: string, over: Partial<Notification> = {}): Notification {
	return {
		id,
		type: 'application_status',
		title: 'Status lamaran diperbarui',
		body: 'Isi',
		data: { kind: 'application_status_changed', application_id: APP_ID, status: 'shortlisted' },
		is_read: false,
		read_at: null,
		created_at: new Date().toISOString(),
		...over
	};
}

const store = $state({ items: [] as Notification[], totalPages: 1 });
const requested: NotificationListParams[] = [];
const markRead = vi.hoisted(() => ({ mutateAsync: vi.fn(), isPending: false }));
const remove = vi.hoisted(() => ({ mutateAsync: vi.fn(), isPending: false }));
vi.mock('./queries', () => ({
	createNotificationsQuery: (params: () => NotificationListParams) => ({
		get data(): NotificationPage {
			requested.push(params());
			return {
				items: store.items,
				meta: {
					page: params().page,
					per_page: 20,
					total: store.items.length,
					total_pages: store.totalPages,
					unread_count: store.items.filter((n) => !n.is_read).length
				}
			} as NotificationPage;
		},
		isPending: false,
		isError: false,
		isFetching: false,
		refetch: vi.fn()
	}),
	createMarkRead: () => markRead,
	createMarkAllRead: () => ({ mutateAsync: vi.fn(), isPending: false }),
	createDeleteNotification: () => remove
}));

const { fakePage, visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { default: Host } = await import('./WithTooltips.testing.svelte');
const { default: NotificationCenter } = await import('./NotificationCenter.svelte');
const { pendingUndoCount, discardPendingUndo } = await import('#lib/components/patterns/index.js');
const { m } = await import('#lib/paraglide/messages.js');

function show() {
	return render(Host, { props: { component: NotificationCenter, props: {} } });
}

function lastToast(): ToastOptions {
	const call = sonner.toast.mock.calls.at(-1);
	if (!call) throw new Error('no toast');
	return (call[1] ?? {}) as ToastOptions;
}

beforeEach(async () => {
	await page.viewport(1024, 768);
	discardPendingUndo();
	app.goto.mockReset();
	app.goto.mockImplementation(async (href: string) => {
		visit(href, '/(auth)/notifications');
	});
	sonner.toast.mockClear();
	sonner.toast.error.mockClear();
	markRead.mutateAsync.mockReset();
	remove.mutateAsync.mockReset();
	remove.mutateAsync.mockResolvedValue(undefined);
	requested.length = 0;
	store.items = [note('0192a3b4-0000-7000-8000-000000000001')];
	store.totalPages = 1;
	visit('/notifications', '/(auth)/notifications');
});

describe('TC-UX-404 notification filters in the URL', () => {
	it('TC-UX-404 reads read, type and page from the query', async () => {
		visit('/notifications?read=unread&type=payment&page=2', '/(auth)/notifications');
		store.totalPages = 3;
		show();
		await expect
			.element(page.getByRole('button', { name: m.notif_filter_unread() }))
			.toHaveAttribute('aria-pressed', 'true');
		await expect.element(page.getByRole('combobox')).toHaveValue('payment');
		expect(requested.at(-1)).toMatchObject({ read: 'unread', type: 'payment', page: 2 });
		await expect
			.element(page.getByRole('navigation', { name: m.notif_pager_label() }))
			.toBeVisible();
	});

	it('TC-UX-404 invalid values read as the defaults', async () => {
		visit('/notifications?read=maybe&type=spam&page=-4', '/(auth)/notifications');
		show();
		await expect
			.element(page.getByRole('button', { name: m.notif_filter_all(), exact: true }))
			.toHaveAttribute('aria-pressed', 'true');
		expect(requested.at(-1)).toMatchObject({ read: 'all', type: null, page: 1 });
	});

	it('TC-UX-404 a filter change writes the URL, resets the page and adds a history entry', async () => {
		visit('/notifications?page=2', '/(auth)/notifications');
		store.totalPages = 3;
		show();
		await page.getByRole('button', { name: m.notif_filter_unread() }).click();
		await expect.poll(() => app.goto.mock.calls.length).toBe(1);
		const [href, opts] = app.goto.mock.calls[0] as [string, { replace?: boolean }];
		const url = new URL(href, 'http://localhost');
		expect(url.searchParams.get('read')).toBe('unread');
		expect(url.searchParams.has('page')).toBe(false);
		expect(opts.replace).toBe(false);

		await page.getByRole('combobox').selectOptions('payment');
		await expect.poll(() => app.goto.mock.calls.length).toBe(2);
		expect(fakePage.url.searchParams.get('type')).toBe('payment');
		expect(fakePage.url.searchParams.get('read')).toBe('unread');
	});

	it('TC-UX-404 a page past the last one steps back by replacing the history entry', async () => {
		// A stale link, or the last item of a page deleted or read: Back must not land on the page
		// that no longer exists, which would step forward again at once.
		visit('/notifications?page=3', '/(auth)/notifications');
		store.totalPages = 2;
		show();
		await expect.poll(() => app.goto.mock.calls.length).toBe(1);
		const [href, opts] = app.goto.mock.calls[0] as [string, { replace?: boolean }];
		expect(new URL(href, 'http://localhost').searchParams.get('page')).toBe('2');
		expect(opts.replace).toBe(true);
	});

	it('TC-UX-404 the pager writes the page to the URL', async () => {
		store.totalPages = 3;
		show();
		const pager = page.getByRole('navigation', { name: m.notif_pager_label() });
		await pager.getByRole('link', { name: m.common_pager_page({ page: 2 }) }).click();
		await expect.poll(() => fakePage.url.searchParams.get('page')).toBe('2');
		expect(requested.at(-1)).toMatchObject({ page: 2 });
	});
});

describe('TC-UX-407 delete with undo', () => {
	it('TC-UX-407 delete hides the notification and waits for the undo window', async () => {
		show();
		await page
			.getByRole('button', { name: m.notif_delete_named({ title: m.notif_app_status_title() }) })
			.click();
		await expect.element(page.getByTestId('notification-item')).not.toBeInTheDocument();
		await expect.element(page.getByText(m.notif_empty_title())).toBeVisible();
		expect(sonner.toast).toHaveBeenCalledWith(m.notif_deleted(), expect.anything());
		expect(lastToast().action?.label).toBe(m.common_undo());
		expect(remove.mutateAsync).not.toHaveBeenCalled();
		expect(pendingUndoCount()).toBe(1);

		lastToast().onAutoClose?.();
		await expect.poll(() => remove.mutateAsync.mock.calls.length).toBe(1);
		expect(remove.mutateAsync.mock.calls[0][0]).toBe('0192a3b4-0000-7000-8000-000000000001');
	});

	it('TC-UX-407 undo brings the notification back and nothing is deleted', async () => {
		show();
		await page
			.getByRole('button', { name: m.notif_delete_named({ title: m.notif_app_status_title() }) })
			.click();
		await expect.element(page.getByTestId('notification-item')).not.toBeInTheDocument();
		lastToast().action?.onClick();
		flushSync();
		await expect.element(page.getByTestId('notification-item')).toBeVisible();
		expect(pendingUndoCount()).toBe(0);
		expect(remove.mutateAsync).not.toHaveBeenCalled();
	});

	it('TC-UX-407 after a delete focus moves to the next notification, then the one before', async () => {
		const a = '0192a3b4-0000-7000-8000-000000000001';
		const b = '0192a3b4-0000-7000-8000-000000000002';
		store.items = [note(a), note(b)];
		show();
		const deleteOf = (id: string) =>
			document.querySelector<HTMLElement>(`[data-notification-id="${id}"] button[aria-label]`);
		const heading = (id: string) =>
			document.querySelector<HTMLElement>(`[data-notification-id="${id}"] h3`);
		await expect.poll(() => deleteOf(a)).not.toBeNull();
		deleteOf(a)?.focus();
		deleteOf(a)?.click();
		await expect.poll(() => document.activeElement).toBe(heading(b));
		deleteOf(b)?.click();
		await expect.poll(() => document.activeElement?.id).toBe('notification-results');
	});

	it('TC-UX-407 notification titles are headings under the results heading (h3)', async () => {
		show();
		const item = page.getByTestId('notification-item');
		await expect.element(item.getByRole('heading', { level: 3 })).toBeVisible();
		expect(item.element().querySelector('h2')).toBeNull();
	});

	it('TC-UX-407 a failed delete brings the notification back with an error', async () => {
		remove.mutateAsync.mockRejectedValue(new Error('boom'));
		show();
		await page
			.getByRole('button', { name: m.notif_delete_named({ title: m.notif_app_status_title() }) })
			.click();
		lastToast().onAutoClose?.();
		await expect.element(page.getByTestId('notification-item')).toBeVisible();
		expect(sonner.toast.error).toHaveBeenCalled();
	});
});

describe('TC-UX-407 focus after "Tandai dibaca"', () => {
	const a = '0192a3b4-0000-7000-8000-000000000001';
	const b = '0192a3b4-0000-7000-8000-000000000002';
	/** The "Tandai dibaca" button of a notification (the delete button is the named icon one). */
	const markReadOf = (id: string) =>
		document.querySelector<HTMLButtonElement>(
			`[data-notification-id="${id}"] button:not([aria-label])`
		);
	const heading = (id: string) =>
		document.querySelector<HTMLElement>(`[data-notification-id="${id}"] h3`);

	it('TC-UX-407 the button goes away with the read state: focus stays on that notification', async () => {
		store.items = [note(a), note(b)];
		markRead.mutateAsync.mockImplementation(async (id: string) => {
			store.items = store.items.map((n) => (n.id === id ? { ...n, is_read: true } : n));
		});
		show();
		await expect.poll(() => markReadOf(a)).toBeTruthy();
		const button = markReadOf(a)!;
		button.focus();
		button.click();
		await expect.poll(() => markRead.mutateAsync.mock.calls.length).toBe(1);
		await expect.poll(() => document.activeElement).toBe(heading(a));
	});

	it('TC-UX-407 under "Belum dibaca" the item leaves: focus moves to the next notification, then the heading', async () => {
		visit('/notifications?read=unread', '/(auth)/notifications');
		store.items = [note(a), note(b)];
		markRead.mutateAsync.mockImplementation(async (id: string) => {
			store.items = store.items.filter((n) => n.id !== id);
		});
		show();
		await expect.poll(() => markReadOf(a)).toBeTruthy();
		markReadOf(a)!.focus();
		markReadOf(a)!.click();
		await expect.poll(() => document.activeElement).toBe(heading(b));
		markReadOf(b)!.click();
		await expect.poll(() => document.activeElement?.id).toBe('notification-results');
	});
});

describe('auth-comms-10 opening does not depend on marking read', () => {
	it('TC-UX-404 "Buka" is a link to the target, named after the notification', async () => {
		show();
		const open = page.getByRole('link', {
			name: m.notif_open_named({ title: m.notif_app_status_title() })
		});
		await expect.element(open).toHaveAttribute('href', `/seeker/applications/${APP_ID}`);
	});

	it('TC-UX-404 opening marks it read on the side, even when that fails', async () => {
		markRead.mutateAsync.mockRejectedValue(new Error('offline'));
		show();
		const link = document.querySelector<HTMLAnchorElement>('[data-testid="notification-open"]');
		expect(link).not.toBeNull();
		// Keep the test page where it is: the link itself is what navigates.
		let prevented = false;
		const stop = (e: Event) => {
			prevented = e.defaultPrevented;
			e.preventDefault();
		};
		document.addEventListener('click', stop);
		link!.click();
		document.removeEventListener('click', stop);
		expect(prevented).toBe(false);
		expect(markRead.mutateAsync).toHaveBeenCalledWith('0192a3b4-0000-7000-8000-000000000001');
		await Promise.resolve();
		expect(sonner.toast.error).not.toHaveBeenCalled();
	});
});
