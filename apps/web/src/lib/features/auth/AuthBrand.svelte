<script lang="ts">
	import { ShapeIcon } from '#lib/components/shape/index.js';
	import type { ShapeName } from '#lib/design/shapes/index.js';
	import { m } from '#lib/paraglide/messages.js';

	/**
	 * The brand half of the auth split layout from 1024px (design doc §B.15): a display line,
	 * three value points and a shape mosaic. Text never sits on a shape (§Z: axe reports text on
	 * SVG as incomplete), so the mosaic has its own row and is decorative.
	 */
	const points: { shape: ShapeName; text: () => string }[] = [
		{ shape: 'Cookie9Sided', text: m.auth_brand_point_jobs },
		{ shape: 'Clover4Leaf', text: m.auth_brand_point_apply },
		{ shape: 'Sunny', text: m.auth_brand_point_chat }
	];

	const mosaic: { shape: ShapeName; class: string }[] = [
		{ shape: 'Cookie12Sided', class: 'text-primary' },
		{ shape: 'Pill', class: 'text-tertiary' },
		{ shape: 'Gem', class: 'text-secondary' },
		{ shape: 'Circle', class: 'text-primary' },
		{ shape: 'Arch', class: 'text-secondary' },
		{ shape: 'SoftBurst', class: 'text-tertiary' },
		{ shape: 'Clover4Leaf', class: 'text-primary' },
		{ shape: 'Puffy', class: 'text-secondary' }
	];
</script>

<div
	data-testid="auth-brand"
	class="hidden flex-col justify-between gap-10 rounded-shape-2xl bg-primary-container p-10 text-on-primary-container lg:flex"
>
	<div class="flex flex-col gap-8">
		<p class="text-display-sm text-balance">{m.auth_brand_title()}</p>
		<ul class="flex flex-col gap-4 text-body-lg">
			{#each points as point (point.shape)}
				<li class="flex items-start gap-3">
					<ShapeIcon shape={point.shape} size={24} class="mt-0.5 shrink-0 text-primary" />
					<span>{point.text()}</span>
				</li>
			{/each}
		</ul>
	</div>
	<div class="grid grid-cols-4 gap-4" aria-hidden="true">
		{#each mosaic as piece, i (i)}
			<ShapeIcon shape={piece.shape} size={56} class="aspect-square h-auto w-full {piece.class}" />
		{/each}
	</div>
</div>
