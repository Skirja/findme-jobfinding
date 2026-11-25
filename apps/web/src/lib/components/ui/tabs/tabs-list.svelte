<script lang="ts" module>
	import type { VariantProps } from 'tailwind-variants';
	import { tv } from '#lib/components/ui/merge.js';

	export const tabsListVariants = tv({
		base: 'group/tabs-list inline-flex w-fit items-center justify-center text-on-surface-variant group-data-vertical/tabs:h-fit group-data-vertical/tabs:flex-col',
		variants: {
			variant: {
				default:
					'gap-0.5 rounded-shape-full bg-surface-container-high p-1 group-data-horizontal/tabs:h-10 max-sm:group-data-horizontal/tabs:h-12 max-sm:p-0.5 group-data-vertical/tabs:rounded-shape-lg',
				line: 'gap-1 rounded-none border-b border-outline-variant bg-transparent group-data-horizontal/tabs:h-12'
			}
		},
		defaultVariants: {
			variant: 'default'
		}
	});

	export type TabsListVariant = VariantProps<typeof tabsListVariants>['variant'];
</script>

<script lang="ts">
	import { Tabs as TabsPrimitive } from 'bits-ui';
	import { cn } from '#lib/components/ui/merge.js';

	let {
		ref = $bindable(null),
		variant = 'default',
		class: className,
		...restProps
	}: TabsPrimitive.ListProps & {
		variant?: TabsListVariant;
	} = $props();
</script>

<TabsPrimitive.List
	bind:ref
	data-slot="tabs-list"
	data-variant={variant}
	class={cn(tabsListVariants({ variant }), className)}
	{...restProps}
/>
