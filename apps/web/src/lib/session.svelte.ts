import { createHttpGateway } from '#lib/features/auth/gateway.js';

/** Roles a FINDME account can have (API §4, `auth.users.role`). */
export type Role = 'seeker' | 'employer' | 'campus' | 'admin';

/** The current user as returned by `GET /auth/me` (API §4.12). */
export interface SessionUser {
	id: string;
	email: string;
	role: Role;
	email_verified: boolean;
}

export type SessionStatus = 'loading' | 'anonymous' | 'authenticated';

/**
 * localStorage key of the session hint (ADR-0037 decision 1, TDD §5.1): `"1"` while this browser
 * has a signed-in session, absent otherwise. It is not a credential and names no one: no token,
 * id or email is ever stored. It only tells a cold load whether the bootstrap is likely to find
 * a session, so guests and crawlers never wait for `/auth/refresh` and `/auth/me`.
 */
export const SESSION_HINT_KEY = 'findme.session.hint';

/** The page's storage. Outside a browser (the prerender runs in Node) there is no `window`, so
 * this throws and the hint reads as absent, without touching Node's own `localStorage`. */
const browserStorage = () => window.localStorage;

/**
 * The calls the session needs from Auth. The refresh token is an HttpOnly cookie, so the
 * browser sends it on its own; the access token is only ever held in memory (ADR-0009).
 */
export interface AuthGateway {
	/** `POST /auth/refresh`. Resolves null when there is no valid refresh cookie (`401`). */
	refresh(): Promise<{ accessToken: string } | null>;
	/** `GET /auth/me` with the given access token. */
	me(accessToken: string): Promise<SessionUser>;
	/** `POST /auth/logout`: revokes the session and clears the cookie. */
	logout(accessToken: string): Promise<void>;
}

export class Session {
	status = $state<SessionStatus>('loading');
	user = $state<SessionUser | null>(null);
	accessToken = $state<string | null>(null);
	role = $derived<Role | null>(this.user?.role ?? null);

	#gateway: AuthGateway;
	#bootstrapping: Promise<void> | null = null;
	/** The one in-flight `/auth/refresh`. Refresh tokens rotate, so two concurrent refreshes
	 * would replay a used token and revoke the whole family (TDD §5.1). */
	#refreshing: Promise<{ accessToken: string } | null> | null = null;
	/** Bumped on every clear, so a refresh that resolves after logout cannot revive the session. */
	#generation = 0;
	#storage: () => Storage;
	/** True once an anonymous-safe read went out without a token while the bootstrap ran. */
	#guestReads = false;
	/** Listeners of {@link onGuestReadsStale} (not reactive state). */
	#guestReadsStale: (() => void)[] = [];

	/**
	 * Whether this browser had a signed-in session when it was last used (the session hint). Read
	 * once at start, then kept in step with the session. A blocked storage reads as false.
	 */
	hinted = $state(false);

	constructor(gateway: AuthGateway, storage: () => Storage = browserStorage) {
		this.#gateway = gateway;
		this.#storage = storage;
		try {
			this.hinted = storage().getItem(SESSION_HINT_KEY) === '1';
		} catch {
			this.hinted = false;
		}
	}

	/** Stores or removes the hint; a blocked or full storage keeps it in memory only. */
	#hint(present: boolean): void {
		this.hinted = present;
		try {
			if (present) this.#storage().setItem(SESSION_HINT_KEY, '1');
			else this.#storage().removeItem(SESSION_HINT_KEY);
		} catch {
			// The hint only speeds up a cold load; without storage every load acts as a guest's.
		}
	}

	/**
	 * Asked by the API client before an anonymous-safe read (TDD §7.4): true while the bootstrap
	 * runs on a browser without the hint, so the read goes out at once without a token instead of
	 * waiting for `/auth/refresh` and `/auth/me`. The session remembers it, and if the bootstrap
	 * (or a sign-in) then finds a session after all, it asks for those results to be refetched
	 * with the token ({@link onGuestReadsStale}). Otherwise false: the read waits as usual.
	 */
	readsAsGuest(): boolean {
		if (this.status !== 'loading' || this.hinted) return false;
		this.#guestReads = true;
		return true;
	}

	/** Calls `listener` when reads made as a guest during the bootstrap belong to a session now. */
	onGuestReadsStale(listener: () => void): () => void {
		this.#guestReadsStale.push(listener);
		return () => {
			this.#guestReadsStale = this.#guestReadsStale.filter((l) => l !== listener);
		};
	}

	/** Marks the session authenticated and sets the hint; refetches guest reads made before. */
	#authenticated(accessToken: string, user: SessionUser): void {
		const stale = this.status === 'loading' && this.#guestReads;
		this.#guestReads = false;
		this.accessToken = accessToken;
		this.user = user;
		this.status = 'authenticated';
		this.#hint(true);
		if (stale) for (const listener of this.#guestReadsStale) listener();
	}

	/** Restores the session from the refresh cookie. Runs once; later calls share the result. */
	bootstrap(): Promise<void> {
		this.#bootstrapping ??= this.#restore();
		return this.#bootstrapping;
	}

	/**
	 * Resolves when the bootstrap has finished. The API client waits for it before sending,
	 * except anonymous-safe reads on a browser without the hint ({@link readsAsGuest}).
	 */
	ready(): Promise<void> {
		return this.bootstrap();
	}

	async #restore(): Promise<void> {
		const generation = this.#generation;
		try {
			const refreshed = await this.#rotate();
			// A login (signIn) or logout during the bootstrap decides the state instead.
			if (generation !== this.#generation) return;
			if (!refreshed) return this.#clear();
			const user = await this.#gateway.me(refreshed.accessToken);
			if (generation !== this.#generation) return;
			this.#authenticated(refreshed.accessToken, user);
		} catch {
			if (generation === this.#generation) this.#clear();
		}
	}

	/** Single-flight wrapper around `gateway.refresh()`; errors resolve as "no session". */
	#rotate(): Promise<{ accessToken: string } | null> {
		this.#refreshing ??= this.#gateway
			.refresh()
			.catch(() => null)
			.finally(() => {
				this.#refreshing = null;
			});
		return this.#refreshing;
	}

	/** Rotates the access token. Used by the API client after a `401 TOKEN_EXPIRED`. */
	async refresh(): Promise<boolean> {
		const generation = this.#generation;
		const refreshed = await this.#rotate();
		if (generation !== this.#generation) return false;
		if (!refreshed) {
			this.#clear();
			return false;
		}
		this.accessToken = refreshed.accessToken;
		return true;
	}

	/**
	 * Revokes the session on the server, then clears it locally. Waits for a running bootstrap
	 * first, and when no access token is in memory it refreshes once to get one, so the refresh
	 * cookie is never left valid behind a "logged out" UI.
	 */
	async logout(): Promise<void> {
		try {
			if (this.#bootstrapping) await this.#bootstrapping;
			const token = this.accessToken ?? (await this.#rotate())?.accessToken ?? null;
			if (!token) return;
			try {
				await this.#gateway.logout(token);
			} catch {
				// Typically the in-memory token expired while the tab was idle: get a fresh one
				// from the refresh cookie and revoke with it, so the cookie does not stay valid.
				const fresh = await this.#rotate();
				if (fresh) await this.#gateway.logout(fresh.accessToken);
			}
		} catch {
			// The local session is cleared regardless; the server session then ends on expiry.
		} finally {
			this.#clear();
		}
	}

	/**
	 * Starts the session after a login or registration answered with an access token (the
	 * refresh cookie is already set by the response). Ends any earlier session state.
	 */
	signIn(accessToken: string, user: SessionUser): void {
		this.#generation++;
		this.#bootstrapping ??= Promise.resolve();
		this.#authenticated(accessToken, user);
	}

	/** Updates the cached user, for example after the email was verified. */
	setUser(user: SessionUser): void {
		if (this.status === 'authenticated') this.user = user;
	}

	hasRole(...roles: Role[]): boolean {
		return this.status === 'authenticated' && this.role !== null && roles.includes(this.role);
	}

	#clear(): void {
		this.#generation++;
		this.#guestReads = false;
		this.accessToken = null;
		this.user = null;
		this.status = 'anonymous';
		this.#hint(false);
	}
}

/** The app-wide session, backed by the Auth endpoints. */
export const session = new Session(createHttpGateway());
