<script lang="ts">
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import CircleDashedIcon from '@lucide/svelte/icons/circle-dashed';
	import Clock3Icon from '@lucide/svelte/icons/clock-3';
	import { resolve } from '$app/paths';
	import { ProgressShape } from '#lib/components/shape/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { onboardingProgress, type OnboardingKey, type OnboardingStep } from './model';

	/**
	 * "Mulai di FINDME" (design doc §B.9, H-07): the onboarding checklist of a new organization,
	 * from real data, with the same `ProgressShape` as the seeker dashboard. Its one expressive
	 * moment is the ring's morph to a burst when every step is done (reduced motion keeps the full
	 * ring). It can be hidden; `onhide` moves focus to the button that shows it again.
	 */
	let { steps, onhide }: { steps: OnboardingStep[]; onhide: () => unknown } = $props();

	const headingId = $props.id();
	const progress = $derived(onboardingProgress(steps));

	const labels: Record<OnboardingKey, () => string> = {
		profile: m.employer_dash_onboarding_profile,
		verification: m.employer_dash_onboarding_verification,
		first_job: m.employer_dash_onboarding_first_job,
		team: m.employer_dash_onboarding_team
	};
</script>

<section
	aria-labelledby={headingId}
	class="flex flex-col gap-4 rounded-shape-xl bg-surface-container-low p-4 sm:p-5"
	data-onboarding
>
	<div class="flex items-start justify-between gap-2">
		<div class="flex items-center gap-3">
			<ProgressShape
				value={progress.percent}
				label={m.employer_dash_onboarding_label()}
				size={48}
			/>
			<div class="flex flex-col">
				<h2 id={headingId} class="text-title-lg text-on-surface">
					{m.employer_dash_onboarding_title()}
				</h2>
				<p class="text-body-md text-on-surface-variant tabular-nums">
					{m.employer_dash_onboarding_progress({ done: progress.done, total: progress.total })}
				</p>
			</div>
		</div>
		<Button
			variant="ghost"
			size="sm"
			class="-mt-1 -mr-2 shrink-0"
			data-onboarding-hide
			onclick={onhide}
		>
			<span>{m.employer_dash_onboarding_hide()}</span>
			<span class="sr-only">{m.employer_dash_onboarding_title()}</span>
		</Button>
	</div>

	{#if progress.done === progress.total}
		<p class="text-body-md text-on-surface">{m.employer_dash_onboarding_complete()}</p>
	{/if}

	<ul class="-mx-2 flex flex-col gap-1">
		{#each steps as step (step.key)}
			<li>
				{#if step.state === 'done'}
					<div class="flex min-h-12 items-center gap-3 px-2 py-2">
						<CircleCheckIcon class="size-5 shrink-0 text-primary" aria-hidden="true" />
						<span class="text-body-md text-on-surface-variant">{labels[step.key]()}</span>
						<span class="sr-only">{m.employer_dash_step_done()}</span>
					</div>
				{:else}
					<a
						href={resolve(localized(step.href))}
						class="state-layer flex min-h-12 items-center gap-3 rounded-shape-lg px-2 py-2 hover:rounded-shape-xl"
					>
						{#if step.state === 'in_review'}
							<Clock3Icon class="size-5 shrink-0 text-on-surface-variant" aria-hidden="true" />
						{:else}
							<CircleDashedIcon
								class="size-5 shrink-0 text-on-surface-variant"
								aria-hidden="true"
							/>
						{/if}
						<span class="flex min-w-0 flex-1 flex-col">
							<span class="text-title-sm text-on-surface">{labels[step.key]()}</span>
							<span class="text-body-sm text-on-surface-variant">
								{step.state === 'in_review' ? m.org_status_pending() : m.employer_dash_step_todo()}
							</span>
						</span>
						<ChevronRightIcon class="size-5 shrink-0 text-on-surface-variant" aria-hidden="true" />
					</a>
				{/if}
			</li>
		{/each}
	</ul>
</section>
