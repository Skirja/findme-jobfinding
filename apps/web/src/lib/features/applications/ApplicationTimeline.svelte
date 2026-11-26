<script lang="ts">
	import { resolve } from '$app/paths';
	import { ShapeIcon } from '#lib/components/shape/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { statusTones, toneTextClass } from '#lib/design/status-tone.js';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { NEXT_STEPS, STAGE_SHAPES } from './stages';
	import { statusLabel, timeline } from './status';
	import type { ApplicationStatus } from './types';

	/**
	 * The pipeline stages of an application, with the dates that are known (FR-335), as a
	 * timeline with one shape marker per stage (design doc §B.8). The current stage says what
	 * happens next (seeker-16). The markers are decorative: the label names every stage, and
	 * `aria-current="step"` marks the current one. Only the current marker enters with a spring,
	 * and never a rejected one or under reduced motion.
	 */
	let {
		status,
		appliedAt,
		statusUpdatedAt,
		headingLevel = 3
	}: {
		status: ApplicationStatus;
		appliedAt: string;
		statusUpdatedAt: string;
		/** The level of the "what's next" heading: one below the section around the timeline. */
		headingLevel?: 3 | 4;
	} = $props();

	const steps = $derived(timeline(status, appliedAt, statusUpdatedAt));
	const next = $derived(NEXT_STEPS[status]);
	const locale = getLocale();
</script>

<ol class="flex flex-col" aria-label={m.apps_timeline()} data-testid="application-timeline">
	{#each steps as step, i (step.status)}
		{@const current = step.state === 'current'}
		{@const still = step.status === 'rejected'}
		<li
			class="relative flex gap-3 pb-6 last:pb-0"
			data-state={step.state}
			data-status={step.status}
			aria-current={current ? 'step' : undefined}
		>
			{#if i < steps.length - 1}
				<span
					class={[
						'absolute top-8 left-[15px] h-[calc(100%-2.25rem)] w-0.5 rounded-shape-full',
						step.state === 'done' ? 'bg-primary' : 'bg-outline-variant'
					]}
					aria-hidden="true"
				></span>
			{/if}
			<span
				class={[
					'flex size-8 shrink-0 items-center justify-center',
					step.state === 'upcoming' && 'text-outline-variant',
					step.state === 'done' && 'text-primary',
					current && toneTextClass[statusTones.application[step.status]],
					current &&
						!still &&
						'motion-safe:animate-in motion-safe:duration-(--dur-spring-default) motion-safe:ease-spring motion-safe:zoom-in-50 motion-reduce:animate-in motion-reduce:fade-in'
				]}
				aria-hidden="true"
				data-shape={STAGE_SHAPES[step.status]}
				data-motion={current && !still ? 'enter' : 'none'}
			>
				<ShapeIcon shape={STAGE_SHAPES[step.status]} size={current ? 32 : 24} />
			</span>
			<div class="flex min-w-0 flex-col gap-0.5 pt-1">
				<span
					class={[
						'text-title-sm',
						step.state === 'upcoming' ? 'text-on-surface-variant' : 'text-on-surface'
					]}
				>
					{statusLabel(step.status)}
				</span>
				<span class="text-body-sm text-on-surface-variant">
					{#if current}
						{m.apps_timeline_current()}{step.date ? ` · ${formatLocalDate(step.date, locale)}` : ''}
					{:else if step.state === 'done'}
						{step.date ? formatLocalDate(step.date, locale) : m.apps_timeline_done()}
					{:else}
						{m.apps_timeline_upcoming()}
					{/if}
				</span>
				{#if current}
					<div
						class="mt-2 flex flex-col items-start gap-2 rounded-shape-md bg-surface-container-low p-3"
						data-testid="application-next-step"
					>
						<svelte:element this={`h${headingLevel}`} class="text-label-lg text-on-surface">
							{m.apps_next_title()}
						</svelte:element>
						<p class="text-body-md text-on-surface-variant">{next.text()}</p>
						{#if next.link}
							<a
								href={resolve(localized(next.link.href))}
								class={buttonVariants({ variant: 'outline', size: 'sm', class: 'max-sm:min-h-11' })}
							>
								{next.link.label()}
							</a>
						{/if}
					</div>
				{/if}
			</div>
		</li>
	{/each}
</ol>
