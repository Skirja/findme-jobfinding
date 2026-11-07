import type { Path } from '$app/types';
import { localizeHref } from '#lib/paraglide/runtime.js';

/**
 * A path in the current locale (`/about` becomes `/en/about` when browsing in English).
 * Pass the result to `resolve()` from `$app/paths` in `href`s.
 */
export function localized(path: string): Path {
	return localizeHref(path) as Path;
}
