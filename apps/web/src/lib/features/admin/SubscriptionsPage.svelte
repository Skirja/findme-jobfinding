<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import {
		formatDate,
		formatDateTime,
		lastValidDay,
		subscriptionStatusLabel
	} from '#lib/features/billing/format.js';
	import { selectClass } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import AdminPager from './AdminPager.svelte';
	import BillingNav from './BillingNav.svelte';
	import { isRoleRefused } from './errors';
	import { subscriptionVariant } from './labels';
	import {
		emptySubscriptionFilter,
		parseSubscriptionFilter,
		orgFilterName,
		queryString,
		SUBSCRIPTION_STATUSES,
		subscriptionFilterToSearch
	} from './params';
	import { createAdminPlansQuery, createSubscriptionsQuery } from './queries';
	import type { AdminSubscriptionStatus, SubscriptionFilter } from './types';

	/**
	 * Every subscription (FR-717), newest first, filtered by status, plan and organization.
	 * The filters live in the URL query.
	 */
	const filter = $derived(parseSubscriptionFilter(page.url.searchParams));
	const subs = createSubscriptionsQuery(() => filter);
	const plans = createAdminPlansQuery();
	const items = $derived(subs.data?.items ?? []);
	const locale = $derived(getLocale());
	const filtered = $derived(
		filter.status !== null || filter.planId !== '' || filter.organizationId !== ''
	);
	const orgName = $derived(orgFilterName(filter.organizationId, items));

	function apply(f: SubscriptionFilter) {
		goto(resolve(localized('/admin/billing' + queryString(subscriptionFilterToSearch(f)))), {
			reset: f.page !== filter.page
		});
	}

	const pastEnd = $derived(
		!!subs.data && subs.data.items.length === 0 && subs.data.meta.total > 0 && filter.page > 1
	);
</script>

<svelte:head>
	<title>{m.admin_billing_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.admin_billing_title()}</h1>
		<p class="text-muted-foreground">{m.admin_billing_subscriptions_subtitle()}</p>
	</div>
	<BillingNav />

	{#if subs.isError && isRoleRefused(subs.error)}
		<Forbidden />
	{:else}
		<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:w-2/3">
			<div class="flex flex-col gap-2">
				<Label for="subs-status">{m.admin_billing_status()}</Label>
				<select
					id="subs-status"
					class={selectClass}
					value={filter.status ?? ''}
					onchange={(e) =>
						apply({
							...filter,
							status: (e.currentTarget.value || null) as AdminSubscriptionStatus | null,
							page: 1
						})}
					data-testid="subs-status"
				>
					<option value="">{m.admin_filter_all()}</option>
					{#each SUBSCRIPTION_STATUSES as s (s)}
						<option value={s}>{subscriptionStatusLabel(s)}</option>
					{/each}
				</select>
			</div>
			<div class="flex flex-col gap-2">
				<Label for="subs-plan">{m.admin_billing_plan()}</Label>
				<select
					id="subs-plan"
					class={selectClass}
					value={filter.planId}
					onchange={(e) => apply({ ...filter, planId: e.currentTarget.value, page: 1 })}
					data-testid="subs-plan"
				>
					<option value="">{m.admin_filter_all()}</option>
					{#each plans.data ?? [] as p (p.id)}
						<option value={p.id}>{p.name}</option>
					{/each}
				</select>
			</div>
		</div>
		{#if orgName}
			<div class="flex flex-wrap items-center gap-2 text-sm" data-testid="subs-org-filter">
				<span>{m.admin_jobs_org_filter({ name: orgName })}</span>
				<Button
					variant="outline"
					size="sm"
					onclick={() => apply({ ...filter, organizationId: '', page: 1 })}
				>
					{m.admin_jobs_org_clear()}
				</Button>
			</div>
		{/if}

		<section class="flex min-w-0 flex-col gap-4" aria-live="polite" aria-busy={subs.isFetching}>
			{#if subs.isPending}
				<Loading rows={6} />
			{:else if subs.isError}
				<ErrorState error={subs.error} retry={() => subs.refetch()} />
			{:else if pastEnd}
				<Empty title={m.admin_page_out_title()}>
					{#snippet action()}
						<Button
							variant="outline"
							onclick={() =>
								apply({ ...filter, page: Math.max(subs.data?.meta.total_pages ?? 1, 1) })}
						>
							{m.admin_page_out_action()}
						</Button>
					{/snippet}
				</Empty>
			{:else if items.length === 0}
				<Empty
					title={m.admin_billing_subscriptions_empty()}
					description={filtered ? m.admin_empty_filtered() : undefined}
				>
					{#snippet action()}
						{#if filtered}
							<Button variant="outline" onclick={() => apply(emptySubscriptionFilter())}>
								{m.admin_filter_reset()}
							</Button>
						{/if}
					{/snippet}
				</Empty>
			{:else}
				<p class="text-sm text-muted-foreground">
					{m.admin_total({ count: subs.data.meta.total })}
				</p>
				<!-- From md a table; below it every row stacks as a card (campus-admin-19). -->
				<div
					class={[
						'md:overflow-x-auto md:rounded-shape-lg md:border md:border-outline-variant',
						subs.isPlaceholderData && 'opacity-60'
					]}
				>
					<Table.Root class="block md:table" data-testid="admin-subscriptions">
						<Table.Header class="hidden md:table-header-group">
							<Table.Row>
								<Table.Head>{m.admin_billing_col_organization()}</Table.Head>
								<Table.Head>{m.admin_billing_plan()}</Table.Head>
								<Table.Head>{m.admin_billing_status()}</Table.Head>
								<Table.Head>{m.admin_billing_col_period()}</Table.Head>
								<Table.Head class="text-right">{m.admin_billing_col_posts()}</Table.Head>
								<Table.Head>{m.admin_billing_col_created()}</Table.Head>
							</Table.Row>
						</Table.Header>
						<Table.Body class="flex flex-col gap-3 md:table-row-group">
							{#each items as s (s.id)}
								<Table.Row
									class="flex flex-col gap-1.5 rounded-shape-lg border border-outline-variant p-3 md:table-row md:rounded-none md:border-x-0 md:p-0"
									data-testid="admin-subscription-row"
								>
									<Table.Cell class="p-0 whitespace-normal md:max-w-56 md:px-3 md:py-2">
										<a
											href={resolve(
												localized(
													'/admin/billing' +
														queryString(
															subscriptionFilterToSearch({
																...filter,
																organizationId: s.organization_id,
																page: 1
															})
														)
												)
											)}
											class="text-primary hover:underline"
										>
											{s.organization_name ?? m.admin_billing_org_unknown()}
										</a>
									</Table.Cell>
									<Table.Cell class="p-0 whitespace-normal md:px-3 md:py-2">
										<span class="text-on-surface-variant md:hidden"
											>{`${m.admin_billing_plan()}: `}
										</span>{s.plan_name}
									</Table.Cell>
									<Table.Cell class="p-0 md:px-3 md:py-2">
										<Badge variant={subscriptionVariant(s.status)}>
											{subscriptionStatusLabel(s.status)}
										</Badge>
									</Table.Cell>
									<Table.Cell class="p-0 whitespace-normal md:px-3 md:py-2">
										<span class="text-on-surface-variant md:hidden"
											>{`${m.admin_billing_col_period()}: `}
										</span>
										{formatDate(s.start_date, locale)} –
										{s.end_date
											? formatDate(lastValidDay(s.end_date), locale)
											: m.admin_billing_no_end()}
									</Table.Cell>
									<Table.Cell class="p-0 tabular-nums md:px-3 md:py-2 md:text-right">
										<span class="text-on-surface-variant md:hidden"
											>{`${m.admin_billing_col_posts()}: `}
										</span>{s.posts_used}/{s.posts_limit}
									</Table.Cell>
									<Table.Cell
										class="p-0 text-body-sm whitespace-normal text-on-surface-variant md:px-3 md:py-2 md:text-body-md md:text-on-surface"
									>
										<span class="md:hidden">{m.admin_billing_col_created()}: </span>
										{formatDateTime(s.created_at, locale)}
									</Table.Cell>
								</Table.Row>
							{/each}
						</Table.Body>
					</Table.Root>
				</div>
				<AdminPager
					page={filter.page}
					total={subs.data.meta.total_pages}
					onpage={(p) => apply({ ...filter, page: p })}
				/>
			{/if}
		</section>
	{/if}
</div>
