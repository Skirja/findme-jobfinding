<script lang="ts">
	import { setMode, userPrefersMode } from 'mode-watcher';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as RadioGroup from '#lib/components/ui/radio-group/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import SectionCard from './SectionCard.svelte';

	/**
	 * The theme choice of the settings pages (design-system-22, ADR-0037): the top bar toggles
	 * light and dark, and "Sistem" lives here, so the page can follow the device again. The
	 * choice is kept on this device by mode-watcher.
	 */
	type Choice = 'light' | 'dark' | 'system';
	const choices: { value: Choice; label: () => string }[] = [
		{ value: 'light', label: m.profile_settings_theme_light },
		{ value: 'dark', label: m.profile_settings_theme_dark },
		{ value: 'system', label: m.profile_settings_theme_system }
	];
	const isChoice = (v: string): v is Choice => choices.some((c) => c.value === v);
</script>

<SectionCard title={m.profile_settings_theme_title()} description={m.profile_settings_theme_body()}>
	<RadioGroup.Root
		value={userPrefersMode.current}
		onValueChange={(v) => {
			if (isChoice(v)) setMode(v);
		}}
		aria-label={m.profile_settings_theme_title()}
		class="flex flex-wrap gap-x-6 gap-y-3"
		data-testid="theme-preference"
	>
		{#each choices as c (c.value)}
			<div class="flex min-h-11 items-center gap-3">
				<RadioGroup.Item value={c.value} id="theme-{c.value}" />
				<Label for="theme-{c.value}" class="font-normal">{c.label()}</Label>
			</div>
		{/each}
	</RadioGroup.Root>
</SectionCard>
