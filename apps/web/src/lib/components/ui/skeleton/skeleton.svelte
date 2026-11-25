<script lang="ts">
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithElementRef, WithoutChildren } from '#lib/utils.js';
	import type { HTMLAttributes } from 'svelte/elements';

	let {
		ref = $bindable(null),
		class: className,
		...restProps
	}: WithoutChildren<WithElementRef<HTMLAttributes<HTMLDivElement>>> = $props();
</script>

<div
	bind:this={ref}
	data-slot="skeleton"
	class={cn('relative overflow-hidden rounded-shape-sm bg-surface-container-highest', className)}
	{...restProps}
></div>

<style>
	/*
	 * Shimmer (design §A.6): a transform-only sweep, three passes (under 5 s, WCAG 2.2.2), and
	 * none at all when the viewer prefers reduced motion.
	 */
	@keyframes shimmer {
		from {
			transform: translateX(-100%);
		}
		to {
			transform: translateX(100%);
		}
	}

	@media (prefers-reduced-motion: no-preference) {
		[data-slot='skeleton']::after {
			content: '';
			position: absolute;
			inset: 0;
			background: linear-gradient(
				90deg,
				transparent,
				color-mix(in oklch, var(--color-surface-container-lowest) 60%, transparent),
				transparent
			);
			transform: translateX(-100%);
			animation: shimmer 1.5s var(--ease-standard) 3;
			pointer-events: none;
		}
	}
</style>
