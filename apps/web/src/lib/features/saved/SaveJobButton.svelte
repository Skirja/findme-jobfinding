<script lang="ts">
	import BookmarkIcon from '@lucide/svelte/icons/bookmark';
	import BookmarkCheckIcon from '@lucide/svelte/icons/bookmark-check';
	import { toast } from 'svelte-sonner';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized, type LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import { saveErrorMessage } from './errors';
	import { createToggleSaved } from './queries';

	/**
	 * The bookmark of a job (FR-351, FR-352). A seeker toggles it; a visitor is sent to log in
	 * and come back; other roles do not see it. `compact` is the icon-only button of a job card.
	 */
	let {
		jobId,
		title,
		saved,
		compact = false
	}: { jobId: string; title: string; saved: boolean; compact?: boolean } = $props();

	const toggle = createToggleSaved();
	const isSeeker = $derived(session.status === 'authenticated' && session.role === 'seeker');
	const loginHref = $derived(
		`${localized('/login')}?next=${encodeURIComponent(page.url.pathname + page.url.search)}` as LocalizedPath
	);
	const label = $derived(saved ? m.saved_unsave_label({ title }) : m.saved_save_label({ title }));
	/** A 44px touch target on phones (WCAG 2.5.5); the desktop size elsewhere. */
	const touch = $derived(compact ? 'max-sm:size-11' : 'max-sm:h-11');

	async function flip() {
		const save = !saved;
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
		{#if !compact}{m.saved_save()}{/if}
	</a>
{:else if isSeeker}
	<Button
		variant={saved ? 'secondary' : 'outline'}
		size={compact ? 'icon' : 'default'}
		class={['relative z-10', touch]}
		aria-pressed={saved}
		aria-label={compact ? m.saved_save_label({ title }) : undefined}
		title={label}
		disabled={toggle.isPending}
		onclick={flip}
		data-testid="save-job"
	>
		{#if saved}
			<BookmarkCheckIcon aria-hidden="true" />
		{:else}
			<BookmarkIcon aria-hidden="true" />
		{/if}
		{#if !compact}{saved ? m.saved_saved() : m.saved_save()}{/if}
	</Button>
{/if}
