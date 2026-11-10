<script lang="ts">
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import ZapIcon from '@lucide/svelte/icons/zap';
	import { toast } from 'svelte-sonner';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { localized, type LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import ApplyForm from './ApplyForm.svelte';
	import { applyErrorMessage, isAlreadyApplied, isNoResume } from './errors';
	import { newIdempotencyKey } from './idempotency';
	import { createApplicationForJobQuery, createApply } from './queries';
	import type { ApplicationCreated } from './types';

	/**
	 * The apply call to action of a job (FR-331, FR-332, FR-333). Visitors are sent to log in
	 * and come back; other roles see why they cannot apply; a seeker applies with the dialog or
	 * quick-applies with the primary resume. Once applied, it links to the application.
	 */
	let { jobId, jobTitle, open }: { jobId: string; jobTitle: string; open: boolean } = $props();

	const apply = createApply();
	let dialogOpen = $state(false);
	/** Set once applied here; `id` is null when the server only said "already applied". */
	let appliedNow = $state<{ id: string | null } | null>(null);
	let quickError = $state<string | null>(null);
	let quickNoResume = $state(false);

	const loginHref = $derived(
		`${localized('/login')}?next=${encodeURIComponent(page.url.pathname + page.url.search)}` as LocalizedPath
	);
	const isSeeker = $derived(session.status === 'authenticated' && session.role === 'seeker');
	// An earlier application to this job (after a reload) shows the applied state too.
	const existing = createApplicationForJobQuery(
		() => jobId,
		() => isSeeker
	);
	const applied = $derived(existing.data ? { id: existing.data.id } : appliedNow);

	const appliedHref = $derived(
		resolve(localized(applied?.id ? `/seeker/applications/${applied.id}` : '/seeker/applications'))
	);

	function done(app: ApplicationCreated) {
		appliedNow = { id: app.id };
		dialogOpen = false;
		quickError = null;
		toast.success(m.apps_applied_toast({ title: jobTitle }));
	}

	function already() {
		appliedNow = { id: null };
		void existing.refetch();
		dialogOpen = false;
		quickError = null;
		toast.info(m.apps_err_already_applied());
	}

	async function quickApply() {
		quickError = null;
		quickNoResume = false;
		try {
			done(await apply.mutateAsync({ jobId, key: newIdempotencyKey(), body: null }));
		} catch (err) {
			if (isAlreadyApplied(err)) {
				already();
				return;
			}
			quickNoResume = isNoResume(err);
			quickError = applyErrorMessage(err);
		}
	}
</script>

{#if applied}
	<p class="flex items-center gap-2 text-sm font-medium" data-testid="applied-state">
		<CircleCheckIcon class="size-4 text-primary" aria-hidden="true" />
		{m.apps_applied_title()}
	</p>
	<a href={appliedHref} class={buttonVariants()} data-testid="applied-link">
		{m.apps_applied_view()}
	</a>
{:else if !open}
	<Button disabled aria-describedby="apply-note" data-testid="apply-button">
		{m.search_apply_cta()}
	</Button>
	<p id="apply-note" class="text-xs text-muted-foreground">{m.search_closed_title()}</p>
{:else if session.status === 'loading' || (isSeeker && existing.isPending)}
	<Button disabled data-testid="apply-button">{m.search_apply_cta()}</Button>
{:else if session.status !== 'authenticated'}
	<a href={resolve(loginHref)} class={buttonVariants()} data-testid="apply-button">
		{m.search_apply_cta()}
	</a>
	<p class="text-xs text-muted-foreground">{m.apps_login_to_apply()}</p>
{:else if !isSeeker}
	<Button disabled aria-describedby="apply-note" data-testid="apply-button">
		{m.search_apply_cta()}
	</Button>
	<p id="apply-note" class="text-xs text-muted-foreground" data-testid="apply-role-note">
		{m.apps_role_note()}
	</p>
{:else}
	<Button onclick={() => (dialogOpen = true)} data-testid="apply-button">
		{m.search_apply_cta()}
	</Button>
	<Button
		variant="secondary"
		disabled={apply.isPending}
		onclick={quickApply}
		data-testid="quick-apply-button"
	>
		<ZapIcon aria-hidden="true" />
		{apply.isPending ? m.apps_applying() : m.apps_quick_apply()}
	</Button>
	<p class="text-xs text-muted-foreground">{m.apps_quick_apply_hint()}</p>
	<div data-testid="quick-apply-error" class="flex flex-col gap-2">
		<FormAlert message={quickError} />
		{#if quickNoResume}
			<a
				href={resolve(localized('/seeker/profile'))}
				class={buttonVariants({ variant: 'outline', size: 'sm' })}
			>
				{m.apps_upload_resume()}
			</a>
		{/if}
	</div>
{/if}

<Dialog.Root bind:open={dialogOpen}>
	<Dialog.Content class="max-h-[90dvh] overflow-y-auto sm:max-w-lg" data-testid="apply-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.apps_apply_title()}</Dialog.Title>
			<Dialog.Description>{m.apps_apply_body({ title: jobTitle })}</Dialog.Description>
		</Dialog.Header>
		<ApplyForm {jobId} onApplied={done} onAlreadyApplied={already} />
	</Dialog.Content>
</Dialog.Root>
