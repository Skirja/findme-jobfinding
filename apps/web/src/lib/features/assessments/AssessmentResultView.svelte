<script lang="ts">
	import { resolve } from '$app/paths';
	import AwardIcon from '@lucide/svelte/icons/award';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { attemptsLeft } from './labels';
	import type { AssessmentResult } from './types';

	/**
	 * The graded attempt (FR-633–FR-636): score against the pass score, the correct answers, the
	 * badge when this submission issued it and whether the profile skill is verified yet.
	 */
	let { result, onRetry }: { result: AssessmentResult; onRetry: () => void } = $props();

	const left = $derived(attemptsLeft(result));
</script>

<section
	class="flex flex-col gap-4 rounded-xl border p-6"
	aria-labelledby="assess-result-title"
	data-testid="assess-result"
	data-passed={result.passed ? 'true' : 'false'}
>
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h2 id="assess-result-title" class="text-xl font-semibold">{m.assess_result_title()}</h2>
		<Badge variant={result.passed ? 'default' : 'secondary'} data-testid="assess-result-status">
			{result.passed ? m.assess_result_passed() : m.assess_result_failed()}
		</Badge>
	</div>
	<div class="flex flex-col gap-1">
		<p class="text-4xl font-extrabold" data-testid="assess-result-score">
			{m.assess_result_score({ score: result.score })}
		</p>
		<p class="text-sm text-muted-foreground">
			{m.assess_result_pass_score({ score: result.pass_score })} ·
			<span data-testid="assess-result-correct"
				>{m.assess_result_correct({
					correct: result.correct_count,
					total: result.question_count
				})}</span
			>
		</p>
	</div>

	{#if result.passed}
		{#if result.badge_issued && result.badge}
			<p class="flex items-center gap-2 font-medium" data-testid="assess-result-badge">
				<AwardIcon class="size-5 text-primary" aria-hidden="true" />
				{m.assess_result_badge({ skill: result.badge.skill.name })}
			</p>
		{/if}
		<p class="text-sm" data-testid="assess-result-verified">
			{result.skill_verified ? m.assess_result_verified() : m.assess_result_pending()}
		</p>
		<a
			href={resolve(localized('/seeker/profile#badges'))}
			class={[buttonVariants(), 'min-h-11 self-start sm:min-h-9']}
			data-testid="assess-view-badges"
		>
			{m.assess_view_badges()}
		</a>
	{:else}
		<p class="text-sm text-muted-foreground" data-testid="assess-result-attempts">
			{left > 0 ? m.assess_result_attempts_left({ count: left }) : m.assess_result_no_attempts()}
		</p>
		<div class="flex flex-wrap gap-2">
			{#if left > 0}
				<Button class="min-h-11 sm:min-h-9" onclick={onRetry} data-testid="assess-try-again">
					{m.assess_try_again()}
				</Button>
			{/if}
			<a
				href={resolve(localized('/seeker/assessments'))}
				class={[buttonVariants({ variant: 'outline' }), 'min-h-11 sm:min-h-9']}
			>
				{m.assess_back()}
			</a>
		</div>
	{/if}
</section>
