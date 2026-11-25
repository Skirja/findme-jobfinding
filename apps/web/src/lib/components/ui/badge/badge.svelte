<script lang="ts" module>
	import type { VariantProps } from 'tailwind-variants';
	import { tv } from '#lib/components/ui/merge.js';
	import { toneContainerClass } from '#lib/design/status-tone.js';

	/**
	 * Status badges (design §A.2, `#lib/design/status-tone.ts`): each tone pairs a `*-container`
	 * fill with its `on-*-container` text, so no badge depends on a raw palette colour.
	 */
	export const badgeVariants = tv({
		base: [
			'group/badge relative inline-flex h-6 w-fit shrink-0 items-center justify-center gap-1 overflow-hidden rounded-shape-sm border border-transparent px-2 text-label-md whitespace-nowrap transition-colors duration-(--dur-effects-fast) ease-effects',
			'has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&>svg]:pointer-events-none [&>svg]:size-3.5!',
			'outline-hidden focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid',
			'aria-invalid:border-destructive'
		],
		variants: {
			variant: {
				default: 'bg-primary text-primary-foreground [a]:state-layer',
				secondary: 'bg-secondary-container text-on-secondary-container [a]:state-layer',
				outline: 'border-outline-variant text-on-surface-variant [a]:state-layer',
				ghost: 'text-on-surface-variant [a]:state-layer',
				link: 'text-primary underline-offset-4 hover:underline',
				/* Status tones: one source, `toneContainerClass` (status-tone.ts). */
				neutral: `${toneContainerClass.neutral} [a]:state-layer`,
				primary: `${toneContainerClass.primary} [a]:state-layer`,
				tertiary: `${toneContainerClass.tertiary} [a]:state-layer`,
				info: `${toneContainerClass.info} [a]:state-layer`,
				success: `${toneContainerClass.success} [a]:state-layer`,
				warning: `${toneContainerClass.warning} [a]:state-layer`,
				destructive: `${toneContainerClass.destructive} [a]:state-layer`
			}
		},
		defaultVariants: {
			variant: 'default'
		}
	});

	export type BadgeVariant = VariantProps<typeof badgeVariants>['variant'];
</script>

<script lang="ts">
	import { cn } from '#lib/components/ui/merge.js';
	import type { WithElementRef } from '#lib/utils.js';
	import type { HTMLAnchorAttributes } from 'svelte/elements';

	let {
		ref = $bindable(null),
		href,
		class: className,
		variant = 'default',
		children,
		...restProps
	}: WithElementRef<HTMLAnchorAttributes> & {
		variant?: BadgeVariant;
	} = $props();
</script>

<svelte:element
	this={href ? 'a' : 'span'}
	bind:this={ref}
	data-slot="badge"
	{href}
	class={cn(badgeVariants({ variant }), className)}
	{...restProps}
>
	{@render children?.()}
</svelte:element>
