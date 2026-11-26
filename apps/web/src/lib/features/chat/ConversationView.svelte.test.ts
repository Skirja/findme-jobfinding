import { flushSync } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type { Conversation, Message, PresenceStatus } from './types';

// TC-UX-406 (U4, design doc §B.12, audit auth-comms-07, -08, -13, -14, -15; FR-409, UI-07): the
// conversation shows day separators and a time on every bubble, says when an offline partner was
// last seen, lets Enter add a new line on a coarse pointer (the Send button sends), announces
// only the newest incoming message (never the whole history), and follows new messages only
// when the reader is already at the bottom ("Pesan baru" otherwise). Blocking asks first (T4).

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
vi.mock('svelte-sonner', () => ({
	toast: Object.assign(
		vi.fn(() => 'toast'),
		{ success: vi.fn(), error: vi.fn(), dismiss: vi.fn() }
	)
}));

const ME = '0192a3b4-0000-7000-8000-0000000000aa';
const YOU = '0192a3b4-0000-7000-8000-0000000000bb';
const CONV = '0192a3b4-0000-7000-8000-000000000001';

vi.mock('#lib/session.svelte.js', () => ({
	session: {
		status: 'authenticated',
		role: 'seeker',
		user: { id: '0192a3b4-0000-7000-8000-0000000000aa' },
		hasRole: () => true
	}
}));

const store = $state({
	presence: 'online' as PresenceStatus,
	lastSeen: null as string | null,
	/** Newest first, like the API pages. */
	messages: [] as Message[]
});

const live = vi.hoisted(() => ({
	live: true,
	socket: {
		send: vi.fn(() => true),
		sendMessage: vi.fn()
	},
	isTyping: () => false
}));
vi.mock('./context', () => ({ getChatLive: () => live }));
vi.mock('@tanstack/svelte-query', async (importOriginal) => ({
	...(await importOriginal<object>()),
	useQueryClient: () => ({ setQueryData: vi.fn(), invalidateQueries: vi.fn() })
}));

function conversation(): Conversation {
	return {
		id: CONV,
		status: 'active',
		job: null,
		seeker: { id: ME, full_name: 'Budi Santoso', avatar_url: null, presence: 'online' },
		employer: {
			id: YOU,
			full_name: 'Sari Perekrut',
			avatar_url: null,
			presence: store.presence,
			organization: { id: CONV, name: 'FINDME Demo Tech', logo_url: null }
		},
		last_message: null,
		last_message_at: null,
		unread_count: 0,
		created_at: '2026-11-01T08:00:00Z'
	} as Conversation;
}

const status = vi.hoisted(() => ({ mutateAsync: vi.fn(async () => ({})), isPending: false }));
vi.mock('./queries', () => ({
	createConversationQuery: () => ({
		get data() {
			return conversation();
		},
		isPending: false,
		isError: false,
		error: null,
		refetch: vi.fn()
	}),
	createMessagesQuery: () => ({
		get data() {
			return {
				pages: [{ items: store.messages, meta: { next_cursor: null, has_more: false, limit: 30 } }],
				pageParams: [null]
			};
		},
		isPending: false,
		isError: false,
		error: null,
		hasNextPage: false,
		isFetchingNextPage: false,
		fetchNextPage: vi.fn(),
		refetch: vi.fn()
	}),
	createPresenceQuery: () => ({
		get data() {
			return { user_id: YOU, status: store.presence, last_seen: store.lastSeen };
		}
	}),
	createStatusMutation: () => status,
	markRead: vi.fn(async () => {}),
	refreshConversation: vi.fn(),
	sendRest: vi.fn(),
	upsertMessage: vi.fn()
}));

const { default: Host } = await import('#lib/features/notifications/WithTooltips.testing.svelte');
const { default: ConversationView } = await import('./ConversationView.svelte');
const { m } = await import('#lib/paraglide/messages.js');

let seq = 0;
function msg(sender: string, sent: Date, content = `pesan ${(seq += 1)}`): Message {
	return {
		id: `0192a3b4-0000-7000-8000-${String((seq += 1)).padStart(12, '0')}`,
		conversation_id: CONV,
		sender_id: sender,
		content,
		type: 'text',
		attachment: null,
		read_at: null,
		sent_at: sent.toISOString()
	};
}

function daysAgo(n: number, hour: number): Date {
	const now = new Date();
	return new Date(now.getFullYear(), now.getMonth(), now.getDate() - n, hour, 0);
}

function show() {
	return render(Host, { props: { component: ConversationView, props: { id: CONV } } });
}

const scroller = () => document.querySelector<HTMLElement>('[data-testid="chat-messages"]')!;
const input = () => page.getByLabelText(m.chat_input_label());

let coarse = false;
const realMatchMedia = window.matchMedia.bind(window);

beforeEach(async () => {
	await page.viewport(1024, 768);
	coarse = false;
	vi.spyOn(window, 'matchMedia').mockImplementation((query: string) => {
		if (!query.includes('pointer')) return realMatchMedia(query);
		return {
			matches: coarse ? query.includes('coarse') : query.includes('fine'),
			media: query,
			onchange: null,
			addEventListener: () => {},
			removeEventListener: () => {},
			addListener: () => {},
			removeListener: () => {},
			dispatchEvent: () => false
		} as MediaQueryList;
	});
	store.presence = 'online';
	store.lastSeen = null;
	store.messages = [];
	live.socket.sendMessage.mockReset();
	live.socket.sendMessage.mockImplementation(async (d: { content?: string }) =>
		msg(ME, new Date(), d.content)
	);
});

afterEach(() => {
	vi.restoreAllMocks();
});

describe('TC-UX-406 day separators and times', () => {
	it('TC-UX-406 separates the days with a heading and shows a time on every bubble', async () => {
		store.messages = [msg(ME, daysAgo(0, 9), 'pagi ini'), msg(YOU, daysAgo(1, 16), 'kemarin sore')];
		show();
		const yesterday = page.getByRole('heading', { level: 3, name: m.chat_day_yesterday() });
		const today = page.getByRole('heading', { level: 3, name: m.chat_day_today() });
		await expect.element(yesterday).toBeInTheDocument();
		await expect.element(today).toBeInTheDocument();
		const headings = [...scroller().querySelectorAll('h3')].map((h) => h.textContent?.trim());
		expect(headings).toEqual([m.chat_day_yesterday(), m.chat_day_today()]);
		for (const bubble of scroller().querySelectorAll('[data-testid="chat-message"]')) {
			expect(bubble.querySelector('time')?.textContent?.trim()).toMatch(/^\d{2}\.\d{2}$/);
		}
	});
});

describe('TC-UX-406 last_seen (FR-409)', () => {
	it('TC-UX-406 an online partner reads "Online"', async () => {
		show();
		await expect
			.element(page.getByTestId('chat-peer-presence'))
			.toHaveTextContent(m.chat_presence_online());
	});

	it('TC-UX-406 an offline partner shows when they were last seen', async () => {
		store.presence = 'offline';
		store.lastSeen = new Date(Date.now() - 5 * 60_000).toISOString();
		show();
		await expect
			.element(page.getByTestId('chat-peer-presence'))
			.toHaveTextContent(m.chat_last_seen({ when: '5 menit yang lalu' }));
	});
});

describe('TC-UX-406 Enter key', () => {
	it('TC-UX-406 on a fine pointer Enter sends the message', async () => {
		show();
		await input().fill('Halo');
		await userEvent.keyboard('{Enter}');
		await expect.poll(() => live.socket.sendMessage.mock.calls.length).toBe(1);
		expect(live.socket.sendMessage.mock.calls[0][0]).toMatchObject({ content: 'Halo' });
	});

	it('TC-UX-406 on a coarse pointer Enter adds a new line and Send sends', async () => {
		coarse = true;
		show();
		await input().fill('Halo');
		await userEvent.keyboard('{Enter}');
		await expect.element(input()).toHaveValue('Halo\n');
		expect(live.socket.sendMessage).not.toHaveBeenCalled();
		await expect.element(page.getByText(m.chat_input_hint_coarse())).toBeInTheDocument();
		await page.getByRole('button', { name: m.chat_send() }).click();
		await expect.poll(() => live.socket.sendMessage.mock.calls.length).toBe(1);
	});
});

describe('TC-UX-406 aria-live scope', () => {
	it('TC-UX-406 only the newest incoming message is announced, never the history', async () => {
		store.messages = [msg(YOU, daysAgo(0, 8), 'riwayat lama')];
		show();
		const region = page.getByTestId('chat-live-incoming');
		await expect.element(region).toHaveAttribute('aria-live', 'polite');
		await expect.element(region).toHaveTextContent('');
		// Nothing else in the conversation is a live region.
		const regions = [...scroller().querySelectorAll('[aria-live], [role="status"], [role="log"]')];
		expect(regions.map((el) => el.getAttribute('data-testid'))).toEqual(['chat-live-incoming']);
		expect(scroller().hasAttribute('aria-live')).toBe(false);

		store.messages = [msg(YOU, new Date(), 'jadwal wawancara'), ...store.messages];
		flushSync();
		await expect.element(region).toHaveTextContent('jadwal wawancara');

		store.messages = [msg(ME, new Date(), 'balasan saya'), ...store.messages];
		flushSync();
		await expect.element(region).toHaveTextContent('jadwal wawancara');
		await expect.element(region).not.toHaveTextContent('balasan saya');
	});
});

describe('TC-UX-406 smart auto-scroll', () => {
	function history(n: number): Message[] {
		const out: Message[] = [];
		for (let i = 0; i < n; i += 1) out.unshift(msg(i % 2 ? ME : YOU, daysAgo(0, 8)));
		return out;
	}

	it('TC-UX-406 a new message while reading older ones shows "Pesan baru" instead of jumping', async () => {
		store.messages = history(40);
		show();
		await expect.poll(() => scroller().scrollHeight > scroller().clientHeight).toBe(true);
		await expect
			.poll(() => scroller().scrollTop + scroller().clientHeight)
			.toBeGreaterThan(scroller().scrollHeight - 80);

		scroller().scrollTop = 0;
		scroller().dispatchEvent(new Event('scroll'));
		store.messages = [msg(YOU, new Date(), 'pesan terbaru'), ...store.messages];
		const jump = page.getByRole('button', { name: m.chat_new_messages() });
		await expect.element(jump).toBeVisible();
		expect(scroller().scrollTop).toBeLessThan(80);

		await jump.click();
		await expect
			.poll(() => scroller().scrollTop + scroller().clientHeight)
			.toBeGreaterThan(scroller().scrollHeight - 80);
		await expect.element(jump).not.toBeInTheDocument();
	});

	it('TC-UX-406 activating "Pesan baru" moves focus to the message list, never the page body', async () => {
		store.messages = history(40);
		show();
		await expect.poll(() => scroller().scrollHeight > scroller().clientHeight).toBe(true);
		scroller().scrollTop = 0;
		scroller().dispatchEvent(new Event('scroll'));
		store.messages = [msg(YOU, new Date(), 'pesan terbaru'), ...store.messages];
		const jump = page.getByRole('button', { name: m.chat_new_messages() });
		await expect.element(jump).toBeVisible();
		(jump.element() as HTMLElement).focus();
		await userEvent.keyboard('{Enter}');
		await expect.element(jump).not.toBeInTheDocument();
		expect(document.activeElement).toBe(scroller());
	});

	it('TC-UX-406 at the bottom a new message keeps the view at the bottom', async () => {
		store.messages = history(40);
		show();
		await expect
			.poll(() => scroller().scrollTop + scroller().clientHeight)
			.toBeGreaterThan(scroller().scrollHeight - 80);
		store.messages = [msg(YOU, new Date(), 'pesan terbaru'), ...store.messages];
		await expect
			.poll(() => scroller().scrollTop + scroller().clientHeight)
			.toBeGreaterThan(scroller().scrollHeight - 80);
		await expect
			.element(page.getByRole('button', { name: m.chat_new_messages() }))
			.not.toBeInTheDocument();
	});
});

describe('TC-UX-406 blocking asks first (T4)', () => {
	it('TC-UX-406 Block opens a confirmation naming the partner with Cancel focused', async () => {
		show();
		await page.getByRole('button', { name: m.chat_block() }).click();
		const dialog = page.getByRole('dialog');
		await expect.element(dialog).toBeVisible();
		await expect.element(dialog.getByText('Sari Perekrut')).toBeVisible();
		await expect.element(dialog.getByRole('button', { name: m.chat_cancel() })).toHaveFocus();
		expect(status.mutateAsync).not.toHaveBeenCalled();
	});
});
