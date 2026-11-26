<script lang="ts">
	import { mode } from 'mode-watcher';
	import { Toaster as Sonner, type ToasterProps as SonnerProps } from 'svelte-sonner';
	import { m } from '#lib/paraglide/messages.js';
	import Loader2Icon from '@lucide/svelte/icons/loader-2';
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import OctagonXIcon from '@lucide/svelte/icons/octagon-x';
	import InfoIcon from '@lucide/svelte/icons/info';
	import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';

	/*
	 * Toasts (design §A.3, §A.6): rich colours from the tone containers, a close button, an icon
	 * per type, and they sit above the bottom navigation bar (`--bottom-bar-h`, set by the shell)
	 * and the sticky CTA bar of a job (`--cta-bar-h`, set while it is docked) instead of covering
	 * them.
	 */
	let { ...restProps }: SonnerProps = $props();

	const tones = [
		'--normal-bg: var(--color-inverse-surface)',
		'--normal-text: var(--color-inverse-on-surface)',
		'--normal-border: transparent',
		'--success-bg: var(--color-success-container)',
		'--success-text: var(--color-on-success-container)',
		'--success-border: transparent',
		'--info-bg: var(--color-info-container)',
		'--info-text: var(--color-on-info-container)',
		'--info-border: transparent',
		'--warning-bg: var(--color-warning-container)',
		'--warning-text: var(--color-on-warning-container)',
		'--warning-border: transparent',
		'--error-bg: var(--color-error-container)',
		'--error-text: var(--color-on-error-container)',
		'--error-border: transparent',
		'--border-radius: var(--radius-shape-md)'
	].join('; ');

	/*
	 * svelte-sonner ships unlayered global styles (outline: none, a 40% black focus shadow, 24px
	 * buttons, 12px text) that beat the layered utilities, so the overrides below are `!`. The
	 * focus ring is the app's solid 2px outline (ADR-0036 decision 3) in a colour that reaches
	 * 3:1 on the toast, and the buttons reach 44px below `sm` (decision 4, TC-UX-104).
	 */
	const focusRing =
		'focus-visible:outline-2! focus-visible:outline-offset-2! focus-visible:outline-solid!';
	const toastButton = 'h-10! rounded-shape-full! px-4! text-label-lg! max-sm:h-11!';
</script>

<Sonner
	theme={mode.current}
	class="toaster group"
	style={tones}
	richColors
	closeButton
	closeButtonAriaLabel={m.common_close()}
	containerAriaLabel={m.notif_title()}
	offset={{ bottom: 'calc(var(--bottom-bar-h, 0px) + var(--cta-bar-h, 0px) + 24px)' }}
	mobileOffset={{
		bottom: 'calc(var(--bottom-bar-h, 0px) + var(--cta-bar-h, 0px) + 16px)',
		left: 16,
		right: 16
	}}
	toastOptions={{
		classes: {
			toast: [
				'cn-toast rounded-shape-md! font-sans text-body-md shadow-e3',
				focusRing,
				'focus-visible:outline-ring!',
				/* The toast's own text colour, for the focus ring of the buttons sitting on it. */
				'[--toast-fg:var(--normal-text)] data-[type=error]:[--toast-fg:var(--error-text)] data-[type=info]:[--toast-fg:var(--info-text)] data-[type=success]:[--toast-fg:var(--success-text)] data-[type=warning]:[--toast-fg:var(--warning-text)]'
			].join(' '),
			title: 'text-label-lg',
			description: 'text-body-sm',
			actionButton: `${toastButton} ${focusRing} focus-visible:outline-(--toast-fg)!`,
			cancelButton: `${toastButton} ${focusRing} focus-visible:outline-(--toast-fg)!`,
			closeButton: [
				/* The toast's own fill and text (inverse or tone container), so the icon keeps its
				 * contrast in every theme and on hover; the state layer gives the hover feedback. */
				'state-layer size-6! border-transparent! bg-inherit! text-inherit!',
				'after:absolute after:-inset-[11px]',
				/* At 375px the corner sits 16px from the screen edge: nudge it in so the 44px
				 * target stays on screen. */
				'max-sm:[--toast-close-button-transform:translate(-15%,-35%)]',
				focusRing,
				'focus-visible:outline-(--toast-fg)!'
			].join(' ')
		}
	}}
	{...restProps}
>
	{#snippet loadingIcon()}
		<Loader2Icon class="size-5 motion-safe:animate-spin" />
	{/snippet}
	{#snippet successIcon()}
		<CircleCheckIcon class="size-5" />
	{/snippet}
	{#snippet errorIcon()}
		<OctagonXIcon class="size-5" />
	{/snippet}
	{#snippet infoIcon()}
		<InfoIcon class="size-5" />
	{/snippet}
	{#snippet warningIcon()}
		<TriangleAlertIcon class="size-5" />
	{/snippet}
</Sonner>
