<script lang="ts">
	import { resolve } from '$app/paths';
	import { ShapeIcon } from '#lib/components/shape/index.js';
	import { ErrorState } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { assessmentErrorMessage } from '#lib/features/assessments/errors.js';
	import { createBadgesQuery } from '#lib/features/assessments/queries.js';
	import VerifiedStudentBadge from '#lib/features/campus/VerifiedStudentBadge.svelte';
	import type { VerifiedCampus } from '#lib/features/campus/types.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import DashboardCard from './DashboardCard.svelte';
	import type { HiddenCards } from './hidden.svelte';

	/**
	 * Badges the seeker has earned (UI-27, ADR-0038 rule 2): the skill badges of passed AI
	 * assessments (FR-637), the "Verified Student" badge (FR-804) and "Profil lengkap" at 100 %.
	 * Only earned badges are listed; nothing locked, nothing to compare with other people.
	 */
	let {
		completeness,
		campuses,
		hidden,
		restoreId
	}: {
		completeness: number;
		campuses: VerifiedCampus[];
		hidden: HiddenCards;
		restoreId?: string;
	} = $props();

	const badges = createBadgesQuery();
	const complete = $derived(completeness >= 100);
	const nothing = $derived(badges.data?.length === 0 && campuses.length === 0 && !complete);
</script>

{#if !hidden.isHidden('badges')}
	<DashboardCard card="badges" title={m.seeker_dash_badges_title()} {hidden} {restoreId}>
		{#if badges.isPending}
			<div class="flex flex-wrap gap-2" aria-hidden="true">
				<Skeleton class="h-9 w-32 rounded-shape-full" />
				<Skeleton class="h-9 w-40 rounded-shape-full" />
			</div>
		{:else if badges.isError}
			<ErrorState
				headingLevel={3}
				description={assessmentErrorMessage(badges.error)}
				retry={() => badges.refetch()}
			/>
		{:else if nothing}
			<p class="text-body-md text-on-surface-variant">{m.seeker_dash_badges_empty()}</p>
			<a
				href={resolve(localized('/seeker/assessments'))}
				class={buttonVariants({ variant: 'outline', class: 'w-fit' })}
			>
				{m.assess_badges_cta()}
			</a>
		{:else}
			<ul class="flex flex-wrap items-center gap-2" aria-label={m.seeker_dash_badges_title()}>
				{#if complete}
					<li
						class="inline-flex min-h-9 items-center gap-2 rounded-shape-full bg-primary-container px-3 text-label-lg text-on-primary-container"
					>
						<ShapeIcon shape="SoftBurst" size={16} class="text-primary" />
						{m.seeker_dash_complete_badge()}
					</li>
				{/if}
				{#each campuses as campus (campus.organization_id)}
					<li class="inline-flex"><VerifiedStudentBadge campuses={[campus]} /></li>
				{/each}
				{#each badges.data ?? [] as b (b.id)}
					<li
						class="inline-flex min-h-9 items-center gap-2 rounded-shape-full bg-secondary-container px-3 text-label-lg text-on-secondary-container"
					>
						<ShapeIcon shape="Sunny" size={16} class="text-primary" />
						<span>{m.seeker_dash_badge_skill({ skill: b.skill.name })}</span>
					</li>
				{/each}
			</ul>
			<a
				href={resolve(localized('/seeker/profile#badges'))}
				class="w-fit text-label-lg text-primary underline-offset-4 hover:underline max-sm:inline-flex max-sm:min-h-11 max-sm:items-center"
			>
				{m.assess_badges_title()}
			</a>
		{/if}
	</DashboardCard>
{/if}
