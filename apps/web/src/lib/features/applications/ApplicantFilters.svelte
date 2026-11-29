<script lang="ts">
	import CheckIcon from '@lucide/svelte/icons/check';
	import { onDestroy } from 'svelte';
	import KanbanIcon from '@lucide/svelte/icons/square-kanban';
	import ListIcon from '@lucide/svelte/icons/list';
	import RotateCcwIcon from '@lucide/svelte/icons/rotate-ccw';
	import SlidersIcon from '@lucide/svelte/icons/sliders-horizontal';
	import { MediaQuery } from 'svelte/reactivity';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Sheet from '#lib/components/ui/sheet/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import type { Patch, Values } from '#lib/url-state.svelte.js';
	import { NO_MIN_ATS, type applicantsParams } from './list-params';
	import { validScore } from './params';
	import StatusTabs from './StatusTabs.svelte';
	import type { ApplicantsSort, ApplicationStatus } from './types';

	type Spec = typeof applicantsParams;

	/**
	 * The filters of the applicant pipeline (FR-336, FR-340, employer-12, employer-20): status
	 * tabs, sort, skill, badge and minimum ATS score apply as soon as they change (the score while
	 * typing, after a short pause), one "Reset filter" clears them all, and the filtered total says
	 * how many applicants match. Everything is written to the URL by the owner (`onchange`). The
	 * view switch picks the list or the board (`?view=board`, design doc §B.10). Below 768px only
	 * the sort stays on the page: the skill, badge and score filters open in a bottom sheet from
	 * a "Filter" button that counts them (as in the talent search, employer-13), so the first
	 * applicant shows without scrolling past them. They still apply as soon as they change.
	 */
	let {
		values,
		skills,
		badgeSkills,
		total,
		onchange
	}: {
		values: Values<Spec>;
		skills: { id: string; name: string }[];
		badgeSkills: { id: string; name: string }[];
		/** The number of applicants that match, or null while it is unknown. */
		total: number | null;
		onchange: (patch: Patch<Spec>) => void;
	} = $props();

	/** How long the score waits after the last keystroke before it applies. */
	const SCORE_DELAY_MS = 400;

	const medium = new MediaQuery('min-width: 768px');
	let sheetOpen = $state(false);
	const board = $derived(values.view === 'board');
	/** The filters the sheet holds that are set (the sort and status stay on the page). */
	const sheetCount = $derived(
		[values.skill !== '', values.badge !== '', values.min_ats !== NO_MIN_ATS].filter(Boolean).length
	);
	const status = $derived(values.status === 'all' ? null : values.status);
	const filtered = $derived(
		values.status !== 'all' ||
			values.sort !== 'applied_at:desc' ||
			values.skill !== '' ||
			values.badge !== '' ||
			values.min_ats !== NO_MIN_ATS
	);
	// The typed score; the URL value replaces it whenever the URL changes (a reset, back).
	let score = $derived<number | null>(values.min_ats === NO_MIN_ATS ? null : values.min_ats);
	const scoreInvalid = $derived(score !== null && !validScore(score));
	let timer: ReturnType<typeof setTimeout> | undefined;
	/** The other URL values when the score was typed: a pending score only applies to them. */
	let typedOn = '';
	let sortSelect = $state<HTMLSelectElement | null>(null);
	const others = $derived(JSON.stringify({ ...values, min_ats: NO_MIN_ATS }));

	const sortOptions = $derived([
		{ value: 'applied_at:desc', label: m.apps_sort_newest() },
		{ value: 'ats_score:desc', label: m.apps_sort_ats() }
	]);
	const views = $derived([
		{ id: 'list', label: m.apps_view_list(), Icon: ListIcon },
		{ id: 'board', label: m.apps_view_board(), Icon: KanbanIcon }
	] as const);
	const skillOptions = $derived(skills.map((s) => ({ value: s.id, label: s.name })));
	const badgeOptions = $derived(badgeSkills.map((s) => ({ value: s.id, label: s.name })));

	onDestroy(() => clearTimeout(timer));

	/** Every filter change starts again at page 1 with no preview. */
	function apply(patch: Patch<Spec>) {
		onchange({ ...patch, page: undefined, selected: undefined });
	}

	/** A badge skill goes to the URL with its name, so it stays a named option (`badge_name`). */
	function chooseBadge(id: string) {
		const name = badgeSkills.find((s) => s.id === id)?.name;
		apply({ badge: id || undefined, badge_name: id ? name : undefined });
	}

	function chooseStatus(s: ApplicationStatus | null) {
		apply({ status: s ?? 'all' });
	}

	function commitScore() {
		clearTimeout(timer);
		if (score === null) apply({ min_ats: undefined });
		else if (validScore(score)) apply({ min_ats: score });
	}

	function typeScore(e: Event & { currentTarget: HTMLInputElement }) {
		const raw = e.currentTarget.value;
		score = raw === '' ? null : e.currentTarget.valueAsNumber;
		clearTimeout(timer);
		typedOn = others;
		// The URL may have changed meanwhile (Back, a link): the score never rewrites that page.
		timer = setTimeout(() => {
			if (others === typedOn) commitScore();
		}, SCORE_DELAY_MS);
	}

	/** Clears every filter; the button goes with them, so focus moves to the first filter. */
	function reset() {
		sortSelect?.focus();
		clearAll();
	}

	/** "Reset filter" in the sheet closes it: focus goes back to its "Filter" button. */
	function resetFromSheet() {
		sheetOpen = false;
		clearAll();
	}

	function clearAll() {
		clearTimeout(timer);
		apply({
			status: undefined,
			sort: undefined,
			skill: undefined,
			badge: undefined,
			badge_name: undefined,
			min_ats: undefined
		});
	}
</script>

{#snippet sortField()}
	<label class="flex flex-col gap-1 text-body-md">
		<span class="text-on-surface-variant">{m.apps_sort()}</span>
		<NativeSelect
			bind:ref={sortSelect}
			value={values.sort}
			options={sortOptions}
			onchange={(e) => apply({ sort: e.currentTarget.value as ApplicantsSort })}
			data-testid="applicants-sort"
		/>
	</label>
{/snippet}

{#snippet skillField()}
	<label class="flex flex-col gap-1 text-body-md">
		<span class="text-on-surface-variant">{m.apps_filter_skill()}</span>
		<NativeSelect
			value={values.skill}
			placeholder={m.apps_filter_skill_any()}
			options={skillOptions}
			onchange={(e) => apply({ skill: e.currentTarget.value || undefined })}
			data-testid="applicants-skill"
		/>
	</label>
{/snippet}

{#snippet badgeField()}
	<label class="flex flex-col gap-1 text-body-md">
		<span class="text-on-surface-variant">{m.apps_filter_badge()}</span>
		<NativeSelect
			value={values.badge}
			placeholder={m.apps_filter_badge_any()}
			options={badgeOptions}
			onchange={(e) => chooseBadge(e.currentTarget.value)}
			data-testid="applicants-badge-skill"
		/>
	</label>
{/snippet}

{#snippet scoreField()}
	<label class="flex flex-col gap-1 text-body-md">
		<span class="text-on-surface-variant">{m.apps_filter_min_ats()}</span>
		<Input
			type="number"
			min={0}
			max={100}
			step={1}
			inputmode="numeric"
			placeholder="0–100"
			value={score}
			oninput={typeScore}
			onchange={commitScore}
			aria-invalid={scoreInvalid}
			aria-describedby="min-ats-help"
			data-testid="applicants-min-ats"
		/>
		<span
			id="min-ats-help"
			class={['text-body-sm', scoreInvalid ? 'text-destructive' : 'text-on-surface-variant']}
		>
			{scoreInvalid ? m.apps_v_min_ats() : m.apps_filter_min_ats_hint()}
		</span>
	</label>
{/snippet}

<div class="flex flex-col gap-3">
	<div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
		{#if !board}
			<StatusTabs value={status} onChoose={chooseStatus} />
		{/if}
		<div
			class="flex shrink-0 gap-0.5 self-start lg:ml-auto lg:self-center"
			role="group"
			aria-label={m.apps_view_label()}
		>
			{#each views as v (v.id)}
				{@const on = values.view === v.id}
				<button
					type="button"
					class={[
						'state-layer inline-flex min-h-10 items-center gap-1.5 px-4 text-label-lg transition-[border-radius] duration-(--dur-spring-fast) ease-spring-fast max-sm:min-h-11',
						on
							? 'rounded-shape-full bg-secondary-container text-on-secondary-container'
							: 'rounded-shape-xs bg-surface-container-high text-on-surface-variant first:rounded-l-shape-full last:rounded-r-shape-full'
					]}
					aria-pressed={on}
					onclick={() =>
						onchange({ view: v.id === 'list' ? undefined : 'board', selected: undefined })}
				>
					{#if on}
						<CheckIcon class="size-4.5" aria-hidden="true" />
					{:else}
						<v.Icon class="size-4.5" aria-hidden="true" />
					{/if}
					{v.label}
				</button>
			{/each}
		</div>
	</div>

	{#if medium.current}
		<div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
			{@render sortField()}
			{@render skillField()}
			{@render badgeField()}
			{@render scoreField()}
		</div>
	{:else}
		<div class="flex items-end gap-2">
			<div class="min-w-0 flex-1">{@render sortField()}</div>
			<Button
				variant="outline"
				class="shrink-0"
				aria-haspopup="dialog"
				onclick={() => (sheetOpen = true)}
				data-testid="applicants-filter-trigger"
			>
				<SlidersIcon aria-hidden="true" />
				{m.apps_filters_open()}
				{#if sheetCount > 0}
					<span
						class="inline-flex min-w-5 items-center justify-center rounded-shape-full bg-primary px-1.5 text-label-sm text-primary-foreground tabular-nums"
						aria-hidden="true">{sheetCount}</span
					>
					<span class="sr-only">{m.apps_filters_active_count({ count: sheetCount })}</span>
				{/if}
			</Button>
		</div>
		<Sheet.Root bind:open={sheetOpen}>
			<Sheet.Content side="bottom" class="gap-0">
				<Sheet.Header class="pr-14">
					<Sheet.Title>{m.apps_filters_title()}</Sheet.Title>
				</Sheet.Header>
				<div class="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-4 pb-4">
					{@render skillField()}
					{@render badgeField()}
					{@render scoreField()}
				</div>
				<Sheet.Footer class="flex-row border-t border-outline-variant">
					{#if sheetCount > 0}
						<Button type="button" variant="outline" onclick={resetFromSheet}>
							{m.apps_filters_reset()}
						</Button>
					{/if}
					<Button type="button" class="flex-1" onclick={() => (sheetOpen = false)}>
						{m.apps_filters_done()}
					</Button>
				</Sheet.Footer>
			</Sheet.Content>
		</Sheet.Root>
	{/if}

	{#if !board || filtered}
		<div class="flex min-h-10 flex-wrap items-center gap-3">
			{#if !board}
				<p class="text-title-sm text-on-surface" aria-live="polite" data-testid="applicants-total">
					{total === null ? '' : m.apps_filtered_total({ count: total })}
				</p>
			{/if}
			{#if filtered}
				<Button variant="ghost" size="sm" onclick={reset}>
					<RotateCcwIcon aria-hidden="true" />
					{m.apps_filters_reset()}
				</Button>
			{/if}
		</div>
	{/if}
</div>
