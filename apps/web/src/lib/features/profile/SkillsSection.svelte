<script lang="ts">
	import BadgeCheckIcon from '@lucide/svelte/icons/badge-check';
	import XIcon from '@lucide/svelte/icons/x';
	import { toast } from 'svelte-sonner';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { profileErrorMessage } from './errors';
	import { selectClass } from './form';
	import { levelLabel } from './labels';
	import {
		createAddSkill,
		createDeleteSkill,
		createSkillSearch,
		createUpdateSkill,
		createUserSkillsQuery
	} from './queries';
	import SectionCard from './SectionCard.svelte';
	import type { SkillLevel } from './types';

	const levels: SkillLevel[] = ['beginner', 'intermediate', 'advanced', 'expert'];

	const skills = createUserSkillsQuery();
	const add = createAddSkill();
	const update = createUpdateSkill();
	const remove = createDeleteSkill();

	let query = $state('');
	// The search follows the input after a short pause.
	let debounced = $state('');
	let timer: ReturnType<typeof setTimeout> | undefined;
	let level = $state<SkillLevel>('intermediate');
	const search = createSkillSearch(() => debounced);
	const owned = $derived(new Set((skills.data ?? []).map((s) => s.skill_id)));
	const results = $derived((search.data ?? []).filter((s) => !owned.has(s.id)));

	function typed(value: string) {
		query = value;
		clearTimeout(timer);
		timer = setTimeout(() => (debounced = value), 250);
	}

	async function run(action: () => Promise<unknown>, done?: string) {
		try {
			await action();
			if (done) toast.success(done);
		} catch (err) {
			toast.error(profileErrorMessage(err));
		}
	}
</script>

<SectionCard id="skills" title={m.profile_skills_title()} description={m.profile_skills_hint()}>
	<div class="flex flex-col gap-4">
		<div class="flex flex-col gap-2 sm:flex-row">
			<div class="relative flex-1">
				<Input
					type="search"
					value={query}
					oninput={(e) => typed(e.currentTarget.value)}
					placeholder={m.profile_skills_search()}
					aria-label={m.profile_skills_search()}
					autocomplete="off"
				/>
			</div>
			<select
				class={[selectClass, 'sm:w-44']}
				bind:value={level}
				aria-label={m.profile_skill_level()}
			>
				{#each levels as l (l)}
					<option value={l}>{levelLabel(l)}</option>
				{/each}
			</select>
		</div>
		{#if debounced.trim() !== ''}
			{#if search.isPending}
				<Loading rows={1} />
			{:else if results.length === 0}
				<p class="text-sm text-muted-foreground">{m.profile_skills_no_match()}</p>
			{:else}
				<ul class="flex flex-wrap gap-2" aria-label={m.profile_skills_search()}>
					{#each results as s (s.id)}
						<li>
							<Button
								variant="outline"
								size="sm"
								disabled={add.isPending}
								onclick={() =>
									run(async () => {
										await add.mutateAsync({ skillId: s.id, level });
										typed('');
										debounced = '';
									}, m.profile_saved())}
							>
								+ {s.name}
							</Button>
						</li>
					{/each}
				</ul>
			{/if}
		{/if}

		{#if skills.isPending}
			<Loading rows={2} />
		{:else if skills.isError}
			<ErrorState error={skills.error} retry={() => skills.refetch()} />
		{:else if (skills.data ?? []).length === 0}
			<Empty title={m.profile_skills_empty()} />
		{:else}
			<ul class="flex flex-col divide-y">
				{#each skills.data ?? [] as s (s.id)}
					<li class="flex flex-wrap items-center gap-2 py-2">
						<span class="font-medium">{s.name}</span>
						{#if s.verified}
							<Badge variant="secondary">
								<BadgeCheckIcon aria-hidden="true" />
								{m.profile_skills_verified()}
							</Badge>
						{/if}
						<span class="flex-1"></span>
						<select
							class={[selectClass, 'w-40']}
							value={s.level}
							aria-label={m.profile_skill_level_of({ skill: s.name })}
							onchange={(e) => {
								const value = e.currentTarget.value as SkillLevel;
								void run(() => update.mutateAsync({ id: s.id, level: value }));
							}}
						>
							{#each levels as l (l)}
								<option value={l}>{levelLabel(l)}</option>
							{/each}
						</select>
						<Button
							variant="ghost"
							size="icon"
							aria-label={m.profile_skill_remove({ skill: s.name })}
							onclick={() => run(() => remove.mutateAsync(s.id), m.profile_deleted())}
						>
							<XIcon aria-hidden="true" />
						</Button>
					</li>
				{/each}
			</ul>
		{/if}
	</div>
</SectionCard>
