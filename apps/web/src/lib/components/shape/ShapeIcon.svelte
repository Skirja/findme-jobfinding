<script lang="ts">
	import type { SVGAttributes } from 'svelte/elements';
	import { shapePath, type ShapeName } from '#lib/design/shapes/index.js';

	type Props = SVGAttributes<SVGSVGElement> & {
		shape: ShapeName;
		/** Edge length in px. */
		size?: number;
		/** Accessible name; without one the icon is decorative. */
		label?: string;
	};

	let { shape, size = 24, label, ...rest }: Props = $props();
</script>

<svg
	viewBox="0 0 1 1"
	width={size}
	height={size}
	role={label ? 'img' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
	focusable="false"
	{...rest}
>
	<path d={shapePath(shape)} fill="currentColor" />
</svg>
