<script lang="ts">
	import { resolve } from '$app/paths';
	import BadgeCheckIcon from '@lucide/svelte/icons/badge-check';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { urlState, type Param } from '#lib/url-state.svelte.js';
	import BadgesSection from './BadgesSection.svelte';
	import { createClock } from './clock';
	import { assessmentErrorMessage } from './errors';
	import { assessmentTitle, startState } from './labels';
	import { createAssessmentsQuery } from './queries';
	import { parseSkillFilter } from './schemas';

	/**
	 * The seeker's skill assessments (FR-631, FR-636): one per profile skill, with the attempts,
	 * the best score and whether it is passed, filtered by one skill kept in `?skill_id=` (urlState); the
	 * badges earned so far below (FR-637). The clock keeps each card's button current, so an
	 * open session that expires while the page is open turns from resume to start.
	 */
	/** `?skill_id=`: a uuid, anything else reads as no filter. */
	const skillParam: Param<string> = {
		default: '',
		parse: (raw) => parseSkillFilter(raw) ?? undefined,
		serialize: (value) => value
	};
	const view = urlState({ skill_id: skillParam });
	const skillId = $derived(view.values.skill_id || null);
	/** Every assessment: the filter's options. */
	const all = createAssessmentsQuery(() => null);
	const list = createAssessmentsQuery(() => skillId);
	const clock = createClock();

	const skills = $derived((all.data ?? []).map((a) => a.skill));

	function setSkill(id: string | null) {
		void view.set({ skill_id: id ?? undefined });
	}
</script>

<svelte:head>
	<title>{m.assess_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-6">
	<PageHeader title={m.assess_title()} description={m.assess_subtitle()} />

	{#if skills.length > 0}
		<label class="flex flex-col gap-1 text-sm sm:w-72">
			<span class="text-muted-foreground">{m.assess_filter_skill()}</span>
			<NativeSelect
				value={skillId ?? ''}
				onchange={(e) => setSkill(e.currentTarget.value || null)}
				data-testid="assess-skill-filter"
			>
				<option value="">{m.assess_filter_all()}</option>
				{#each skills as s (s.id)}
					<option value={s.id}>{s.name}</option>
				{/each}
			</NativeSelect>
		</label>
	{/if}

	{#if list.isPending}
		<Loading variant="list" rows={4} />
	{:else if list.isError}
		<ErrorState title={assessmentErrorMessage(list.error)} retry={() => list.refetch()} />
	{:else if list.data.length === 0}
		{#if skillId}
			<Empty title={m.assess_empty_filtered_title()} description={m.assess_empty_filtered()}>
				{#snippet action()}
					<Button variant="outline" onclick={() => setSkill(null)}>{m.assess_show_all()}</Button>
				{/snippet}
			</Empty>
		{:else}
			<Empty title={m.assess_empty_title()} description={m.assess_empty_body()}>
				{#snippet action()}
					<a href={resolve(localized('/seeker/profile#skills'))} class={buttonVariants()}
						>{m.assess_add_skills()}</a
					>
				{/snippet}
			</Empty>
		{/if}
	{:else}
		<ul
			class="grid gap-3 sm:grid-cols-2"
			aria-label={m.assess_list_label()}
			data-testid="assess-list"
		>
			{#each list.data as a (a.id)}
				{@const phase = startState(a, clock.now, list.dataUpdatedAt)}
				<li
					class="flex flex-col gap-3 rounded-xl border p-4"
					data-testid="assess-card"
					data-skill={a.skill.name}
				>
					<div class="flex flex-wrap items-start justify-between gap-2">
						<div class="flex min-w-0 flex-col">
							<h2 class="font-semibold break-words" data-testid="assess-title">
								{assessmentTitle(a.title)}
							</h2>
						</div>
						{#if a.passed}
							<Badge variant="secondary" data-testid="assess-passed">
								<BadgeCheckIcon aria-hidden="true" />{m.assess_passed()}
							</Badge>
						{/if}
					</div>
					<p class="text-sm text-muted-foreground">
						<span data-testid="assess-attempts"
							>{m.assess_attempts({ used: a.attempts_used, max: a.max_attempts })}</span
						>
						·
						<span data-testid="assess-best"
							>{a.best_score === null
								? m.assess_no_score()
								: m.assess_best_score({ score: a.best_score })}</span
						>
					</p>
					{#if phase === 'start' || phase === 'resume'}
						<a
							href={resolve(localized(`/seeker/assessments/${a.id}`))}
							class={[
								buttonVariants({ variant: phase === 'resume' ? 'default' : 'outline' }),
								'min-h-11 sm:min-h-9'
							]}
							data-testid="assess-open"
						>
							{phase === 'resume' ? m.assess_resume() : m.assess_start()}
						</a>
					{:else}
						<Button
							disabled
							variant="outline"
							class="min-h-11 sm:min-h-9"
							data-testid="assess-open"
						>
							{phase === 'passed' ? m.assess_passed() : m.assess_exhausted()}
						</Button>
					{/if}
				</li>
			{/each}
		</ul>
	{/if}

	<BadgesSection showCta={false} />
</div>
