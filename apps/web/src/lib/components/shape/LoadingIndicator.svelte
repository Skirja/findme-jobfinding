<script lang="ts">
	import { Spring, prefersReducedMotion } from 'svelte/motion';
	import type { Attachment } from 'svelte/attachments';
	import type { HTMLAttributes } from 'svelte/elements';
	import { springs } from '#lib/design/motion.js';
	import { interpolate, resampleShape, toPath, type ShapeName } from '#lib/design/shapes/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { cn } from '#lib/utils.js';

	type Props = HTMLAttributes<HTMLDivElement> & {
		/** Accessible name of the progressbar. */
		label?: string;
		/** Tonal container behind the indicator (M3 "contained" variant). */
		contained?: boolean;
	};

	let { label = m.state_loading(), contained = false, class: className, ...rest }: Props = $props();

	/** M3 Expressive indeterminate sequence (androidx LoadingIndicator.kt). */
	const SEQUENCE: ShapeName[] = [
		'SoftBurst',
		'Cookie9Sided',
		'Pentagon',
		'Pill',
		'Sunny',
		'Cookie4Sided',
		'Oval'
	];
	const MORPH_MS = 650;

	let visible = $state(false);
	let step = $state(0);
	const progress = new Spring(1, springs.fastSpatial);

	const from = $derived(resampleShape(SEQUENCE[step % SEQUENCE.length]));
	const to = $derived(resampleShape(SEQUENCE[(step + 1) % SEQUENCE.length]));
	const d = $derived(toPath(interpolate(from, to, progress.current)));
	// Each finished morph adds a quarter turn on top of the steady CSS rotation.
	const turn = $derived(step * 90 + progress.current * 90);
	const active = $derived(visible && !prefersReducedMotion.current);

	/** Tracks whether the indicator is on screen, so offscreen loaders stop painting. */
	const observeVisibility: Attachment<HTMLElement> = (node) => {
		const observer = new IntersectionObserver(([entry]) => {
			visible = entry.isIntersecting;
		});
		observer.observe(node);
		return () => observer.disconnect();
	};

	// Paint work only while the indicator is on screen and motion is allowed.
	$effect(() => {
		if (!active) return;
		const timer = setInterval(() => {
			step = (step + 1) % (SEQUENCE.length * 4);
			progress.set(0, { instant: true });
			progress.target = 1;
		}, MORPH_MS);
		return () => clearInterval(timer);
	});
</script>

<div
	{@attach observeVisibility}
	role="progressbar"
	aria-label={label}
	data-active={active}
	style:display="inline-grid"
	style:width="48px"
	style:height="48px"
	class={cn(
		'shrink-0 place-items-center rounded-full',
		contained ? 'bg-primary-container text-on-primary-container' : 'text-primary',
		className
	)}
	{...rest}
>
	<svg
		viewBox="0 0 1 1"
		width="38"
		height="38"
		class={['spin', { paused: !visible }]}
		aria-hidden="true"
		focusable="false"
		overflow="visible"
	>
		<path {d} fill="currentColor" transform="rotate({turn} 0.5 0.5)" />
	</svg>
</div>

<style>
	@media (prefers-reduced-motion: no-preference) {
		.spin {
			animation: spin 4666ms linear infinite;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.spin {
			animation: pulse 1.6s ease-in-out infinite;
		}
	}

	.paused {
		animation-play-state: paused;
	}

	@keyframes spin {
		to {
			transform: rotate(1turn);
		}
	}

	@keyframes pulse {
		50% {
			opacity: 0.4;
		}
	}
</style>
