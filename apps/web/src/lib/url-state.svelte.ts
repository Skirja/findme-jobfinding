import { goto } from '$app/navigation';
import { page } from '$app/state';
import type { ResolvedPathname } from '$app/types';
import { localized, type LocalizedPath } from '#lib/nav.js';
import { deLocalizeHref } from '#lib/paraglide/runtime.js';

/**
 * One typed query param: its default, how a raw value is read (`undefined` when it is invalid,
 * so the default applies) and how a value is written.
 */
export interface Param<T> {
	readonly default: T;
	parse(raw: string): T | undefined;
	serialize(value: T): string;
}

/** The params of one page, by query key. */
export type ParamSpec = Record<string, Param<string> | Param<number> | Param<boolean>>;

/** The values a spec describes, for example `{ q: string; page: number }`. */
export type Values<S extends ParamSpec> = { [K in keyof S]: S[K]['default'] };

/** A change to some values; `undefined` resets a param to its default (drops it from the URL). */
export type Patch<S extends ParamSpec> = { [K in keyof S]?: S[K]['default'] | undefined };

const NUMBER = /^-?\d+(?:\.\d+)?$/;

/** Param builders for `urlState`. Every param has a default; an invalid value reads as it. */
export const param = {
	/** Text; an empty value reads as the default, a longer one than `max` is invalid. */
	string(fallback = '', opts: { max?: number; pattern?: RegExp } = {}): Param<string> {
		return {
			default: fallback,
			parse(raw) {
				const value = raw.trim();
				if (value === '') return undefined;
				if (opts.max !== undefined && value.length > opts.max) return undefined;
				if (opts.pattern && !opts.pattern.test(value)) return undefined;
				return value;
			},
			serialize: (value) => value
		};
	},
	/** A plain decimal number (no exponent), optionally an integer and within bounds. */
	number(
		fallback: number,
		opts: { min?: number; max?: number; integer?: boolean } = {}
	): Param<number> {
		return {
			default: fallback,
			parse(raw) {
				if (!NUMBER.test(raw)) return undefined;
				const value = Number(raw);
				if (!Number.isFinite(value)) return undefined;
				if (opts.integer && !Number.isSafeInteger(value)) return undefined;
				if (opts.min !== undefined && value < opts.min) return undefined;
				if (opts.max !== undefined && value > opts.max) return undefined;
				return value;
			},
			serialize: (value) => String(value)
		};
	},
	/** One of a fixed list of values. */
	enum<const V extends string>(values: readonly V[], fallback: NoInfer<V>): Param<V> {
		return {
			default: fallback,
			parse: (raw) => ((values as readonly string[]).includes(raw) ? (raw as V) : undefined),
			serialize: (value) => value
		} as Param<V>;
	},
	/** `true` or `false`; anything else is invalid. */
	boolean(fallback = false): Param<boolean> {
		return {
			default: fallback,
			parse: (raw) => (raw === 'true' ? true : raw === 'false' ? false : undefined),
			serialize: (value) => String(value)
		};
	}
};

function read<T>(p: Param<T>, raw: string | null): T {
	if (raw === null) return p.default;
	return p.parse(raw) ?? p.default;
}

/** Reads every param of `spec` from a query; a missing or invalid value reads as its default. */
export function parseParams<S extends ParamSpec>(
	spec: S,
	params: Pick<URLSearchParams, 'get'>
): Values<S> {
	const values = {} as Record<string, unknown>;
	for (const [key, p] of Object.entries(spec)) {
		values[key] = read(p as Param<unknown>, params.get(key));
	}
	return values as Values<S>;
}

/** A URL as `page.url` (read-only params) or `new URL()` give it. */
type AppUrl = Pick<URL, 'href' | 'pathname' | 'search' | 'hash'>;

/** A plain (non-reactive) copy: the result is a value to navigate to, never shared state. */
function copyOf(url: AppUrl): URL {
	return new URL(url.href);
}

/**
 * A copy of `url` with the patched params written. A value equal to its default (or
 * `undefined`) is dropped; params outside the patch, unrelated params and the hash stay.
 */
export function withParams<S extends ParamSpec>(spec: S, url: AppUrl, patch: Patch<S>): URL {
	const next = copyOf(url);
	for (const [key, value] of Object.entries(patch)) {
		const p = spec[key] as Param<unknown> | undefined;
		if (!p) continue;
		if (value === undefined || value === p.default) next.searchParams.delete(key);
		else next.searchParams.set(key, p.serialize(value));
	}
	return next;
}

/** The path, query and hash of a URL of this app (already base-prefixed and localized). */
function pathOf(url: AppUrl): ResolvedPathname {
	return (url.pathname + url.search + url.hash) as ResolvedPathname;
}

const LIST_KEY = 'findme:list:';

function tabStorage(): Storage | null {
	try {
		return globalThis.sessionStorage ?? null;
	} catch {
		return null;
	}
}

/** The unlocalized path of an app href, without query or hash. */
function listPath(href: string): string {
	return new URL(deLocalizeHref(href), 'http://findme.invalid').pathname;
}

/**
 * Remembers the current list URL (unlocalized, with its query) for `backHref`. Only the path
 * and query of a page the user is on are stored, never a token, in the tab's sessionStorage.
 */
function rememberList(url: AppUrl) {
	const href = deLocalizeHref(url.pathname + url.search);
	try {
		tabStorage()?.setItem(LIST_KEY + listPath(href), href);
	} catch {
		// Storage can be blocked or full; going back then lands on the unfiltered list.
	}
}

function storedList(path: string): string | null {
	try {
		return tabStorage()?.getItem(LIST_KEY + path) ?? null;
	} catch {
		return null;
	}
}

/**
 * The href back to a list: the last URL of that list in this tab, with its filters, or
 * `fallback` (an unlocalized app path such as `/employer/jobs`) when there is none. The result
 * is localized; pass it to `resolve()` from `$app/paths`.
 */
export function backHref(fallback: string): LocalizedPath {
	const path = listPath(fallback);
	const stored = storedList(path);
	// Only an in-app path of that same list is used, never another origin or page.
	const valid =
		stored !== null &&
		stored.startsWith('/') &&
		!stored.startsWith('//') &&
		!stored.startsWith('/\\') &&
		listPath(stored) === path;
	return localized(valid ? (stored as string) : fallback);
}

/**
 * Remembers the current page as a list for `backHref`, for a list page that reads its query
 * without `urlState`. Call it while the component initializes.
 */
export function rememberListPage() {
	$effect(() => {
		rememberList(page.url);
	});
}

export interface UrlStateOptions {
	/** Add a history entry for every change instead of replacing the current one. */
	push?: boolean;
}

export interface UrlState<S extends ParamSpec> {
	/** The current values, read from the page URL (reactive). */
	readonly values: Values<S>;
	/**
	 * Writes the patched values to the URL. Focus and scroll stay where they are; the history
	 * entry is replaced unless `push` is set here or for the whole state.
	 */
	set(patch: Patch<S>, opts?: UrlStateOptions): Promise<void>;
	/** The href of the current page with the patch applied, for crawlable links. */
	href(patch: Patch<S>): ResolvedPathname;
}

/**
 * Typed state in the page's query string (TDD §7.5): filters, sort, tab and paging survive a
 * reload, can be shared and work with the back button. Call it while a list page component
 * initializes: it also remembers the list URL so a detail page can go back with `backHref`.
 *
 * ```ts
 * const filters = urlState({
 *   q: param.string('', { max: 200 }),
 *   page: param.number(1, { min: 1, integer: true })
 * });
 * filters.values.page; // 1
 * filters.set({ q: 'design', page: undefined });
 * ```
 */
export function urlState<S extends ParamSpec>(spec: S, options: UrlStateOptions = {}): UrlState<S> {
	rememberListPage();

	return {
		get values() {
			return parseParams(spec, page.url.searchParams);
		},
		href(patch) {
			return pathOf(withParams(spec, page.url, patch));
		},
		async set(patch, opts = {}) {
			const next = withParams(spec, page.url, patch);
			// Compared as serialized params: the same values in another encoding are no change.
			if (next.searchParams.toString() === page.url.searchParams.toString()) return;
			await goto(pathOf(next), { replace: !(opts.push ?? options.push ?? false), reset: false });
		}
	};
}
