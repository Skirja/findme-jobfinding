<script lang="ts">
	import BadgeCheckIcon from '@lucide/svelte/icons/badge-check';
	import XIcon from '@lucide/svelte/icons/x';
	import { toast } from 'svelte-sonner';
	import { ConfirmAction, NativeSelect } from '#lib/components/patterns/index.js';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { toastAction } from './actions';
	import { levelLabel } from './labels';
	import {
		createAddSkill,
		createDeleteSkill,
		createSkillSearch,
		createUpdateSkill,
		createUserSkillsQuery
	} from './queries';
	import SectionCard from './SectionCard.svelte';
	import SectionEmpty from './SectionEmpty.svelte';
	import type { SkillLevel, UserSkill } from './types';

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
	let deleting = $state<UserSkill | null>(null);
	let deleteOpen = $state(false);
	const search = createSkillSearch(() => debounced);
	const owned = $derived(new Set((skills.data ?? []).map((s) => s.skill_id)));
	const results = $derived((search.data ?? []).filter((s) => !owned.has(s.id)));

	function typed(value: string) {
		query = value;
		clearTimeout(timer);
		timer = setTimeout(() => (debounced = value), 250);
	}

	/** The skill that takes focus once the one being removed is gone. */
	let neighbour: string | undefined;

	function askDelete(skill: UserSkill) {
		const list = skills.data ?? [];
		const at = list.findIndex((s) => s.id === skill.id);
		neighbour = list[at + 1]?.id ?? list[at - 1]?.id;
		deleting = skill;
		deleteOpen = true;
	}

	/** After a removal: the next skill (or the one before), or the section heading. */
	function afterDelete(): HTMLElement | null {
		const row = neighbour
			? document.querySelector<HTMLElement>(`[data-skill-id="${CSS.escape(neighbour)}"]`)
			: null;
		return row ?? document.querySelector<HTMLElement>('#skills h2');
	}

	async function confirmDelete() {
		if (!deleting) return;
		await remove.mutateAsync(deleting.id);
		toast.success(m.profile_deleted());
	}

	const run = toastAction;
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
			<NativeSelect class="sm:w-44" bind:value={level} aria-label={m.profile_skill_level()}>
				{#each levels as l (l)}
					<option value={l}>{levelLabel(l)}</option>
				{/each}
			</NativeSelect>
		</div>
		{#if debounced.trim() !== ''}
			{#if search.isPending}
				<Loading rows={1} />
			{:else if results.length === 0}
				<p class="text-body-md text-on-surface-variant">{m.profile_skills_no_match()}</p>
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
			<ErrorState error={skills.error} retry={() => skills.refetch()} headingLevel={3} />
		{:else if (skills.data ?? []).length === 0}
			<SectionEmpty title={m.profile_skills_empty()} />
		{:else}
			<ul class="flex flex-col divide-y divide-outline-variant">
				{#each skills.data ?? [] as s (s.id)}
					<li class="flex items-center gap-2 py-2" data-skill-id={s.id}>
						<div class="flex min-w-0 flex-1 flex-wrap items-center gap-2">
							<span class="min-w-0 font-medium break-words">{s.name}</span>
							{#if s.verified}
								<Badge variant="secondary">
									<BadgeCheckIcon aria-hidden="true" />
									{m.profile_skills_verified()}
								</Badge>
							{/if}
						</div>
						<NativeSelect
							class="w-32 shrink-0 sm:w-40"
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
						</NativeSelect>
						<IconButton
							label={m.profile_skill_remove({ skill: s.name })}
							onclick={() => askDelete(s)}
						>
							<XIcon aria-hidden="true" />
						</IconButton>
					</li>
				{/each}
			</ul>
		{/if}
	</div>
</SectionCard>

<ConfirmAction
	bind:open={deleteOpen}
	title={m.profile_skill_delete_title()}
	objectName={deleting?.name ?? ''}
	description={deleting?.verified
		? m.profile_skill_delete_verified()
		: m.profile_skill_delete_body()}
	confirmLabel={m.profile_skill_delete_confirm()}
	pendingLabel={m.common_deleting()}
	variant="destructive"
	onconfirm={confirmDelete}
	focusAfter={afterDelete}
/>
