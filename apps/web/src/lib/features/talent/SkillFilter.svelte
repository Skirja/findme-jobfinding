<script lang="ts">
	import { onDestroy } from 'svelte';
	import XIcon from '@lucide/svelte/icons/x';
	import { Badge } from '#lib/components/ui/badge/index.js';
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
		<span id="{id}-label" class="text-sm font-medium">{label}</span>
		<div role="group" aria-labelledby="{id}-label">
			<Badge variant="secondary" class="gap-1 pr-1">
				{value.name}
				<button
					type="button"
					class="rounded-sm p-0.5 hover:bg-muted"
					aria-label={m.talent_filter_skill_remove({ skill: value.name })}
					onclick={() => onchange(null)}
				>
					<XIcon class="size-3" aria-hidden="true" />
				</button>
			</Badge>
		</div>
	{:else}
		<label for={id} class="text-sm font-medium">{label}</label>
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
				<p class="text-sm text-muted-foreground">{m.jobs_skills_searching()}</p>
			{:else if search.isError}
				<p class="text-sm text-destructive">{m.jobs_skills_error()}</p>
			{:else if results.length === 0}
				<p class="text-sm text-muted-foreground">{m.jobs_skills_no_match()}</p>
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
