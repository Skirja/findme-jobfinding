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

/**
 * The gateway used until slice S1 ships the Auth endpoints: there is never a session,
 * so every guarded area sends the visitor to `/login`.
 */
export const anonymousGateway: AuthGateway = {
	refresh: async () => null,
	me: async () => {
		throw new Error('Auth endpoints are delivered in slice S1');
	},
	logout: async () => undefined
};

export class Session {
	status = $state<SessionStatus>('loading');
	user = $state<SessionUser | null>(null);
	accessToken = $state<string | null>(null);
	role = $derived<Role | null>(this.user?.role ?? null);

	#gateway: AuthGateway;
	#bootstrapping: Promise<void> | null = null;

	constructor(gateway: AuthGateway) {
		this.#gateway = gateway;
	}

	/** Restores the session from the refresh cookie. Runs once; later calls share the result. */
	bootstrap(): Promise<void> {
		this.#bootstrapping ??= this.#restore();
		return this.#bootstrapping;
	}

	async #restore(): Promise<void> {
		try {
			const refreshed = await this.#gateway.refresh();
			if (!refreshed) return this.#clear();
			const user = await this.#gateway.me(refreshed.accessToken);
			this.accessToken = refreshed.accessToken;
			this.user = user;
			this.status = 'authenticated';
		} catch {
			this.#clear();
		}
	}

	/** Rotates the access token. Used by the API client after a `401`. */
	async refresh(): Promise<boolean> {
		try {
			const refreshed = await this.#gateway.refresh();
			if (!refreshed) {
				this.#clear();
				return false;
			}
			this.accessToken = refreshed.accessToken;
			return true;
		} catch {
			this.#clear();
			return false;
		}
	}

	async logout(): Promise<void> {
		const token = this.accessToken;
		try {
			if (token) await this.#gateway.logout(token);
		} catch {
			// The local session is cleared regardless; the server revokes it on its own expiry.
		} finally {
			this.#clear();
		}
	}

	hasRole(...roles: Role[]): boolean {
		return this.status === 'authenticated' && this.role !== null && roles.includes(this.role);
	}

	#clear(): void {
		this.accessToken = null;
		this.user = null;
		this.status = 'anonymous';
	}
}

/** The app-wide session. S1 replaces `anonymousGateway` with the real Auth gateway. */
export const session = new Session(anonymousGateway);
