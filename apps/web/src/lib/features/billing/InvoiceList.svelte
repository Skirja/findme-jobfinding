<script lang="ts">
	import { resolve } from '$app/paths';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { localized } from '#lib/nav.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import Pager from './Pager.svelte';
	import { formatDateTime, formatIDR, invoiceStatusLabel } from './format';
	import { createInvoicesQuery } from './queries';
	import type { InvoiceSummary } from './types';

	/** The organization's invoices, newest first (FR-509), each linking to its detail. */
	const locale = $derived(getLocale());
	let page = $state(1);
	const invoices = createInvoicesQuery(() => page);

	function what(i: InvoiceSummary): string {
		return i.purpose === 'subscription'
			? m.billing_invoice_for_plan({ plan: i.plan_name ?? '-' })
			: m.billing_invoice_for_credits({ count: i.quantity ?? 0 });
	}
</script>

<Card.Root>
	<Card.Header>
		<Card.Title><h2 class="text-xl font-bold">{m.billing_invoices_title()}</h2></Card.Title>
	</Card.Header>
	<Card.Content class="flex flex-col gap-4">
		{#if invoices.isPending}
			<Loading rows={3} />
		{:else if invoices.isError}
			<ErrorState error={invoices.error} retry={() => invoices.refetch()} />
		{:else if invoices.data && invoices.data.items.length === 0}
			<p class="text-sm text-muted-foreground">{m.billing_invoices_empty()}</p>
		{:else if invoices.data}
			{@const meta = invoices.data.meta}
			<ul class="flex flex-col divide-y rounded-lg border">
				{#each invoices.data.items as inv (inv.id)}
					<li>
						<a
							href={resolve(localized(`/employer/billing/invoices/${inv.id}`))}
							class="flex flex-wrap items-center justify-between gap-2 px-4 py-3 text-sm hover:bg-muted/50 focus-visible:bg-muted/50 focus-visible:outline-none"
						>
							<div class="flex flex-col">
								<span class="font-medium">{inv.invoice_number}</span>
								<span class="text-muted-foreground">
									{what(inv)} · {formatDateTime(inv.created_at, locale)}
								</span>
							</div>
							<div class="flex items-center gap-2">
								<span>{formatIDR(inv.amount_idr, locale)}</span>
								<Badge variant={inv.status === 'paid' ? 'default' : 'secondary'}>
									{invoiceStatusLabel(inv.status)}
								</Badge>
							</div>
						</a>
					</li>
				{/each}
			</ul>
			<Pager bind:page total={meta.total_pages} />
		{/if}
	</Card.Content>
</Card.Root>
