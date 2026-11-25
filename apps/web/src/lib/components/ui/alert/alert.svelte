<script lang="ts" module>
	import type { VariantProps } from 'tailwind-variants';
	import { tv } from '#lib/components/ui/merge.js';

	export const alertVariants = tv({
		base: "group/alert relative grid w-full gap-0.5 rounded-shape-md border border-transparent px-4 py-3 text-left text-body-md has-data-[slot=alert-action]:relative has-data-[slot=alert-action]:pr-18 has-[>svg]:grid-cols-[auto_1fr] has-[>svg]:gap-x-3 *:[svg]:row-span-2 *:[svg]:translate-y-0.5 *:[svg]:text-current *:[svg:not([class*='size-'])]:size-5",
		/* Tones mirror `#lib/design/status-tone.ts`: a container fill with its on-container text. */
		variants: {
			variant: {
				default: 'border-outline-variant bg-surface-container-low text-on-surface',
				primary: 'bg-primary-container text-on-primary-container',
				success: 'bg-success-container text-on-success-container',
				warning: 'bg-warning-container text-on-warning-container',
				info: 'bg-info-container text-on-info-container',
				neutral: 'bg-surface-container-highest text-on-surface-variant',
				destructive: 'bg-error-container text-on-error-container'
			}
		},
		defaultVariants: {
			variant: 'default'
		}
	});

	export type AlertVariant = VariantProps<typeof alertVariants>['variant'];
</script>

<script lang="ts">
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithElementRef } from '#lib/utils.js';
	import type { HTMLAttributes } from 'svelte/elements';

	let {
		ref = $bindable(null),
		class: className,
		variant = 'default',
		children,
		...restProps
	}: WithElementRef<HTMLAttributes<HTMLDivElement>> & {
		variant?: AlertVariant;
	} = $props();
</script>

<div
	bind:this={ref}
	data-slot="alert"
	role="alert"
	class={cn(alertVariants({ variant }), className)}
	{...restProps}
>
	{@render children?.()}
</div>
