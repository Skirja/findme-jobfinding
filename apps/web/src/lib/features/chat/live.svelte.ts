import type { QueryClient } from '@tanstack/svelte-query';
import { isApiError } from '#lib/api/errors.js';
import { SvelteMap } from 'svelte/reactivity';
import type { ServerFrame } from './frames';
import {
	applyPresence,
	applyReceipt,
	fetchTicket,
	refreshConversation,
	upsertMessage
} from './queries';
import { ChatSocket } from './socket.svelte';

/** A typing indicator lasts this long without a new typing frame (FR-410). */
export const TYPING_TTL_MS = 6_000;

/**
 * The live side of chat for one signed-in user: the socket, and the frames it delivers applied
 * to the query cache (messages, read receipts, presence) and to the typing state.
 */
export class ChatLive {
	readonly socket: ChatSocket;
	/** conversation id → when the other participant's typing indicator expires. */
	readonly typing = new SvelteMap<string, number>();
	#client: QueryClient;
	#me: () => string;
	#off: () => void;

	constructor(client: QueryClient, me: () => string, socket?: ChatSocket) {
		this.#client = client;
		this.#me = me;
		this.socket =
			socket ??
			new ChatSocket({
				ticket: fetchTicket,
				url: (t) => {
					const { protocol, host } = window.location;
					return `${protocol === 'https:' ? 'wss:' : 'ws:'}//${host}/ws?ticket=${encodeURIComponent(t)}`;
				},
				hidden: () => document.visibilityState === 'hidden',
				fatal: (err) => isApiError(err) && (err.status === 401 || err.status === 403)
			});
		this.#off = this.socket.on((f) => this.apply(f));
	}

	get live(): boolean {
		return this.socket.state === 'open';
	}

	/** Applies one server frame. */
	apply(f: ServerFrame) {
		switch (f.type) {
			case 'message':
				upsertMessage(this.#client, f.data);
				this.typing.delete(f.data.conversation_id);
				refreshConversation(this.#client, f.data.conversation_id);
				break;
			case 'read_receipt':
				applyReceipt(
					this.#client,
					f.data.conversation_id,
					f.data.message_id,
					f.data.read_at,
					this.#me()
				);
				break;
			case 'presence':
				applyPresence(this.#client, f.data.user_id, f.data.status, f.data.last_seen);
				break;
			case 'typing':
				if (f.data.user_id === this.#me()) break;
				if (f.data.is_typing) this.typing.set(f.data.conversation_id, Date.now() + TYPING_TTL_MS);
				else this.typing.delete(f.data.conversation_id);
				break;
		}
	}

	/** Whether the other participant is typing in conversation id at time now. */
	isTyping(id: string, now: number): boolean {
		const until = this.typing.get(id);
		return until !== undefined && until > now;
	}

	destroy() {
		this.#off();
		this.socket.stop();
	}
}
