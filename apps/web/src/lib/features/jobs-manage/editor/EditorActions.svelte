<script lang="ts">
	import CircleAlertIcon from '@lucide/svelte/icons/circle-alert';
	import SendIcon from '@lucide/svelte/icons/send';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { clearStickyBar, liftToasts } from './attachments';

	export type EditorMode = 'new' | 'draft' | 'active';
	export type SaveIntent = 'save' | 'publish';

	/**
	 * The action bar of the job editor, stuck to the bottom of the viewport (design doc §B.11).
	 * Next to the buttons it reports how many fields need fixing (or why a save failed) with
	 * "Lihat", which opens the first one (employer-07). A new job or a draft with unsaved input
	 * gets the split button "Simpan draf | Simpan & terbitkan", so publishing always saves first
	 * (H-09); an untouched new job gets "Simpan draf" (which reports what is missing), a saved,
	 * unchanged draft "Terbitkan", and an active job saves its changes. The main button of the
	 * moment carries `data-editor-primary`, where focus returns after the publish confirmation.
	 * While it is shown, toasts rise above it (`liftToasts`).
	 */
	let {
		class: className,
		mode,
		dirty,
		submitting,
		errorCount,
		formError,
		onShowErrors,
		onIntent,
		onPublish
	}: {
		class?: string;
		mode: EditorMode;
		dirty: boolean;
		submitting: boolean;
		errorCount: number;
		/** A failed save that is not about one field, already translated. */
		formError: string | null;
		onShowErrors: () => void;
		/** Called by a save button before the form submits. */
		onIntent: (intent: SaveIntent) => void;
		/** Opens the publish confirmation of the saved draft. */
		onPublish: () => void;
	} = $props();
</script>

<div
	{@attach clearStickyBar}
	{@attach liftToasts}
	class={[
		className,
		'sticky bottom-[calc(var(--bottom-bar-h)+var(--fab-clearance,0px))] z-10 -mx-4 flex flex-col border-t border-outline-variant bg-surface-container px-4 py-3 shadow-e2 sm:mx-0 sm:flex-row sm:items-center sm:justify-between sm:gap-3 sm:rounded-shape-lg sm:border'
	]}
	data-testid="job-editor-actions"
>
	<!-- Beside the buttons (sm and up) it is always as tall as they are, so a message appearing
		(a blur validation while the pointer is on a button) never moves them under the pointer.
		Above them (compact) it takes no room until a message shows: the bar is pinned to the
		bottom, so it grows upwards and the buttons stay where they are. -->
	<div class="flex min-w-0 items-center sm:min-h-10" role="status">
		{#if errorCount > 0 || formError}
			<p
				class="flex flex-wrap items-center gap-x-2 gap-y-1 text-body-md text-destructive max-sm:mb-3"
			>
				<CircleAlertIcon class="size-5 shrink-0" aria-hidden="true" />
				<span>{formError ?? m.jobs_errors_count({ count: errorCount })}</span>
				{#if errorCount > 0}
					<Button variant="link" size="sm" class="h-6 px-1 max-sm:min-h-11" onclick={onShowErrors}>
						{m.jobs_errors_show()}
					</Button>
				{/if}
			</p>
		{/if}
	</div>

	<div class="flex flex-wrap items-center justify-end gap-2">
		{#if mode === 'active'}
			<Button
				type="submit"
				disabled={submitting}
				onclick={() => onIntent('save')}
				data-editor-primary
			>
				{submitting ? m.jobs_saving() : m.jobs_save()}
			</Button>
		{:else if dirty}
			<div class="flex items-center gap-0.5" role="group" aria-label={m.jobs_save_actions()}>
				<Button
					type="submit"
					variant="tonal"
					class="rounded-r-shape-xs max-sm:rounded-r-shape-xs"
					disabled={submitting}
					onclick={() => onIntent('save')}
				>
					{m.jobs_create_submit()}
				</Button>
				<Button
					type="submit"
					class="rounded-l-shape-xs max-sm:rounded-l-shape-xs"
					disabled={submitting}
					onclick={() => onIntent('publish')}
					data-editor-primary
				>
					<SendIcon aria-hidden="true" />
					{m.jobs_save_publish()}
				</Button>
			</div>
		{:else if mode === 'new'}
			<Button
				type="submit"
				disabled={submitting}
				onclick={() => onIntent('save')}
				data-editor-primary
			>
				{m.jobs_create_submit()}
			</Button>
		{:else}
			<Button onclick={onPublish} data-editor-primary>
				<SendIcon aria-hidden="true" />
				{m.jobs_publish()}
			</Button>
		{/if}
		{#if submitting}<span class="sr-only" role="status">{m.jobs_saving()}</span>{/if}
	</div>
</div>
