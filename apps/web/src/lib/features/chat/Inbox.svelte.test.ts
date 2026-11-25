import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type { Conversation, ConversationStatus } from './types';

// TC-UX-404 (U4, T2, TDD §7.5, audit auth-comms-09): the inbox tab lives in the URL
// (`?status=`), so a reload, a shared link and Back keep it; an invalid value reads as the
// default tab, and a conversation link keeps the tab. TC-UX-406 / auth-comms-12: the empty
// inbox offers the next step of the reader's role.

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

const ME = '0192a3b4-0000-7000-8000-0000000000aa';
const CONV = '0192a3b4-0000-7000-8000-000000000001';

const who = vi.hoisted(() => ({ role: 'seeker' as 'seeker' | 'employer' }));
vi.mock('#lib/session.svelte.js', () => ({
	session: {
		status: 'authenticated',
		get role() {
			return who.role;
		},
		user: { id: '0192a3b4-0000-7000-8000-0000000000aa' },
		hasRole: (...roles: string[]) => roles.includes(who.role)
	}
}));
const socket = $state({ live: true });
vi.mock('./context', () => ({ getChatLive: () => socket }));

const store = $state({ items: [] as Conversation[] });
const asked: ConversationStatus[] = [];
vi.mock('./queries', () => ({
	createConversationsQuery: (status: () => ConversationStatus) => ({
		get data() {
			asked.push(status());
			return {
				pages: [{ items: store.items, meta: { next_cursor: null, has_more: false, limit: 20 } }]
			};
		},
		isPending: false,
		isError: false,
		isFetching: false,
		hasNextPage: false,
		isFetchingNextPage: false,
		fetchNextPage: vi.fn(),
		refetch: vi.fn()
	})
}));

const { fakePage, visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { default: Inbox } = await import('./Inbox.svelte');
const { m } = await import('#lib/paraglide/messages.js');

function conversation(): Conversation {
	return {
		id: CONV,
		status: 'archived',
		job: { id: CONV, title: 'Data Analyst Intern', slug: 'data-analyst-intern' },
		seeker: { id: ME, full_name: 'Budi', avatar_url: null, presence: 'online' },
		employer: {
			id: '0192a3b4-0000-7000-8000-0000000000bb',
			full_name: 'Sari',
			avatar_url: null,
			presence: 'offline',
			organization: { id: CONV, name: 'FINDME Demo Tech', logo_url: null }
		},
		last_message: null,
		last_message_at: null,
		unread_count: 0,
		created_at: '2026-11-01T08:00:00Z'
	} as Conversation;
}

beforeEach(async () => {
	await page.viewport(1024, 768);
	app.goto.mockReset();
	app.goto.mockImplementation(async (href: string) => {
		visit(href, '/(auth)/messages');
	});
	asked.length = 0;
	store.items = [];
	who.role = 'seeker';
	socket.live = true;
	visit('/messages', '/(auth)/messages');
});

describe('TC-UX-404 inbox tab in the URL', () => {
	it('TC-UX-404 reads the tab from ?status= and lists that tab', async () => {
		visit('/messages?status=archived', '/(auth)/messages');
		store.items = [conversation()];
		render(Inbox);
		await expect
			.element(page.getByRole('button', { name: m.chat_tab_archived() }))
			.toHaveAttribute('aria-pressed', 'true');
		expect(asked.at(-1)).toBe('archived');
		// Opening a conversation keeps the tab, so the list comes back the same.
		await expect
			.element(page.getByTestId('chat-inbox-item'))
			.toHaveAttribute('href', `/messages/${CONV}?status=archived`);
	});

	it('TC-UX-404 an invalid tab reads as the active tab', async () => {
		visit('/messages?status=deleted', '/(auth)/messages');
		render(Inbox);
		await expect
			.element(page.getByRole('button', { name: m.chat_tab_active() }))
			.toHaveAttribute('aria-pressed', 'true');
		expect(asked.at(-1)).toBe('active');
	});

	it('TC-UX-404 choosing a tab writes it to the URL with a history entry', async () => {
		render(Inbox);
		await page.getByRole('button', { name: m.chat_tab_blocked() }).click();
		await expect.poll(() => app.goto.mock.calls.length).toBe(1);
		const [href, opts] = app.goto.mock.calls[0] as [string, { replace?: boolean }];
		expect(new URL(href, 'http://localhost').searchParams.get('status')).toBe('blocked');
		expect(opts.replace).toBe(false);
		await expect
			.element(page.getByRole('button', { name: m.chat_tab_blocked() }))
			.toHaveAttribute('aria-pressed', 'true');
		expect(fakePage.url.searchParams.get('status')).toBe('blocked');

		await page.getByRole('button', { name: m.chat_tab_active() }).click();
		await expect.poll(() => app.goto.mock.calls.length).toBe(2);
		expect(new URL(app.goto.mock.calls[1][0] as string, 'http://localhost').search).toBe('');
	});
});

describe('TC-UX-406 empty inbox call to action (auth-comms-12)', () => {
	it('TC-UX-406 a seeker is sent to the job search', async () => {
		render(Inbox);
		const cta = page.getByRole('link', { name: m.chat_empty_cta_seeker() });
		await expect.element(cta).toHaveAttribute('href', '/jobs');
		await expect.element(page.getByText(m.chat_empty_active_seeker())).toBeVisible();
	});

	it('TC-UX-406 an employer is sent to the applicants', async () => {
		who.role = 'employer';
		render(Inbox);
		const cta = page.getByRole('link', { name: m.chat_empty_cta_employer() });
		await expect.element(cta).toHaveAttribute('href', '/employer/applicants');
		await expect.element(page.getByText(m.chat_empty_active_employer())).toBeVisible();
	});

	it('TC-UX-406 the archived and blocked tabs have no call to action', async () => {
		visit('/messages?status=archived', '/(auth)/messages');
		render(Inbox);
		await expect.element(page.getByText(m.chat_empty_archived())).toBeVisible();
		await expect
			.element(page.getByRole('link', { name: m.chat_empty_cta_seeker() }))
			.not.toBeInTheDocument();
	});
});

describe('TC-UX-406 connection state is debounced (auth-comms-06)', () => {
	it('TC-UX-406 a socket that is still connecting says so before falling back', async () => {
		socket.live = false;
		render(Inbox);
		const state = page.getByTestId('chat-connection');
		await expect.element(state).toHaveTextContent(m.chat_connecting());
		await expect
			.poll(() => document.querySelector('[data-testid="chat-connection"]')?.textContent?.trim(), {
				timeout: 4000
			})
			.toBe(m.chat_fallback_short());
		socket.live = true;
		await expect.element(state).toHaveTextContent(m.chat_live());
	});
});

describe('TC-UX-406 aria-live scope in the inbox (auth-comms-13, design doc §B.12)', () => {
	it('TC-UX-406 the connection label is not a live region', async () => {
		socket.live = false;
		render(Inbox);
		const state = page.getByTestId('chat-connection');
		await expect.element(state).toHaveTextContent(m.chat_connecting());
		expect(state.element().closest('[role="status"], [role="alert"], [aria-live]')).toBeNull();
	});
});
