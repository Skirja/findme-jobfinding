<script lang="ts">
	import CheckIcon from '@lucide/svelte/icons/check';
	import XIcon from '@lucide/svelte/icons/x';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { statusLabel, timeline } from './status';
	import type { ApplicationStatus } from './types';

	/** The pipeline stages of an application, with the dates that are known (FR-335). */
	let {
		status,
		appliedAt,
		statusUpdatedAt
	}: { status: ApplicationStatus; appliedAt: string; statusUpdatedAt: string } = $props();

	const steps = $derived(timeline(status, appliedAt, statusUpdatedAt));
	const locale = getLocale();
</script>

<ol class="flex flex-col" aria-label={m.apps_timeline()} data-testid="application-timeline">
	{#each steps as step, i (step.status)}
		<li
			class="relative flex gap-3 pb-6 last:pb-0"
			data-state={step.state}
			data-status={step.status}
			aria-current={step.state === 'current' ? 'step' : undefined}
		>
			{#if i < steps.length - 1}
				<span
					class={[
						'absolute top-7 left-3.5 h-[calc(100%-1.75rem)] w-px',
						step.state === 'done' ? 'bg-primary' : 'bg-border'
					]}
					aria-hidden="true"
				></span>
			{/if}
			<span
				class={[
					'flex size-7 shrink-0 items-center justify-center rounded-full border text-xs font-semibold',
					step.state === 'done' && 'border-primary bg-primary text-primary-foreground',
					step.state === 'current' &&
						(step.status === 'rejected'
							? 'border-destructive bg-destructive text-white dark:text-background'
							: 'border-primary bg-background text-primary ring-3 ring-primary/30'),
					step.state === 'upcoming' && 'border-border bg-background text-muted-foreground'
				]}
				aria-hidden="true"
			>
				{#if step.state === 'done'}
					<CheckIcon class="size-4" />
				{:else if step.status === 'rejected'}
					<XIcon class="size-4" />
				{:else}
					{i + 1}
				{/if}
			</span>
			<div class="flex flex-col gap-0.5 pt-1">
				<span class={['text-sm font-medium', step.state === 'upcoming' && 'text-muted-foreground']}>
					{statusLabel(step.status)}
				</span>
				<span class="text-xs text-muted-foreground">
					{#if step.state === 'current'}
						{m.apps_timeline_current()}{step.date ? ` · ${formatLocalDate(step.date, locale)}` : ''}
					{:else if step.state === 'done'}
						{step.date ? formatLocalDate(step.date, locale) : m.apps_timeline_done()}
					{:else}
						{m.apps_timeline_upcoming()}
					{/if}
				</span>
			</div>
		</li>
	{/each}
</ol>
