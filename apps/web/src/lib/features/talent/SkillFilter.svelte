<script lang="ts">
	import { onDestroy } from 'svelte';
	import XIcon from '@lucide/svelte/icons/x';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { createSkillSearch } from '#lib/features/profile/queries.js';
	import { m } from '#lib/paraglide/messages.js';
	import type { FilterSkill } from './types';

	/**
	 * Picks one skill of the master list (User `GET /users/skills`) as a talent filter: a search
	 * box with results, and the chosen skill as a removable badge.
	 */
	let {
		id,
		label,
		value,
		onchange
	}: {
		id: string;
		label: string;
		value: FilterSkill | null;
		onchange: (skill: FilterSkill | null) => void;
	} = $props();

	let query = $state('');
	let debounced = $state('');
	let timer: ReturnType<typeof setTimeout> | undefined;
	const search = createSkillSearch(() => debounced);
	const results = $derived((search.data ?? []).slice(0, 8));

	// A pending search of a destroyed filter is dropped.
	onDestroy(() => clearTimeout(timer));

	function typed(text: string) {
		query = text;
		clearTimeout(timer);
		timer = setTimeout(() => (debounced = text), 250);
	}

	function pick(s: FilterSkill) {
		clearTimeout(timer);
		query = '';
		debounced = '';
		onchange({ id: s.id, name: s.name });
	}
</script>

<div class="flex flex-col gap-2">
	{#if value}
		<span id="{id}-label" class="text-label-lg text-on-surface">{label}</span>
		<div role="group" aria-labelledby="{id}-label">
			<span
				class="inline-flex min-h-8 max-w-full min-w-0 items-center gap-1 rounded-shape-sm bg-secondary-container py-1 pr-1 pl-3 text-label-lg text-on-secondary-container"
			>
				<span class="min-w-0 wrap-anywhere">{value.name}</span>
				<IconButton
					size="icon-chip"
					class="text-on-secondary-container"
					label={m.talent_filter_skill_remove({ skill: value.name })}
					onclick={() => onchange(null)}
				>
					<XIcon aria-hidden="true" />
				</IconButton>
			</span>
		</div>
	{:else}
		<label for={id} class="text-label-lg text-on-surface">{label}</label>
		<Input
			{id}
			type="search"
			value={query}
			oninput={(e) => typed(e.currentTarget.value)}
			placeholder={m.jobs_skills_search()}
			autocomplete="off"
		/>
		{#if debounced.trim() !== ''}
			{#if search.isPending}
				<p class="text-body-sm text-on-surface-variant">{m.jobs_skills_searching()}</p>
			{:else if search.isError}
				<p class="text-body-sm text-destructive">{m.jobs_skills_error()}</p>
			{:else if results.length === 0}
				<p class="text-body-sm text-on-surface-variant">{m.jobs_skills_no_match()}</p>
			{:else}
				<ul class="flex flex-wrap gap-2" aria-label={m.jobs_skills_results({ label })}>
					{#each results as s (s.id)}
						<li>
							<Button variant="outline" size="sm" onclick={() => pick(s)}>{s.name}</Button>
						</li>
					{/each}
				</ul>
			{/if}
		{/if}
	{/if}
</div>
