import { existsSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { test as base, expect, type APIRequestContext, type APIResponse } from '@playwright/test';
import { parse } from 'yaml';

// Shared helpers of the Q2 security gate (ADR-0034). They talk to the API directly through the
// gateway (E2E_STACK_URL) and read the bundled contract (`pnpm gen` output) so the
// authorization matrix covers every operation the contract declares.

export const SEED_PASSWORD = 'DemoPass123!';
export const PASSWORD = 'SecurePass123!';
export const MAILPIT = process.env.E2E_MAILPIT_URL ?? 'http://localhost:8025';

/** Seeded accounts (auth seeds S1, S16, S17); every password is DemoPass123!. */
export const ACCOUNTS = {
	seeker: 'seeker@findme.local',
	seekerB: 'andi@findme.local',
	employer: 'employer@findme.local',
	employerB: 'talent.employer@findme.local',
	campus: 'campus@findme.local',
	campusB: 'pending.campus@findme.local',
	admin: 'admin@findme.local'
} as const;

export type Role = 'seeker' | 'employer' | 'campus' | 'admin';
export const ROLES: Role[] = ['seeker', 'employer', 'campus', 'admin'];

export function stamp(): string {
	return `${Date.now()}${Math.floor(Math.random() * 1000)}`;
}

/**
 * Waits out a 429 (Retry-After, or 5 s when the gateway sends none) and repeats the call. With
 * `gatewayOnly`, only the gateway's per-IP 429 (no FINDME envelope) is waited out, so a test
 * can still observe a service limit (`429 RATE_LIMITED`).
 */
export async function retry429(
	call: () => Promise<APIResponse>,
	attempts = 8,
	gatewayOnly = false
): Promise<APIResponse> {
	let res = await call();
	for (let i = 0; i < attempts && (await limited(res, gatewayOnly)); i++) {
		const after = Number(res.headers()['retry-after'] ?? '5');
		await new Promise((r) => setTimeout(r, (Number.isFinite(after) ? after : 5) * 1000 + 250));
		res = await call();
	}
	return res;
}

async function limited(res: APIResponse, gatewayOnly: boolean): Promise<boolean> {
	if (res.status() !== 429) return false;
	return gatewayOnly ? (await errorCode(res)) === '' : true;
}

const RETRIED = new Set(['get', 'post', 'put', 'patch', 'delete', 'head', 'fetch']);

/**
 * The same request context, with every call wrapped in retry429: the security suite sends
 * hundreds of calls from one IP and shares seeded accounts with the journeys, so a rate limit
 * it does not test must delay a call, never fail it.
 */
export function patient(request: APIRequestContext, gatewayOnly = false): APIRequestContext {
	return new Proxy(request, {
		get(target, prop) {
			const value: unknown = Reflect.get(target, prop, target);
			if (typeof value !== 'function') return value;
			const fn = value as (...args: unknown[]) => Promise<APIResponse>;
			if (typeof prop === 'string' && RETRIED.has(prop)) {
				return (...args: unknown[]) => retry429(() => fn.apply(target, args), 8, gatewayOnly);
			}
			return fn.bind(target);
		}
	});
}

/** The Playwright `test` of the security suite: its `request` waits out every 429. */
export const test = base.extend({
	request: async ({ request }, use) => {
		await use(patient(request));
	}
});

export interface Session {
	token: string;
	userId: string;
	refreshCookie: string;
	/** Authenticated profile reads registerSeeker sent while it waited for the profile. */
	profileReads?: number;
}

/** The `__Host-findme_rt=<value>` pair of a Set-Cookie header, or ''. */
export function refreshCookieOf(res: APIResponse): string {
	const set = res
		.headersArray()
		.filter((h) => h.name.toLowerCase() === 'set-cookie')
		.map((h) => h.value);
	for (const c of set) {
		const m = /^(__Host-findme_rt=[^;]*)/.exec(c);
		if (m) return m[1];
	}
	return '';
}

export async function login(
	request: APIRequestContext,
	email: string,
	password = SEED_PASSWORD
): Promise<Session> {
	const res = await retry429(() =>
		request.post('/api/v1/auth/login', { data: { email, password } })
	);
	expect(res.status(), `login ${email}`).toBe(200);
	const body = (await res.json()) as { data: { access_token: string; user: { id: string } } };
	return {
		token: body.data.access_token,
		userId: body.data.user.id,
		refreshCookie: refreshCookieOf(res)
	};
}

export async function registerSeeker(request: APIRequestContext, tag: string): Promise<Session> {
	const email = `e2e-sec-${tag}-${stamp()}@example.test`;
	const res = await retry429(() =>
		request.post('/api/v1/auth/register', {
			data: {
				email,
				password: PASSWORD,
				full_name: 'E2E Security',
				role: 'seeker',
				age_confirmed: true,
				terms_accepted: true
			}
		})
	);
	expect(res.status(), `register ${email}`).toBe(201);
	const body = (await res.json()) as { data: { access_token: string; user: { id: string } } };
	const token = body.data.access_token;
	// The User profile is created from the registration event: wait until it exists. Every
	// read is counted, since it uses the user's default rate-limit bucket at the User service.
	let profileReads = 0;
	await expect
		.poll(
			async () => {
				profileReads++;
				return (
					await request.get('/api/v1/users/profile', {
						headers: { Authorization: `Bearer ${token}` }
					})
				).status();
			},
			{ timeout: 20_000 }
		)
		.toBe(200);
	return { token, userId: body.data.user.id, refreshCookie: refreshCookieOf(res), profileReads };
}

export function bearer(s: Session | string): Record<string, string> {
	return { Authorization: `Bearer ${typeof s === 'string' ? s : s.token}` };
}

export async function errorCode(res: APIResponse): Promise<string> {
	try {
		const body = (await res.json()) as { error?: { code?: string } };
		return body.error?.code ?? '';
	} catch {
		return '';
	}
}

// ---------------------------------------------------------------------------------------
// Contract access

type Schema = Record<string, unknown>;

export interface Operation {
	id: string;
	method: 'get' | 'post' | 'put' | 'patch' | 'delete';
	/** Path relative to the origin, with `{param}` placeholders. */
	path: string;
	security: 'public' | 'optional' | 'bearer';
	params: { name: string; in: string; required: boolean; schema: Schema }[];
	body?: { contentType: string; schema: Schema; required: boolean };
}

const SPEC_PATH = fileURLToPath(
	new URL('../../../../contracts/openapi/dist/findme.yaml', import.meta.url)
);

let cached: { doc: Schema; ops: Operation[] } | null = null;

function resolve(doc: Schema, node: unknown): Schema {
	let cur = node as Schema;
	for (let i = 0; i < 32 && cur && typeof cur.$ref === 'string'; i++) {
		const parts = (cur.$ref as string).replace(/^#\//, '').split('/');
		cur = parts.reduce<Schema>(
			(acc, p) => acc[p.replace(/~1/g, '/').replace(/~0/g, '~')] as Schema,
			doc
		);
	}
	return cur;
}

/** Every operation of the bundled contract, in document order. */
export function operations(): Operation[] {
	if (cached) return cached.ops;
	if (!existsSync(SPEC_PATH)) {
		throw new Error(
			`${SPEC_PATH} is missing: it is a gitignored \`pnpm gen\` output. Run \`pnpm gen\` ` +
				'(or `pnpm exec node scripts/openapi.mjs` in contracts/) first.'
		);
	}
	const doc = parse(readFileSync(SPEC_PATH, 'utf8')) as Schema;
	const ops: Operation[] = [];
	const paths = doc.paths as Record<string, Schema>;
	for (const [p, rawItem] of Object.entries(paths)) {
		const item = resolve(doc, rawItem);
		const servers = item.servers as { url: string }[] | undefined;
		const prefix = servers?.[0]?.url === '/' ? '' : '/api/v1';
		for (const method of ['get', 'post', 'put', 'patch', 'delete'] as const) {
			const op = item[method] as Schema | undefined;
			if (!op) continue;
			const sec = (op.security ?? doc.security ?? []) as Schema[];
			const security =
				sec.length === 0
					? 'public'
					: sec.some((s) => Object.keys(s).length === 0)
						? 'optional'
						: 'bearer';
			const params = [
				...((item.parameters as unknown[]) ?? []),
				...((op.parameters as unknown[]) ?? [])
			].map((raw) => {
				const pr = resolve(doc, raw);
				return {
					name: pr.name as string,
					in: pr.in as string,
					required: Boolean(pr.required),
					schema: resolve(doc, pr.schema ?? {})
				};
			});
			let body: Operation['body'];
			if (op.requestBody) {
				const rb = resolve(doc, op.requestBody);
				const content = rb.content as Record<string, Schema>;
				const contentType = Object.keys(content)[0];
				body = {
					contentType,
					schema: resolve(doc, content[contentType].schema ?? {}),
					required: Boolean(rb.required)
				};
			}
			ops.push({
				id: op.operationId as string,
				method,
				path: prefix + p,
				security,
				params,
				body
			});
		}
	}
	cached = { doc, ops };
	return ops;
}

function specDoc(): Schema {
	operations();
	return (cached as { doc: Schema }).doc;
}

const RANDOM_UUID = '01990000-0000-7000-8000-00000000dead';

/**
 * A minimal value that satisfies `schema`: the request validator must accept it, so the call
 * reaches authentication and authorization. Optional properties are left out.
 */
export function sample(schema: unknown, depth = 0): unknown {
	const s = resolve(specDoc(), schema);
	if (!s || depth > 12) return null;
	if (s.example !== undefined) return s.example;
	if (Array.isArray(s.examples) && s.examples.length) return s.examples[0];
	if (s.const !== undefined) return s.const;
	if (Array.isArray(s.enum)) return s.enum.find((v) => v !== null) ?? s.enum[0];
	if (Array.isArray(s.allOf)) {
		// Merge the parts first: a part may only add `required` names to another's properties.
		const parts = s.allOf.map((x) => resolve(specDoc(), x));
		const merged: Schema = { type: 'object', properties: {}, required: [] };
		for (const p of parts) {
			Object.assign(merged.properties as object, p.properties ?? {});
			(merged.required as string[]).push(...((p.required as string[] | undefined) ?? []));
			if (p.minProperties !== undefined) merged.minProperties = p.minProperties;
		}
		return sample(merged, depth + 1);
	}
	for (const key of ['oneOf', 'anyOf'] as const) {
		const alts = s[key] as unknown[] | undefined;
		if (Array.isArray(alts)) {
			const pick = alts.find((a) => (resolve(specDoc(), a).type as unknown) !== 'null');
			return sample(pick ?? alts[0], depth + 1);
		}
	}
	let type = s.type;
	if (Array.isArray(type)) type = type.find((t) => t !== 'null') ?? type[0];
	if (!type && s.properties) type = 'object';
	switch (type) {
		case 'object': {
			const out: Record<string, unknown> = {};
			const props = (s.properties ?? {}) as Record<string, unknown>;
			for (const name of (s.required as string[] | undefined) ?? []) {
				out[name] = sample(props[name] ?? {}, depth + 1);
			}
			// A PATCH body needs at least one property (minProperties).
			const minProps = (s.minProperties as number | undefined) ?? 0;
			for (const name of Object.keys(props)) {
				if (Object.keys(out).length >= minProps) break;
				const value = sample(props[name], depth + 1);
				if (value !== null) out[name] = value;
			}
			return out;
		}
		case 'array': {
			const min = (s.minItems as number | undefined) ?? 0;
			return Array.from({ length: Math.max(min, 1) }, () => sample(s.items ?? {}, depth + 1));
		}
		case 'integer':
		case 'number': {
			const min = s.minimum as number | undefined;
			const exMin = s.exclusiveMinimum as number | undefined;
			if (min !== undefined) return min;
			if (typeof exMin === 'number') return exMin + 1;
			return 1;
		}
		case 'boolean':
			return true;
		case 'string':
			return sampleString(s);
		default:
			return null;
	}
}

function sampleString(s: Schema): string {
	switch (s.format) {
		case 'uuid':
			return RANDOM_UUID;
		case 'email':
			return `e2e-sec-${stamp()}@example.test`;
		case 'date':
			return new Date().toISOString().slice(0, 10);
		case 'date-time':
			return new Date().toISOString();
		case 'uri':
		case 'url':
			return 'https://example.test/q2';
	}
	const min = (s.minLength as number | undefined) ?? 1;
	const max = (s.maxLength as number | undefined) ?? Math.max(min, 8);
	const pattern = s.pattern as string | undefined;
	if (pattern) {
		for (const candidate of ['q2-security', 'q2security', 'Q2', 'a', '1', 'IDR', 'id', 'en']) {
			if (new RegExp(pattern).test(candidate) && candidate.length >= min && candidate.length <= max)
				return candidate;
		}
	}
	return 'q2 security check'.padEnd(min, 'x').slice(0, Math.max(min, Math.min(max, 17)));
}

/** URL, query and body of a well-formed call of `op` with the given path parameters. */
export function wellFormed(
	op: Operation,
	pathParams: Record<string, string> = {},
	bodyOverride?: unknown
): { url: string; body?: unknown; headers: Record<string, string> } {
	let url = op.path;
	const query = new URLSearchParams();
	const headers: Record<string, string> = {};
	for (const p of op.params) {
		if (p.in === 'path') {
			const v = pathParams[p.name] ?? String(sample(p.schema));
			url = url.replace(`{${p.name}}`, encodeURIComponent(v));
		} else if (p.in === 'query' && p.required) {
			query.set(p.name, String(sample(p.schema)));
		} else if (p.in === 'header' && p.required) {
			headers[p.name] =
				p.name.toLowerCase() === 'idempotency-key' ? crypto.randomUUID() : String(sample(p.schema));
		}
	}
	const qs = query.toString();
	return {
		url: qs ? `${url}?${qs}` : url,
		body: bodyOverride ?? (op.body ? sample(op.body.schema) : undefined),
		headers
	};
}

/** Sends a well-formed call of `op`, with or without a token, waiting out rate limits. */
export async function call(
	request: APIRequestContext,
	op: Operation,
	token: string | null,
	pathParams: Record<string, string> = {},
	bodyOverride?: unknown
): Promise<APIResponse> {
	const { url, body, headers } = wellFormed(op, pathParams, bodyOverride);
	const h = { ...headers, ...(token ? { Authorization: `Bearer ${token}` } : {}) };
	return retry429(() =>
		request.fetch(url, {
			method: op.method.toUpperCase(),
			headers: h,
			data: body === undefined ? undefined : body,
			maxRedirects: 0
		})
	);
}

// ---------------------------------------------------------------------------------------
// Uploads (API.md §1.8): ticket, PUT to object storage, confirm.

export interface UploadResult {
	ticket: APIResponse;
	put?: APIResponse;
	confirm?: APIResponse;
	objectKey?: string;
}

export async function upload(
	request: APIRequestContext,
	token: string,
	o: {
		ticketPath: string;
		confirmPath: string;
		bytes: Buffer;
		contentType: string;
		fileName: string;
		/** Declared size; defaults to the real size. */
		declaredLength?: number;
		confirmBody?: Record<string, unknown>;
		/** Stop after the PUT: the caller confirms (or attacks) the object key itself. */
		skipConfirm?: boolean;
	}
): Promise<UploadResult> {
	const ticket = await retry429(() =>
		request.post(o.ticketPath, {
			headers: bearer(token),
			data: {
				content_type: o.contentType,
				content_length: o.declaredLength ?? o.bytes.length,
				file_name: o.fileName
			}
		})
	);
	if (ticket.status() !== 201 && ticket.status() !== 200) return { ticket };
	const t = (await ticket.json()) as {
		data: { object_key: string; url: string; method: string; headers: Record<string, string> };
	};
	const put = await request.fetch(t.data.url, {
		method: t.data.method,
		headers: t.data.headers,
		data: o.bytes
	});
	if (o.skipConfirm) return { ticket, put, objectKey: t.data.object_key };
	const confirm = await retry429(() =>
		request.post(o.confirmPath, {
			headers: bearer(token),
			data: { object_key: t.data.object_key, ...(o.confirmBody ?? {}) }
		})
	);
	return { ticket, put, confirm, objectKey: t.data.object_key };
}

/** A small valid PDF (magic `%PDF-`) with one line of text. */
export function pdfBytes(text = 'Q2 security resume'): Buffer {
	const body = `%PDF-1.4
1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj
2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj
3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 300 144]/Contents 4 0 R/Resources<</Font<</F1 5 0 R>>>>>>endobj
4 0 obj<</Length ${text.length + 30}>>stream
BT /F1 12 Tf 20 100 Td (${text}) Tj ET
endstream endobj
5 0 obj<</Type/Font/Subtype/Type1/BaseFont/Helvetica>>endobj
trailer<</Root 1 0 R>>
%%EOF
`;
	return Buffer.from(body, 'latin1');
}

/** A minimal WebM header (EBML magic 1A 45 DF A3) padded to `size` bytes. */
export function webmBytes(size = 2048): Buffer {
	const b = Buffer.alloc(size, 0);
	Buffer.from([0x1a, 0x45, 0xdf, 0xa3, 0x9f, 0x42, 0x86, 0x81, 0x01, 0x42, 0x82, 0x84]).copy(b, 0);
	Buffer.from('webm', 'latin1').copy(b, 12);
	return b;
}

/** PNG signature followed by padding. */
export function pngBytes(size = 1024): Buffer {
	const b = Buffer.alloc(size, 0);
	Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]).copy(b, 0);
	return b;
}
