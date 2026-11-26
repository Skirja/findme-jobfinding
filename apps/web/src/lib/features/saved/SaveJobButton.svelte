<script lang="ts">
	import BookmarkIcon from '@lucide/svelte/icons/bookmark';
	import BookmarkCheckIcon from '@lucide/svelte/icons/bookmark-check';
	import BookmarkMinusIcon from '@lucide/svelte/icons/bookmark-minus';
	import { toast } from 'svelte-sonner';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { guestLinks } from '#lib/features/applications/guest-links.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import { saveErrorMessage } from './errors';
	import { createToggleSaved } from './queries';

	/**
	 * The bookmark of a job (FR-351, FR-352). A seeker toggles it; a visitor is sent to log in
	 * and come back to this page (H-03); other roles do not see it. `compact` is the icon-only
	 * button of a job card; `docked` is the button of the job detail's CTA bar, icon-only below
	 * `lg` with its label kept for assistive tech. With `onunsave`, removing a saved job is left to
	 * the owner (the saved list removes it with an undo window, seeker-18) and the button is the
	 * action "Hapus", named after its job, so a list of them has no two alike and the visible label
	 * starts the accessible name (WCAG 2.5.3); saving still happens here.
	 */
	let {
		jobId,
		title,
		saved,
		compact = false,
		docked = false,
		onunsave
	}: {
		jobId: string;
		title: string;
		saved: boolean;
		compact?: boolean;
		docked?: boolean;
		onunsave?: () => void;
	} = $props();

	const toggle = createToggleSaved();
	const isSeeker = $derived(session.status === 'authenticated' && session.role === 'seeker');
	const loginHref = $derived(guestLinks(page.url.pathname + page.url.search).login);
	const label = $derived(saved ? m.saved_unsave_label({ title }) : m.saved_save_label({ title }));
	/** In the saved list the button removes the job: an action named after it, not a toggle. */
	const removes = $derived(saved && onunsave !== undefined);
	/** A 44px touch target on phones (WCAG 2.5.5); the desktop size elsewhere. */
	const touch = $derived(
		compact ? 'max-sm:size-11' : docked ? 'max-lg:size-11 max-lg:px-0' : 'max-sm:h-11'
	);

	async function flip() {
		const save = !saved;
		if (!save && onunsave) {
			onunsave();
			return;
		}
		try {
			await toggle.mutateAsync({ jobId, save });
			toast.success(save ? m.saved_saved_toast() : m.saved_removed_toast());
		} catch (err) {
			toast.error(saveErrorMessage(err));
		}
	}
</script>

{#if session.status === 'anonymous'}
	<a
		href={resolve(loginHref)}
		class={[
			buttonVariants({ variant: 'outline', size: compact ? 'icon' : 'default' }),
			'relative z-10',
			touch
		]}
		aria-label={compact ? m.saved_login_to_save() : undefined}
		title={m.saved_login_to_save()}
		data-testid="save-job-login"
	>
		<BookmarkIcon aria-hidden="true" />
		{#if !compact}<span class={[docked && 'max-lg:sr-only']}>{m.saved_save()}</span>{/if}
	</a>
{:else if isSeeker}
	<Button
		variant={saved && !removes ? 'secondary' : 'outline'}
		size={compact ? 'icon' : 'default'}
		class={['relative z-10', touch]}
		aria-pressed={removes ? undefined : saved}
		aria-label={compact ? m.saved_save_label({ title }) : removes ? label : undefined}
		title={label}
		disabled={toggle.isPending}
		onclick={flip}
		data-testid="save-job"
	>
		{#if removes}
			<BookmarkMinusIcon aria-hidden="true" />
		{:else if saved}
			<BookmarkCheckIcon aria-hidden="true" />
		{:else}
			<BookmarkIcon aria-hidden="true" />
		{/if}
		{#if !compact}<span class={[docked && 'max-lg:sr-only']}
				>{removes ? m.saved_remove() : saved ? m.saved_saved() : m.saved_save()}</span
			>{/if}
	</Button>
{/if}
