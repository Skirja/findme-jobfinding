<script lang="ts">
	import { resolve } from '$app/paths';
	import { toast } from 'svelte-sonner';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { isApiError } from '#lib/api/errors.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { jobErrorMessage } from './errors';
	import { createEntitlementsQuery, createPublishJob } from './queries';
	import type { Job } from './types';

	/**
	 * The publish confirmation (FR-304, FR-522): shows the posts left (subscription quota first,
	 * then credits) before a draft goes live, and the billing link when none is left.
	 */
	let {
		job = $bindable(),
		onPublished
	}: { job: { id: string; title: string } | null; onPublished?: (job: Job) => void } = $props();

	// Read only while the dialog is open: it calls Payment.
	const entitlements = createEntitlementsQuery(() => job !== null);
	const publish = createPublishJob();
	let error = $state<string | null>(null);
	let noPost = $state(false);

	const e = $derived(entitlements.data);
	const total = $derived(e ? e.subscription_posts_remaining + e.post_credits_remaining : 0);
	const canPublish = $derived(e ? e.unlimited_posts || total > 0 : false);

	function close() {
		job = null;
		error = null;
		noPost = false;
	}

	async function confirm() {
		if (!job) return;
		error = null;
		try {
			const published = await publish.mutateAsync(job.id);
			toast.success(m.jobs_published({ title: published.title }));
			close();
			onPublished?.(published);
		} catch (err) {
			noPost = isApiError(err) && err.code === 'ENTITLEMENT_REQUIRED';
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
	<Dialog.Content>
		<Dialog.Header>
			<Dialog.Title>{m.jobs_publish_title()}</Dialog.Title>
			<Dialog.Description>
				{e?.unlimited_posts
					? m.jobs_publish_body_unlimited({ title: job?.title ?? '' })
					: m.jobs_publish_body({ title: job?.title ?? '' })}
			</Dialog.Description>
		</Dialog.Header>
		<div class="flex flex-col gap-3 text-sm" aria-live="polite">
			{#if entitlements.isPending}
				<p class="text-muted-foreground">{m.jobs_quota_loading()}</p>
			{:else if entitlements.isError}
				<p class="text-muted-foreground">{m.jobs_quota_error()}</p>
			{:else if e}
				{#if e.unlimited_posts}
					<p>{m.jobs_quota_unlimited()}</p>
				{:else}
					<dl class="grid grid-cols-[1fr_auto] gap-x-4 gap-y-1 rounded-lg border p-3">
						<dt>{m.jobs_quota_plan()}</dt>
						<dd class="text-right font-medium">{e.plan_name ?? m.jobs_quota_no_plan()}</dd>
						<dt>{m.jobs_quota_subscription()}</dt>
						<dd class="text-right font-medium">{e.subscription_posts_remaining}</dd>
						<dt>{m.jobs_quota_credits()}</dt>
						<dd class="text-right font-medium">{e.post_credits_remaining}</dd>
					</dl>
					{#if canPublish}
						<p class="text-muted-foreground">
							{e.subscription_posts_remaining > 0
								? m.jobs_quota_uses_subscription()
								: m.jobs_quota_uses_credit()}
						</p>
					{/if}
				{/if}
				{#if !canPublish || noPost}
					<p>
						{m.jobs_quota_none()}
						<a class="underline" href={resolve(localized('/employer/billing'))}
							>{m.jobs_quota_buy()}</a
						>
					</p>
				{/if}
			{/if}
			<FormAlert message={error} />
		</div>
		<Dialog.Footer>
			<Dialog.Close class={buttonVariants({ variant: 'outline' })}>{m.jobs_cancel()}</Dialog.Close>
			<Button disabled={publish.isPending || !canPublish} onclick={confirm}>
				{publish.isPending ? m.jobs_publishing() : m.jobs_publish_confirm()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
