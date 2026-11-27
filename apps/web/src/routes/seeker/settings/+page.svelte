<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { Button } from '#lib/components/ui/button/index.js';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { profileErrorMessage } from '#lib/features/profile/errors.js';
	import PreferencesForm from '#lib/features/profile/PreferencesForm.svelte';
	import SectionCard from '#lib/features/profile/SectionCard.svelte';
	import ThemePreference from '#lib/features/profile/ThemePreference.svelte';
	import { createProfileQuery, createUpdateProfile } from '#lib/features/profile/queries.js';
	import { rememberLocale } from '#lib/i18n.js';
	import { getLocale, setLocale, type Locale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';

	const profile = createProfileQuery();
	const update = createUpdateProfile();
	const options: { locale: Locale; name: string }[] = [
		{ locale: 'id', name: 'Bahasa Indonesia' },
		{ locale: 'en', name: 'English' }
	];

	/** Saves the language to the profile (FR-1202), then switches the UI to it. */
	async function chooseLanguage(locale: Locale) {
		try {
			await update.mutateAsync({ language: locale });
			rememberLocale(locale);
			if (locale !== getLocale()) setLocale(locale);
			else toast.success(m.profile_saved());
		} catch (err) {
			toast.error(profileErrorMessage(err));
		}
	}
</script>

<svelte:head>
	<title>{m.profile_settings_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
	<h1 class="text-3xl font-extrabold tracking-tight">{m.profile_settings_title()}</h1>
	{#if profile.isPending}
		<Loading rows={4} />
	{:else if profile.isError}
		<ErrorState error={profile.error} retry={() => profile.refetch()} />
	{:else if profile.data}
		{@const p = profile.data}
		<SectionCard
			title={m.profile_settings_language_title()}
			description={m.profile_settings_language_body()}
		>
			<div
				class="flex flex-wrap gap-2"
				role="radiogroup"
				aria-label={m.profile_settings_language_title()}
			>
				{#each options as o (o.locale)}
					<Button
						role="radio"
						aria-checked={p.language === o.locale}
						variant={p.language === o.locale ? 'default' : 'outline'}
						disabled={update.isPending}
						lang={o.locale}
						onclick={() => chooseLanguage(o.locale)}
					>
						{o.name}
					</Button>
				{/each}
			</div>
		</SectionCard>
		<SectionCard title={m.profile_prefs_title()} description={m.profile_prefs_body()}>
			<PreferencesForm preferences={p.preferences} />
		</SectionCard>
	{/if}
	<ThemePreference />
</div>
