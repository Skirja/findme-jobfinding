<script lang="ts">
	import { resolve } from '$app/paths';
	import { toast } from 'svelte-sonner';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { canManage as managerRole } from '#lib/features/organization/labels.js';
	import {
		createMyOrganizationQuery,
		isNoOrganization
	} from '#lib/features/organization/queries.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import CreditsSection from './CreditsSection.svelte';
	import CurrentPlan from './CurrentPlan.svelte';
	import InvoiceList from './InvoiceList.svelte';
	import PlanCards from './PlanCards.svelte';
	import { billingErrorMessage, safeCheckoutUrl } from './format';
	import {
		createPlansQuery,
		createStartTrial,
		createSubscribe,
		createSubscriptionQuery
	} from './queries';
	import type { Plan } from './types';

	/**
	 * The employer billing dashboard (FR-508–FR-521): current plan and usage, plans to subscribe
	 * to or try, post credits and invoices. Members without billing permission see it read-only.
	 */
	const org = createMyOrganizationQuery();
	const subscription = createSubscriptionQuery();
	const plans = createPlansQuery();
	const subscribe = createSubscribe();
	const trial = createStartTrial();

	let error = $state<string | null>(null);
	let busy = $state<string | null>(null);
	/** One key per subscribe intent, reused while the same plan is retried (API §8.3). */
	let intent: { planId: string; key: string } | null = null;

	const editable = $derived(org.data ? managerRole(org.data.type, org.data.my_role) : false);
	const current = $derived(subscription.data?.subscription ?? null);
	const live = $derived(current?.status === 'active' || current?.status === 'trial');
	const trialOpen = $derived(!live && (subscription.data?.trialAvailable ?? false));
	/** The plan whose free trial waits for confirmation (one trial per organization). */
	let trialPlan = $state<Plan | null>(null);

	async function choose(plan: Plan) {
		error = null;
		busy = plan.id;
		if (intent?.planId !== plan.id) intent = { planId: plan.id, key: crypto.randomUUID() };
		const request = intent;
		try {
			const c = await subscribe.mutateAsync(request);
			intent = null;
			const url = safeCheckoutUrl(c.checkout_url);
			if (url) {
				window.location.assign(url);
				return;
			}
			error = m.billing_err_generic();
		} catch (err) {
			error = billingErrorMessage(err);
		}
		busy = null;
	}

	async function startTrial(plan: Plan) {
		trialPlan = null;
		error = null;
		busy = `trial:${plan.id}`;
		try {
			await trial.mutateAsync(plan.id);
			toast.success(m.billing_trial_started({ plan: plan.name }));
		} catch (err) {
			error = billingErrorMessage(err);
		}
		busy = null;
	}
</script>

<svelte:head>
	<title>{m.billing_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.billing_title()}</h1>
		<p class="text-muted-foreground">{m.billing_subtitle()}</p>
	</div>

	{#if org.isPending || subscription.isPending}
		<Loading rows={6} />
	{:else if org.isError && isNoOrganization(org.error)}
		<div class="flex flex-col items-start gap-3 rounded-xl border px-6 py-8">
			<p>{m.billing_err_no_organization()}</p>
			<a
				href={resolve(localized('/employer/organization'))}
				class={buttonVariants({ variant: 'default' })}
			>
				{m.billing_create_organization()}
			</a>
		</div>
	{:else if org.isError}
		<ErrorState error={org.error} retry={() => org.refetch()} />
	{:else if subscription.isError}
		<ErrorState error={subscription.error} retry={() => subscription.refetch()} />
	{:else}
		{#if !editable}
			<p class="rounded-lg border bg-muted/50 px-4 py-3 text-sm">{m.billing_readonly_note()}</p>
		{/if}

		<CurrentPlan subscription={current} canManage={editable} />

		<section class="flex flex-col gap-4" aria-labelledby="billing-plans">
			<div class="flex flex-col gap-1">
				<h2 id="billing-plans" class="text-xl font-bold">{m.billing_plans_title()}</h2>
				<p class="text-sm text-muted-foreground">
					{live ? m.billing_plans_replace_note() : m.billing_plans_body()}
				</p>
			</div>
			<FormAlert message={error} />
			{#if plans.isPending}
				<Loading rows={3} />
			{:else if plans.isError}
				<ErrorState error={plans.error} retry={() => plans.refetch()} />
			{:else if plans.data && plans.data.length === 0}
				<p class="text-sm text-muted-foreground">{m.billing_plans_empty()}</p>
			{:else if plans.data}
				<PlanCards plans={plans.data} currentSlug={live ? current?.plan.slug : null}>
					{#snippet actions(plan)}
						{#if editable && !(live && current?.plan.slug === plan.slug)}
							<Button disabled={busy !== null} onclick={() => choose(plan)}>
								{busy === plan.id ? m.billing_redirecting() : m.billing_subscribe()}
							</Button>
						{/if}
						{#if editable && trialOpen}
							<Button variant="outline" disabled={busy !== null} onclick={() => (trialPlan = plan)}>
								{busy === `trial:${plan.id}` ? m.billing_working() : m.billing_trial_start()}
							</Button>
						{/if}
					{/snippet}
				</PlanCards>
				{#if editable && trialOpen}
					<p class="text-xs text-muted-foreground">{m.billing_trial_note()}</p>
				{/if}
				<Dialog.Root
					open={trialPlan !== null}
					onOpenChange={(open) => {
						if (!open) trialPlan = null;
					}}
				>
					<Dialog.Content>
						<Dialog.Header>
							<Dialog.Title>{m.billing_trial_confirm_title()}</Dialog.Title>
							<Dialog.Description>
								{m.billing_trial_confirm_body({ plan: trialPlan?.name ?? '' })}
							</Dialog.Description>
						</Dialog.Header>
						<Dialog.Footer>
							<Button variant="outline" onclick={() => (trialPlan = null)}>
								{m.billing_trial_confirm_back()}
							</Button>
							<Button onclick={() => trialPlan && startTrial(trialPlan)}>
								{m.billing_trial_confirm()}
							</Button>
						</Dialog.Footer>
					</Dialog.Content>
				</Dialog.Root>
			{/if}
		</section>

		{#if editable}
			<CreditsSection canManage={editable} />
			<InvoiceList />
		{/if}
	{/if}
</div>
