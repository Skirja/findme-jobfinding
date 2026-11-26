<script lang="ts">
	import BadgeCheckIcon from '@lucide/svelte/icons/badge-check';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import ShieldIcon from '@lucide/svelte/icons/shield';
	import { tick } from 'svelte';
	import { resolve } from '$app/paths';
	import { isApiError } from '#lib/api/errors.js';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { statusTone, toneContainerClass } from '#lib/design/status-tone.js';
	import { isNoAnalyticsPlan } from '#lib/features/applications/errors.js';
	import { canManage, statusLabel } from '#lib/features/organization/labels.js';
	import OrganizationPrompt from '#lib/features/organization/OrganizationPrompt.svelte';
	import { lastNoOrganization } from '#lib/features/organization/queries.js';
	import { browserStorage } from '#lib/features/profile/dashboard/hidden.svelte.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { createOnboardingDismissal } from './dismissal.svelte';
	import KpiCards, { type Kpi } from './KpiCards.svelte';
	import { needsAction, onboardingSteps, postsRemaining } from './model';
	import NeedsAction from './NeedsAction.svelte';
	import OnboardingChecklist from './OnboardingChecklist.svelte';
	import {
		createAnalyticsTotalsQuery,
		createBusiestJobsQuery,
		createEntitlementsQuery,
		createInvitationsQuery,
		createMyOrganizationQuery,
		createRecentJobsQuery,
		createTeamQuery,
		createUnreviewedQueries
	} from './queries';
	import RecentJobs from './RecentJobs.svelte';

	/**
	 * The employer dashboard (UI-05, H-07/employer-02, design doc §B.9): the organization's name
	 * and verification state with "Buat lowongan", KPI cards from `meta.status_counts`, the
	 * entitlements and the analytics totals, "Perlu tindakan", the "Mulai di FINDME" checklist
	 * and the newest jobs. Every number comes from an existing endpoint; a number the contract
	 * does not give is left out, never guessed. Without an organization it shows the setup prompt.
	 */
	const org = createMyOrganizationQuery();
	// Kept through a refetch: the prompt stays mounted instead of a skeleton (`lastNoOrganization`).
	const noOrganization = $derived.by(lastNoOrganization(org));
	const ready = () => org.isSuccess;
	const recent = createRecentJobsQuery(ready);
	const busiest = createBusiestJobsQuery(ready);
	const candidates = $derived(
		(busiest.data?.items ?? [])
			.filter((j) => j.application_count > 0)
			.map((j) => ({ id: j.id, title: j.title }))
	);
	const unreviewed = createUnreviewedQueries(() => candidates);
	const entitlements = createEntitlementsQuery(ready);
	const analytics = createAnalyticsTotalsQuery(ready);
	const team = createTeamQuery(ready);
	const manager = $derived(org.data ? canManage(org.data.type, org.data.my_role) : false);
	const invitations = createInvitationsQuery(() => org.isSuccess && manager);
	const dismissal = createOnboardingDismissal(browserStorage);
	const restoreId = 'employer-onboarding-restore';

	const counts = $derived(recent.data?.meta.status_counts);
	const posts = $derived(entitlements.data ? postsRemaining(entitlements.data) : null);
	// A plan without analytics (or a role without access) does not give the total: no card.
	const analyticsHidden = $derived(
		isNoAnalyticsPlan(analytics.error) ||
			(isApiError(analytics.error) && analytics.error.code === 'ROLE_NOT_ALLOWED')
	);

	const kpis = $derived<Kpi[]>([
		{
			id: 'active',
			label: m.employer_dash_kpi_active(),
			href: '/employer/jobs?status=active',
			value: counts?.active,
			pending: recent.isPending,
			failed: recent.isError,
			retry: () => recent.refetch()
		},
		{
			id: 'draft',
			label: m.employer_dash_kpi_draft(),
			href: '/employer/jobs?status=draft',
			value: counts?.draft,
			pending: recent.isPending,
			failed: recent.isError,
			retry: () => recent.refetch()
		},
		{
			id: 'quota',
			label: m.employer_dash_kpi_quota(),
			href: '/employer/billing',
			value: posts ?? undefined,
			pending: entitlements.isPending,
			failed: entitlements.isError,
			retry: () => entitlements.refetch()
		},
		{
			id: 'applicants',
			label: m.employer_dash_kpi_applicants(),
			// The jobs with their applicant counts, most first: where those applicants are.
			href: '/employer/jobs?sort=application_count:desc',
			value: analytics.data?.total_applications,
			pending: analytics.isPending,
			failed: analytics.isError && !analyticsHidden,
			hidden: analyticsHidden,
			retry: () => analytics.refetch()
		}
	]);

	const actions = $derived(
		org.data && counts
			? needsAction({
					unreviewed: unreviewed.rows,
					counts,
					posts,
					verification: org.data.verification_status
				})
			: []
	);
	// Unknown entitlements may hide "no posts left": with nothing else listed that is not "nothing
	// to do", so the section offers to load them again.
	const actionsError = $derived(
		recent.error ??
			busiest.error ??
			unreviewed.error ??
			(actions.length === 0 ? entitlements.error : null) ??
			null
	);
	// Unreviewed applicants are counted for the busiest active jobs only (DASHBOARD_JOBS): with
	// more active jobs, "nothing waiting" names how many it checked.
	const checkedJobs = $derived.by(() => {
		const b = busiest.data;
		return b && b.meta.total > b.items.length ? b.items.length : null;
	});

	// The checklist waits for the team, so a teammate step is never shown as to do by mistake.
	const steps = $derived(
		org.data && counts && !team.isPending
			? onboardingSteps({
					organization: org.data,
					counts,
					members: team.data?.length ?? null,
					invitations: manager ? (invitations.data?.length ?? null) : null
				})
			: null
	);
	const dismissed = $derived(org.data ? dismissal.isDismissed(org.data.id) : false);

	async function hideOnboarding() {
		if (!org.data) return;
		dismissal.dismiss(org.data.id);
		await tick();
		document.getElementById(restoreId)?.focus();
	}

	async function showOnboarding() {
		if (!org.data) return;
		dismissal.restore(org.data.id);
		await tick();
		document.querySelector<HTMLElement>('[data-onboarding-hide]')?.focus();
	}

	function retryActions() {
		return Promise.all(
			[recent, busiest, unreviewed, entitlements].filter((q) => q.isError).map((q) => q.refetch())
		);
	}
</script>

{#if noOrganization}
	<PageHeader title={m.area_employer_title()} description={m.employer_dash_intro()} />
	<OrganizationPrompt area="employer" />
{:else if org.isPending}
	<PageHeader title={m.area_employer_title()} />
	<Loading variant="card" rows={4} />
{:else if org.isError && isApiError(org.error) && org.error.code === 'ROLE_NOT_ALLOWED'}
	<Forbidden asPageHeading />
{:else if org.isError}
	<PageHeader title={m.area_employer_title()} />
	<ErrorState error={org.error} retry={() => org.refetch()} />
{:else if org.data}
	{@const o = org.data}
	{@const tone = statusTone('verification', o.verification_status)}
	<PageHeader title={o.name} description={m.employer_dash_intro()}>
		{#snippet actions()}
			<a
				href={resolve(localized('/employer/organization#verification'))}
				class="state-layer inline-flex min-h-10 items-center gap-2 rounded-shape-full px-4 text-label-lg max-sm:min-h-11 {toneContainerClass[
					tone
				]}"
			>
				{#if o.verification_status === 'verified'}
					<BadgeCheckIcon class="size-[18px]" aria-hidden="true" />
				{:else}
					<ShieldIcon class="size-[18px]" aria-hidden="true" />
				{/if}
				{m.employer_dash_verification({ status: statusLabel(o.verification_status) })}
			</a>
			<a href={resolve(localized('/employer/jobs/new'))} class={buttonVariants()}>
				<PlusIcon aria-hidden="true" />
				{m.shell_nav_create_job()}
			</a>
		{/snippet}
	</PageHeader>

	<div class="flex flex-col gap-4 sm:gap-6">
		<KpiCards cards={kpis} />

		<div class="grid items-start gap-4 sm:gap-6 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
			<NeedsAction
				items={actions}
				{checkedJobs}
				pending={recent.isPending || busiest.isPending || unreviewed.isPending}
				error={actionsError}
				retry={retryActions}
			/>
			{#if steps && !dismissed}
				<OnboardingChecklist {steps} onhide={hideOnboarding} />
			{/if}
		</div>

		<RecentJobs
			jobs={recent.data?.items ?? []}
			pending={recent.isPending}
			error={recent.error}
			retry={() => recent.refetch()}
		/>

		{#if steps && dismissed}
			<Button id={restoreId} variant="ghost" class="w-fit" onclick={showOnboarding}>
				{m.employer_dash_onboarding_show()}
			</Button>
		{/if}
	</div>
{/if}
