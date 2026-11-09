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

	constructor(gateway: AuthGateway) {
		this.#gateway = gateway;
	}

	/** Restores the session from the refresh cookie. Runs once; later calls share the result. */
	bootstrap(): Promise<void> {
		this.#bootstrapping ??= this.#restore();
		return this.#bootstrapping;
	}

	/** Resolves when the bootstrap has finished. The API client waits for it before sending. */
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
			this.accessToken = refreshed.accessToken;
			this.user = user;
			this.status = 'authenticated';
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
		this.accessToken = accessToken;
		this.user = user;
		this.status = 'authenticated';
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
		this.accessToken = null;
		this.user = null;
		this.status = 'anonymous';
	}
}

/** The app-wide session, backed by the Auth endpoints. */
export const session = new Session(createHttpGateway());
