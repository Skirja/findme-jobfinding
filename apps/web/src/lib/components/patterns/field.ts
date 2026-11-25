/**
 * Shared classes for native form controls that sit next to the shadcn `Input`, so a `<select>`
 * looks and behaves like a text field: same height, outline, focus outline and invalid state.
 * `NativeSelect` uses these; they replace the per-feature `selectClass` helpers.
 */
export const fieldClass =
	'h-10 w-full min-w-0 rounded-shape-xs border border-outline bg-transparent px-3 text-body-lg text-on-surface outline-hidden max-sm:min-h-11 focus-visible:border-ring focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid disabled:cursor-not-allowed disabled:border-on-surface/12 disabled:text-on-surface/38 aria-invalid:border-destructive md:text-body-md';

/** A native `<select>`: the field look, no platform arrow (NativeSelect draws a chevron). */
export const selectClass = `${fieldClass} cursor-pointer appearance-none pr-9`;
