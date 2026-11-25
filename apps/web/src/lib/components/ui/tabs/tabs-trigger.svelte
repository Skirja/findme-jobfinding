<script lang="ts">
	import { Tabs as TabsPrimitive } from 'bits-ui';
	import { cn } from '#lib/components/ui/merge.js';

	let {
		ref = $bindable(null),
		class: className,
		...restProps
	}: TabsPrimitive.TriggerProps = $props();
</script>

<TabsPrimitive.Trigger
	bind:ref
	data-slot="tabs-trigger"
	class={cn(
		"state-layer relative inline-flex h-full flex-1 items-center justify-center gap-1.5 border border-transparent px-4 text-label-lg whitespace-nowrap text-on-surface-variant outline-hidden transition-[color,background-color,border-color] duration-(--dur-effects-fast) ease-effects group-data-vertical/tabs:min-h-10 group-data-vertical/tabs:w-full group-data-vertical/tabs:justify-start focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid disabled:pointer-events-none disabled:opacity-38 has-data-[icon=inline-end]:pr-3 has-data-[icon=inline-start]:pl-3 max-sm:group-data-vertical/tabs:min-h-11 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-[18px]",
		'group-data-[variant=default]/tabs-list:rounded-shape-full group-data-vertical/tabs:group-data-[variant=default]/tabs-list:rounded-shape-md group-data-[variant=default]/tabs-list:data-active:border-outline group-data-[variant=default]/tabs-list:data-active:bg-secondary-container group-data-[variant=default]/tabs-list:data-active:text-on-secondary-container',
		'group-data-[variant=line]/tabs-list:rounded-t-shape-sm group-data-[variant=line]/tabs-list:bg-transparent group-data-[variant=line]/tabs-list:data-active:text-primary',
		'after:absolute after:rounded-t-full after:bg-primary after:opacity-0 after:transition-opacity after:duration-(--dur-effects-fast) after:ease-effects group-data-horizontal/tabs:after:inset-x-2 group-data-horizontal/tabs:after:-bottom-px group-data-horizontal/tabs:after:h-[3px] group-data-vertical/tabs:after:inset-y-1 group-data-vertical/tabs:after:-right-1 group-data-vertical/tabs:after:w-[3px] group-data-[variant=line]/tabs-list:data-active:after:opacity-100',
		className
	)}
	{...restProps}
/>
