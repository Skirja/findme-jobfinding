<script lang="ts">
	import { resolve } from '$app/paths';
	import { ErrorState, Forbidden } from '#lib/components/state/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { formatIDR } from '#lib/features/billing/format.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { isRoleRefused } from './errors';
	import { formatCount, formatGrowth } from './labels';
	import { createDashboardQuery } from './queries';
	import type { AdminDashboard } from './types';

	/**
	 * The admin dashboard (FR-701): live totals from Auth and Job. Reports, revenue and growth
	 * come with S18 and show "—" with a hint until then (ADR-0029 §8).
	 */
	type Key = Exclude<keyof AdminDashboard, 'growth'>;
	interface Kpi {
		key: Key;
		label: () => string;
		href?: string;
	}

	const kpis: Kpi[] = [
		// Platform users only (no admin accounts), so it is not linked to the full user list.
		{ key: 'total_users', label: m.admin_kpi_users },
		{ key: 'total_seekers', label: m.admin_kpi_seekers },
		{ key: 'total_employers', label: m.admin_kpi_employers },
		{ key: 'total_campus_users', label: m.admin_kpi_campus },
		{ key: 'total_organizations', label: m.admin_kpi_organizations },
		{
			key: 'pending_verifications',
			label: m.admin_kpi_pending_verifications,
			href: '/admin/organizations'
		},
		{ key: 'total_jobs', label: m.admin_kpi_jobs, href: '/admin/jobs' },
		{ key: 'total_active_jobs', label: m.admin_kpi_active_jobs },
		{ key: 'total_applications', label: m.admin_kpi_applications },
		{ key: 'pending_reports', label: m.admin_kpi_pending_reports },
		{ key: 'revenue_this_month', label: m.admin_kpi_revenue }
	];

	const dashboard = createDashboardQuery();
	const locale = $derived(getLocale());

	const growth = $derived([
		{ key: 'users', label: m.admin_growth_users, v: dashboard.data?.growth?.users_growth },
		{ key: 'jobs', label: m.admin_growth_jobs, v: dashboard.data?.growth?.jobs_growth },
		{
			key: 'applications',
			label: m.admin_growth_applications,
			v: dashboard.data?.growth?.applications_growth
		}
	]);

	function value(d: AdminDashboard, key: Key): string {
		const v = d[key];
		if (key === 'revenue_this_month' && v !== null) return formatIDR(v, locale);
		return formatCount(v, locale);
	}
</script>

<svelte:head>
	<title>{m.admin_dashboard_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.admin_dashboard_title()}</h1>
		<p class="text-muted-foreground">{m.admin_dashboard_subtitle()}</p>
	</div>

	{#if dashboard.isPending}
		<div
			role="status"
			aria-live="polite"
			aria-busy="true"
			class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3"
		>
			<span class="sr-only">{m.state_loading()}</span>
			{#each kpis as k (k.key)}
				<div class="flex flex-col gap-3 rounded-xl border p-4">
					<Skeleton class="h-4 w-1/2" />
					<Skeleton class="h-8 w-1/3" />
				</div>
			{/each}
		</div>
	{:else if dashboard.isError && isRoleRefused(dashboard.error)}
		<Forbidden />
	{:else if dashboard.isError}
		<ErrorState error={dashboard.error} retry={() => dashboard.refetch()} />
	{:else}
		{@const d = dashboard.data}
		<ul class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
			{#each kpis as k (k.key)}
				{@const missing = d[k.key] === null}
				<li class="flex flex-col gap-1 rounded-xl border p-4" data-testid="kpi-{k.key}">
					<span class="text-sm text-muted-foreground">{k.label()}</span>
					<span class="text-2xl font-bold tabular-nums">{value(d, k.key)}</span>
					{#if missing}
						<span class="text-xs text-muted-foreground">{m.admin_kpi_later()}</span>
					{:else if k.href}
						<a href={resolve(localized(k.href))} class="text-sm text-primary hover:underline">
							{m.admin_kpi_open()}
						</a>
					{/if}
				</li>
			{/each}
		</ul>

		<section class="flex flex-col gap-3" aria-labelledby="growth-title">
			<h2 id="growth-title" class="text-lg font-semibold">{m.admin_growth_title()}</h2>
			<ul class="grid grid-cols-1 gap-4 sm:grid-cols-3" data-testid="kpi-growth">
				{#each growth as g (g.key)}
					<li class="flex flex-col gap-1 rounded-xl border p-4">
						<span class="text-sm text-muted-foreground">{g.label()}</span>
						<span class="text-2xl font-bold tabular-nums">{formatGrowth(g.v, locale)}</span>
					</li>
				{/each}
			</ul>
			{#if d.growth === null}
				<p class="text-xs text-muted-foreground">{m.admin_kpi_later()}</p>
			{/if}
		</section>
	{/if}
</div>
