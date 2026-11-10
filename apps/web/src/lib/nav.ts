import { localizeHref } from '#lib/paraglide/runtime.js';

/**
 * The static type of an app path built at runtime (localized, or carrying `?next=`).
 * `$app/types` `Path` is a union of every route; once it passes about 24 routes TypeScript
 * can no longer match `resolve(...args)` against a value of that union, and every
 * `resolve(localized(...))` fails to typecheck. Such a path (for example `/en/about`) is not
 * a route ID anyway, so it is typed as one parameterless route ID that `resolve()` accepts:
 * the root page. At runtime `resolve()` only prefixes the base path to the value.
 */
export type LocalizedPath = '/(marketing)';

/**
 * A path in the current locale (`/about` becomes `/en/about` when browsing in English).
 * Pass the result to `resolve()` from `$app/paths` in `href`s.
 */
export function localized(path: string): LocalizedPath {
	return localizeHref(path) as LocalizedPath;
}
