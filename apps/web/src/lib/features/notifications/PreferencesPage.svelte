<script lang="ts">
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { resolve } from '$app/paths';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { localized } from '#lib/nav.js';
	import ThemePreference from '#lib/features/profile/ThemePreference.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import PreferencesForm from './PreferencesForm.svelte';
	import { createPreferencesQuery } from './queries';

	const prefs = createPreferencesQuery();
</script>

<div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
	<a
		href={resolve(localized('/notifications'))}
		class={[buttonVariants({ variant: 'ghost', size: 'sm' }), 'self-start']}
	>
		<ArrowLeftIcon aria-hidden="true" />
		{m.notif_prefs_back()}
	</a>
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.notif_prefs_title()}</h1>
		<p class="text-sm text-muted-foreground">{m.notif_prefs_description()}</p>
	</div>
	{#if prefs.isPending}
		<Loading variant="lines" rows={5} />
	{:else if prefs.isError}
		<ErrorState error={prefs.error} retry={() => prefs.refetch()} />
	{:else if prefs.data}
		<div class="rounded-xl border p-6">
			<PreferencesForm preferences={prefs.data} />
		</div>
	{/if}
	<ThemePreference />
</div>
