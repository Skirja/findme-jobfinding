<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { Tween, prefersReducedMotion } from 'svelte/motion';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import { resolve } from '$app/paths';
	import { focusAndReveal } from '#lib/components/patterns/index.js';
	import { ProgressShape } from '#lib/components/shape/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { durations, easings } from '#lib/design/motion.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { clampPercent, nextTier, tierOf } from '../tiers';
	import { sessionTracker, type CompletenessTracker, type Crossing } from './celebration';
	import Celebration from './Celebration.svelte';
	import DashboardCard from './DashboardCard.svelte';
	import type { HiddenCards } from './hidden.svelte';
	import { missionLabel, tierHint, tierLabel } from './labels';
	import { profileMissions, type ProfileCompletenessItem } from './missions';

	/**
	 * Profile progress of the seeker dashboard (UI-27, FR-203 display, design doc §B.6): the
	 * Cookie12Sided ring with the percentage as text and the tier, the "Misi berikutnya" links
	 * built from the server's `profile_completeness_items`, and the tier celebration, which fires
	 * only for a threshold crossed during this session (`tracker`, ADR-0038 rule 4).
	 */
	let {
		owner,
		completeness,
		items,
		hidden,
		restoreId,
		tracker = sessionTracker
	}: {
		/** The account the values belong to; each account has its own celebration baseline. */
		owner: string;
		completeness: number;
		items: readonly ProfileCompletenessItem[];
		hidden: HiddenCards;
		restoreId?: string;
		tracker?: CompletenessTracker;
	} = $props();

	const pct = $derived(clampPercent(completeness));
	const tier = $derived(tierOf(pct));
	const next = $derived(nextTier(pct));
	const breakdown = $derived(profileMissions(items, completeness));

	// The number counts up to a new value; under reduced motion it changes at once.
	const shown = Tween.of(() => pct, {
		duration: () => (prefersReducedMotion.current ? 0 : durations.long2),
		easing: easings.standardDecel
	});

	let crossing = $state.raw<Crossing | null>(null);
	const progressHidden = $derived(hidden.isHidden('progress'));

	// The baseline follows every value. Hiding the progress card ends its celebration, and a
	// crossing while it is hidden is not kept, so showing it again replays nothing (ADR-0038
	// rules 4 and 5). Seeing the same value again finds no new crossing.
	$effect(() => {
		const found = tracker.observe(owner, pct);
		if (progressHidden) untrack(() => (crossing = null));
		else if (found) untrack(() => (crossing = found));
	});

	/** "Tutup" goes away with the moment: focus moves on to the progress card's heading. */
	async function closeCelebration() {
		crossing = null;
		await tick();
		focusAndReveal('[data-dashboard-card="progress"] h2');
	}
</script>

{#if !progressHidden}
	<Celebration {crossing} onclose={closeCelebration} />
{/if}

<div class="grid gap-4 lg:grid-cols-2">
	{#if !progressHidden}
		<DashboardCard card="progress" title={m.seeker_dash_progress_title()} {hidden} {restoreId}>
			<div class="flex flex-wrap items-center gap-5">
				<ProgressShape value={pct} label={m.profile_completeness_label()} size={96} />
				<div class="flex min-w-0 flex-1 flex-col gap-1">
					<span
						class="text-display-sm text-on-surface tabular-nums"
						data-testid="dashboard-completeness">{Math.round(shown.current)}%</span
					>
					<p class="text-title-md text-on-surface">
						{m.seeker_dash_tier_label({ tier: tierLabel(tier) })}
					</p>
					<p class="text-body-md text-on-surface-variant">{tierHint(tier)}</p>
					{#if tier === 'mulai' || tier === 'berkembang'}
						<!-- UC-04: Siap Melamar is advice; applying never waits for it. -->
						<p class="text-body-sm text-on-surface-variant">{m.seeker_dash_apply_open()}</p>
					{/if}
					{#if next}
						<p class="text-body-sm text-on-surface-variant">
							{m.seeker_dash_next_tier({ points: next.remaining, tier: tierLabel(next.id) })}
						</p>
					{/if}
				</div>
			</div>
			<a
				href={resolve(localized('/seeker/profile'))}
				class={buttonVariants({ variant: pct < 100 ? 'default' : 'outline', class: 'w-fit' })}
			>
				{pct < 100 ? m.seeker_dash_complete_profile() : m.seeker_dash_view_profile()}
			</a>
		</DashboardCard>
	{/if}

	{#if !hidden.isHidden('missions')}
		<DashboardCard card="missions" title={m.seeker_dash_missions_title()} {hidden} {restoreId}>
			{#if !breakdown.consistent}
				<p class="text-body-md text-on-surface-variant">{m.seeker_dash_missions_unavailable()}</p>
				<a
					href={resolve(localized('/seeker/profile'))}
					class={buttonVariants({ variant: 'outline', class: 'w-fit' })}
				>
					{m.seeker_dash_complete_profile()}
				</a>
			{:else if breakdown.missions.length === 0}
				<p class="text-body-md text-on-surface-variant">{m.seeker_dash_missions_done()}</p>
			{:else}
				<p class="text-body-sm text-on-surface-variant">{m.seeker_dash_missions_hint()}</p>
				<ul class="flex flex-col gap-1" aria-label={m.seeker_dash_missions_title()}>
					{#each breakdown.missions as mission (mission.key)}
						<li>
							<a
								href={resolve(localized(mission.href))}
								class="state-layer flex min-h-12 items-center gap-3 rounded-shape-md px-3 py-2 text-on-surface hover:rounded-shape-lg"
							>
								<span
									class="size-3 shrink-0 rounded-full border-2 border-outline"
									aria-hidden="true"
								></span>
								<span class="min-w-0 flex-1 text-body-lg">{missionLabel(mission.key)}</span>
								<span class="text-label-lg text-primary tabular-nums">
									{m.seeker_dash_mission_points({ points: mission.weight })}
								</span>
								<ChevronRightIcon class="size-5 text-on-surface-variant" aria-hidden="true" />
							</a>
						</li>
					{/each}
				</ul>
			{/if}
		</DashboardCard>
	{/if}
</div>
