<script lang="ts">
	import CheckIcon from '@lucide/svelte/icons/check';
	import { MediaQuery } from 'svelte/reactivity';
	import { m } from '#lib/paraglide/messages.js';
	import { STEPS, reachable, type JobField } from './steps';

	/**
	 * The steps of the job editor (design doc §B.11). From md it is a row of the five steps: the
	 * current one is marked (`aria-current="step"`), a valid earlier one carries a check, and a
	 * step can be opened once every step before it is valid. In the compact window it reads
	 * "Langkah 2 dari 5" with the step's name.
	 */
	let {
		current,
		invalid,
		onGo
	}: { current: number; invalid: readonly JobField[]; onGo: (step: number) => void } = $props();

	const wide = new MediaQuery('min-width: 768px');
	const locked = $derived(STEPS.some((_, i) => !reachable(i, invalid)));

	function valid(i: number): boolean {
		return !invalid.some((f) => STEPS[i].fields.includes(f));
	}
</script>

<!-- Only the row of steps navigates; the compact progress is plain text. -->
<svelte:element
	this={wide.current ? 'nav' : 'div'}
	aria-label={wide.current ? m.jobs_stepper_label() : undefined}
	class="flex flex-col gap-2"
>
	{#if wide.current}
		<ol class="flex items-center gap-1">
			{#each STEPS as step, i (step.id)}
				{@const here = i === current}
				{@const done = i < current && valid(i)}
				<li class="flex min-w-0 flex-1 items-center gap-1">
					<button
						type="button"
						class={[
							'state-layer flex min-h-10 min-w-0 items-center gap-2 rounded-shape-full py-1 pr-3 pl-1 text-label-lg transition-colors duration-(--dur-short4) ease-standard',
							here
								? 'bg-secondary-container text-on-secondary-container'
								: 'text-on-surface-variant disabled:text-on-surface/38'
						]}
						aria-current={here ? 'step' : undefined}
						disabled={!reachable(i, invalid)}
						onclick={() => onGo(i)}
					>
						<span
							aria-hidden="true"
							class={[
								'flex size-8 shrink-0 items-center justify-center rounded-shape-full text-label-lg',
								here || done
									? 'bg-primary text-primary-foreground'
									: 'border border-outline text-on-surface-variant'
							]}
						>
							{#if done}<CheckIcon class="size-4" />{:else}{i + 1}{/if}
						</span>
						<span class="truncate">{step.label()}</span>
						{#if done}<span class="sr-only">({m.jobs_step_done()})</span>{/if}
					</button>
					{#if i < STEPS.length - 1}
						<span aria-hidden="true" class="h-px min-w-2 flex-1 bg-outline-variant"></span>
					{/if}
				</li>
			{/each}
		</ol>
		{#if locked && current === 0}
			<p class="text-body-sm text-on-surface-variant">{m.jobs_step_locked()}</p>
		{/if}
	{:else}
		<p class="flex items-baseline gap-2">
			<span class="text-label-lg text-on-surface-variant">
				{m.jobs_step_of({ current: current + 1, total: STEPS.length })}
			</span>
			<span class="text-title-sm text-on-surface">{STEPS[current].label()}</span>
		</p>
		<div class="flex gap-1" aria-hidden="true">
			{#each STEPS as step, i (step.id)}
				<span
					class={[
						'h-1 flex-1 rounded-shape-full',
						i <= current ? 'bg-primary' : 'bg-surface-container-highest'
					]}
				></span>
			{/each}
		</div>
	{/if}
</svelte:element>
