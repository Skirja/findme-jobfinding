import type { components } from './schema';

export type ValidationError = components['schemas']['ValidationError'];

/** Error codes the shell itself produces when the response has no envelope. */
export type ClientErrorCode = 'NETWORK_ERROR' | 'UNKNOWN';

/**
 * A failed API call, built from the error envelope
 * `{success:false, message, error:{code}, errors?}` (API §1.4).
 */
export class ApiError extends Error {
	readonly status: number;
	readonly code: string;
	readonly errors: ValidationError[];
	/** Seconds from `Retry-After`, or null when the header is absent. */
	readonly retryAfter: number | null;

	constructor(init: {
		status: number;
		code: string;
		message: string;
		errors?: ValidationError[];
		retryAfter?: number | null;
	}) {
		super(init.message);
		this.name = 'ApiError';
		this.status = init.status;
		this.code = init.code;
		this.errors = init.errors ?? [];
		this.retryAfter = init.retryAfter ?? null;
	}

	static network(cause: unknown): ApiError {
		const err = new ApiError({ status: 0, code: 'NETWORK_ERROR', message: 'Network error' });
		err.cause = cause;
		return err;
	}

	static async fromResponse(response: Response): Promise<ApiError> {
		const retryAfter = parseRetryAfter(response.headers.get('Retry-After'));
		const body = await readJson(response);
		if (isEnvelope(body)) {
			return new ApiError({
				status: response.status,
				code: body.error.code,
				message: body.message,
				errors: Array.isArray(body.errors) ? body.errors : [],
				retryAfter
			});
		}
		// No envelope: the Traefik rate limiter or a proxy error page (API §15).
		return new ApiError({
			status: response.status,
			code: response.status === 429 ? 'RATE_LIMITED' : 'UNKNOWN',
			message: response.statusText || `HTTP ${response.status}`,
			retryAfter
		});
	}
}

export function isApiError(value: unknown): value is ApiError {
	return value instanceof ApiError;
}

function parseRetryAfter(value: string | null): number | null {
	if (value === null || value.trim() === '') return null;
	const seconds = Number(value);
	if (Number.isFinite(seconds) && seconds >= 0) return Math.ceil(seconds);
	const date = Date.parse(value);
	if (Number.isNaN(date)) return null;
	return Math.max(0, Math.ceil((date - Date.now()) / 1000));
}

async function readJson(response: Response): Promise<unknown> {
	try {
		return JSON.parse(await response.text());
	} catch {
		return null;
	}
}

function isEnvelope(
	body: unknown
): body is { message: string; error: { code: string }; errors?: ValidationError[] } {
	if (typeof body !== 'object' || body === null) return false;
	const b = body as Record<string, unknown>;
	const error = b.error as Record<string, unknown> | undefined;
	return (
		b.success === false &&
		typeof b.message === 'string' &&
		typeof error === 'object' &&
		error !== null &&
		typeof error.code === 'string'
	);
}
