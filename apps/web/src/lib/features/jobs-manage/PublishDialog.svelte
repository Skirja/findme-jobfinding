<script lang="ts">
	import { resolve } from '$app/paths';
	import { toast } from 'svelte-sonner';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { isApiError } from '#lib/api/errors.js';
	import { resolveTarget, type FocusTarget } from '#lib/components/patterns/focus.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { jobErrorMessage } from './errors';
	import { createEntitlementsQuery, createPublishJob } from './queries';
	import type { Job, JobArea } from './types';

	/**
	 * The publish confirmation (FR-304, FR-522): shows the posts left (subscription quota first,
	 * then credits) before a draft goes live. It never leaves the employer stuck (employer-09,
	 * employer-10): a quota that cannot be loaded and a publish that failed for a temporary reason
	 * both offer "Coba lagi", and with no posts left the billing link carries this draft as `next`
	 * so the employer comes back to it after buying. A campus has no billing area (its partnership
	 * plan posts without limit), so it gets no billing link. A refusal a retry cannot fix (the
	 * job is no longer a draft, the plan no longer allows a flag) shows its reason with the action
	 * off. While the publish runs the dialog cannot be dismissed: it would still publish.
	 */
	let {
		job = $bindable(),
		area = 'employer',
		onPublished,
		onClosed,
		focusAfter
	}: {
		job: { id: string; title: string } | null;
		area?: JobArea;
		onPublished?: (job: Job) => void;
		/** After the dialog closed, published or not. */
		onClosed?: () => void;
		/**
		 * Where focus goes once the dialog closed, for a page where the control that opened it is
		 * gone by then (the editor swaps its buttons after a save). By default it returns there.
		 */
		focusAfter?: (job: { id: string; title: string }) => FocusTarget;
	} = $props();

	// Read only while the dialog is open: it calls Payment.
	const entitlements = createEntitlementsQuery(() => job !== null);
	const publish = createPublishJob();
	let pending = $state(false);
	// Every opening (another job, or the same one again) starts without the last failure.
	let error: string | null = $derived.by(() => {
		void job;
		return null;
	});
	let noPost = $derived.by(() => {
		void job;
		return false;
	});
	let temporary = $derived.by(() => {
		void job;
		return false;
	});
	// The job stays on screen while the dialog animates closed.
	let last: { id: string; title: string } | null = null;
	const shown = $derived.by(() => {
		if (job) last = job;
		return job ?? last;
	});

	const e = $derived(entitlements.data);
	const total = $derived(e ? e.subscription_posts_remaining + e.post_credits_remaining : 0);
	const canPublish = $derived(e ? e.unlimited_posts || total > 0 : false);
	// Only a temporary failure (a service down, a lost connection) can simply be tried again.
	const retry = $derived(error !== null && !noPost && temporary);
	const refused = $derived(error !== null && !noPost && !temporary);
	const billingHref = $derived.by(() => {
		if (area !== 'employer' || !job) return null;
		const next = `/${area}/jobs/${job.id}`;
		return localized(`/employer/billing?next=${encodeURIComponent(next)}`);
	});

	function close() {
		if (pending) return;
		job = null;
		onClosed?.();
	}

	async function confirm() {
		if (!job || pending) return;
		error = null;
		pending = true;
		try {
			const published = await publish.mutateAsync(job.id);
			pending = false;
			toast.success(m.jobs_published({ title: published.title }));
			onPublished?.(published);
			close();
		} catch (err) {
			pending = false;
			noPost = isApiError(err) && err.code === 'ENTITLEMENT_REQUIRED';
			temporary = !isApiError(err) || err.status === 429 || err.status >= 500;
			error = jobErrorMessage(err);
		}
	}
</script>

<Dialog.Root
	open={job !== null}
	onOpenChange={(open) => {
		if (!open) close();
	}}
>
	<Dialog.Content
		class="rounded-shape-xl"
		interactOutsideBehavior={pending ? 'ignore' : 'close'}
		escapeKeydownBehavior={pending ? 'ignore' : 'close'}
		onCloseAutoFocus={(ev) => {
			const target = shown && focusAfter ? resolveTarget(focusAfter(shown)) : null;
			if (!target) return;
			ev.preventDefault();
			target.focus();
		}}
	>
		<Dialog.Header>
			<Dialog.Title class="text-headline-sm">{m.jobs_publish_title()}</Dialog.Title>
			<Dialog.Description class="text-body-md text-on-surface-variant">
				{e?.unlimited_posts
					? m.jobs_publish_body_unlimited({ title: shown?.title ?? '' })
					: m.jobs_publish_body({ title: shown?.title ?? '' })}
			</Dialog.Description>
		</Dialog.Header>
		<div class="flex flex-col gap-3 text-body-md" aria-live="polite">
			{#if entitlements.isPending}
				<p class="text-on-surface-variant">{m.jobs_quota_loading()}</p>
			{:else if entitlements.isError}
				<div class="flex flex-wrap items-center justify-between gap-2">
					<p class="text-on-surface-variant">{m.jobs_quota_error()}</p>
					<Button variant="outline" size="sm" onclick={() => entitlements.refetch()}>
						{m.jobs_retry()}
					</Button>
				</div>
			{:else if e}
				{#if e.unlimited_posts}
					<p>{m.jobs_quota_unlimited()}</p>
				{:else}
					<dl
						class="grid grid-cols-[1fr_auto] gap-x-4 gap-y-1 rounded-shape-md border border-outline-variant p-3"
					>
						<dt class="text-on-surface-variant">{m.jobs_quota_plan()}</dt>
						<dd class="text-right font-medium">{e.plan_name ?? m.jobs_quota_no_plan()}</dd>
						<dt class="text-on-surface-variant">{m.jobs_quota_subscription()}</dt>
						<dd class="text-right font-medium tabular-nums">{e.subscription_posts_remaining}</dd>
						<dt class="text-on-surface-variant">{m.jobs_quota_credits()}</dt>
						<dd class="text-right font-medium tabular-nums">{e.post_credits_remaining}</dd>
					</dl>
					{#if canPublish}
						<p class="text-on-surface-variant">
							{e.subscription_posts_remaining > 0
								? m.jobs_quota_uses_subscription()
								: m.jobs_quota_uses_credit()}
						</p>
					{/if}
				{/if}
				{#if !canPublish || noPost}
					<div class="flex flex-col gap-1">
						<p>
							{m.jobs_quota_none()}
							{#if billingHref}
								<a
									class="font-medium text-primary underline underline-offset-4"
									href={resolve(billingHref)}>{m.jobs_quota_buy()}</a
								>
							{/if}
						</p>
						{#if billingHref}
							<p class="text-on-surface-variant">{m.jobs_quota_return_note()}</p>
						{/if}
					</div>
				{/if}
			{/if}
			<FormAlert message={error} />
		</div>
		<Dialog.Footer>
			<Dialog.Close class={buttonVariants({ variant: 'outline' })} disabled={pending}>
				{m.jobs_cancel()}
			</Dialog.Close>
			<Button disabled={pending || !canPublish || refused} onclick={confirm}>
				{#if pending}
					{m.jobs_publishing()}
				{:else if retry}
					{m.jobs_retry()}
				{:else}
					{m.jobs_publish_confirm()}
				{/if}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
