<script lang="ts">
	import { tick } from 'svelte';
	import XIcon from '@lucide/svelte/icons/x';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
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
	 * in the other list of the job. Enter in the search adds the first result and never submits
	 * the job form (employer-06). Adding or removing a skill unmounts the button that did it, so
	 * focus moves on: to the search after an add (or the new chip once the list is full), to the
	 * next chip after a remove (or the search when none is left).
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
	let chips: HTMLUListElement | null = null;
	const keepChips = (node: HTMLUListElement) => {
		chips = node;
		return () => {
			if (chips === node) chips = null;
		};
	};

	function chipButtons(): HTMLButtonElement[] {
		return [...(chips?.querySelectorAll<HTMLButtonElement>('button') ?? [])];
	}

	function focusSearch() {
		document.getElementById(id)?.focus();
	}

	function typed(text: string) {
		query = text;
		clearTimeout(timer);
		timer = setTimeout(() => (debounced = text), 250);
	}

	async function add(s: PickedSkill) {
		if (full) return;
		value = [...value, { id: s.id, name: s.name }];
		query = '';
		debounced = '';
		await tick();
		if (full) chipButtons().at(-1)?.focus();
		else focusSearch();
	}

	async function remove(skillId: string) {
		const index = value.findIndex((s) => s.id === skillId);
		value = value.filter((s) => s.id !== skillId);
		await tick();
		const rest = chipButtons();
		const next = rest[Math.min(index, rest.length - 1)];
		if (next) next.focus();
		else focusSearch();
	}

	function keydown(event: KeyboardEvent & { currentTarget: HTMLInputElement }) {
		if (event.key !== 'Enter') return;
		event.preventDefault();
		// Only results of what is in the box now: a slower search may still show older ones.
		const first = results[0];
		if (first && debounced === query && query.trim() !== '') void add(first);
	}
</script>

<div class="flex flex-col gap-2">
	<label for={id} class="text-label-lg text-on-surface">{label}</label>
	<Input
		{id}
		type="search"
		value={query}
		oninput={(e) => typed(e.currentTarget.value)}
		onkeydown={keydown}
		placeholder={m.jobs_skills_search()}
		autocomplete="off"
		disabled={full}
		aria-invalid={invalid || undefined}
	/>
	{#if debounced.trim() !== ''}
		{#if search.isPending}
			<p class="text-body-md text-on-surface-variant">{m.jobs_skills_searching()}</p>
		{:else if search.isError}
			<p class="text-body-md text-destructive">{m.jobs_skills_error()}</p>
		{:else if results.length === 0}
			<p class="text-body-md text-on-surface-variant">{m.jobs_skills_no_match()}</p>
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
		<ul class="flex flex-wrap gap-2" aria-label={label} {@attach keepChips}>
			{#each value as s (s.id)}
				<li>
					<Badge variant="secondary" class="gap-1 pr-1">
						{s.name || m.jobs_skill_unknown()}
						<IconButton
							size="icon-chip"
							label={m.jobs_skill_remove({ skill: s.name || m.jobs_skill_unknown() })}
							onclick={() => remove(s.id)}
						>
							<XIcon aria-hidden="true" />
						</IconButton>
					</Badge>
				</li>
			{/each}
		</ul>
	{/if}
	<p class="text-body-sm text-on-surface-variant">
		{m.jobs_skills_count({ count: value.length, max: LIMITS.skillsMax })}
	</p>
</div>
