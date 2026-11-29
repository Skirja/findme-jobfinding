<script lang="ts">
	import { EmptyApplications } from '#lib/components/illustrations/index.js';
	import BriefcaseIcon from '@lucide/svelte/icons/briefcase';
	import ClipboardCheckIcon from '@lucide/svelte/icons/clipboard-check';
	import GraduationCapIcon from '@lucide/svelte/icons/graduation-cap';
	import { resolve } from '$app/paths';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import OrganizationPrompt from '#lib/features/organization/OrganizationPrompt.svelte';
	import {
		createMyOrganizationQuery,
		isNoOrganization
	} from '#lib/features/organization/queries.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { createCampusDashboardQuery, createCampusStatsQuery } from './queries';

	/**
	 * The campus dashboard (FR-801, FR-805): the affiliation queue, the application and internship
	 * statistics of the campus's verified students and the campus-only jobs. The verifications that
	 * wait on the campus lead the page; posting an internship is the area's FAB (design doc §B.13).
	 */
	const org = createMyOrganizationQuery();
	const hasOrg = $derived(!!org.data);
	const dashboard = createCampusDashboardQuery(() => hasOrg);
	const stats = createCampusStatsQuery(() => hasOrg);
	const fmt = new Intl.NumberFormat(getLocale());
	const n = (v: number | null | undefined) => (v === null || v === undefined ? '–' : fmt.format(v));
	const STATUS_ROWS = [
		{ key: 'submitted', label: m.campus_app_submitted },
		{ key: 'reviewed', label: m.campus_app_reviewed },
		{ key: 'shortlisted', label: m.campus_app_shortlisted },
		{ key: 'interview', label: m.campus_app_interview },
		{ key: 'offered', label: m.campus_app_offered },
		{ key: 'rejected', label: m.campus_app_rejected }
	] as const;
	const studentsHref = resolve(localized('/campus/students'));
</script>

<svelte:head>
	<title>{m.area_campus_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<PageHeader title={m.area_campus_title()} />
	<OrganizationPrompt area="campus" />

	{#if org.isPending}
		<Loading variant="card" rows={4} />
	{:else if org.isError && !isNoOrganization(org.error)}
		<ErrorState error={org.error} retry={() => org.refetch()} />
	{:else if hasOrg}
		{#if dashboard.data}
			{@const waiting = dashboard.data.affiliations.pending}
			<!-- design doc §B.13: the work that waits on the campus comes first. -->
			<section
				class="flex flex-wrap items-center gap-4 rounded-shape-xl bg-primary-container p-5 text-on-primary-container"
				aria-labelledby="campus-waiting"
				data-testid="campus-waiting"
			>
				<ClipboardCheckIcon class="size-8 shrink-0" aria-hidden="true" />
				<!-- A minimum width, so on a phone the button wraps below instead of squeezing the text. -->
				<div class="flex min-w-48 flex-1 flex-col gap-1">
					<h2 id="campus-waiting" class="text-title-lg">{m.campus_dash_waiting_title()}</h2>
					<p class="text-body-md">
						{waiting > 0
							? m.campus_dash_waiting_body({ count: n(waiting) })
							: m.campus_dash_waiting_none()}
					</p>
				</div>
				{#if waiting > 0}
					<a href={studentsHref} class="{buttonVariants()} max-sm:min-h-11">
						{m.campus_dash_waiting_cta()}
					</a>
				{/if}
			</section>
		{/if}

		<section class="flex flex-col gap-3" aria-labelledby="campus-affiliations">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<h2 id="campus-affiliations" class="text-lg font-semibold">
					{m.campus_dash_affiliations()}
				</h2>
				<a
					href={studentsHref}
					class="{buttonVariants({ variant: 'outline', size: 'sm' })} max-sm:min-h-11"
				>
					<GraduationCapIcon aria-hidden="true" />
					{m.campus_nav_students()}
				</a>
			</div>
			{#if dashboard.isPending}
				<Loading variant="lines" rows={1} />
			{:else if dashboard.isError}
				<ErrorState error={dashboard.error} retry={() => dashboard.refetch()} />
			{:else}
				{@const a = dashboard.data.affiliations}
				<dl class="grid gap-3 sm:grid-cols-3" data-testid="campus-affiliation-counts">
					<!-- A dl may only hold dt/dd groups in a div: the link covers the card instead. -->
					<div class="relative rounded-xl border p-4 hover:bg-muted/50">
						<dt class="text-sm text-muted-foreground">
							<a href={studentsHref} class="after:absolute after:inset-0 after:rounded-xl">
								{m.campus_dash_pending()}
							</a>
						</dt>
						<dd class="text-3xl font-bold" data-testid="count-pending">{n(a.pending)}</dd>
					</div>
					<div class="rounded-xl border p-4">
						<dt class="text-sm text-muted-foreground">{m.campus_dash_verified()}</dt>
						<dd class="text-3xl font-bold" data-testid="count-verified">{n(a.verified)}</dd>
					</div>
					<div class="rounded-xl border p-4">
						<dt class="text-sm text-muted-foreground">{m.campus_dash_rejected()}</dt>
						<dd class="text-3xl font-bold" data-testid="count-rejected">{n(a.rejected)}</dd>
					</div>
				</dl>
			{/if}
		</section>

		<section class="flex flex-col gap-3" aria-labelledby="campus-stats">
			<h2 id="campus-stats" class="text-lg font-semibold">{m.campus_dash_stats()}</h2>
			{#if stats.isPending}
				<Loading variant="lines" rows={3} />
			{:else if stats.isError}
				<ErrorState error={stats.error} retry={() => stats.refetch()} />
			{:else if stats.data.verified_students === 0}
				<Empty title={m.campus_dash_no_students()} description={m.campus_dash_no_students_body()}>
					{#snippet illustration()}<EmptyApplications />{/snippet}
				</Empty>
			{:else}
				{@const s = stats.data}
				<dl class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4" data-testid="campus-stats">
					<div class="rounded-xl border p-4">
						<dt class="text-sm text-muted-foreground">{m.campus_dash_verified_students()}</dt>
						<dd class="text-3xl font-bold">{n(s.verified_students)}</dd>
					</div>
					<div class="rounded-xl border p-4">
						<dt class="text-sm text-muted-foreground">{m.campus_dash_applying()}</dt>
						<dd class="text-3xl font-bold">{n(s.students_with_applications)}</dd>
					</div>
					<div class="rounded-xl border p-4">
						<dt class="text-sm text-muted-foreground">{m.campus_dash_internship_total()}</dt>
						<dd class="text-3xl font-bold">{n(s.internship.total)}</dd>
					</div>
					<div class="rounded-xl border p-4">
						<dt class="text-sm text-muted-foreground">{m.campus_dash_internship_active()}</dt>
						<dd class="text-3xl font-bold">{n(s.internship.active)}</dd>
					</div>
				</dl>
				<div class="grid gap-3 lg:grid-cols-2">
					<div class="rounded-xl border p-4">
						<h3 class="mb-3 font-semibold">{m.campus_dash_by_status()}</h3>
						<dl class="grid grid-cols-2 gap-2 text-sm sm:grid-cols-3">
							{#each STATUS_ROWS as { key, label } (key)}
								<div class="flex flex-col">
									<dt class="text-muted-foreground">{label()}</dt>
									<dd class="text-xl font-semibold">{n(s.applications_by_status[key])}</dd>
								</div>
							{/each}
						</dl>
					</div>
					<div class="rounded-xl border p-4">
						<h3 class="mb-3 font-semibold">{m.campus_dash_internship()}</h3>
						<dl class="grid grid-cols-2 gap-2 text-sm">
							<div class="flex flex-col">
								<dt class="text-muted-foreground">{m.campus_dash_internship_completed()}</dt>
								<dd class="text-xl font-semibold">{n(s.internship.completed)}</dd>
							</div>
							<div class="flex flex-col">
								<dt class="text-muted-foreground">{m.campus_dash_internship_dropped()}</dt>
								<dd class="text-xl font-semibold">{n(s.internship.dropped_out)}</dd>
							</div>
						</dl>
						<p class="mt-3 text-xs text-muted-foreground">{m.campus_dash_not_tracked()}</p>
					</div>
				</div>
			{/if}
		</section>

		<section class="flex flex-col gap-3" aria-labelledby="campus-jobs">
			<h2 id="campus-jobs" class="text-lg font-semibold">{m.campus_dash_jobs()}</h2>
			<div class="flex flex-wrap items-center gap-3 rounded-xl border p-4">
				<BriefcaseIcon class="size-6 text-primary" aria-hidden="true" />
				<p class="flex-1 text-sm">
					{m.campus_dash_jobs_active({ count: n(stats.data?.campus_only_jobs_active ?? null) })}
				</p>
				<a
					href={resolve(localized('/campus/jobs'))}
					class="{buttonVariants({ variant: 'outline' })} max-sm:min-h-11"
				>
					{m.jobs_nav()}
				</a>
				<a href={resolve(localized('/campus/jobs/new'))} class="{buttonVariants()} max-sm:min-h-11">
					{m.campus_dash_new_job()}
				</a>
			</div>
		</section>
	{/if}
</div>
