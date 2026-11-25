<script lang="ts">
	import { ToggleGroup as ToggleGroupPrimitive } from 'bits-ui';
	import { type ToggleVariants, toggleVariants } from '#lib/components/ui/toggle/index.js';
	import { cn } from '#lib/components/ui/merge.js';
	import { getToggleGroupCtx } from './toggle-group.svelte';

	let {
		ref = $bindable(null),
		value = $bindable(),
		class: className,
		size,
		variant,
		...restProps
	}: ToggleGroupPrimitive.ItemProps & ToggleVariants = $props();

	const ctx = getToggleGroupCtx();
</script>

<ToggleGroupPrimitive.Item
	bind:ref
	data-slot="toggle-group-item"
	data-variant={ctx.variant || variant}
	data-size={ctx.size || size}
	data-spacing={ctx.spacing}
	class={cn(
		'shrink-0 group-data-[spacing=0]/toggle-group:rounded-shape-sm group-data-[spacing=0]/toggle-group:bg-surface-container-high focus:z-10 focus-visible:z-10 group-data-[spacing=0]/toggle-group:active:rounded-shape-xs group-data-horizontal/toggle-group:data-[spacing=0]:first:rounded-l-shape-lg-plus group-data-vertical/toggle-group:data-[spacing=0]:first:rounded-t-shape-lg-plus group-data-horizontal/toggle-group:data-[spacing=0]:last:rounded-r-shape-lg-plus group-data-vertical/toggle-group:data-[spacing=0]:last:rounded-b-shape-lg-plus group-data-[spacing=0]/toggle-group:data-[state=on]:rounded-shape-lg-plus group-data-[spacing=0]/toggle-group:data-[state=on]:bg-secondary-container',
		toggleVariants({
			variant: ctx.variant || variant,
			size: ctx.size || size
		}),
		className
	)}
	{value}
	{...restProps}
/>
