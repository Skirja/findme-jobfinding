<script lang="ts">
	import { resolve } from '$app/paths';
	import { ErrorState, Forbidden } from '#lib/components/state/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { formatIDR } from '#lib/features/billing/format.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { isRoleRefused } from './errors';
	import { formatCount, formatGrowth, growthFigures } from './labels';
	import { revenueTransactionsHref, todayUTC } from './params';
	import { createDashboardQuery } from './queries';
	import type { AdminDashboard } from './types';

	/**
	 * The admin dashboard (FR-701): live totals from Auth and Job, open reports, this month's
	 * revenue and 30-day growth (ADR-0030 §6). Revenue is "—" while Payment cannot answer; a
	 * growth figure is "—" while the earlier 30 days have no stats.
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
		{ key: 'pending_reports', label: m.admin_kpi_pending_reports, href: '/admin/reports' },
		// This month's transactions, where the figure comes from (campus-admin-06).
		{
			key: 'revenue_this_month',
			label: m.admin_kpi_revenue,
			href: revenueTransactionsHref(todayUTC())
		}
	];

	const dashboard = createDashboardQuery();
	const locale = $derived(getLocale());

	const growth = $derived(growthFigures(dashboard.data?.growth ?? null));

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
						<span class="text-xs text-muted-foreground">
							{k.key === 'revenue_this_month' ? m.admin_kpi_unavailable() : m.admin_kpi_later()}
						</span>
					{:else if k.href}
						<!-- "Buka" names its figure for screen readers too (campus-admin-22, WCAG 2.5.3). -->
						<a
							href={resolve(localized(k.href))}
							aria-label={m.admin_kpi_open_label({ label: k.label() })}
							class="text-sm text-primary hover:underline"
						>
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
					<li class="flex flex-col gap-1 rounded-xl border p-4" data-testid="growth-{g.key}">
						<span class="text-sm text-muted-foreground">{g.label()}</span>
						<span class="text-2xl font-bold tabular-nums">{formatGrowth(g.value, locale)}</span>
						{#if g.value === null}
							<span class="text-xs text-muted-foreground">{m.admin_growth_no_data()}</span>
						{/if}
					</li>
				{/each}
			</ul>
			<p class="text-xs text-muted-foreground">{m.admin_growth_hint()}</p>
		</section>
	{/if}
</div>
