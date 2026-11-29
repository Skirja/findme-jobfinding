<script lang="ts">
	import { MediaQuery } from 'svelte/reactivity';
	import SearchIcon from '@lucide/svelte/icons/search';
	import SlidersIcon from '@lucide/svelte/icons/sliders-horizontal';
	import UsersIcon from '@lucide/svelte/icons/users';
	import { resolve } from '$app/paths';
	import { isApiError } from '#lib/api/errors.js';
	import { EmptySearch } from '#lib/components/illustrations/index.js';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Sheet from '#lib/components/ui/sheet/index.js';
	import {
		createMyOrganizationQuery,
		isNoOrganization
	} from '#lib/features/organization/queries.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { urlState } from '#lib/url-state.svelte.js';
	import CandidateCard from './CandidateCard.svelte';
	import { isNoTalentPlan, isRoleRefused } from './errors';
	import InviteDialog from './InviteDialog.svelte';
	import { isFiltered, Q_MAX, scoreFieldInvalid } from './params';
	import { createTalentSearchQuery } from './queries';
	import TalentFilters from './TalentFilters.svelte';
	import type { TalentCandidate, TalentDraft, TalentFilter } from './types';
	import { activeFilterCount, filterFromUrl, talentParams, urlPatch } from './url';

	/**
	 * The employer's talent pool (FR-361, FR-363): seekers who opted in, filtered by keyword,
	 * skill, AI badge, ATS score, city and job preferences, with an invite dialog (FR-362). A plan
	 * without the talent pool sees the upgrade prompt.
	 *
	 * The search lives in the URL query (H-02, `talentParams`). The keyword box stays on the page;
	 * the other filters are a draft in one panel with a single "Terapkan" model (employer-13): a
	 * side panel from 1024px (lg), a bottom sheet below it, opened from a "Filter" button that
	 * counts the applied filters. The keyword search applies the panel's edits too.
	 */
	const view = urlState(talentParams);
	const applied = $derived(filterFromUrl(view.values));
	const wide = new MediaQuery('min-width: 1024px');
	const org = createMyOrganizationQuery();
	const talent = createTalentSearchQuery(() => applied);

	// The box follows the applied keyword, through a string: another filter changing in the URL
	// (a reset landing while the keyword is typed) does not change it, so it keeps the typing.
	const appliedQ = $derived(applied.q);
	let keyword = $derived(appliedQ);
	// The applied panel filters as one value: the draft is rebuilt only when they change, so a
	// new keyword or page keeps the panel's unapplied edits.
	const appliedPanel = $derived(JSON.stringify(panelOf(applied)));
	let draft = $derived.by(() => {
		const d = $state<TalentDraft>(JSON.parse(appliedPanel));
		return d;
	});
	let panel = $state<ReturnType<typeof TalentFilters>>();
	let sheetOpen = $state(false);
	let inviting = $state<{ user_id: string; full_name: string } | null>(null);

	const items = $derived(talent.data?.items ?? []);
	const meta = $derived(talent.data?.meta);
	const filterCount = $derived(activeFilterCount(applied));
	const upsell = $derived(isNoTalentPlan(talent.error));
	const roleRefused = $derived(isRoleRefused(talent.error));
	const noOrganization = $derived(
		(org.isError && isNoOrganization(org.error)) ||
			(isApiError(talent.error) && talent.error.code === 'ORGANIZATION_NOT_FOUND')
	);

	// A page past the end (a stale link, or fewer candidates since) has candidates on earlier
	// pages: offer the first page with the same filters.
	const pastEnd = $derived(
		!!meta && items.length === 0 && meta.total > 0 && applied.page > meta.total_pages
	);

	function panelOf(f: TalentFilter): TalentDraft {
		return {
			city: f.city,
			minAtsScore: f.minAtsScore,
			employmentType: f.employmentType,
			experienceLevel: f.experienceLevel,
			skill: f.skill,
			badgeSkill: f.badgeSkill
		};
	}

	function emptyDraft(): TalentDraft {
		return {
			city: '',
			minAtsScore: null,
			employmentType: null,
			experienceLevel: null,
			skill: null,
			badgeSkill: null
		};
	}

	/** The search the keyword box and the panel describe, from its first page. */
	function edited(d: TalentDraft): TalentFilter {
		return {
			...$state.snapshot(d),
			minAtsScore: d.minAtsScore ?? null,
			q: keyword.trim().slice(0, Q_MAX),
			page: 1
		};
	}

	async function go(next: TalentFilter) {
		// The same search again refreshes the results instead of doing nothing.
		if (JSON.stringify(urlPatch(next)) === JSON.stringify(urlPatch(applied))) {
			void talent.refetch();
			return;
		}
		await view.set(urlPatch(next));
	}

	/**
	 * Applies the keyword and the panel's edits. An out-of-range score stops it: the field with
	 * its error gets focus (the sheet opens for it below lg).
	 */
	function apply() {
		if (scoreFieldInvalid(draft.minAtsScore)) {
			if (wide.current || sheetOpen) panel?.focusScore();
			else sheetOpen = true;
			return;
		}
		sheetOpen = false;
		void go(edited(draft));
	}

	function search(e: SubmitEvent) {
		e.preventDefault();
		apply();
	}

	/** Clears the panel's edits; the side panel applies at once, the sheet waits for "Terapkan". */
	function reset() {
		Object.assign(draft, emptyDraft());
		if (wide.current) void go(edited(draft));
	}

	/** Clears the keyword and every filter (the empty state's action). */
	function clearAll() {
		keyword = '';
		void view.set(urlPatch({ ...edited(emptyDraft()), q: '' }));
	}

	/** Leaving the sheet without applying drops its edits. */
	function sheetChange(open: boolean) {
		if (!open) Object.assign(draft, JSON.parse(appliedPanel));
	}

	function invite(c: TalentCandidate) {
		inviting = { user_id: c.user_id, full_name: c.full_name };
	}
</script>

<svelte:head>
	<title>{m.talent_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-2">
	<PageHeader title={m.talent_title()} description={m.talent_subtitle()} />

	{#if org.isPending}
		<Loading variant="card" rows={6} />
	{:else if noOrganization}
		<div
			class="flex flex-col items-start gap-3 rounded-shape-lg border border-outline-variant px-6 py-8"
		>
			<p class="text-body-lg">{m.jobs_err_no_organization()}</p>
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
			class="flex flex-col items-center gap-3 rounded-shape-lg border border-outline-variant px-6 py-12 text-center"
			data-testid="talent-upsell"
		>
			<UsersIcon class="size-10 text-on-surface-variant" aria-hidden="true" />
			<h2 class="text-title-lg text-on-surface">{m.talent_upsell_title()}</h2>
			<p class="max-w-prose text-body-md text-on-surface-variant">{m.talent_upsell_body()}</p>
			<a href={resolve(localized('/employer/billing'))} class={buttonVariants()}>
				{m.talent_upsell_cta()}
			</a>
		</div>
	{:else}
		<div class="flex flex-col gap-6">
			<form class="flex flex-col gap-2 sm:flex-row" role="search" onsubmit={search}>
				<div class="relative flex-1">
					<SearchIcon
						class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-on-surface-variant"
						aria-hidden="true"
					/>
					<Input
						type="search"
						class="pl-9"
						maxlength={Q_MAX}
						placeholder={m.talent_filter_q_placeholder()}
						aria-label={m.talent_filter_q()}
						bind:value={keyword}
						data-testid="talent-q"
					/>
				</div>
				<div class="flex gap-2">
					<Button type="submit" class="flex-1 sm:flex-none" data-testid="talent-apply">
						{m.talent_search_submit()}
					</Button>
					{#if !wide.current}
						<Button
							type="button"
							variant="outline"
							aria-haspopup="dialog"
							onclick={() => (sheetOpen = true)}
							data-testid="talent-filter-trigger"
						>
							<SlidersIcon aria-hidden="true" />
							{m.talent_filter_open()}
							{#if filterCount > 0}
								<span
									class="inline-flex min-w-5 items-center justify-center rounded-shape-full bg-primary px-1.5 text-label-sm text-primary-foreground tabular-nums"
									aria-hidden="true"
									data-testid="talent-filter-count"
								>
									{filterCount}
								</span>
								<span class="sr-only">{m.talent_filter_active_count({ count: filterCount })}</span>
							{/if}
						</Button>
					{/if}
				</div>
			</form>

			<div class="grid grid-cols-1 gap-6 lg:grid-cols-[18rem_minmax(0,1fr)]">
				{#if wide.current}
					<aside
						class="flex min-w-0 flex-col gap-4 self-start rounded-shape-lg border border-outline-variant p-4"
						aria-label={m.talent_filters()}
					>
						<TalentFilters
							bind:this={panel}
							id="talent-filters"
							bind:draft
							onapply={apply}
							onreset={reset}
						/>
					</aside>
				{/if}

				<section
					class="flex min-w-0 flex-col gap-4"
					aria-labelledby="talent-results-heading"
					aria-busy={talent.isFetching}
				>
					<h2
						id="talent-results-heading"
						class={['text-title-md text-on-surface', !meta && 'sr-only']}
						aria-live="polite"
						data-testid="talent-total"
					>
						{meta ? m.talent_total({ count: meta.total }) : m.talent_results()}
					</h2>
					{#if talent.isPending}
						<Loading variant="card" rows={4} />
					{:else if talent.isError}
						<ErrorState error={talent.error} retry={() => talent.refetch()} />
					{:else if pastEnd}
						<Empty title={m.talent_page_out_title()} description={m.talent_page_out_body()}>
							{#snippet illustration()}<EmptySearch />{/snippet}
							{#snippet action()}
								<a
									href={view.href({ page: undefined })}
									class={buttonVariants({ variant: 'outline' })}
								>
									{m.talent_first_page()}
								</a>
							{/snippet}
						</Empty>
					{:else if items.length === 0}
						<Empty
							title={m.talent_empty_title()}
							description={isFiltered(applied) ? m.talent_empty_filtered() : m.talent_empty_body()}
						>
							{#snippet illustration()}<EmptySearch />{/snippet}
							{#snippet action()}
								{#if isFiltered(applied)}
									<Button variant="outline" onclick={clearAll}>{m.talent_filter_reset()}</Button>
								{/if}
							{/snippet}
						</Empty>
					{:else}
						<ul
							class={[
								'grid grid-cols-1 gap-4 xl:grid-cols-2',
								talent.isPlaceholderData && 'opacity-60'
							]}
						>
							{#each items as c (c.user_id)}
								<CandidateCard candidate={c} oninvite={invite} />
							{/each}
						</ul>
					{/if}
					{#if meta && !talent.isError && !pastEnd}
						<!-- A page whose candidates all left User meanwhile still counts them (ADR-0028). -->
						<Pager
							page={applied.page}
							total={meta.total_pages}
							focusTarget="#talent-results-heading"
							href={(p) => view.href({ page: p })}
							onchange={(p) => view.set({ page: p }, { push: true })}
						/>
					{/if}
				</section>
			</div>
		</div>
	{/if}
</div>

{#if !wide.current}
	<Sheet.Root bind:open={sheetOpen} onOpenChange={sheetChange}>
		<Sheet.Content side="bottom" class="gap-0">
			<Sheet.Header class="pr-14">
				<Sheet.Title>{m.talent_filters()}</Sheet.Title>
			</Sheet.Header>
			<div class="min-h-0 flex-1 overflow-y-auto px-4 pb-4">
				<TalentFilters
					bind:this={panel}
					id="talent-filters-sheet"
					inSheet
					bind:draft
					onapply={apply}
					onreset={reset}
				/>
			</div>
			<Sheet.Footer class="flex-row border-t border-outline-variant">
				<Button type="button" variant="outline" onclick={reset} data-testid="talent-reset">
					{m.talent_filter_reset()}
				</Button>
				<Button
					type="submit"
					form="talent-filters-sheet"
					class="flex-1"
					data-testid="talent-filters-apply"
				>
					{m.talent_filter_apply()}
				</Button>
			</Sheet.Footer>
		</Sheet.Content>
	</Sheet.Root>
{/if}

<InviteDialog bind:candidate={inviting} />
