import { QueryClient } from '@tanstack/svelte-query';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { contentSchema, parseFrame } from './frames';
import { applyPresence, applyReceipt, chatKeys, upsertMessage, type MessagePages } from './queries';
import { CLOSE_SESSION_ENDED, ChatSocket, FrameError, backoffMs } from './socket.svelte';
import { checkAttachment } from './upload';
import type { Message } from './types';

const CONV = '0192a3b4-0000-7000-8000-000000000001';
const ME = '0192a3b4-0000-7000-8000-0000000000aa';
const YOU = '0192a3b4-0000-7000-8000-0000000000bb';

function msg(id: string, sender: string, sentAt: string, over: Partial<Message> = {}): Message {
	return {
		id,
		conversation_id: CONV,
		sender_id: sender,
		content: 'Halo',
		type: 'text',
		attachment: null,
		read_at: null,
		sent_at: sentAt,
		...over
	};
}

// TC-CHAT-401 (web): frames are parsed against the contract, never trusted.
describe('parseFrame', () => {
	it('accepts contract frames', () => {
		const raw = JSON.stringify({
			type: 'message',
			request_id: 'r1',
			data: msg('0192a3b4-0000-7000-8000-000000000010', ME, '2026-11-11T08:00:00Z')
		});
		expect(parseFrame(raw)?.type).toBe('message');
		expect(parseFrame(JSON.stringify({ type: 'pong', data: {} }))?.type).toBe('pong');
	});
	it('drops unknown or malformed frames', () => {
		expect(parseFrame('{')).toBeNull();
		expect(parseFrame(JSON.stringify({ type: 'evil', data: {} }))).toBeNull();
		expect(
			parseFrame(JSON.stringify({ type: 'typing', data: { conversation_id: 'x' } }))
		).toBeNull();
		expect(parseFrame(42)).toBeNull();
	});
});

// TC-CHAT-404 (web): the composer mirrors the 1–2000 character rule.
describe('contentSchema', () => {
	it('trims and bounds the text', () => {
		expect(contentSchema.safeParse('  hai ').success).toBe(true);
		expect(contentSchema.safeParse('   ').success).toBe(false);
		expect(contentSchema.safeParse('x'.repeat(2000)).success).toBe(true);
		expect(contentSchema.safeParse('x'.repeat(2001)).success).toBe(false);
	});
	it('checks attachments before upload', () => {
		expect(checkAttachment({ type: 'application/pdf', size: 10 })).toBeNull();
		expect(checkAttachment({ type: 'application/zip', size: 10 })).toBe('type');
		expect(checkAttachment({ type: 'image/png', size: 6 * 1024 * 1024 })).toBe('size');
		expect(checkAttachment({ type: 'image/png', size: 0 })).toBe('empty');
	});
});

// TC-CHAT-406, TC-CHAT-408 (web): live frames update the cached history.
describe('cache updates', () => {
	function seeded() {
		const client = new QueryClient();
		const data: MessagePages = {
			pages: [
				{
					items: [
						msg('m3', YOU, '2026-11-11T08:03:00Z'),
						msg('m2', ME, '2026-11-11T08:02:00Z'),
						msg('m1', ME, '2026-11-11T08:01:00Z')
					],
					meta: { next_cursor: null, has_more: false, limit: 30 }
				}
			],
			pageParams: [null]
		};
		client.setQueryData(chatKeys.messages(CONV), data);
		return client;
	}
	it('prepends a new message once', () => {
		const client = seeded();
		const m4 = msg('m4', YOU, '2026-11-11T08:04:00Z');
		upsertMessage(client, m4);
		upsertMessage(client, m4);
		const items = client.getQueryData<MessagePages>(chatKeys.messages(CONV))!.pages[0].items;
		expect(items.map((x) => x.id)).toEqual(['m4', 'm3', 'm2', 'm1']);
	});
	it('marks my messages up to the receipt as read', () => {
		const client = seeded();
		applyReceipt(client, CONV, 'm2', '2026-11-11T09:00:00Z', ME);
		const items = client.getQueryData<MessagePages>(chatKeys.messages(CONV))!.pages[0].items;
		expect(items.find((x) => x.id === 'm1')?.read_at).toBe('2026-11-11T09:00:00Z');
		expect(items.find((x) => x.id === 'm2')?.read_at).toBe('2026-11-11T09:00:00Z');
		expect(items.find((x) => x.id === 'm3')?.read_at).toBeNull();
	});
});

class FakeWS {
	static all: FakeWS[] = [];
	url: string;
	sent: string[] = [];
	onmessage: ((ev: { data: unknown }) => void) | null = null;
	onclose: ((ev: { code: number }) => void) | null = null;
	constructor(url: string) {
		this.url = url;
		FakeWS.all.push(this);
	}
	send(s: string) {
		this.sent.push(s);
	}
	close(code = 1000) {
		this.onclose?.({ code });
	}
	receive(f: unknown) {
		this.onmessage?.({ data: JSON.stringify(f) });
	}
}

// TC-CHAT-415 (web): each connection uses a fresh one-time ticket, reconnects after a drop and
// at once after a session close; while closed, sends fall back to REST.
describe('ChatSocket', () => {
	beforeEach(() => {
		vi.useFakeTimers();
		FakeWS.all = [];
	});
	afterEach(() => vi.useRealTimers());

	function socket() {
		let n = 0;
		return new ChatSocket({
			ticket: async () => `t${(n += 1)}`,
			url: (t) => `ws://test/ws?ticket=${t}`,
			hidden: () => false,
			create: (u) => new FakeWS(u) as unknown as WebSocket
		});
	}

	it('connects with a ticket, pings and echoes sends', async () => {
		const s = socket();
		s.start();
		await vi.advanceTimersByTimeAsync(0);
		expect(FakeWS.all[0].url).toBe('ws://test/ws?ticket=t1');
		expect(s.send({ type: 'typing', data: { conversation_id: CONV, is_typing: true } })).toBe(
			false
		);
		FakeWS.all[0].receive({ type: 'connection', data: { status: 'connected', user_id: ME } });
		expect(s.state).toBe('open');
		expect(JSON.parse(FakeWS.all[0].sent[0])).toEqual({ type: 'ping', data: { status: 'online' } });
		const p = s.sendMessage({ conversation_id: CONV, type: 'text', content: 'hai' });
		const out = JSON.parse(FakeWS.all[0].sent[1]);
		FakeWS.all[0].receive({
			type: 'error',
			request_id: out.request_id,
			data: { code: 'INVALID_STATE', message: 'blocked' }
		});
		await expect(p).rejects.toBeInstanceOf(FrameError);
		s.stop();
	});

	it('reconnects with a new ticket', async () => {
		const s = socket();
		s.start();
		await vi.advanceTimersByTimeAsync(0);
		FakeWS.all[0].receive({ type: 'connection', data: { status: 'connected', user_id: ME } });
		FakeWS.all[0].close(1006);
		expect(s.state).toBe('closed');
		await vi.advanceTimersByTimeAsync(backoffMs(0));
		expect(FakeWS.all[1].url).toBe('ws://test/ws?ticket=t2');
		FakeWS.all[1].close(CLOSE_SESSION_ENDED);
		await vi.advanceTimersByTimeAsync(0);
		expect(FakeWS.all[2].url).toBe('ws://test/ws?ticket=t3');
		s.stop();
		expect(s.state).toBe('idle');
	});

	it('backs off up to 30 s', () => {
		expect(backoffMs(0)).toBe(1000);
		expect(backoffMs(3)).toBe(8000);
		expect(backoffMs(10)).toBe(30_000);
	});
});

// TC-CHAT-408 (web): receipts compare instants, not RFC 3339 strings of different precision.
describe('applyReceipt precision', () => {
	it('orders fractional and whole-second timestamps by time', () => {
		const client = new QueryClient();
		client.setQueryData(chatKeys.messages(CONV), {
			pages: [
				{
					items: [
						msg('late', ME, '2026-11-11T08:00:05.5Z'),
						msg('read', ME, '2026-11-11T08:00:05.12345Z'),
						msg('early', ME, '2026-11-11T08:00:05Z')
					],
					meta: { next_cursor: null, has_more: false, limit: 30 }
				}
			],
			pageParams: [null]
		});
		applyReceipt(client, CONV, 'read', '2026-11-11T09:00:00Z', ME);
		const items = client.getQueryData<MessagePages>(chatKeys.messages(CONV))!.pages[0].items;
		expect(items.find((x) => x.id === 'early')?.read_at).not.toBeNull();
		expect(items.find((x) => x.id === 'read')?.read_at).not.toBeNull();
		expect(items.find((x) => x.id === 'late')?.read_at).toBeNull();
	});
});

// TC-CHAT-415 (web): a signed-out session stops the socket instead of retrying forever.
describe('ChatSocket fatal ticket', () => {
	beforeEach(() => vi.useFakeTimers());
	afterEach(() => vi.useRealTimers());
	it('stops when the ticket error is final', async () => {
		let calls = 0;
		const s = new ChatSocket({
			ticket: async () => {
				calls += 1;
				throw new Error('401');
			},
			url: (t) => t,
			hidden: () => false,
			fatal: () => true
		});
		s.start();
		await vi.advanceTimersByTimeAsync(120_000);
		expect(calls).toBe(1);
		expect(s.state).toBe('closed');
	});
});

// TC-CHAT-409 (web, U4): a presence frame updates the partner's cached presence with its
// last_seen, so the header's "Terakhir dilihat" follows without a refetch.
describe('applyPresence last_seen', () => {
	it('updates the cached presence and keeps the last_seen a frame leaves out', () => {
		const client = new QueryClient();
		client.setQueryData(chatKeys.presence(YOU), {
			user_id: YOU,
			status: 'online',
			last_seen: null
		});
		applyPresence(client, YOU, 'offline', '2026-11-11T09:00:00Z');
		expect(client.getQueryData(chatKeys.presence(YOU))).toEqual({
			user_id: YOU,
			status: 'offline',
			last_seen: '2026-11-11T09:00:00Z'
		});
		applyPresence(client, YOU, 'online', null);
		expect(client.getQueryData(chatKeys.presence(YOU))).toMatchObject({
			status: 'online',
			last_seen: '2026-11-11T09:00:00Z'
		});
	});
});
