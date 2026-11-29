<script lang="ts">
	import { EmptyInbox, EmptySearch } from '#lib/components/illustrations/index.js';
	import { statusTone } from '#lib/design/status-tone.js';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { formatDateTime, formatIDR } from '#lib/features/billing/format.js';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import BillingNav from './BillingNav.svelte';
	import { isRoleRefused } from './errors';
	import { paymentMethodLabel, purposeLabel, transactionStatusLabel } from './labels';
	import {
		emptyTransactionFilter,
		isDay,
		parseTransactionFilter,
		PAYMENT_METHODS,
		orgFilterName,
		queryString,
		TRANSACTION_STATUSES,
		transactionFilterToSearch,
		transactionRangeInvalid
	} from './params';
	import { createTransactionsQuery } from './queries';
	import type { AdminPaymentMethod, AdminTransactionStatus, TransactionFilter } from './types';

	/**
	 * Every payment transaction (FR-718), newest first, filtered by status, method,
	 * organization and a UTC day range. Provider responses are never shown.
	 */
	const filter = $derived(parseTransactionFilter(page.url.searchParams));
	const invalidRange = $derived(transactionRangeInvalid(filter));
	const txs = createTransactionsQuery(
		() => filter,
		() => !invalidRange
	);
	const items = $derived(txs.data?.items ?? []);
	const locale = $derived(getLocale());
	const filtered = $derived(
		filter.status !== null ||
			filter.method !== null ||
			filter.organizationId !== '' ||
			filter.from !== '' ||
			filter.to !== ''
	);
	const orgName = $derived(orgFilterName(filter.organizationId, items));

	function apply(f: TransactionFilter) {
		goto(
			resolve(localized('/admin/billing/transactions' + queryString(transactionFilterToSearch(f)))),
			{ reset: f.page !== filter.page }
		);
	}

	function setDay(key: 'from' | 'to', v: string) {
		apply({ ...filter, [key]: isDay(v) ? v : '', page: 1 });
	}

	const pastEnd = $derived(
		!!txs.data && txs.data.items.length === 0 && txs.data.meta.total > 0 && filter.page > 1
	);
</script>

<svelte:head>
	<title>{m.admin_billing_transactions_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<PageHeader
		title={m.admin_billing_title()}
		description={m.admin_billing_transactions_subtitle()}
	/>
	<BillingNav />

	{#if txs.isError && isRoleRefused(txs.error)}
		<Forbidden />
	{:else}
		<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
			<div class="flex flex-col gap-2">
				<Label for="tx-status">{m.admin_billing_status()}</Label>
				<NativeSelect
					id="tx-status"
					value={filter.status ?? ''}
					onchange={(e) =>
						apply({
							...filter,
							status: (e.currentTarget.value || null) as AdminTransactionStatus | null,
							page: 1
						})}
					data-testid="tx-status"
				>
					<option value="">{m.admin_filter_all()}</option>
					{#each TRANSACTION_STATUSES as s (s)}
						<option value={s}>{transactionStatusLabel(s)}</option>
					{/each}
				</NativeSelect>
			</div>
			<div class="flex flex-col gap-2">
				<Label for="tx-method">{m.admin_billing_method()}</Label>
				<NativeSelect
					id="tx-method"
					value={filter.method ?? ''}
					onchange={(e) =>
						apply({
							...filter,
							method: (e.currentTarget.value || null) as AdminPaymentMethod | null,
							page: 1
						})}
					data-testid="tx-method"
				>
					<option value="">{m.admin_filter_all()}</option>
					{#each PAYMENT_METHODS as p (p)}
						<option value={p}>{paymentMethodLabel(p)}</option>
					{/each}
				</NativeSelect>
			</div>
			<div class="flex flex-col gap-2">
				<Label for="tx-from">{m.admin_billing_from()}</Label>
				<Input
					id="tx-from"
					type="date"
					value={filter.from}
					onchange={(e) => setDay('from', e.currentTarget.value)}
					aria-invalid={invalidRange}
					data-testid="tx-from"
				/>
			</div>
			<div class="flex flex-col gap-2">
				<Label for="tx-to">{m.admin_billing_to()}</Label>
				<Input
					id="tx-to"
					type="date"
					value={filter.to}
					onchange={(e) => setDay('to', e.currentTarget.value)}
					aria-invalid={invalidRange}
					data-testid="tx-to"
				/>
			</div>
		</div>
		{#if orgName}
			<div class="flex flex-wrap items-center gap-2 text-sm" data-testid="tx-org-filter">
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

		<section class="flex min-w-0 flex-col gap-4" aria-live="polite" aria-busy={txs.isFetching}>
			{#if invalidRange}
				<FormAlert message={m.admin_billing_err_range()} />
			{:else if txs.isPending}
				<Loading variant="table" rows={6} />
			{:else if txs.isError}
				<ErrorState error={txs.error} retry={() => txs.refetch()} />
			{:else if pastEnd}
				<Empty title={m.admin_page_out_title()}>
					{#snippet illustration()}<EmptySearch />{/snippet}
					{#snippet action()}
						<Button
							variant="outline"
							onclick={() =>
								apply({ ...filter, page: Math.max(txs.data?.meta.total_pages ?? 1, 1) })}
						>
							{m.admin_page_out_action()}
						</Button>
					{/snippet}
				</Empty>
			{:else if items.length === 0}
				<Empty
					title={m.admin_billing_transactions_empty()}
					description={filtered ? m.admin_empty_filtered() : undefined}
				>
					{#snippet illustration()}<EmptyInbox />{/snippet}
					{#snippet action()}
						{#if filtered}
							<Button variant="outline" onclick={() => apply(emptyTransactionFilter())}>
								{m.admin_filter_reset()}
							</Button>
						{/if}
					{/snippet}
				</Empty>
			{:else}
				<p class="text-sm text-muted-foreground">
					{m.admin_total({ count: txs.data.meta.total })}
				</p>
				<!-- From md a table; below it every row stacks as a card (campus-admin-19). -->
				<div
					class={[
						'md:overflow-x-auto md:rounded-shape-lg md:border md:border-outline-variant',
						txs.isPlaceholderData && 'opacity-60'
					]}
				>
					<Table.Root
						id="transactions-list"
						class="block md:table"
						data-testid="admin-transactions"
					>
						<Table.Header class="hidden md:table-header-group">
							<Table.Row>
								<Table.Head>{m.admin_billing_col_invoice()}</Table.Head>
								<Table.Head>{m.admin_billing_col_organization()}</Table.Head>
								<Table.Head>{m.admin_billing_col_purpose()}</Table.Head>
								<Table.Head class="text-right">{m.admin_billing_col_amount()}</Table.Head>
								<Table.Head>{m.admin_billing_method()}</Table.Head>
								<Table.Head>{m.admin_billing_status()}</Table.Head>
								<Table.Head>{m.admin_billing_col_created()}</Table.Head>
							</Table.Row>
						</Table.Header>
						<Table.Body
							class="flex flex-col gap-3 md:table-row-group max-md:[&_tr:last-child]:border"
						>
							{#each items as t (t.id)}
								<Table.Row
									class="flex flex-col gap-1.5 rounded-shape-lg border border-outline-variant p-3 md:table-row md:rounded-none md:border-x-0 md:p-0"
									data-testid="admin-transaction-row"
								>
									<Table.Cell
										class="p-0 font-mono text-body-sm break-all whitespace-normal md:px-3 md:py-2"
									>
										<span class="font-sans text-on-surface-variant md:hidden"
											>{`${m.admin_billing_col_invoice()}: `}
										</span>{t.invoice_number}
									</Table.Cell>
									<Table.Cell class="p-0 whitespace-normal md:max-w-56 md:px-3 md:py-2">
										<a
											href={resolve(
												localized(
													'/admin/billing/transactions' +
														queryString(
															transactionFilterToSearch({
																...filter,
																organizationId: t.organization_id,
																page: 1
															})
														)
												)
											)}
											class="text-primary hover:underline"
										>
											{t.organization_name ?? m.admin_billing_org_unknown()}
										</a>
									</Table.Cell>
									<Table.Cell class="p-0 whitespace-normal md:px-3 md:py-2">
										<span class="text-on-surface-variant md:hidden"
											>{`${m.admin_billing_col_purpose()}: `}
										</span>{purposeLabel(t.purpose)}{t.plan_name ? ` · ${t.plan_name}` : ''}
									</Table.Cell>
									<Table.Cell
										class="p-0 text-title-sm tabular-nums md:px-3 md:py-2 md:text-right md:text-body-md"
									>
										<span class="font-normal text-on-surface-variant md:hidden"
											>{`${m.admin_billing_col_amount()}: `}
										</span><span data-testid="tx-amount">{formatIDR(t.amount_idr, locale)}</span>
									</Table.Cell>
									<Table.Cell class="p-0 whitespace-normal md:px-3 md:py-2">
										<span class="text-on-surface-variant md:hidden"
											>{`${m.admin_billing_method()}: `}
										</span>{paymentMethodLabel(t.payment_method)}
									</Table.Cell>
									<Table.Cell class="p-0 md:px-3 md:py-2">
										<Badge variant={statusTone('transaction', t.status)}>
											{transactionStatusLabel(t.status)}
										</Badge>
									</Table.Cell>
									<Table.Cell
										class="p-0 text-body-sm whitespace-normal text-on-surface-variant md:px-3 md:py-2 md:text-body-md md:text-on-surface"
									>
										<span class="md:hidden">{m.admin_billing_col_created()}: </span>
										{formatDateTime(t.created_at, locale)}
									</Table.Cell>
								</Table.Row>
							{/each}
						</Table.Body>
					</Table.Root>
				</div>
				<Pager
					page={filter.page}
					total={txs.data.meta.total_pages}
					label={m.admin_pages()}
					focusTarget="#transactions-list"
					onchange={(p) => apply({ ...filter, page: p })}
				/>
			{/if}
		</section>
	{/if}
</div>
