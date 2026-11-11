import { parseFrame, type ClientFrame, type MessageData, type ServerFrame } from './frames';

/** Socket lifecycle as the UI shows it: `open` sends over the socket, anything else uses REST. */
export type SocketState = 'idle' | 'connecting' | 'open' | 'closed';

/** Heartbeat interval: the server keeps presence for 30 s (FR-414). */
export const PING_MS = 15_000;
/** How long a sent message waits for its echo before failing. */
export const SEND_TIMEOUT_MS = 10_000;
/** Close code of a revoked or expired session: reconnect at once with a new ticket. */
export const CLOSE_SESSION_ENDED = 4001;

/** Reconnect delay after the n-th failure: 1 s doubling up to 30 s. */
export function backoffMs(attempt: number): number {
	return Math.min(30_000, 1000 * 2 ** Math.max(0, attempt));
}

/** A frame-level error of a sent frame (API §15 code). */
export class FrameError extends Error {
	readonly code: string;
	constructor(code: string, message: string) {
		super(message);
		this.name = 'FrameError';
		this.code = code;
	}
}

export interface SocketDeps {
	/** `POST /chat/ws-ticket`: a fresh one-time ticket (FR-415). */
	ticket: () => Promise<string>;
	/** The `/ws?ticket=` URL on the current origin. */
	url: (ticket: string) => string;
	/** Whether the tab is hidden (presence `away`). */
	hidden: () => boolean;
	/** Whether a ticket error is final (signed out, role): then the socket stops retrying. */
	fatal?: (err: unknown) => boolean;
	create?: (url: string) => WebSocket;
}

interface Pending {
	resolve: (m: MessageData) => void;
	reject: (e: Error) => void;
	timer: ReturnType<typeof setTimeout>;
}

/**
 * The chat WebSocket (FR-401): connects with a one-time ticket, reconnects with a fresh one
 * after a drop or a session close, pings every 15 s with the tab's presence, and hands parsed
 * frames to listeners. The access token never enters the URL (ADR-0009).
 */
export class ChatSocket {
	state = $state<SocketState>('idle');
	#deps: SocketDeps;
	#ws: WebSocket | null = null;
	#listeners: ((f: ServerFrame) => void)[] = [];
	/** Sent messages awaiting their echo, by request id (not reactive). */
	#pending: Record<string, Pending> = {};
	#attempt = 0;
	#retry: ReturnType<typeof setTimeout> | null = null;
	#ping: ReturnType<typeof setInterval> | null = null;
	#running = false;
	#seq = 0;

	constructor(deps: SocketDeps) {
		this.#deps = deps;
	}

	/** Starts connecting; idempotent. */
	start() {
		if (this.#running) return;
		this.#running = true;
		void this.#connect();
	}

	/** Closes the socket for good (sign-out, leaving the messages area). */
	stop() {
		this.#running = false;
		if (this.#retry) clearTimeout(this.#retry);
		this.#retry = null;
		this.#stopPing();
		this.#failPending(new FrameError('UNAVAILABLE', 'socket closed'));
		const ws = this.#ws;
		this.#ws = null;
		ws?.close(1000);
		this.state = 'idle';
	}

	/** Subscribes to parsed server frames; returns the unsubscribe function. */
	on(fn: (f: ServerFrame) => void): () => void {
		this.#listeners = [...this.#listeners, fn];
		return () => {
			this.#listeners = this.#listeners.filter((x) => x !== fn);
		};
	}

	/** Sends a frame when the socket is open; false otherwise (the caller falls back to REST). */
	send(frame: ClientFrame): boolean {
		if (this.state !== 'open' || !this.#ws) return false;
		this.#ws.send(JSON.stringify(frame));
		return true;
	}

	/** Sends a message and resolves with the stored message (its echo), or rejects. */
	sendMessage(data: Extract<ClientFrame, { type: 'message' }>['data']): Promise<MessageData> {
		const requestId = `m-${Date.now().toString(36)}-${(this.#seq += 1)}`;
		return new Promise((resolve, reject) => {
			if (!this.send({ type: 'message', request_id: requestId, data })) {
				reject(new FrameError('UNAVAILABLE', 'socket not open'));
				return;
			}
			const timer = setTimeout(() => {
				delete this.#pending[requestId];
				reject(new FrameError('TIMEOUT', 'no reply'));
			}, SEND_TIMEOUT_MS);
			this.#pending[requestId] = { resolve, reject, timer };
		});
	}

	/** Sends a heartbeat now (also used when the tab's visibility changes). */
	ping() {
		this.send({ type: 'ping', data: { status: this.#deps.hidden() ? 'away' : 'online' } });
	}

	async #connect() {
		if (!this.#running) return;
		this.state = 'connecting';
		let ticket: string;
		try {
			ticket = await this.#deps.ticket();
		} catch (err) {
			if (this.#deps.fatal?.(err)) {
				// The session is gone: stop; the views keep working over REST and the
				// API client sends the user to sign in.
				this.#running = false;
				this.state = 'closed';
				return;
			}
			this.#scheduleRetry();
			return;
		}
		if (!this.#running) return;
		let ws: WebSocket;
		try {
			ws = this.#deps.create
				? this.#deps.create(this.#deps.url(ticket))
				: new WebSocket(this.#deps.url(ticket));
		} catch {
			this.#scheduleRetry();
			return;
		}
		this.#ws = ws;
		ws.onmessage = (ev) => this.#receive(ev.data);
		ws.onclose = (ev) => {
			if (this.#ws !== ws) return;
			this.#ws = null;
			this.#stopPing();
			this.#failPending(new FrameError('UNAVAILABLE', 'socket closed'));
			if (!this.#running) return;
			this.state = 'closed';
			if (ev.code === CLOSE_SESSION_ENDED) this.#attempt = 0;
			this.#scheduleRetry(ev.code === CLOSE_SESSION_ENDED ? 0 : undefined);
		};
	}

	#receive(raw: unknown) {
		const f = parseFrame(raw);
		if (!f) return;
		if (f.type === 'connection') {
			this.state = 'open';
			this.#attempt = 0;
			this.#startPing();
		}
		if (f.request_id) {
			const p = this.#pending[f.request_id];
			if (p && (f.type === 'message' || f.type === 'error')) {
				delete this.#pending[f.request_id];
				clearTimeout(p.timer);
				if (f.type === 'message') p.resolve(f.data);
				else p.reject(new FrameError(f.data.code, f.data.message));
			}
		}
		for (const fn of this.#listeners) fn(f);
	}

	#scheduleRetry(delay?: number) {
		if (!this.#running) return;
		this.state = 'closed';
		const wait = delay ?? backoffMs(this.#attempt);
		this.#attempt += 1;
		this.#retry = setTimeout(() => {
			this.#retry = null;
			void this.#connect();
		}, wait);
	}

	#startPing() {
		this.#stopPing();
		this.ping();
		this.#ping = setInterval(() => this.ping(), PING_MS);
	}

	#stopPing() {
		if (this.#ping) clearInterval(this.#ping);
		this.#ping = null;
	}

	#failPending(err: Error) {
		const pending = this.#pending;
		this.#pending = {};
		for (const p of Object.values(pending)) {
			clearTimeout(p.timer);
			p.reject(err);
		}
	}
}
