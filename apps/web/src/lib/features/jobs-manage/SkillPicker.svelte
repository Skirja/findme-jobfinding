<script lang="ts">
	import XIcon from '@lucide/svelte/icons/x';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { createSkillSearch } from '#lib/features/profile/queries.js';
	import { m } from '#lib/paraglide/messages.js';
	import { LIMITS } from './schemas';
	import type { PickedSkill } from './types';

	/**
	 * Picks skills of the master list (User `GET /users/skills`) for a job: a search box with
	 * results to add, and the chosen skills as removable badges. `exclude` hides skills chosen
	 * in the other list of the job.
	 */
	let {
		id,
		label,
		value = $bindable(),
		exclude = [],
		invalid = false
	}: {
		id: string;
		label: string;
		value: PickedSkill[];
		exclude?: PickedSkill[];
		invalid?: boolean;
	} = $props();

	let query = $state('');
	// The search follows the input after a short pause.
	let debounced = $state('');
	let timer: ReturnType<typeof setTimeout> | undefined;
	const search = createSkillSearch(() => debounced);
	const taken = $derived(new Set([...value, ...exclude].map((s) => s.id)));
	const results = $derived((search.data ?? []).filter((s) => !taken.has(s.id)).slice(0, 12));
	const full = $derived(value.length >= LIMITS.skillsMax);

	function typed(text: string) {
		query = text;
		clearTimeout(timer);
		timer = setTimeout(() => (debounced = text), 250);
	}

	function add(s: PickedSkill) {
		if (full) return;
		value = [...value, { id: s.id, name: s.name }];
		query = '';
		debounced = '';
	}

	function remove(skillId: string) {
		value = value.filter((s) => s.id !== skillId);
	}
</script>

<div class="flex flex-col gap-2">
	<label for={id} class="text-sm font-medium">{label}</label>
	<Input
		{id}
		type="search"
		value={query}
		oninput={(e) => typed(e.currentTarget.value)}
		placeholder={m.jobs_skills_search()}
		autocomplete="off"
		disabled={full}
		aria-invalid={invalid || undefined}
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
						<Button variant="outline" size="sm" onclick={() => add(s)}>+ {s.name}</Button>
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
	{#if value.length > 0}
		<ul class="flex flex-wrap gap-2" aria-label={label}>
			{#each value as s (s.id)}
				<li>
					<Badge variant="secondary" class="gap-1 pr-1">
						{s.name || m.jobs_skill_unknown()}
						<button
							type="button"
							class="rounded-sm p-0.5 hover:bg-muted"
							aria-label={m.jobs_skill_remove({ skill: s.name || m.jobs_skill_unknown() })}
							onclick={() => remove(s.id)}
						>
							<XIcon class="size-3" aria-hidden="true" />
						</button>
					</Badge>
				</li>
			{/each}
		</ul>
	{/if}
	<p class="text-xs text-muted-foreground">
		{m.jobs_skills_count({ count: value.length, max: LIMITS.skillsMax })}
	</p>
</div>
