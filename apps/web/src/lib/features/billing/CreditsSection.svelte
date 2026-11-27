<script lang="ts">
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { submitError } from '#lib/forms/submit.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import { param, urlState } from '#lib/url-state.svelte.js';
	import { billingErrorMessage, formatDateTime, formatIDR } from './format';
	import { purchaseFlow } from './pay';
	import { createPricingQuery, createPurchaseCredits, createPurchasesQuery } from './queries';
	import { creditsSchema, MAX_CREDITS } from './schemas';
	import type { PostPurchase } from './types';

	/**
	 * Pay-per-post credits (FR-519–FR-521): the price, the purchase form for billing managers
	 * and the purchase history with the credits still usable.
	 */
	let { canManage }: { canManage: boolean } = $props();

	const locale = $derived(getLocale());
	const pricing = createPricingQuery();
	// The history page lives in the URL (H-02), next to the invoice list's own page.
	const view = urlState({ credit_page: param.number(1, { min: 1, integer: true }) });
	const page = $derived(view.values.credit_page);
	const purchases = createPurchasesQuery(() => page);
	const purchase = createPurchaseCredits();
	const pay = purchaseFlow(purchase);
	let formError = $state<string | null>(null);

	const form = superForm(defaults({ quantity: 1 }, zod4(creditsSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(creditsSchema),
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid || f.data.quantity === null) return;
			try {
				await pay(f.data.quantity);
			} catch (err) {
				formError = submitError(f, err, {
					field: () => m.billing_v_quantity({ max: MAX_CREDITS }),
					request: billingErrorMessage
				});
			}
		}
	});
	const { form: formData, enhance, submitting } = form;

	const total = $derived.by(() => {
		const q = $formData.quantity;
		const valid = typeof q === 'number' && Number.isInteger(q) && q >= 1 && q <= MAX_CREDITS;
		return pricing.data && valid ? pricing.data.unit_price_idr * q : null;
	});

	function creditVariant(p: PostPurchase): 'success' | 'neutral' | 'warning' {
		return p.status === 'active' ? 'success' : p.status === 'pending' ? 'warning' : 'neutral';
	}

	function statusLabel(p: PostPurchase): string {
		switch (p.status) {
			case 'active':
				return m.billing_credit_active();
			case 'exhausted':
				return m.billing_credit_exhausted();
			case 'pending':
				return m.billing_credit_pending();
			default:
				return m.billing_credit_cancelled();
		}
	}
</script>

<Card.Root>
	<Card.Header>
		<Card.Title>
			<h2 id="billing-credits" class="text-title-lg text-on-surface">
				{m.billing_credits_title()}
			</h2>
		</Card.Title>
		<Card.Description>{m.billing_credits_body()}</Card.Description>
	</Card.Header>
	<Card.Content class="flex flex-col gap-6">
		{#if pricing.data}
			<p class="text-body-md">
				{m.billing_credits_price({ price: formatIDR(pricing.data.unit_price_idr, locale) })}
			</p>
		{/if}
		{#if purchases.data}
			<p class="text-title-md text-on-surface">
				{m.billing_credits_remaining({ count: purchases.data.meta.credits_remaining })}
			</p>
		{/if}

		{#if canManage}
			<FormAlert message={formError} />
			<form
				method="POST"
				use:enhance
				class="flex flex-col gap-3 sm:flex-row sm:items-end"
				novalidate
			>
				<Form.Field {form} name="quantity" class="sm:w-40">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>{m.billing_credits_quantity()}</Form.Label>
							<Input
								{...props}
								type="number"
								min="1"
								max={MAX_CREDITS}
								inputmode="numeric"
								bind:value={$formData.quantity}
							/>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>
				<Form.Button disabled={$submitting}>
					{$submitting
						? m.billing_working()
						: total === null
							? m.billing_credits_buy()
							: m.billing_credits_buy_total({ total: formatIDR(total, locale) })}
				</Form.Button>
			</form>
		{/if}

		{#if purchases.isPending}
			<Loading rows={2} />
		{:else if purchases.isError}
			<ErrorState error={purchases.error} retry={() => purchases.refetch()} />
		{:else if purchases.data && purchases.data.items.length === 0}
			<p class="text-body-md text-on-surface-variant">{m.billing_credits_empty()}</p>
		{:else if purchases.data}
			{@const meta = purchases.data.meta}
			<ul
				class="flex flex-col divide-y divide-outline-variant rounded-shape-md border border-outline-variant"
			>
				{#each purchases.data.items as p (p.id)}
					<li class="flex flex-wrap items-center justify-between gap-2 px-4 py-3 text-body-md">
						<div class="flex flex-col">
							<span class="font-medium">
								{m.billing_credits_row({ quantity: p.quantity, remaining: p.remaining })}
							</span>
							<span class="text-on-surface-variant">{formatDateTime(p.created_at, locale)}</span>
						</div>
						<div class="flex items-center gap-2">
							<span>{formatIDR(p.total_amount_idr, locale)}</span>
							<Badge variant={creditVariant(p)}>{statusLabel(p)}</Badge>
						</div>
					</li>
				{/each}
			</ul>
			<Pager
				{page}
				total={meta.total_pages}
				label={m.billing_credits_pager()}
				focusTarget="#billing-credits"
				href={(p) => view.href({ credit_page: p })}
				onchange={(p) => view.set({ credit_page: p }, { push: true })}
			/>
		{/if}
	</Card.Content>
</Card.Root>
