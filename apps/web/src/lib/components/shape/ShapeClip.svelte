<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';
	import { shapePath, type ShapeName } from '#lib/design/shapes/index.js';
	import { cn } from '#lib/utils.js';

	type Props = HTMLAttributes<HTMLDivElement> & {
		/** Library shape that clips the content (findme-expressive.md §A.3). */
		shape: ShapeName;
		children: Snippet;
	};

	let { shape, children, class: className, ...rest }: Props = $props();

	const id = $props.id();
	const clipId = `shape-clip-${id}`;
</script>

<!-- The focus ring sits on the unclipped wrapper: an outline inside the clip would be cut off. -->
<div
	data-shape={shape}
	class={cn(
		'relative isolate has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-ring',
		className
	)}
	{...rest}
>
	<svg width="0" height="0" style:position="absolute" aria-hidden="true" focusable="false">
		<clipPath id={clipId} clipPathUnits="objectBoundingBox">
			<path d={shapePath(shape)} />
		</clipPath>
	</svg>
	<div data-shape-content class="size-full" style:clip-path="url(#{clipId})">
		{@render children()}
	</div>
</div>
