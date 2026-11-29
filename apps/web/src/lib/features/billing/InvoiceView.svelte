<script lang="ts">
	import { NotFound } from '#lib/components/illustrations/index.js';
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import CircleXIcon from '@lucide/svelte/icons/circle-x';
	import LoaderIcon from '@lucide/svelte/icons/loader-circle';
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { isApiError } from '#lib/api/index.js';
	import { localized } from '#lib/nav.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import { backHref } from '#lib/url-state.svelte.js';
	import {
		formatDate,
		formatDateTime,
		formatIDR,
		invoiceStatusLabel,
		safeCheckoutUrl
	} from './format';
	import { canPayAgain, invoiceStatusVariant, paymentMethodLabel } from './impact';
	import { createInvoiceQuery, RESULT_POLL_LIMIT_MS } from './queries';
	import RetryPayment from './RetryPayment.svelte';
	import { recallReturn } from './return-to';
	import type { Transaction } from './types';

	/**
	 * One invoice with its transactions (FR-510). As the payment result page (`result`), it polls
	 * a pending invoice until the provider webhook settles it (API §8.3). A failed or expired
	 * payment offers "Coba bayar lagi" (employer-10); payment methods read as words (employer-21).
	 * A paid result leads back to the job draft billing was opened from, when there is one
	 * (employer-09).
	 */
	let { invoiceId, result = false }: { invoiceId: string; result?: boolean } = $props();

	const locale = $derived(getLocale());
	const since = Date.now();
	const invoice = createInvoiceQuery(
		() => invoiceId,
		() => (result ? { since } : { since: 0 })
	);
	/** The result page stops waiting when the polling window closes. */
	let timedOut = $state(false);
	onMount(() => {
		if (!result) return;
		const t = setTimeout(() => (timedOut = true), RESULT_POLL_LIMIT_MS);
		return () => clearTimeout(t);
	});
	const checkout = $derived(
		invoice.data?.checkout_url ? safeCheckoutUrl(invoice.data.checkout_url) : null
	);
	/** The job draft this tab came to billing from (`?next=` of the publish dialog). */
	const draft = $derived(result ? recallReturn() : null);
	// Back to the billing page with the invoice page it was left on (H-02).
	const billingHref = resolve(backHref('/employer/billing'));

	function txVariant(s: Transaction['status']): 'success' | 'destructive' | 'warning' {
		return s === 'success' ? 'success' : s === 'failed' ? 'destructive' : 'warning';
	}

	const notFound = $derived(
		invoice.isError &&
			isApiError(invoice.error) &&
			(invoice.error.status === 404 || invoice.error.status === 422)
	);
</script>

<svelte:head>
	<title>{result ? m.billing_result_title() : m.billing_invoice_title()} | FINDME</title>
</svelte:head>

<div class="flex w-full flex-col gap-6">
	<a
		href={billingHref}
		class="state-layer -ml-3 inline-flex min-h-10 w-fit items-center gap-2 rounded-shape-full px-3 text-label-lg text-primary max-sm:min-h-11"
	>
		<ArrowLeftIcon class="size-[18px]" aria-hidden="true" />
		{m.billing_back()}
	</a>
	{#if invoiceId === '' || notFound}
		<Empty title={m.billing_invoice_not_found()} description={m.billing_invoice_not_found_body()}>
			{#snippet illustration()}<NotFound />{/snippet}
		</Empty>
	{:else if invoice.isPending}
		<Loading variant="detail" rows={4} />
	{:else if invoice.isError}
		<ErrorState error={invoice.error} retry={() => invoice.refetch()} />
	{:else if invoice.data}
		{@const inv = invoice.data}
		{#if result}
			<div
				role="status"
				class="flex flex-col items-center gap-3 rounded-shape-xl border border-outline-variant px-6 py-10 text-center"
			>
				{#if inv.status === 'paid'}
					<CircleCheckIcon class="size-12 text-primary" aria-hidden="true" />
					<h1 class="text-headline-md text-on-surface">{m.billing_result_paid()}</h1>
					<p class="text-body-lg text-on-surface-variant">
						{inv.purpose === 'subscription'
							? m.billing_result_paid_plan({ plan: inv.subscription?.plan_name ?? '-' })
							: m.billing_result_paid_credits({ count: inv.post_purchase?.quantity ?? 0 })}
					</p>
				{:else if inv.status === 'pending' && !timedOut}
					<LoaderIcon
						class="size-12 text-on-surface-variant motion-safe:animate-spin"
						aria-hidden="true"
					/>
					<h1 class="text-headline-md text-on-surface">{m.billing_result_waiting()}</h1>
					<p class="text-body-lg text-on-surface-variant">{m.billing_result_waiting_body()}</p>
				{:else if inv.status === 'pending'}
					<LoaderIcon class="size-12 text-on-surface-variant" aria-hidden="true" />
					<h1 class="text-headline-md text-on-surface">{m.billing_result_slow()}</h1>
					<p class="text-body-lg text-on-surface-variant">{m.billing_result_slow_body()}</p>
				{:else}
					<CircleXIcon class="size-12 text-destructive" aria-hidden="true" />
					<h1 class="text-headline-md text-on-surface">{m.billing_result_failed()}</h1>
					<p class="text-body-lg text-on-surface-variant">{m.billing_result_failed_body()}</p>
					<RetryPayment invoice={inv} primary />
				{/if}
				{#if inv.status === 'paid' && draft}
					<a href={resolve(localized(draft))} class={buttonVariants({ variant: 'default' })}>
						{m.billing_return_draft()}
					</a>
				{/if}
				<a
					href={resolve(localized('/employer/billing'))}
					class={buttonVariants({
						variant: inv.status === 'paid' && !draft ? 'default' : 'outline'
					})}
				>
					{m.billing_result_dashboard()}
				</a>
			</div>
		{:else}
			<h1 class="text-headline-lg text-on-surface">{inv.invoice_number}</h1>
		{/if}

		<Card.Root>
			<Card.Header>
				<div class="flex flex-wrap items-center justify-between gap-2">
					<Card.Title>
						<h2 class="text-title-lg text-on-surface">
							{result ? inv.invoice_number : m.billing_invoice_title()}
						</h2>
					</Card.Title>
					<Badge variant={invoiceStatusVariant(inv.status)}>
						{invoiceStatusLabel(inv.status)}
					</Badge>
				</div>
			</Card.Header>
			<Card.Content class="flex flex-col gap-4">
				<dl class="grid gap-3 text-body-md sm:grid-cols-2">
					<div>
						<dt class="text-on-surface-variant">{m.billing_invoice_item()}</dt>
						<dd>
							{inv.purpose === 'subscription'
								? m.billing_invoice_for_plan({ plan: inv.subscription?.plan_name ?? '-' })
								: m.billing_invoice_for_credits({ count: inv.post_purchase?.quantity ?? 0 })}
						</dd>
					</div>
					<div>
						<dt class="text-on-surface-variant">{m.billing_invoice_amount()}</dt>
						<dd class="font-semibold">{formatIDR(inv.amount_idr, locale)}</dd>
					</div>
					<div>
						<dt class="text-on-surface-variant">{m.billing_invoice_due()}</dt>
						<dd>{formatDate(inv.due_date, locale)}</dd>
					</div>
					<div>
						<dt class="text-on-surface-variant">{m.billing_invoice_paid_at()}</dt>
						<dd>{formatDateTime(inv.paid_at, locale)}</dd>
					</div>
				</dl>
				{#if checkout && inv.status === 'pending'}
					<a href={checkout} rel="external noopener" class={buttonVariants({ variant: 'default' })}>
						{m.billing_invoice_pay()}
					</a>
				{:else if !result && canPayAgain(inv)}
					<div class="flex">
						<RetryPayment invoice={inv} primary />
					</div>
				{/if}
				<div class="flex flex-col gap-2">
					<h3 class="text-title-sm text-on-surface">{m.billing_tx_title()}</h3>
					{#if inv.transactions.length === 0}
						<p class="text-body-md text-on-surface-variant">{m.billing_tx_empty()}</p>
					{:else}
						<ul
							class="flex flex-col divide-y divide-outline-variant rounded-shape-md border border-outline-variant text-body-md"
						>
							{#each inv.transactions as tx (tx.id)}
								<li class="flex flex-wrap items-center justify-between gap-2 px-4 py-3">
									<span>
										{paymentMethodLabel(tx.payment_method)} · {formatDateTime(
											tx.processed_at,
											locale
										)}
									</span>
									<Badge variant={txVariant(tx.status)}>
										{tx.status === 'success'
											? m.billing_tx_success()
											: tx.status === 'failed'
												? m.billing_tx_failed()
												: m.billing_tx_pending()}
									</Badge>
								</li>
							{/each}
						</ul>
					{/if}
				</div>
			</Card.Content>
		</Card.Root>
	{/if}
</div>
