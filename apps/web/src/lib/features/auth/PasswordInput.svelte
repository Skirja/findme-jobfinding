<script lang="ts">
	import EyeIcon from '@lucide/svelte/icons/eye';
	import EyeOffIcon from '@lucide/svelte/icons/eye-off';
	import type { HTMLInputAttributes } from 'svelte/elements';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { Input } from '#lib/components/ui/input/index.js';
	import { cn } from '#lib/components/ui/merge.js';
	import { m } from '#lib/paraglide/messages.js';

	/**
	 * A password field with a show/hide toggle (auth-comms-05, design doc §B.15). The toggle is an
	 * icon button with a constant name and `aria-pressed`, so assistive tech hears its state; its
	 * name never repeats the field label, so the label still finds only the field. Spread the
	 * Form.Control props on it like on `Input`.
	 */
	type Props = Omit<HTMLInputAttributes, 'type' | 'value' | 'files'> & { value?: string };

	let { value = $bindable(''), class: className, ...rest }: Props = $props();

	let visible = $state(false);
</script>

<div class="relative">
	<Input
		{...rest}
		type={visible ? 'text' : 'password'}
		autocapitalize="off"
		spellcheck="false"
		bind:value
		class={cn('pr-12', className)}
	/>
	<IconButton
		type="button"
		size="icon-sm"
		label={m.auth_password_show()}
		tooltip={visible ? m.auth_password_hide() : m.auth_password_show()}
		aria-pressed={visible}
		aria-controls={rest.id}
		class="absolute top-1/2 right-1 -translate-y-1/2 max-sm:right-0"
		onclick={() => (visible = !visible)}
	>
		{#if visible}
			<EyeOffIcon aria-hidden="true" />
		{:else}
			<EyeIcon aria-hidden="true" />
		{/if}
	</IconButton>
</div>
