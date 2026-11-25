<script lang="ts">
	import CircleAlertIcon from '@lucide/svelte/icons/circle-alert';
	import { m } from '#lib/paraglide/messages.js';
	import { cn } from '#lib/utils.js';
	import { focusAndReveal } from './focus';

	type Field = { id: string; label: string; message?: string };

	let {
		message,
		fields = [],
		focus = true,
		class: className
	}: {
		/** The form-level message of a failed submit (already translated, never the server's). */
		message?: string | null;
		/** Fields to fix, each linked to its control by `id`. */
		fields?: Field[];
		/** Focus and reveal the summary whenever a new error arrives. */
		focus?: boolean;
		class?: string;
	} = $props();

	const visible = $derived(Boolean(message) || fields.length > 0);
	// Changes whenever a different error is reported, so the summary is focused again.
	const signature = $derived(
		`${message ?? ''}|${fields.map((f) => `${f.id}:${f.message ?? ''}`).join(',')}`
	);

	/** Focuses and reveals the summary when it appears and whenever the error changes. */
	function reveal(node: HTMLElement) {
		void signature;
		if (focus) focusAndReveal(node);
	}

	function toField(event: MouseEvent, id: string) {
		event.preventDefault();
		focusAndReveal(document.getElementById(id));
	}
</script>

{#if visible}
	<div
		{@attach reveal}
		role="alert"
		tabindex="-1"
		class={cn(
			'flex gap-3 rounded-shape-md bg-error-container p-4 text-body-md text-on-error-container',
			className
		)}
	>
		<CircleAlertIcon class="mt-0.5 size-5 shrink-0" aria-hidden="true" />
		<div class="flex flex-col gap-2">
			{#if fields.length > 0}
				<p class="text-title-sm">{m.common_submit_error_title()}</p>
			{/if}
			{#if message}
				<p>{message}</p>
			{/if}
			{#if fields.length > 0}
				<p class="sr-only">{m.common_submit_error_fields()}</p>
				<ul class="flex list-disc flex-col gap-1 pl-5">
					{#each fields as field (field.id)}
						<li>
							<a
								href={`#${field.id}`}
								class="font-medium underline underline-offset-4"
								onclick={(e) => toField(e, field.id)}
							>
								{field.label}{#if field.message}: {field.message}{/if}
							</a>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	</div>
{/if}
