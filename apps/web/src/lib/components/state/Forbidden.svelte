<script lang="ts">
	import ShieldXIcon from '@lucide/svelte/icons/shield-x';
	import { resolve } from '$app/paths';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	let {
		asPageHeading = false
	}: {
		/** True when the state is the whole page (no other h1): the title becomes the h1. */
		asPageHeading?: boolean;
	} = $props();
</script>

<div
	class="flex flex-col items-center gap-3 rounded-shape-xl bg-surface-container-low px-6 py-12 text-center text-on-surface"
>
	<span
		class="flex size-16 items-center justify-center rounded-shape-lg bg-surface-container-highest text-on-surface-variant"
		aria-hidden="true"
	>
		<ShieldXIcon class="size-8" />
	</span>
	<svelte:element this={asPageHeading ? 'h1' : 'h2'} class="text-title-lg">
		{m.state_forbidden_title()}
	</svelte:element>
	<p class="max-w-prose text-body-md text-on-surface-variant">{m.state_forbidden_body()}</p>
	<a href={resolve(localized('/'))} class={buttonVariants({ variant: 'outline' })}>
		{m.state_forbidden_home()}
	</a>
</div>
