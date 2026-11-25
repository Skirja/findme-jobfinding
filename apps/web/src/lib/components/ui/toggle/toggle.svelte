<script lang="ts" module>
	import type { VariantProps } from 'tailwind-variants';
	import { tv } from '#lib/components/ui/merge.js';

	/**
	 * Toggle buttons (design §A.3): a pill at rest that squares to the medium corner when
	 * selected, filled with `secondary-container`, and to a smaller corner while pressed; 44px
	 * target below `sm` (TC-UX-104). `size="chip"` is the filter chip: 32px, 8px corner, 16px when
	 * selected, 48px target.
	 */
	export const toggleVariants = tv({
		base: [
			'group/toggle state-layer relative inline-flex items-center justify-center gap-2 text-label-lg whitespace-nowrap text-on-surface-variant',
			/* The corner morph rides the fast spring; colour uses effects (no overshoot, §A.6). */
			'[transition:border-radius_var(--dur-spring-fast)_var(--ease-spring-fast),background-color_var(--dur-effects-fast)_var(--ease-effects),color_var(--dur-effects-fast)_var(--ease-effects),border-color_var(--dur-effects-fast)_var(--ease-effects)]',
			'outline-hidden focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid',
			'data-[state=on]:bg-secondary-container data-[state=on]:text-on-secondary-container aria-pressed:bg-secondary-container aria-pressed:text-on-secondary-container',
			'aria-invalid:border-destructive disabled:pointer-events-none disabled:text-on-surface/38',
			"[&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-[18px]"
		],
		variants: {
			variant: {
				default: 'bg-transparent',
				outline:
					'border border-outline-variant bg-transparent data-[state=on]:border-transparent aria-pressed:border-transparent'
			},
			size: {
				default:
					'h-10 min-w-10 rounded-shape-lg-plus px-4 data-[state=on]:rounded-shape-md aria-pressed:rounded-shape-md active:rounded-shape-sm has-data-[icon=inline-end]:pr-3 has-data-[icon=inline-start]:pl-3 max-sm:min-h-11 max-sm:min-w-11 max-sm:rounded-[22px]',
				sm: "h-8 min-w-8 rounded-shape-lg px-3 data-[state=on]:rounded-shape-sm aria-pressed:rounded-shape-sm active:rounded-shape-xs has-data-[icon=inline-end]:pr-2.5 has-data-[icon=inline-start]:pl-2.5 max-sm:min-h-11 max-sm:min-w-11 max-sm:rounded-[22px] [&_svg:not([class*='size-'])]:size-4",
				lg: 'h-14 min-w-14 rounded-shape-xl px-6 text-title-md data-[state=on]:rounded-shape-lg aria-pressed:rounded-shape-lg active:rounded-shape-md has-data-[icon=inline-end]:pr-5 has-data-[icon=inline-start]:pl-5',
				chip: "h-8 min-w-12 rounded-shape-sm px-4 after:absolute after:-inset-x-px after:-inset-y-[9px] data-[state=on]:rounded-shape-lg aria-pressed:rounded-shape-lg has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2 [&_svg:not([class*='size-'])]:size-[18px]"
			}
		},
		defaultVariants: {
			variant: 'default',
			size: 'default'
		}
	});

	export type ToggleVariant = VariantProps<typeof toggleVariants>['variant'];
	export type ToggleSize = VariantProps<typeof toggleVariants>['size'];
	export type ToggleVariants = VariantProps<typeof toggleVariants>;
</script>

<script lang="ts">
	import { Toggle as TogglePrimitive } from 'bits-ui';
	import { cn } from '#lib/components/ui/merge.js';

	let {
		ref = $bindable(null),
		pressed = $bindable(false),
		class: className,
		size = 'default',
		variant = 'default',
		...restProps
	}: TogglePrimitive.RootProps & {
		variant?: ToggleVariant;
		size?: ToggleSize;
	} = $props();
</script>

<TogglePrimitive.Root
	bind:ref
	bind:pressed
	data-slot="toggle"
	class={cn(toggleVariants({ variant, size }), className)}
	{...restProps}
/>
