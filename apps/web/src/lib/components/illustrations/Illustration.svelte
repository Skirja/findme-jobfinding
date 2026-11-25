<script lang="ts" module>
	import type { Component } from 'svelte';
	import type { ShapeName } from '#lib/design/shapes/index.js';

	/** Tonal container role a piece is filled with (findme-expressive.md §A.2, §A.7). */
	export type Tone = 'primary' | 'secondary' | 'tertiary' | 'neutral' | 'error' | 'success';

	/** One library shape placed in the 160×120 frame. */
	export type Piece = {
		shape: ShapeName;
		x: number;
		y: number;
		size: number;
		rotate?: number;
		tone: Tone;
		/** Gently floats a few times when motion is allowed (stops within 5 s). */
		idle?: boolean;
	};

	export type Glyph = {
		icon: Component<{ x?: number; y?: number; size?: number; class?: string }>;
		x: number;
		y: number;
		size: number;
		tone: Tone;
	};
</script>

<script lang="ts">
	import type { SVGAttributes } from 'svelte/elements';
	import { shapePath } from '#lib/design/shapes/index.js';
	import { cn } from '#lib/utils.js';

	type Props = SVGAttributes<SVGSVGElement> & { pieces: Piece[]; glyph: Glyph };

	let { pieces, glyph, class: className, ...rest }: Props = $props();

	const FILL: Record<Tone, string> = {
		primary: 'fill-primary-container',
		secondary: 'fill-secondary-container',
		tertiary: 'fill-tertiary-container',
		neutral: 'fill-surface-container-highest',
		error: 'fill-error-container',
		success: 'fill-success-container'
	};
	/** Places a unit-box shape: rotate about its centre, scale to `size`, move to (x, y). */
	const placement = (p: Piece) =>
		`translate(${p.x} ${p.y}) scale(${p.size}) rotate(${p.rotate ?? 0} 0.5 0.5)`;

	const INK: Record<Tone, string> = {
		primary: 'text-on-primary-container',
		secondary: 'text-on-secondary-container',
		tertiary: 'text-on-tertiary-container',
		neutral: 'text-on-surface-variant',
		error: 'text-on-error-container',
		success: 'text-on-success-container'
	};
</script>

<svg
	viewBox="0 0 160 120"
	class={cn('h-auto w-40', className)}
	aria-hidden="true"
	focusable="false"
	{...rest}
>
	{#each pieces as piece, i (i)}
		<g class={{ idle: piece.idle }}>
			<path d={shapePath(piece.shape)} class={FILL[piece.tone]} transform={placement(piece)} />
		</g>
	{/each}
	<glyph.icon x={glyph.x} y={glyph.y} size={glyph.size} class={INK[glyph.tone]} />
</svg>

<style>
	.idle {
		transform-box: fill-box;
		transform-origin: center;
	}

	@media (prefers-reduced-motion: no-preference) {
		.idle {
			animation: drift 2.4s ease-in-out 2;
		}
	}

	@keyframes drift {
		50% {
			transform: translateY(-4px) rotate(8deg);
		}
	}
</style>
