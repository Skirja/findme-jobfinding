import {
	createInfiniteQuery,
	createMutation,
	createQuery,
	useQueryClient,
	type InfiniteData,
	type QueryClient
} from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import type { Conversation, ConversationStatus, CursorPage, Message, Presence } from './types';

export const chatKeys = {
	all: ['chat'] as const,
	lists: ['chat', 'conversations'] as const,
	list: (status: ConversationStatus) => ['chat', 'conversations', status] as const,
	one: (id: string) => ['chat', 'conversation', id] as const,
	messages: (id: string) => ['chat', 'messages', id] as const,
	presence: (userId: string) => ['chat', 'presence', userId] as const
};

/** While the socket is down the views poll (REST fallback, FR-405). */
export const FALLBACK_POLL_MS = 5_000;

export type MessagePages = InfiniteData<CursorPage<Message>, string | null>;
type ConversationPages = InfiniteData<CursorPage<Conversation>, string | null>;

/** `GET /chat/conversations`, newest activity first, cursor-paged (FR-402). */
export function createConversationsQuery(status: () => ConversationStatus, live: () => boolean) {
	return createInfiniteQuery(() => ({
		queryKey: chatKeys.list(status()),
		queryFn: async ({
			pageParam
		}: {
			pageParam: string | null;
		}): Promise<CursorPage<Conversation>> => {
			const res = await api.GET('/chat/conversations', {
				params: {
					query: { status: status(), limit: 20, ...(pageParam ? { cursor: pageParam } : {}) }
				}
			});
			if (!res.data) throw new Error('empty conversation list');
			return { items: res.data.data, meta: res.data.meta };
		},
		initialPageParam: null as string | null,
		getNextPageParam: (last: CursorPage<Conversation>) => last.meta.next_cursor ?? undefined,
		refetchInterval: live() ? false : FALLBACK_POLL_MS,
		refetchOnWindowFocus: true
	}));
}

/** `GET /chat/conversations/{id}` (deep link). */
export function createConversationQuery(id: () => string, live: () => boolean) {
	return createQuery(() => ({
		queryKey: chatKeys.one(id()),
		queryFn: async (): Promise<Conversation> => {
			const res = await api.GET('/chat/conversations/{conversation_id}', {
				params: { path: { conversation_id: id() } }
			});
			if (!res.data) throw new Error('empty conversation');
			return res.data.data;
		},
		refetchInterval: live() ? false : FALLBACK_POLL_MS * 3
	}));
}

/** `GET /chat/conversations/{id}/messages`, newest first; older pages on demand (FR-406). */
export function createMessagesQuery(id: () => string, live: () => boolean) {
	return createInfiniteQuery(() => ({
		queryKey: chatKeys.messages(id()),
		queryFn: async ({ pageParam }: { pageParam: string | null }): Promise<CursorPage<Message>> => {
			const res = await api.GET('/chat/conversations/{conversation_id}/messages', {
				params: {
					path: { conversation_id: id() },
					query: { limit: 30, ...(pageParam ? { cursor: pageParam } : {}) }
				}
			});
			if (!res.data) throw new Error('empty history');
			return { items: res.data.data, meta: res.data.meta };
		},
		initialPageParam: null as string | null,
		getNextPageParam: (last: CursorPage<Message>) => last.meta.next_cursor ?? undefined,
		// Without the socket, new messages arrive by polling the newest page.
		refetchInterval: live() ? false : FALLBACK_POLL_MS
	}));
}

/**
 * `GET /chat/presence/{user_id}` (FR-409): the partner's status with `last_seen`, for the
 * conversation header. Live `presence` frames update it in place; without the socket it polls.
 */
export function createPresenceQuery(userId: () => string | null, live: () => boolean) {
	return createQuery(() => {
		const id = userId();
		return {
			queryKey: chatKeys.presence(id ?? ''),
			queryFn: async (): Promise<Presence> => {
				const res = await api.GET('/chat/presence/{user_id}', {
					params: { path: { user_id: id ?? '' } }
				});
				if (!res.data) throw new Error('empty presence');
				return res.data.data;
			},
			enabled: id !== null,
			refetchInterval: live() ? false : FALLBACK_POLL_MS * 3
		};
	});
}

/** Adds (or replaces) a message at the top of the cached history. */
export function upsertMessage(client: QueryClient, m: Message) {
	client.setQueryData<MessagePages>(chatKeys.messages(m.conversation_id), (old) => {
		if (!old) return old;
		const exists = old.pages.some((p) => p.items.some((x) => x.id === m.id));
		if (exists) {
			return {
				...old,
				pages: old.pages.map((p) => ({ ...p, items: p.items.map((x) => (x.id === m.id ? m : x)) }))
			};
		}
		const [first, ...rest] = old.pages;
		return { ...old, pages: [{ ...first, items: [m, ...first.items] }, ...rest] };
	});
}

/** Marks my messages up to messageId as read (a read receipt, FR-408). */
export function applyReceipt(
	client: QueryClient,
	conversationId: string,
	messageId: string,
	readAt: string,
	me: string
) {
	client.setQueryData<MessagePages>(chatKeys.messages(conversationId), (old) => {
		if (!old) return old;
		const flat = old.pages.flatMap((p) => p.items);
		// Timestamps are RFC 3339 with a variable fraction: compare instants, not strings.
		const sent = flat.find((x) => x.id === messageId)?.sent_at;
		if (!sent) return old;
		const at = Date.parse(sent);
		const mark = (x: Message) =>
			x.sender_id === me && x.read_at === null && Date.parse(x.sent_at) <= at
				? { ...x, read_at: readAt }
				: x;
		return { ...old, pages: old.pages.map((p) => ({ ...p, items: p.items.map(mark) })) };
	});
}

/** Updates a user's presence in every cached conversation and their `last_seen` (FR-409). */
export function applyPresence(
	client: QueryClient,
	userId: string,
	presence: Conversation['seeker']['presence'],
	lastSeen: string | null = null
) {
	client.setQueryData<Presence>(chatKeys.presence(userId), (old) =>
		old ? { ...old, status: presence, last_seen: lastSeen ?? old.last_seen } : old
	);
	const patch = (c: Conversation): Conversation => ({
		...c,
		seeker: c.seeker.id === userId ? { ...c.seeker, presence } : c.seeker,
		employer: c.employer.id === userId ? { ...c.employer, presence } : c.employer
	});
	client.setQueriesData<ConversationPages>({ queryKey: chatKeys.lists }, (old) =>
		old ? { ...old, pages: old.pages.map((p) => ({ ...p, items: p.items.map(patch) })) } : old
	);
	client.setQueriesData<Conversation>({ queryKey: ['chat', 'conversation'] }, (old) =>
		old ? patch(old) : old
	);
}

/** Refreshes the inbox and the conversation after a change. */
export function refreshConversation(client: QueryClient, id: string) {
	void client.invalidateQueries({ queryKey: chatKeys.lists });
	void client.invalidateQueries({ queryKey: chatKeys.one(id) });
}

/** `POST /chat/conversations/{id}/messages`: the REST fallback (FR-405). */
export async function sendRest(
	conversationId: string,
	body: { type: 'text' | 'file'; content?: string; attachment_key?: string }
): Promise<Message> {
	const res = await api.POST('/chat/conversations/{conversation_id}/messages', {
		params: { path: { conversation_id: conversationId } },
		body
	});
	if (!res.data) throw new Error('empty message');
	return res.data.data;
}

/** `POST /chat/conversations/{id}/read` (FR-407). */
export async function markRead(conversationId: string, messageId?: string) {
	await api.POST('/chat/conversations/{conversation_id}/read', {
		params: { path: { conversation_id: conversationId } },
		body: messageId ? { message_id: messageId } : {}
	});
}

/** Archive or block (FR-411, FR-412); both refresh the inbox. */
export function createStatusMutation(action: 'archive' | 'block') {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: async (id: string): Promise<Conversation> => {
			const res =
				action === 'archive'
					? await api.POST('/chat/conversations/{conversation_id}/archive', {
							params: { path: { conversation_id: id } }
						})
					: await api.POST('/chat/conversations/{conversation_id}/block', {
							params: { path: { conversation_id: id } }
						});
			if (!res.data) throw new Error('empty conversation');
			return res.data.data;
		},
		onSuccess: (c: Conversation) => client.setQueryData(chatKeys.one(c.id), c),
		onSettled: () => client.invalidateQueries({ queryKey: chatKeys.lists })
	}));
}

/** `POST /chat/conversations` (FR-403): resolves to the conversation id. */
export async function startConversation(body: {
	recipient_id: string;
	job_id?: string;
	initial_message?: string;
}): Promise<string> {
	const res = await api.POST('/chat/conversations', { body });
	if (!res.data) throw new Error('empty conversation');
	return res.data.data.id;
}

/** `POST /chat/ws-ticket` (FR-415). */
export async function fetchTicket(): Promise<string> {
	const res = await api.POST('/chat/ws-ticket');
	if (!res.data) throw new Error('empty ticket');
	return res.data.data.ticket;
}
