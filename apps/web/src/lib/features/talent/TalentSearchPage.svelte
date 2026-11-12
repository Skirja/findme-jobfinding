<script lang="ts">
	import UsersIcon from '@lucide/svelte/icons/users';
	import { resolve } from '$app/paths';
	import { isApiError } from '#lib/api/errors.js';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import Pager from '#lib/features/billing/Pager.svelte';
	import {
		createMyOrganizationQuery,
		isNoOrganization
	} from '#lib/features/organization/queries.js';
	import { selectClass } from '#lib/features/profile/form.js';
	import { employmentLabel, experienceLevelLabel } from '#lib/features/profile/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import CandidateCard from './CandidateCard.svelte';
	import { isNoTalentPlan, isRoleRefused } from './errors';
	import InviteDialog from './InviteDialog.svelte';
	import { CITY_MAX, emptyFilter, isFiltered, Q_MAX, scoreFieldInvalid } from './params';
	import { createTalentSearchQuery } from './queries';
	import SkillFilter from './SkillFilter.svelte';
	import type {
		EmploymentType,
		ExperienceLevel,
		FilterSkill,
		TalentCandidate,
		TalentFilter
	} from './types';

	/**
	 * The employer's talent pool (FR-361, FR-363): seekers who opted in, filtered by keyword,
	 * skill, AI badge, ATS score, city and job preferences, with an invite dialog (FR-362). A
	 * plan without the talent pool sees the upgrade prompt.
	 */
	const employmentTypes: EmploymentType[] = [
		'internship',
		'full_time',
		'part_time',
		'contract',
		'freelance'
	];
	const experienceLevels: ExperienceLevel[] = ['internship', 'entry_level'];

	const org = createMyOrganizationQuery();
	let filter = $state<TalentFilter>(emptyFilter());
	// The text inputs apply on submit; the choices apply at once.
	let q = $state('');
	let city = $state('');
	let scoreInput = $state<number | null | undefined>(null);
	let inviting = $state<{ user_id: string; full_name: string } | null>(null);

	const talent = createTalentSearchQuery(() => filter);
	const items = $derived(talent.data?.items ?? []);
	const totalPages = $derived(talent.data?.meta.total_pages ?? 0);
	const scoreInvalid = $derived(scoreFieldInvalid(scoreInput));
	const upsell = $derived(isNoTalentPlan(talent.error));
	const roleRefused = $derived(isRoleRefused(talent.error));
	const noOrganization = $derived(
		(org.isError && isNoOrganization(org.error)) ||
			(isApiError(talent.error) && talent.error.code === 'ORGANIZATION_NOT_FOUND')
	);

	// A page past the end (candidates left meanwhile) has no rows and no total: go back to
	// the first page.
	$effect(() => {
		if (filter.page > 1 && talent.data && !talent.isPlaceholderData && talent.data.meta.total === 0)
			filter.page = 1;
	});

	function refilter(change: Partial<TalentFilter>) {
		filter = { ...filter, ...change, page: 1 };
	}

	function submit(e: SubmitEvent) {
		e.preventDefault();
		if (scoreInvalid) return;
		const next = { ...filter, q, city, minAtsScore: scoreInput ?? null, page: 1 };
		// The same filters again refresh the results instead of doing nothing.
		if (JSON.stringify(next) === JSON.stringify(filter)) void talent.refetch();
		else filter = next;
	}

	function reset() {
		q = '';
		city = '';
		scoreInput = null;
		filter = emptyFilter();
	}

	function setSkill(skill: FilterSkill | null) {
		refilter({ skill });
	}

	function setBadgeSkill(badgeSkill: FilterSkill | null) {
		refilter({ badgeSkill });
	}

	function invite(c: TalentCandidate) {
		inviting = { user_id: c.user_id, full_name: c.full_name };
	}
</script>

<svelte:head>
	<title>{m.talent_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-6xl flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.talent_title()}</h1>
		<p class="text-muted-foreground">{m.talent_subtitle()}</p>
	</div>

	{#if org.isPending}
		<Loading rows={6} />
	{:else if noOrganization}
		<div class="flex flex-col items-start gap-3 rounded-xl border px-6 py-8">
			<p>{m.jobs_err_no_organization()}</p>
			<a href={resolve(localized('/employer/organization'))} class={buttonVariants()}>
				{m.jobs_create_organization()}
			</a>
		</div>
	{:else if org.isError}
		<ErrorState error={org.error} retry={() => org.refetch()} />
	{:else if roleRefused}
		<Forbidden />
	{:else if upsell}
		<div
			class="flex flex-col items-center gap-3 rounded-xl border px-6 py-12 text-center"
			data-testid="talent-upsell"
		>
			<UsersIcon class="size-10 text-muted-foreground" aria-hidden="true" />
			<h2 class="text-lg font-semibold">{m.talent_upsell_title()}</h2>
			<p class="max-w-prose text-sm text-muted-foreground">{m.talent_upsell_body()}</p>
			<a href={resolve(localized('/employer/billing'))} class={buttonVariants()}>
				{m.talent_upsell_cta()}
			</a>
		</div>
	{:else}
		<div class="grid grid-cols-1 gap-6 lg:grid-cols-[18rem_minmax(0,1fr)]">
			<aside
				class="flex min-w-0 flex-col gap-4 rounded-xl border p-4"
				aria-label={m.talent_filters()}
			>
				<form class="flex flex-col gap-4" onsubmit={submit} novalidate>
					<div class="flex flex-col gap-2">
						<Label for="talent-q">{m.talent_filter_q()}</Label>
						<Input
							id="talent-q"
							type="search"
							maxlength={Q_MAX}
							placeholder={m.talent_filter_q_placeholder()}
							bind:value={q}
							data-testid="talent-q"
						/>
					</div>
					<div class="flex flex-col gap-2">
						<Label for="talent-city">{m.talent_filter_city()}</Label>
						<Input
							id="talent-city"
							maxlength={CITY_MAX}
							placeholder={m.talent_filter_city_placeholder()}
							bind:value={city}
							data-testid="talent-city"
						/>
					</div>
					<div class="flex flex-col gap-2">
						<Label for="talent-score">{m.talent_filter_min_ats()}</Label>
						<Input
							id="talent-score"
							type="number"
							inputmode="numeric"
							min={0}
							max={100}
							step={1}
							bind:value={scoreInput}
							aria-invalid={scoreInvalid || undefined}
							aria-describedby={scoreInvalid ? 'talent-score-error' : undefined}
							data-testid="talent-min-ats"
						/>
						{#if scoreInvalid}
							<p id="talent-score-error" class="text-sm text-destructive">
								{m.talent_v_score()}
							</p>
						{/if}
					</div>
					<Button type="submit" disabled={scoreInvalid} data-testid="talent-apply">
						{m.talent_filter_apply()}
					</Button>
				</form>
				<div class="flex flex-col gap-2">
					<Label for="talent-employment">{m.talent_filter_employment()}</Label>
					<select
						id="talent-employment"
						class={selectClass}
						value={filter.employmentType ?? ''}
						onchange={(e) =>
							refilter({
								employmentType: (e.currentTarget.value || null) as EmploymentType | null
							})}
						data-testid="talent-employment"
					>
						<option value="">{m.talent_filter_any()}</option>
						{#each employmentTypes as t (t)}
							<option value={t}>{employmentLabel(t)}</option>
						{/each}
					</select>
				</div>
				<div class="flex flex-col gap-2">
					<Label for="talent-level">{m.talent_filter_level()}</Label>
					<select
						id="talent-level"
						class={selectClass}
						value={filter.experienceLevel ?? ''}
						onchange={(e) =>
							refilter({
								experienceLevel: (e.currentTarget.value || null) as ExperienceLevel | null
							})}
						data-testid="talent-level"
					>
						<option value="">{m.talent_filter_any()}</option>
						{#each experienceLevels as l (l)}
							<option value={l}>{experienceLevelLabel(l)}</option>
						{/each}
					</select>
				</div>
				<SkillFilter
					id="talent-skill"
					label={m.talent_filter_skill()}
					value={filter.skill}
					onchange={setSkill}
				/>
				<SkillFilter
					id="talent-badge"
					label={m.talent_filter_badge()}
					value={filter.badgeSkill}
					onchange={setBadgeSkill}
				/>
				<Button variant="outline" onclick={reset} data-testid="talent-reset">
					{m.talent_filter_reset()}
				</Button>
			</aside>

			<section class="flex min-w-0 flex-col gap-4" aria-live="polite" aria-busy={talent.isFetching}>
				{#if talent.isPending}
					<Loading rows={6} />
				{:else if talent.isError}
					<ErrorState error={talent.error} retry={() => talent.refetch()} />
				{:else if items.length === 0}
					<Empty
						title={m.talent_empty_title()}
						description={isFiltered(filter) ? m.talent_empty_filtered() : m.talent_empty_body()}
					>
						{#snippet action()}
							{#if isFiltered(filter)}
								<Button variant="outline" onclick={reset}>{m.talent_filter_reset()}</Button>
							{/if}
						{/snippet}
					</Empty>
					<!-- A page whose candidates all left User meanwhile still counts them (ADR-0028). -->
					<Pager bind:page={filter.page} total={totalPages} />
				{:else}
					<p class="text-sm text-muted-foreground" data-testid="talent-total">
						{m.talent_total({ count: talent.data.meta.total })}
					</p>
					<ul class="grid grid-cols-1 gap-4 xl:grid-cols-2">
						{#each items as c (c.user_id)}
							<CandidateCard candidate={c} oninvite={invite} />
						{/each}
					</ul>
					<Pager bind:page={filter.page} total={totalPages} />
				{/if}
			</section>
		</div>
	{/if}
</div>

<InviteDialog bind:candidate={inviting} />
