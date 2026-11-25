<script lang="ts">
	import { shapePath, type ShapeName } from '#lib/design/shapes/index.js';
	import { cn } from '#lib/utils.js';

	/**
	 * The decorative shape mosaic of the landing hero (design §A.3, §A.7, §B.3): at most five
	 * library shapes in tonal containers, inline SVG so it never competes with the hero text for
	 * LCP, and no text over any shape (review §Z, axe "incomplete" on text over SVG).
	 */
	let { class: className }: { class?: string } = $props();

	type Piece = {
		shape: ShapeName;
		x: number;
		y: number;
		size: number;
		rotate?: number;
		fill: string;
	};

	const pieces: Piece[] = [
		{ shape: 'Arch', x: 24, y: 56, size: 216, fill: 'fill-primary-container' },
		{ shape: 'SemiCircle', x: 228, y: 24, size: 148, rotate: 180, fill: 'fill-tertiary-container' },
		{ shape: 'Sunny', x: 248, y: 196, size: 128, fill: 'fill-secondary-container' },
		{ shape: 'Cookie9Sided', x: 40, y: 284, size: 96, fill: 'fill-tertiary' },
		{ shape: 'Pill', x: 164, y: 300, size: 76, rotate: -35, fill: 'fill-primary' }
	];

	/** Rotates a unit-box shape about its centre, scales it to `size` and moves it to (x, y). */
	const placement = (p: Piece) =>
		`translate(${p.x} ${p.y}) scale(${p.size}) rotate(${p.rotate ?? 0} 0.5 0.5)`;
</script>

<div data-testid="hero-mosaic-box" class={cn('pointer-events-none', className)} aria-hidden="true">
	<svg
		data-testid="hero-mosaic"
		viewBox="0 0 400 400"
		class="h-auto w-full"
		aria-hidden="true"
		focusable="false"
	>
		{#each pieces as piece (piece.shape)}
			<path d={shapePath(piece.shape)} class={piece.fill} transform={placement(piece)} />
		{/each}
	</svg>
</div>
