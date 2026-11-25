<script lang="ts" module>
	import type { VariantProps } from 'tailwind-variants';
	import { tv } from '#lib/components/ui/merge.js';

	/**
	 * Cards (design §A.3, §A.5): medium shape, hierarchy from surface containers rather than
	 * shadow. `outlined` is the default so existing pages keep their visible edge; it reads the
	 * `--card` role (surface-container-lowest in light, one tone above the page in dark).
	 */
	export const cardVariants = tv({
		base: [
			'group/card flex flex-col gap-(--card-spacing) overflow-hidden rounded-shape-md py-(--card-spacing) text-body-md text-on-surface [--card-spacing:--spacing(4)]',
			'has-data-[slot=card-footer]:pb-0 has-[>img:first-child]:pt-0 data-[size=sm]:[--card-spacing:--spacing(3)] data-[size=sm]:has-data-[slot=card-footer]:pb-0',
			'*:[img:first-child]:rounded-t-shape-md *:[img:last-child]:rounded-b-shape-md'
		],
		variants: {
			variant: {
				outlined: 'border border-outline-variant bg-card',
				elevated: 'bg-surface-container-low shadow-e1',
				filled: 'bg-surface-container-highest'
			}
		},
		defaultVariants: {
			variant: 'outlined'
		}
	});

	export type CardVariant = VariantProps<typeof cardVariants>['variant'];
</script>

<script lang="ts">
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithElementRef } from '#lib/utils.js';
	import type { HTMLAttributes } from 'svelte/elements';

	let {
		ref = $bindable(null),
		class: className,
		children,
		size = 'default',
		variant = 'outlined',
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> & {
		size?: 'default' | 'sm';
		variant?: CardVariant;
	} = $props();
</script>

<div
	bind:this={ref}
	data-slot="card"
	data-size={size}
	data-variant={variant}
	class={cn(cardVariants({ variant }), className)}
	{...restProps}
>
	{@render children?.()}
</div>
