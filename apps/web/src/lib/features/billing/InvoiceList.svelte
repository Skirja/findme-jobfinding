<script lang="ts">
	import { resolve } from '$app/paths';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { localized } from '#lib/nav.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import { param, urlState } from '#lib/url-state.svelte.js';
	import { formatDateTime, formatIDR, invoiceStatusLabel } from './format';
	import { invoiceStatusVariant } from './impact';
	import { createInvoicesQuery } from './queries';
	import type { InvoiceSummary } from './types';

	/** The organization's invoices, newest first (FR-509), each linking to its detail. */
	const locale = $derived(getLocale());
	// The list page lives in the URL (H-02), so an invoice's "back" returns to it.
	const view = urlState({ invoice_page: param.number(1, { min: 1, integer: true }) });
	const page = $derived(view.values.invoice_page);
	const invoices = createInvoicesQuery(() => page);

	function what(i: InvoiceSummary): string {
		return i.purpose === 'subscription'
			? m.billing_invoice_for_plan({ plan: i.plan_name ?? '-' })
			: m.billing_invoice_for_credits({ count: i.quantity ?? 0 });
	}
</script>

<Card.Root>
	<Card.Header>
		<Card.Title>
			<h2 id="billing-invoices" class="text-title-lg text-on-surface">
				{m.billing_invoices_title()}
			</h2>
		</Card.Title>
	</Card.Header>
	<Card.Content class="flex flex-col gap-4">
		{#if invoices.isPending}
			<Loading rows={3} />
		{:else if invoices.isError}
			<ErrorState error={invoices.error} retry={() => invoices.refetch()} />
		{:else if invoices.data && invoices.data.items.length === 0}
			<p class="text-body-md text-on-surface-variant">{m.billing_invoices_empty()}</p>
		{:else if invoices.data}
			{@const meta = invoices.data.meta}
			<ul
				class="flex flex-col divide-y divide-outline-variant rounded-shape-md border border-outline-variant"
			>
				{#each invoices.data.items as inv (inv.id)}
					<li>
						<a
							href={resolve(localized(`/employer/billing/invoices/${inv.id}`))}
							class="state-layer flex min-h-11 flex-wrap items-center justify-between gap-2 px-4 py-3 text-body-md focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid"
						>
							<div class="flex flex-col">
								<span class="font-medium">{inv.invoice_number}</span>
								<span class="text-on-surface-variant">
									{what(inv)} · {formatDateTime(inv.created_at, locale)}
								</span>
							</div>
							<div class="flex items-center gap-2">
								<span class="tabular-nums">{formatIDR(inv.amount_idr, locale)}</span>
								<Badge variant={invoiceStatusVariant(inv.status)}>
									{invoiceStatusLabel(inv.status)}
								</Badge>
							</div>
						</a>
					</li>
				{/each}
			</ul>
			<Pager
				{page}
				total={meta.total_pages}
				label={m.billing_invoices_pager()}
				focusTarget="#billing-invoices"
				href={(p) => view.href({ invoice_page: p })}
				onchange={(p) => view.set({ invoice_page: p }, { push: true })}
			/>
		{/if}
	</Card.Content>
</Card.Root>
