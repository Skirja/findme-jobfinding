<script lang="ts">
	import { ShapeIcon } from '#lib/components/shape/index.js';
	import type { ShapeName } from '#lib/design/shapes/index.js';
	import { m } from '#lib/paraglide/messages.js';

	/**
	 * "Cara kerja" (UI-01, design §B.3): three steps marked Circle → Pentagon → SoftBurst, the
	 * same markers the application timeline uses. The number sits beside the shape, never on it.
	 */
	type Step = { title: () => string; body: () => string; shape: ShapeName; ink: string };

	const steps: Step[] = [
		{
			title: m.home_how_profile_title,
			body: m.home_how_profile_body,
			shape: 'Circle',
			ink: 'text-primary'
		},
		{
			title: m.home_how_search_title,
			body: m.home_how_search_body,
			shape: 'Pentagon',
			ink: 'text-on-secondary-container'
		},
		{
			title: m.home_how_apply_title,
			body: m.home_how_apply_body,
			shape: 'SoftBurst',
			ink: 'text-tertiary'
		}
	];
</script>

<section aria-labelledby="home-how" class="flex flex-col gap-6">
	<h2 id="home-how" class="text-title-lg text-balance sm:text-headline-sm">
		{m.home_how_title()}
	</h2>
	<ol class="grid gap-6 md:grid-cols-3">
		{#each steps as step, i (step.shape)}
			<li class="flex flex-col gap-3">
				<div class="flex items-center gap-3">
					<ShapeIcon shape={step.shape} size={48} class={step.ink} />
					<span class="text-title-lg text-on-surface-variant tabular-nums" aria-hidden="true">
						{i + 1}
					</span>
				</div>
				<h3 class="text-title-md">{step.title()}</h3>
				<p class="text-body-md text-on-surface-variant">{step.body()}</p>
			</li>
		{/each}
	</ol>
</section>
