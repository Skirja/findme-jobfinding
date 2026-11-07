import createClient, { type Client, type Middleware } from 'openapi-fetch';
import type { paths } from './schema';
import { ApiError } from './errors';

/** How the client reaches the session without importing it (keeps the client testable). */
export interface AuthHooks {
	/** The in-memory access token, or null when anonymous. */
	getAccessToken(): string | null;
	/** Rotates the access token through `/auth/refresh`. Resolves false when there is no session. */
	refresh(): Promise<boolean>;
}

export type ApiClient = Client<paths>;

const REFRESH_PATH = '/auth/refresh';

/**
 * One openapi-fetch client (TDD §7.4):
 * - attaches `Authorization: Bearer <access token>` from memory;
 * - on `401`, runs one shared ("single-flight") refresh and retries the request once;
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

	const middleware: Middleware = {
		onRequest({ request, id }) {
			const prepared = withToken(request);
			// Keep an unread copy so the body can be sent again on retry.
			pending.set(id, prepared.clone());
			return prepared;
		},
		async onResponse({ response, schemaPath, options: opts, id }) {
			const original = pending.get(id);
			pending.delete(id);
			let final = response;
			if (response.status === 401 && schemaPath !== REFRESH_PATH && original) {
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
