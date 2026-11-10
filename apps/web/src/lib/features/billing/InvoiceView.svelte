<script lang="ts">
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
	import {
		formatDate,
		formatDateTime,
		formatIDR,
		invoiceStatusLabel,
		safeCheckoutUrl
	} from './format';
	import { createInvoiceQuery, RESULT_POLL_LIMIT_MS } from './queries';

	/**
	 * One invoice with its transactions (FR-510). As the payment result page (`result`), it polls
	 * a pending invoice until the provider webhook settles it (API §8.3).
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
	const notFound = $derived(
		invoice.isError &&
			isApiError(invoice.error) &&
			(invoice.error.status === 404 || invoice.error.status === 422)
	);
</script>

<svelte:head>
	<title>{result ? m.billing_result_title() : m.billing_invoice_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
	<a href={resolve(localized('/employer/billing'))} class="text-sm underline underline-offset-4">
		{m.billing_back()}
	</a>
	{#if invoiceId === '' || notFound}
		<Empty title={m.billing_invoice_not_found()} description={m.billing_invoice_not_found_body()} />
	{:else if invoice.isPending}
		<Loading rows={4} />
	{:else if invoice.isError}
		<ErrorState error={invoice.error} retry={() => invoice.refetch()} />
	{:else if invoice.data}
		{@const inv = invoice.data}
		{#if result}
			<div
				role="status"
				class="flex flex-col items-center gap-3 rounded-xl border px-6 py-10 text-center"
			>
				{#if inv.status === 'paid'}
					<CircleCheckIcon class="size-12 text-primary" aria-hidden="true" />
					<h1 class="text-2xl font-bold">{m.billing_result_paid()}</h1>
					<p class="text-muted-foreground">
						{inv.purpose === 'subscription'
							? m.billing_result_paid_plan({ plan: inv.subscription?.plan_name ?? '-' })
							: m.billing_result_paid_credits({ count: inv.post_purchase?.quantity ?? 0 })}
					</p>
				{:else if inv.status === 'pending' && !timedOut}
					<LoaderIcon class="size-12 animate-spin text-muted-foreground" aria-hidden="true" />
					<h1 class="text-2xl font-bold">{m.billing_result_waiting()}</h1>
					<p class="text-muted-foreground">{m.billing_result_waiting_body()}</p>
				{:else if inv.status === 'pending'}
					<LoaderIcon class="size-12 text-muted-foreground" aria-hidden="true" />
					<h1 class="text-2xl font-bold">{m.billing_result_slow()}</h1>
					<p class="text-muted-foreground">{m.billing_result_slow_body()}</p>
				{:else}
					<CircleXIcon class="size-12 text-destructive" aria-hidden="true" />
					<h1 class="text-2xl font-bold">{m.billing_result_failed()}</h1>
					<p class="text-muted-foreground">{m.billing_result_failed_body()}</p>
				{/if}
				<a
					href={resolve(localized('/employer/billing'))}
					class={buttonVariants({ variant: inv.status === 'paid' ? 'default' : 'outline' })}
				>
					{m.billing_result_dashboard()}
				</a>
			</div>
		{:else}
			<h1 class="text-3xl font-extrabold tracking-tight">{inv.invoice_number}</h1>
		{/if}

		<Card.Root>
			<Card.Header>
				<div class="flex flex-wrap items-center justify-between gap-2">
					<Card.Title>
						<h2 class="text-lg font-bold">
							{result ? inv.invoice_number : m.billing_invoice_title()}
						</h2>
					</Card.Title>
					<Badge variant={inv.status === 'paid' ? 'default' : 'secondary'}>
						{invoiceStatusLabel(inv.status)}
					</Badge>
				</div>
			</Card.Header>
			<Card.Content class="flex flex-col gap-4">
				<dl class="grid gap-3 text-sm sm:grid-cols-2">
					<div>
						<dt class="text-muted-foreground">{m.billing_invoice_item()}</dt>
						<dd>
							{inv.purpose === 'subscription'
								? m.billing_invoice_for_plan({ plan: inv.subscription?.plan_name ?? '-' })
								: m.billing_invoice_for_credits({ count: inv.post_purchase?.quantity ?? 0 })}
						</dd>
					</div>
					<div>
						<dt class="text-muted-foreground">{m.billing_invoice_amount()}</dt>
						<dd class="font-semibold">{formatIDR(inv.amount_idr, locale)}</dd>
					</div>
					<div>
						<dt class="text-muted-foreground">{m.billing_invoice_due()}</dt>
						<dd>{formatDate(inv.due_date, locale)}</dd>
					</div>
					<div>
						<dt class="text-muted-foreground">{m.billing_invoice_paid_at()}</dt>
						<dd>{formatDateTime(inv.paid_at, locale)}</dd>
					</div>
				</dl>
				{#if checkout && inv.status === 'pending'}
					<a href={checkout} rel="external noopener" class={buttonVariants({ variant: 'default' })}>
						{m.billing_invoice_pay()}
					</a>
				{/if}
				<div class="flex flex-col gap-2">
					<h3 class="font-semibold">{m.billing_tx_title()}</h3>
					{#if inv.transactions.length === 0}
						<p class="text-sm text-muted-foreground">{m.billing_tx_empty()}</p>
					{:else}
						<ul class="flex flex-col divide-y rounded-lg border text-sm">
							{#each inv.transactions as tx (tx.id)}
								<li class="flex flex-wrap items-center justify-between gap-2 px-4 py-3">
									<span
										>{tx.payment_method.toUpperCase()} · {formatDateTime(
											tx.processed_at,
											locale
										)}</span
									>
									<Badge variant={tx.status === 'success' ? 'default' : 'secondary'}>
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
