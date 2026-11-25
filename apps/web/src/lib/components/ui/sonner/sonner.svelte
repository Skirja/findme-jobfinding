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
	 * per type, and on phones they sit above the bottom navigation bar (`--bottom-bar-h`, set by
	 * the shell) instead of covering it.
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
</script>

<Sonner
	theme={mode.current}
	class="toaster group"
	style={tones}
	richColors
	closeButton
	closeButtonAriaLabel={m.common_close()}
	containerAriaLabel={m.notif_title()}
	mobileOffset={{ bottom: 'calc(var(--bottom-bar-h, 0px) + 16px)', left: 16, right: 16 }}
	toastOptions={{
		classes: {
			toast: 'cn-toast rounded-shape-md! font-sans text-body-md shadow-e3',
			title: 'text-label-lg',
			description: 'text-body-sm',
			actionButton: 'rounded-shape-full! text-label-lg',
			cancelButton: 'rounded-shape-full! text-label-lg'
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
