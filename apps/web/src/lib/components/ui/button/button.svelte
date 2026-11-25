<script lang="ts" module>
	import type { VariantProps } from 'tailwind-variants';
	import { cn, tv } from '#lib/components/ui/merge.js';
	import type { WithElementRef } from '#lib/utils.js';
	import type { HTMLAnchorAttributes, HTMLButtonAttributes } from 'svelte/elements';

	/**
	 * FINDME Expressive buttons (design §A.3, §A.5): the rest shape is a pill sized per height and
	 * morphs to a smaller corner while pressed (spring-fast). Hover and press use the `state-layer`
	 * overlay rather than a lighter fill. Every size reaches a 44px target below `sm` (TC-UX-104).
	 */
	export const buttonVariants = tv({
		base: [
			'group/button relative isolate inline-flex shrink-0 items-center justify-center whitespace-nowrap select-none',
			'border border-transparent bg-clip-padding text-label-lg',
			/* Square hit area over the whole border box: rounded corners must not shrink the target. */
			'after:absolute after:-inset-px',
			/* The corner morph rides the fast spring; colour and shadow use effects (no overshoot, §A.6). */
			'[transition:border-radius_var(--dur-spring-fast)_var(--ease-spring-fast),background-color_var(--dur-effects-fast)_var(--ease-effects),color_var(--dur-effects-fast)_var(--ease-effects),border-color_var(--dur-effects-fast)_var(--ease-effects),box-shadow_var(--dur-effects-fast)_var(--ease-effects)]',
			'outline-hidden focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid',
			'aria-invalid:border-destructive',
			'disabled:pointer-events-none disabled:text-on-surface/38 aria-disabled:pointer-events-none aria-disabled:text-on-surface/38',
			"[&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-[18px]"
		],
		variants: {
			variant: {
				default:
					'state-layer bg-primary text-primary-foreground hover:shadow-e1 disabled:bg-on-surface/12 disabled:shadow-none aria-disabled:bg-on-surface/12',
				tonal:
					'state-layer bg-secondary-container text-on-secondary-container disabled:bg-on-surface/12 aria-disabled:bg-on-surface/12',
				secondary:
					'state-layer bg-secondary-container text-on-secondary-container disabled:bg-on-surface/12 aria-disabled:bg-on-surface/12',
				outline:
					'state-layer border-outline-variant bg-transparent text-on-surface-variant aria-expanded:bg-secondary-container aria-expanded:text-on-secondary-container disabled:border-on-surface/12',
				ghost:
					'state-layer bg-transparent text-on-surface-variant aria-expanded:bg-secondary-container aria-expanded:text-on-secondary-container',
				destructive:
					'state-layer bg-destructive text-destructive-foreground hover:shadow-e1 disabled:bg-on-surface/12 disabled:shadow-none aria-disabled:bg-on-surface/12',
				link: 'text-primary underline-offset-4 hover:underline'
			},
			size: {
				default:
					'h-10 gap-2 rounded-shape-lg-plus px-4 active:not-aria-[haspopup]:rounded-shape-sm has-data-[icon=inline-end]:pr-3 has-data-[icon=inline-start]:pl-3 max-sm:min-h-11 max-sm:rounded-[22px]',
				xs: "h-6 gap-1 rounded-shape-md px-2.5 text-label-md active:not-aria-[haspopup]:rounded-shape-xs has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2 max-sm:min-h-11 max-sm:min-w-11 max-sm:rounded-[22px] [&_svg:not([class*='size-'])]:size-3.5",
				sm: "h-8 gap-1.5 rounded-shape-lg px-3 active:not-aria-[haspopup]:rounded-shape-sm has-data-[icon=inline-end]:pr-2.5 has-data-[icon=inline-start]:pl-2.5 max-sm:min-h-11 max-sm:min-w-11 max-sm:rounded-[22px] [&_svg:not([class*='size-'])]:size-4",
				lg: "h-14 gap-2 rounded-shape-xl px-6 text-title-md active:not-aria-[haspopup]:rounded-shape-md has-data-[icon=inline-end]:pr-5 has-data-[icon=inline-start]:pl-5 [&_svg:not([class*='size-'])]:size-5",
				xl: "h-16 gap-3 rounded-shape-xl-plus px-8 text-title-lg active:not-aria-[haspopup]:rounded-shape-lg lg:h-24 lg:rounded-shape-2xl lg:px-12 lg:text-headline-sm lg:active:not-aria-[haspopup]:rounded-shape-xl [&_svg:not([class*='size-'])]:size-6",
				/* Icon buttons: 40px with a 48px target (§C U1); 44px pills below `sm`. */
				icon: 'size-10 rounded-shape-lg-plus after:-inset-[5px] active:not-aria-[haspopup]:rounded-shape-md max-sm:size-11 max-sm:rounded-[22px]',
				'icon-xs':
					"size-6 rounded-shape-md active:not-aria-[haspopup]:rounded-shape-xs max-sm:size-11 max-sm:rounded-[22px] [&_svg:not([class*='size-'])]:size-3.5",
				'icon-sm':
					"size-8 rounded-shape-lg after:-inset-[9px] active:not-aria-[haspopup]:rounded-shape-sm max-sm:size-11 max-sm:rounded-[22px] max-sm:after:-inset-[5px] [&_svg:not([class*='size-'])]:size-4",
				'icon-lg':
					"size-12 rounded-shape-xl active:not-aria-[haspopup]:rounded-shape-md [&_svg:not([class*='size-'])]:size-6",
				/* The remove "X" inside a chip: 24px at every width, 44px target (employer-14). */
				'icon-chip':
					"size-6 rounded-shape-full after:-inset-[11px] [&_svg:not([class*='size-'])]:size-4"
			}
		},
		defaultVariants: {
			variant: 'default',
			size: 'default'
		}
	});

	export type ButtonVariant = VariantProps<typeof buttonVariants>['variant'];
	export type ButtonSize = VariantProps<typeof buttonVariants>['size'];

	export type ButtonProps = WithElementRef<HTMLButtonAttributes> &
		WithElementRef<HTMLAnchorAttributes> & {
			variant?: ButtonVariant;
			size?: ButtonSize;
		};
</script>

<script lang="ts">
	let {
		class: className,
		variant = 'default',
		size = 'default',
		ref = $bindable(null),
		href = undefined,
		type = 'button',
		disabled,
		children,
		...restProps
	}: ButtonProps = $props();
</script>

{#if href}
	<a
		bind:this={ref}
		data-slot="button"
		class={cn(buttonVariants({ variant, size }), className)}
		href={disabled ? undefined : href}
		aria-disabled={disabled}
		role={disabled ? 'link' : undefined}
		tabindex={disabled ? -1 : undefined}
		{...restProps}
	>
		{@render children?.()}
	</a>
{:else}
	<button
		bind:this={ref}
		data-slot="button"
		class={cn(buttonVariants({ variant, size }), className)}
		{type}
		{disabled}
		{...restProps}
	>
		{@render children?.()}
	</button>
{/if}
