/**
 * A component fetched on demand (NFR-107), such as a form a guest never opens: `load()` fetches
 * it once and may be called again freely; after a failed fetch `error` is set and `load()`
 * retries.
 */
export class LazyComponent<T> {
	current = $state<T | null>(null);
	error = $state<unknown>(null);
	#loading = false;
	readonly #importer: () => Promise<{ default: T }>;

	constructor(importer: () => Promise<{ default: T }>) {
		this.#importer = importer;
	}

	load = (): void => {
		if (this.current || this.#loading) return;
		this.#loading = true;
		this.error = null;
		this.#importer()
			.then(
				(mod) => (this.current = mod.default),
				(err: unknown) => (this.error = err)
			)
			.finally(() => (this.#loading = false));
	};
}

/** The component `importer` resolves to, fetched when its `load()` is first called. */
export function lazyComponent<T>(importer: () => Promise<{ default: T }>): LazyComponent<T> {
	return new LazyComponent(importer);
}
