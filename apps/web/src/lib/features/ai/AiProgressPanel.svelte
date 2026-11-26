<script lang="ts">
	import { createSubscriber } from 'svelte/reactivity';
	import { LoadingIndicator } from '#lib/components/shape/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { STAGE_SCHEDULE, stageAt } from './progress';

	/**
	 * The wait of an AI request (audit seeker-14, T13): the M3 loading indicator, the work's title,
	 * the likely stage in text (announced through a polite live region) and "Tahap n dari N". The
	 * stages follow a fixed schedule from the moment the panel appears, since the server reports
	 * no progress; the last stage stays until the answer replaces the panel. The live region comes
	 * with the panel, so its first text is written a moment later: text added in the same task as
	 * its live region is not read out (as in the dashboard's Celebration).
	 */
	let {
		title,
		stages,
		schedule = STAGE_SCHEDULE
	}: {
		/** What is being done, for example "Menganalisis CV-mu"; also names the progressbar. */
		title: string;
		/** One short sentence per stage, in order. */
		stages: string[];
		/** When each stage starts, in ms after the panel appeared. */
		schedule?: readonly number[];
	} = $props();

	const started = performance.now();
	/** Re-reads the time four times a second while the panel is on screen. */
	const tick = createSubscriber((update) => {
		const timer = setInterval(update, 250);
		return () => clearInterval(timer);
	});
	const elapsed = $derived.by(() => {
		tick();
		return performance.now() - started;
	});

	const current = $derived(Math.min(stageAt(elapsed, schedule), Math.max(stages.length - 1, 0)));

	/**
	 * How long the live region exists before the first stage is written into it; the text then
	 * comes with the next tick of the clock (at most 250 ms later).
	 */
	const ANNOUNCE_DELAY_MS = 150;
	const announcing = $derived(elapsed >= ANNOUNCE_DELAY_MS);
</script>

<section
	class="flex flex-col items-center gap-4 rounded-shape-xl bg-surface-container-low p-6 text-center text-on-surface"
	aria-labelledby="ai-progress-title"
	data-testid="ai-progress"
>
	<LoadingIndicator contained label={title} />
	<h2 id="ai-progress-title" class="text-title-lg text-balance">{title}</h2>
	<p role="status" class="text-body-lg" data-testid="ai-progress-stage">
		{announcing ? stages[current] : ''}
	</p>
	<p class="text-label-lg text-on-surface-variant" data-testid="ai-progress-step">
		{m.ai_progress_step({ n: current + 1, total: stages.length })}
	</p>
	<ol
		class="flex w-full max-w-sm flex-col gap-2 text-left"
		aria-label={m.ai_progress_stages()}
		data-testid="ai-progress-stages"
	>
		{#each stages as stage, i (i)}
			<li
				class={[
					'flex items-start gap-3 text-body-md',
					i === current ? 'font-semibold text-on-surface' : 'text-on-surface-variant'
				]}
				aria-current={i === current ? 'step' : undefined}
			>
				<span
					class={[
						'mt-1.5 size-2.5 shrink-0 rounded-full',
						i <= current ? 'bg-primary' : 'border border-outline'
					]}
					aria-hidden="true"
				></span>
				<span class="min-w-0 break-words">{stage}</span>
			</li>
		{/each}
	</ol>
	<p class="max-w-prose text-body-sm text-on-surface-variant">{m.ai_progress_note()}</p>
</section>
