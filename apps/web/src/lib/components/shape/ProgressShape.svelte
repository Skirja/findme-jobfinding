<script lang="ts">
	import { Spring, prefersReducedMotion } from 'svelte/motion';
	import type { HTMLAttributes } from 'svelte/elements';
	import { springs } from '#lib/design/motion.js';
	import { interpolate, resampleShape, toPath } from '#lib/design/shapes/index.js';
	import { cn } from '#lib/utils.js';

	type Props = HTMLAttributes<HTMLDivElement> & {
		/** Progress from 0 to 100; values outside are clamped. */
		value: number;
		/** Accessible name of the progressbar. */
		label: string;
		/** Edge length in px. */
		size?: number;
	};

	let { value, label, size = 48, class: className, ...rest }: Props = $props();

	const TRACK = resampleShape('Cookie12Sided');
	const DONE = resampleShape('SoftBurst');

	const clamped = $derived(
		Math.round(Math.min(100, Math.max(0, Number.isFinite(value) ? value : 0)))
	);
	const complete = $derived(clamped === 100);

	// Track and indicator morph to SoftBurst when progress reaches 100%, only when motion is
	// allowed; with reduced motion the ring simply stays full.
	const morph = Spring.of(
		() => (complete && !prefersReducedMotion.current ? 1 : 0),
		springs.slowSpatial
	);

	const d = $derived(toPath(interpolate(TRACK, DONE, morph.current)));
</script>

<div
	role="progressbar"
	aria-label={label}
	aria-valuemin={0}
	aria-valuemax={100}
	aria-valuenow={clamped}
	class={cn('inline-grid shrink-0 place-items-center', className)}
	style:width="{size}px"
	style:height="{size}px"
	{...rest}
>
	<svg
		viewBox="-0.06 -0.06 1.12 1.12"
		width="100%"
		height="100%"
		aria-hidden="true"
		focusable="false"
	>
		<path
			data-progress-track
			{d}
			fill="none"
			class="stroke-secondary-container"
			stroke-width="0.09"
		/>
		<path
			data-progress-indicator
			{d}
			fill="none"
			class="stroke-primary motion-safe:transition-[stroke-dashoffset] motion-safe:duration-(--dur-medium2) motion-safe:ease-standard"
			stroke-width="0.09"
			stroke-linecap="round"
			pathLength="100"
			stroke-dasharray="100"
			stroke-dashoffset={100 - clamped}
		/>
	</svg>
</div>
