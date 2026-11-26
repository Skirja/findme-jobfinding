<script lang="ts">
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import SendIcon from '@lucide/svelte/icons/send';
	import type { Attachment } from 'svelte/attachments';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
	import type { ContentStatus } from '#lib/features/admin/types.js';
	import { clearStickyBar } from '#lib/features/jobs-manage/editor/attachments.js';
	import { m } from '#lib/paraglide/messages.js';
	import { saveActions } from './editor';

	/**
	 * The save bar of the CMS editor, stuck to the bottom of the viewport. It is the only way to
	 * change the status (campus-admin-12): a new item or a draft gets the split button "Simpan
	 * draf | Simpan & terbitkan", an archived one "Simpan | Simpan & terbitkan", a published one
	 * "Simpan"; the menu beside it saves into the other statuses. Every action saves the input
	 * on screen, so publishing never publishes an older saved version (H-10).
	 */
	let {
		current,
		submitting,
		onIntent,
		onMenu
	}: {
		/** The saved status; null for a new item. */
		current: ContentStatus | null;
		submitting: boolean;
		/** Called by a save button, before the form submits, with the status it saves. */
		onIntent: (status: ContentStatus) => void;
		/** Called by a menu item with the status it saves; the owner submits the form. */
		onMenu: (status: ContentStatus) => void;
	} = $props();

	const actions = $derived(saveActions(current));

	function label(status: ContentStatus): string {
		if (status === 'draft') return m.admin_cms_save_draft();
		if (status === 'published' && current !== 'published') return m.admin_cms_save_publish();
		return m.admin_save();
	}

	function menuLabel(status: ContentStatus): string {
		return status === 'archived' ? m.admin_cms_save_archive() : m.admin_cms_save_as_draft();
	}

	/**
	 * The toaster sits at the bottom right, where this bar is stuck: while the bar is shown it
	 * gets the bar's height and the FAB clearance under it as `--cta-bar-h`, so the toast of a
	 * save never covers the save buttons (the sticky CTA bar of a job does the same).
	 */
	const liftToasts: Attachment<HTMLElement> = (bar) => {
		const root = document.documentElement;
		const write = () => {
			const height = Math.ceil(bar.getBoundingClientRect().height);
			root.style.setProperty('--cta-bar-h', `calc(var(--fab-clearance, 0px) + ${height}px)`);
		};
		write();
		const observer = new ResizeObserver(write);
		observer.observe(bar);
		return () => {
			observer.disconnect();
			root.style.removeProperty('--cta-bar-h');
		};
	};

	/** Publishing is the main action; the button keeping the status saves. */
	const publishes = (status: ContentStatus) => status === 'published' && current !== 'published';
</script>

<div
	{@attach clearStickyBar}
	{@attach liftToasts}
	class="sticky bottom-[calc(var(--bottom-bar-h)+var(--fab-clearance,0px))] z-10 -mx-4 flex flex-col gap-2 border-t border-outline-variant bg-surface-container px-4 py-3 shadow-e2 sm:mx-0 sm:flex-row sm:items-center sm:justify-between sm:rounded-shape-lg sm:border"
	data-testid="cms-save-bar"
>
	<p class="text-body-sm text-on-surface-variant">
		{#if actions.primary.some(publishes)}{m.admin_cms_publish_hint()}{/if}
	</p>
	<!-- On a phone the buttons share the bar's width and their labels may wrap, so the split
	     button never runs past the gutter. -->
	<div class="flex items-center justify-end gap-2 max-sm:w-full">
		<div
			class="flex items-center gap-0.5 max-sm:min-w-0 max-sm:flex-1"
			role="group"
			aria-label={m.admin_cms_save_actions()}
		>
			{#each actions.primary as status, i (status)}
				{@const first = i === 0}
				{@const last = i === actions.primary.length - 1}
				<Button
					type="submit"
					variant={publishes(status) || actions.primary.length === 1 ? 'default' : 'tonal'}
					class={[
						'max-sm:h-auto max-sm:min-h-11 max-sm:min-w-0 max-sm:flex-1 max-sm:whitespace-normal',
						!first && 'rounded-l-shape-xs max-sm:rounded-l-shape-xs',
						!last && 'rounded-r-shape-xs max-sm:rounded-r-shape-xs'
					]}
					disabled={submitting}
					onclick={() => onIntent(status)}
					data-testid={publishes(status) ? 'cms-publish' : 'cms-save'}
				>
					{#if publishes(status)}<SendIcon aria-hidden="true" />{/if}
					{label(status)}
				</Button>
			{/each}
		</div>
		{#if actions.more.length > 0}
			<DropdownMenu.Root>
				<DropdownMenu.Trigger>
					{#snippet child({ props })}
						<IconButton
							{...props}
							label={m.admin_cms_more_status()}
							variant="outline"
							disabled={submitting}
							data-testid="cms-save-more"
						>
							<ChevronDownIcon aria-hidden="true" />
						</IconButton>
					{/snippet}
				</DropdownMenu.Trigger>
				<DropdownMenu.Content align="end">
					{#each actions.more as status (status)}
						<DropdownMenu.Item onSelect={() => onMenu(status)}
							>{menuLabel(status)}</DropdownMenu.Item
						>
					{/each}
				</DropdownMenu.Content>
			</DropdownMenu.Root>
		{/if}
		<!-- Always in the page, so the text written into it is announced. -->
		<span class="sr-only" role="status">{submitting ? m.admin_saving() : ''}</span>
	</div>
</div>
