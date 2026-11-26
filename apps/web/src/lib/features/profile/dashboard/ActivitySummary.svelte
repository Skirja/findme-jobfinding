<script lang="ts">
	import { resolve } from '$app/paths';
	import { ErrorState } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import DashboardCard from './DashboardCard.svelte';
	import type { HiddenCards } from './hidden.svelte';
	import { countRecent } from './momentum';
	import {
		MOMENTUM_PAGE_SIZE,
		createRecentApplicationsQuery,
		createSavedTotalQuery
	} from './queries';

	/**
	 * Status and momentum of the seeker dashboard (UI-04, UI-27, design doc §B.6). The totals link
	 * to their lists; the momentum card counts the applications sent and the applications whose
	 * status an employer updated in the last 7 days, from the existing application list, a rolling
	 * count with no streak (ADR-0038 rule 3). The list holds each application's latest status
	 * only, so the second number counts applications, never individual updates, and is worded so.
	 * A number the API cannot give is not shown, never guessed.
	 */
	let { hidden, restoreId }: { hidden: HiddenCards; restoreId?: string } = $props();

	const byApplied = createRecentApplicationsQuery('applied_at:desc');
	const byUpdate = createRecentApplicationsQuery('status_updated_at:desc');
	const saved = createSavedTotalQuery();

	const now = new Date();

	const sent = $derived(
		byApplied.data
			? countRecent(
					byApplied.data.items.map((a) => a.applied_at),
					{ now, pageSize: MOMENTUM_PAGE_SIZE }
				)
			: null
	);

	// An employer's move: an application whose latest status is no longer "submitted".
	const updates = $derived.by(() => {
		if (!byUpdate.data) return null;
		const rows = byUpdate.data.items;
		const recent = countRecent(
			rows.map((a) => a.status_updated_at),
			{ now, pageSize: MOMENTUM_PAGE_SIZE }
		);
		const moved = countRecent(
			rows.filter((a) => a.status !== 'submitted').map((a) => a.status_updated_at),
			{ now, pageSize: Infinity }
		);
		return { count: moved.count, atLeast: recent.atLeast };
	});

	const quiet = $derived(sent?.count === 0 && updates?.count === 0);
</script>

{#snippet total(
	label: string,
	href: string,
	value: number | undefined,
	pending: boolean,
	failed: boolean,
	retry: () => unknown
)}
	<div class="flex flex-col gap-2 rounded-shape-xl bg-surface-container-low p-5">
		{#if pending}
			<Skeleton class="h-10 w-16" />
			<span class="text-label-lg text-on-surface-variant">{label}</span>
		{:else if failed}
			<span class="text-label-lg text-on-surface-variant">{label}</span>
			<p class="text-body-md text-on-surface-variant">{m.state_error_title()}</p>
			<button
				type="button"
				class={buttonVariants({ variant: 'outline', size: 'sm', class: 'w-fit' })}
				onclick={retry}
			>
				{m.state_error_retry()}
			</button>
		{:else}
			<a
				href={resolve(localized(href))}
				class="state-layer -m-2 flex flex-col gap-1 rounded-shape-lg p-2 hover:rounded-shape-xl"
			>
				<span class="text-display-sm text-on-surface tabular-nums">{value ?? 0}</span>
				<span class="text-label-lg text-on-surface-variant">{label}</span>
			</a>
		{/if}
	</div>
{/snippet}

<div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
	{@render total(
		m.seeker_dash_stat_applications(),
		'/seeker/applications',
		byApplied.data?.meta.total,
		byApplied.isPending,
		byApplied.isError,
		() => byApplied.refetch()
	)}
	{@render total(
		m.seeker_dash_stat_saved(),
		'/seeker/saved',
		saved.data?.meta.total,
		saved.isPending,
		saved.isError,
		() => saved.refetch()
	)}

	{#if !hidden.isHidden('momentum')}
		<DashboardCard
			card="momentum"
			title={m.seeker_dash_momentum_title()}
			{hidden}
			{restoreId}
			class="sm:col-span-2"
		>
			{#if byApplied.isError || byUpdate.isError}
				<ErrorState
					headingLevel={3}
					error={byApplied.error ?? byUpdate.error}
					retry={() => Promise.all([byApplied.refetch(), byUpdate.refetch()])}
				/>
			{:else if !sent || !updates}
				<div class="flex flex-col gap-2" aria-hidden="true">
					<Skeleton class="h-6 w-48" />
					<Skeleton class="h-6 w-56" />
				</div>
			{:else if quiet}
				<p class="text-body-md text-on-surface-variant">{m.seeker_dash_momentum_quiet()}</p>
				<a
					href={resolve(localized('/seeker/recommendations'))}
					class={buttonVariants({ variant: 'outline', class: 'w-fit' })}
				>
					{m.rec_nav()}
				</a>
			{:else}
				<ul class="flex flex-col gap-1 text-title-md text-on-surface">
					<li>
						{sent.atLeast
							? m.seeker_dash_momentum_sent_at_least({ count: sent.count })
							: m.seeker_dash_momentum_sent({ count: sent.count })}
					</li>
					<li>
						{updates.atLeast
							? m.seeker_dash_momentum_updates_at_least({ count: updates.count })
							: m.seeker_dash_momentum_updates({ count: updates.count })}
					</li>
				</ul>
				<p class="text-body-sm text-on-surface-variant">{m.seeker_dash_momentum_hint()}</p>
			{/if}
		</DashboardCard>
	{/if}
</div>
