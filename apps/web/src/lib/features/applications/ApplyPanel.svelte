<script lang="ts">
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import ZapIcon from '@lucide/svelte/icons/zap';
	import type { Attachment } from 'svelte/attachments';
	import { MediaQuery } from 'svelte/reactivity';
	import { toast } from 'svelte-sonner';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { cn } from '#lib/components/ui/merge.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import SaveJobButton from '#lib/features/saved/SaveJobButton.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import type ApplyFormComponent from './ApplyForm.svelte';
	import { applyErrorMessage, isAlreadyApplied, isNoResume } from './errors';
	import { guestLinks } from './guest-links';
	import { newIdempotencyKey } from './idempotency';
	import { createApplicationForJobQuery, createApply } from './queries';
	import type { ApplicationCreated } from './types';

	/**
	 * The apply and save actions of a job (FR-331, FR-332, FR-333, FR-351; design doc §B.5).
	 * A visitor signs up as a job seeker or logs in, both back to this job (H-03); other roles
	 * see why they cannot apply; a seeker applies with the dialog or quick-applies with the
	 * primary resume, and once applied it links to the application.
	 *
	 * From `lg` it is a card of the supporting pane. Below `lg`, while a visitor or a seeker can
	 * act on an open job, it is a bar fixed above the bottom navigation and the safe area (H-04):
	 * the page gets room below it and the scroll padding clears it, so it never covers the
	 * focused element (WCAG 2.4.11); toasts rise above it (`--cta-bar-h`). From `md` a seeker has
	 * the navigation rail (88px wide below `lg`), so the bar starts right of it.
	 *
	 * The apply form is loaded only once a seeker can apply, so a guest reading the job loads
	 * no form validation code (NFR-107).
	 */
	let {
		jobId,
		jobTitle,
		open,
		saved
	}: { jobId: string; jobTitle: string; open: boolean; saved: boolean } = $props();

	const apply = createApply();
	const large = new MediaQuery('min-width: 1024px');
	let dialogOpen = $state(false);
	/** Set once applied here; `id` is null when the server only said "already applied". */
	let appliedNow = $state<{ id: string | null } | null>(null);
	let quickError = $state<string | null>(null);
	let quickNoResume = $state(false);

	const guest = $derived(session.status === 'anonymous');
	const isSeeker = $derived(session.status === 'authenticated' && session.role === 'seeker');
	// The way back after sign-up or log-in is this job page (in the current locale).
	const links = $derived(guestLinks(page.url.pathname));
	// An earlier application to this job (after a reload) shows the applied state too.
	const existing = createApplicationForJobQuery(
		() => jobId,
		() => isSeeker
	);
	const applied = $derived(existing.data ? { id: existing.data.id } : appliedNow);
	/** Only those who can act on an open job get the bar; other roles keep the card. */
	const docked = $derived(open && (guest || isSeeker));

	let ApplyForm = $state<typeof ApplyFormComponent | null>(null);
	let applyFormError = $state<unknown>(null);
	let loadingApplyForm = false;

	function loadApplyForm() {
		if (ApplyForm || loadingApplyForm) return;
		loadingApplyForm = true;
		import('./ApplyForm.svelte')
			.then(
				(mod) => (ApplyForm = mod.default),
				(err: unknown) => (applyFormError = err)
			)
			.finally(() => (loadingApplyForm = false));
	}

	function retryApplyForm() {
		applyFormError = null;
		loadApplyForm();
	}

	// A seeker can apply to an open job: the form is fetched ahead, so the dialog opens ready.
	$effect(() => {
		if (isSeeker && open) loadApplyForm();
	});

	const appliedHref = $derived(
		resolve(localized(applied?.id ? `/seeker/applications/${applied.id}` : '/seeker/applications'))
	);

	/**
	 * While the bar is fixed: the page gets its height as bottom padding (so the end of the
	 * page scrolls clear of it), the scroll padding of layout.css gets it as clearance (so a
	 * focused or scrolled-to element stops above it) and the toaster gets it as `--cta-bar-h`
	 * (so a toast never covers the actions).
	 */
	const reserveRoom: Attachment<HTMLElement> = (bar) => {
		const root = document.documentElement;
		const body = document.body;
		const write = () => {
			const height = bar.getBoundingClientRect().height;
			body.style.paddingBottom = `${height}px`;
			root.style.setProperty('--fab-clearance', `${height + 16}px`);
			root.style.setProperty('--cta-bar-h', `${height}px`);
		};
		write();
		const observer = new ResizeObserver(write);
		observer.observe(bar);
		return () => {
			observer.disconnect();
			body.style.removeProperty('padding-bottom');
			root.style.removeProperty('--fab-clearance');
			root.style.removeProperty('--cta-bar-h');
		};
	};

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

	/** The main action of the bar takes the free width and may wrap on the narrowest phones. */
	const grow =
		'max-lg:h-auto max-lg:min-h-11 max-lg:min-w-0 max-lg:flex-1 max-lg:shrink max-lg:py-1 max-lg:text-center max-lg:leading-tight max-lg:whitespace-normal';
</script>

<div
	{@attach docked && !large.current ? reserveRoom : undefined}
	class={[
		'flex flex-col gap-3',
		docked && isSeeker && 'md:max-lg:left-22',
		docked &&
			'max-lg:fixed max-lg:inset-x-0 max-lg:bottom-(--bottom-bar-h) max-lg:z-30 max-lg:gap-2 max-lg:border-t max-lg:border-outline-variant max-lg:bg-surface-container max-lg:px-4 max-lg:pt-3 max-lg:pb-[max(0.75rem,calc(env(safe-area-inset-bottom)_-_var(--bottom-bar-h)))] max-lg:shadow-e2'
	]}
	data-testid="apply-panel"
>
	{#if applied}
		<p class="flex items-center gap-2 text-sm font-medium" data-testid="applied-state">
			<CircleCheckIcon class="size-4 shrink-0 text-primary" aria-hidden="true" />
			{m.apps_applied_title()}
		</p>
		<div class="flex items-center gap-2 lg:flex-col lg:items-stretch">
			<a href={appliedHref} class={cn(buttonVariants(), grow)} data-testid="applied-link">
				{m.apps_applied_view()}
			</a>
			<SaveJobButton {jobId} title={jobTitle} {saved} {docked} />
		</div>
	{:else if !open}
		<Button disabled aria-describedby="apply-note" data-testid="apply-button">
			{m.search_apply_cta()}
		</Button>
		<p id="apply-note" class="text-xs text-muted-foreground">{m.search_closed_title()}</p>
		<SaveJobButton {jobId} title={jobTitle} {saved} />
	{:else if session.status === 'loading' || (isSeeker && existing.isPending)}
		<div class="flex items-center gap-2 lg:flex-col lg:items-stretch">
			<Button disabled class={grow} data-testid="apply-button">{m.search_apply_cta()}</Button>
			<SaveJobButton {jobId} title={jobTitle} {saved} {docked} />
		</div>
	{:else if guest}
		<div class="flex items-center gap-2 lg:flex-col lg:items-stretch">
			<a
				href={resolve(links.register)}
				class={cn(buttonVariants(), grow)}
				data-testid="apply-register"
			>
				{m.apps_guest_register()}
			</a>
			<p class="text-body-sm text-on-surface-variant max-lg:sr-only lg:text-center">
				{m.apps_guest_have_account()}
			</p>
			<a
				href={resolve(links.login)}
				class={buttonVariants({ variant: 'outline' })}
				data-testid="apply-login"
			>
				{m.apps_guest_login()}
			</a>
			<SaveJobButton {jobId} title={jobTitle} {saved} {docked} />
		</div>
	{:else if !isSeeker}
		<Button disabled aria-describedby="apply-note" data-testid="apply-button">
			{m.search_apply_cta()}
		</Button>
		<p id="apply-note" class="text-xs text-muted-foreground" data-testid="apply-role-note">
			{m.apps_role_note()}
		</p>
	{:else}
		<div data-testid="quick-apply-error" class="flex flex-col gap-2 empty:hidden">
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
		<div class="flex items-center gap-2 lg:flex-col lg:items-stretch">
			<Button onclick={() => (dialogOpen = true)} class={grow} data-testid="apply-button">
				{m.search_apply_cta()}
			</Button>
			<Button
				variant="secondary"
				disabled={apply.isPending}
				onclick={quickApply}
				class="max-[24rem]:w-11 max-[24rem]:px-0"
				data-testid="quick-apply-button"
			>
				<ZapIcon aria-hidden="true" />
				<span class="max-[24rem]:sr-only">
					{apply.isPending ? m.apps_applying() : m.apps_quick_apply()}
				</span>
			</Button>
			<SaveJobButton {jobId} title={jobTitle} {saved} {docked} />
		</div>
		<p class="text-xs text-muted-foreground max-lg:hidden">{m.apps_quick_apply_hint()}</p>
	{/if}
</div>

<Dialog.Root bind:open={dialogOpen}>
	<Dialog.Content class="max-h-[90dvh] overflow-y-auto sm:max-w-lg" data-testid="apply-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.apps_apply_title()}</Dialog.Title>
			<Dialog.Description>{m.apps_apply_body({ title: jobTitle })}</Dialog.Description>
		</Dialog.Header>
		{#if ApplyForm}
			<ApplyForm {jobId} onApplied={done} onAlreadyApplied={already} />
		{:else if applyFormError}
			<ErrorState error={applyFormError} retry={retryApplyForm} />
		{:else}
			<Loading rows={3} />
		{/if}
	</Dialog.Content>
</Dialog.Root>
