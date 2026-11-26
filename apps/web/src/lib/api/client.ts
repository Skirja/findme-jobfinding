import createClient, { type Client, type Middleware } from 'openapi-fetch';
import type { paths } from './schema';
import { ApiError } from './errors';

/** How the client reaches the session without importing it (keeps the client testable). */
export interface AuthHooks {
	/** The in-memory access token, or null when anonymous. */
	getAccessToken(): string | null;
	/** Rotates the access token through `/auth/refresh`. Resolves false when there is no session. */
	refresh(): Promise<boolean>;
	/**
	 * Resolves once the session bootstrap has finished, so no request goes out before the
	 * access token is known (and none races the bootstrap refresh).
	 */
	ready?(): Promise<void>;
	/**
	 * Asked before an anonymous-safe read ({@link GUEST_READS}): true lets it go out at once,
	 * without waiting for {@link ready}, because no session is expected yet (the browser has no
	 * session hint, ADR-0037 decision 1). Omitted or false: the read waits like every request.
	 */
	readsAsGuest?(): boolean;
}

export type ApiClient = Client<paths>;

const REFRESH_PATH = '/auth/refresh';
/** Calls the session bootstrap itself makes; they must not wait for it. */
const BOOTSTRAP_PATHS = new Set([REFRESH_PATH, '/auth/me']);
/**
 * GETs the contract serves without a token (`security: []` or `[{}, bearerAuth]`) that the
 * public funnel reads on a cold load (NFR-107): job search and the featured jobs (`/jobs`), the
 * job detail, the categories of the search filters, and a public organization with its
 * reviews and the blog. Only these may skip the bootstrap ({@link AuthHooks.readsAsGuest});
 * a protected endpoint never goes out before the session is known.
 */
const GUEST_READS = new Set([
	'/jobs',
	'/public/jobs/{slug}',
	'/categories',
	'/organizations/by-slug/{slug}',
	'/organizations/{organization_id}/reviews',
	'/content/blog',
	'/content/blog/{slug}'
]);
/** The only 401 that a token refresh can fix (API §15). */
const EXPIRED_CODE = 'TOKEN_EXPIRED';

/**
 * One openapi-fetch client (TDD §7.4):
 * - waits for the session bootstrap, then attaches `Authorization: Bearer <token>` from memory;
 *   an anonymous-safe read goes out at once, without a token, when no session is expected;
 * - when a request that carried a token gets `401 TOKEN_EXPIRED`, runs one shared
 *   ("single-flight") refresh and retries it once. Other 401s (wrong credentials, revoked
 *   session, anonymous calls) are returned as they are and never replayed;
 * - turns every non-2xx response, and network failures, into an {@link ApiError}.
 */
export function createApiClient(options: {
	auth: AuthHooks;
	baseUrl?: string;
	fetch?: typeof fetch;
}): ApiClient {
	const { auth } = options;
	const pending = new Map<string, Request>();
	let refreshing: Promise<boolean> | null = null;

	function refreshOnce(): Promise<boolean> {
		refreshing ??= auth
			.refresh()
			.catch(() => false)
			.finally(() => {
				refreshing = null;
			});
		return refreshing;
	}

	function withToken(request: Request): Request {
		const token = auth.getAccessToken();
		if (token) request.headers.set('Authorization', `Bearer ${token}`);
		else request.headers.delete('Authorization');
		return request;
	}

	/** True when this request may skip the bootstrap: a guest read while no session is expected. */
	function asGuest(request: Request, schemaPath: string): boolean {
		return (
			request.method === 'GET' && GUEST_READS.has(schemaPath) && (auth.readsAsGuest?.() ?? false)
		);
	}

	const middleware: Middleware = {
		async onRequest({ request, schemaPath, id }) {
			if (auth.ready && !BOOTSTRAP_PATHS.has(schemaPath) && !asGuest(request, schemaPath)) {
				await auth.ready();
			}
			// The body is read into bytes once. The request goes out with those bytes rather than
			// a teed stream (`clone()`), whose payload the browser's network tooling cannot show,
			// and a retry sends the same bytes again.
			const body = request.body === null ? null : await request.clone().arrayBuffer();
			const copy = () =>
				withToken(body === null ? request.clone() : new Request(request, { body }));
			pending.set(id, copy());
			return copy();
		},
		async onResponse({ response, schemaPath, options: opts, id }) {
			const original = pending.get(id);
			pending.delete(id);
			let final = response;
			if (
				response.status === 401 &&
				schemaPath !== REFRESH_PATH &&
				original?.headers.has('Authorization') &&
				(await ApiError.fromResponse(response.clone())).code === EXPIRED_CODE
			) {
				if (await refreshOnce()) {
					try {
						final = await opts.fetch(withToken(original));
					} catch (cause) {
						throw ApiError.network(cause);
					}
				}
			}
			if (!final.ok) throw await ApiError.fromResponse(final);
			return final;
		},
		onError({ error, id }) {
			pending.delete(id);
			return error instanceof ApiError ? error : ApiError.network(error);
		}
	};

	const client = createClient<paths>({
		baseUrl: options.baseUrl ?? '/api/v1',
		fetch: options.fetch,
		credentials: 'same-origin'
	});
	client.use(middleware);
	return client;
}
