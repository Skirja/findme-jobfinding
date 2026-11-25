<script lang="ts">
	import { untrack } from 'svelte';
	import { Spring, prefersReducedMotion } from 'svelte/motion';
	import type { SVGAttributes } from 'svelte/elements';
	import { springs } from '#lib/design/motion.js';
	import { interpolate, resampleShape, toPath, type ShapeName } from '#lib/design/shapes/index.js';

	type Props = SVGAttributes<SVGSVGElement> & {
		/** Target shape; changing it morphs the outline with a spatial spring. */
		shape: ShapeName;
		/** Edge length in px. */
		size?: number;
		/** Accessible name; without one the shape is decorative. */
		label?: string;
	};

	let { shape, size = 48, label, ...rest }: Props = $props();

	const initial = resampleShape(untrack(() => shape));
	let from = $state(initial);
	let to = $state(initial);
	let shown: ShapeName = untrack(() => shape);
	const progress = new Spring(1, springs.defaultSpatial);

	$effect(() => {
		const next = shape;
		untrack(() => {
			if (next === shown) return;
			shown = next;
			// Start from what is on screen, also when a morph is still running.
			from = interpolate(from, to, progress.current);
			to = resampleShape(next);
			if (prefersReducedMotion.current) {
				progress.set(1, { instant: true });
			} else {
				progress.set(0, { instant: true });
				progress.target = 1;
			}
		});
	});

	const d = $derived(toPath(interpolate(from, to, progress.current)));
</script>

<svg
	viewBox="0 0 1 1"
	width={size}
	height={size}
	overflow="visible"
	role={label ? 'img' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
	focusable="false"
	{...rest}
>
	<path {d} fill="currentColor" />
</svg>
