<script lang="ts">
	import ApplicationTimeline from './ApplicationTimeline.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import type { MyApplicationDetail } from './types';

	/**
	 * The content of one of the seeker's applications (FR-335): the timeline with what comes next,
	 * the cover letter, the resume copy and the answers. Shared by the detail page and the preview
	 * pane of the list (design doc §B.8). In the pane, under the pane's own `h2`, the sections are
	 * `h3` (`level`) and everything stacks in one column.
	 */
	let { app, level = 2 }: { app: MyApplicationDetail; level?: 2 | 3 } = $props();

	const stacked = $derived(level === 3);
	const tag = $derived(`h${level}`);

	const answers = $derived(Object.entries(app.answers ?? {}));
</script>

<div class={['grid gap-6', !stacked && 'md:grid-cols-[18rem_1fr]']}>
	<section
		class="flex flex-col gap-3 self-start rounded-shape-lg border border-outline-variant p-4"
		aria-labelledby="application-timeline-title-{app.id}"
	>
		<svelte:element
			this={tag}
			id="application-timeline-title-{app.id}"
			class="text-title-md text-on-surface"
		>
			{m.apps_timeline()}
		</svelte:element>
		<ApplicationTimeline
			status={app.status}
			appliedAt={app.applied_at}
			statusUpdatedAt={app.status_updated_at}
			headingLevel={level === 2 ? 3 : 4}
		/>
	</section>

	<div class="flex min-w-0 flex-col gap-6">
		<section class="flex flex-col gap-2">
			<svelte:element this={tag} class="text-title-md text-on-surface"
				>{m.apps_field_cover_letter()}</svelte:element
			>
			{#if app.cover_letter}
				<p
					class="text-body-md break-words whitespace-pre-line"
					data-testid="application-cover-letter"
				>
					{app.cover_letter}
				</p>
			{:else}
				<p class="text-body-md text-on-surface-variant">{m.apps_no_cover_letter()}</p>
			{/if}
		</section>

		<section class="flex flex-col gap-2">
			<svelte:element this={tag} class="text-title-md text-on-surface"
				>{m.apps_resume()}</svelte:element
			>
			<p class="text-body-md break-words">{app.resume.file_name}</p>
			<p class="text-body-sm text-on-surface-variant">{m.apps_resume_snapshot_note()}</p>
		</section>

		{#if answers.length}
			<section class="flex flex-col gap-2">
				<svelte:element this={tag} class="text-title-md text-on-surface"
					>{m.apps_answers()}</svelte:element
				>
				<dl class="flex flex-col gap-2 text-body-md">
					{#each answers as [question, answer] (question)}
						<div>
							<dt class="text-on-surface-variant">{question}</dt>
							<dd class="break-words whitespace-pre-line">{answer}</dd>
						</div>
					{/each}
				</dl>
			</section>
		{/if}
	</div>
</div>
