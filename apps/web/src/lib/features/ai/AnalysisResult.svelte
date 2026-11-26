<script lang="ts">
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { bySeverity, priorityLabel, suggestionTypeLabel } from './labels';
	import ScoreGauge from './ScoreGauge.svelte';
	import type { ResumeAnalysis } from './types';

	/**
	 * One resume analysis: the score gauge and breakdown (FR-612), suggestions by severity
	 * (FR-613), found and missing keywords (FR-614) and format issues (FR-615).
	 */
	let { analysis }: { analysis: ResumeAnalysis } = $props();

	const locale = getLocale();
	const groups = $derived(bySeverity(analysis.suggestions));
	const breakdown = $derived([
		{ label: m.ai_breakdown_keywords(), value: analysis.score_breakdown.keywords, max: 40 },
		{ label: m.ai_breakdown_sections(), value: analysis.score_breakdown.sections, max: 25 },
		{ label: m.ai_breakdown_format(), value: analysis.score_breakdown.format, max: 20 },
		{ label: m.ai_breakdown_length(), value: analysis.score_breakdown.length, max: 15 }
	]);
	const severityTone = {
		high: 'border-destructive/40 bg-destructive/5',
		medium: 'border-warning/40 bg-warning/5',
		low: 'border-border bg-muted/40'
	} as const;
</script>

<section class="flex flex-col gap-4" aria-label={m.ai_score_label()} data-testid="analysis-result">
	<Card.Root>
		<Card.Content class="flex flex-col items-center gap-6 sm:flex-row sm:items-start">
			<ScoreGauge score={analysis.ats_score} />
			<div class="flex w-full min-w-0 flex-1 flex-col gap-3">
				<div class="flex flex-col gap-0.5">
					<p class="font-semibold break-words" data-testid="analysis-file">
						{m.ai_resume_of({ file: analysis.resume_file_name })}
					</p>
					<p class="text-xs text-muted-foreground">
						{m.ai_analyzed_at({ date: formatLocalDate(analysis.analyzed_at, locale) })} ·
						{m.ai_generated_in({
							language: analysis.language === 'en' ? m.ai_language_en() : m.ai_language_id()
						})}
					</p>
				</div>
				<h2 class="text-sm font-semibold">{m.ai_breakdown_title()}</h2>
				<dl class="grid grid-cols-1 gap-2 sm:grid-cols-2" data-testid="score-breakdown">
					{#each breakdown as b (b.label)}
						<div class="flex flex-col gap-1">
							<div class="flex justify-between text-sm">
								<dt>{b.label}</dt>
								<dd class="font-medium">{m.ai_breakdown_value({ value: b.value, max: b.max })}</dd>
							</div>
							<div class="h-2 rounded-full bg-muted" aria-hidden="true">
								<div
									class="h-2 rounded-full bg-primary"
									style:width={`${Math.round((100 * b.value) / b.max)}%`}
								></div>
							</div>
						</div>
					{/each}
				</dl>
			</div>
		</Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header><Card.Title><h2>{m.ai_suggestions_title()}</h2></Card.Title></Card.Header>
		<Card.Content class="flex flex-col gap-4" data-testid="suggestions">
			{#if groups.length === 0}
				<p class="text-sm text-muted-foreground">{m.ai_suggestions_empty()}</p>
			{/if}
			{#each groups as g (g.severity)}
				<div class="flex flex-col gap-2">
					<h3 class="text-sm font-semibold">
						{m.ai_priority_group({ priority: priorityLabel(g.severity) })}
					</h3>
					<ul class="flex flex-col gap-2">
						{#each g.items as s, i (`${g.severity}-${i}`)}
							<li
								class={['rounded-lg border p-3', severityTone[g.severity]]}
								data-testid="suggestion"
								data-severity={g.severity}
							>
								<div class="flex flex-wrap items-center gap-2">
									<Badge variant="outline">{suggestionTypeLabel(s.type)}</Badge>
									<span class="font-medium break-words">{s.message}</span>
								</div>
								<p class="mt-1 text-sm break-words text-muted-foreground">{s.suggestion}</p>
							</li>
						{/each}
					</ul>
				</div>
			{/each}
		</Card.Content>
	</Card.Root>

	<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
		<Card.Root>
			<Card.Header><Card.Title><h2>{m.ai_keywords_title()}</h2></Card.Title></Card.Header>
			<Card.Content class="flex flex-col gap-3">
				<div class="flex flex-col gap-2">
					<h3 class="text-sm font-semibold">{m.ai_keywords_found()}</h3>
					<div class="flex flex-wrap gap-1.5" data-testid="keywords-found">
						{#each analysis.keywords_found as k (k)}
							<Badge>{k}</Badge>
						{:else}
							<span class="text-sm text-muted-foreground">{m.ai_keywords_none()}</span>
						{/each}
					</div>
				</div>
				<div class="flex flex-col gap-2">
					<h3 class="text-sm font-semibold">{m.ai_keywords_missing()}</h3>
					<div class="flex flex-wrap gap-1.5" data-testid="keywords-missing">
						{#each analysis.keywords_missing as k (k)}
							<Badge variant="outline">{k}</Badge>
						{:else}
							<span class="text-sm text-muted-foreground">{m.ai_keywords_none()}</span>
						{/each}
					</div>
				</div>
			</Card.Content>
		</Card.Root>

		<Card.Root>
			<Card.Header><Card.Title><h2>{m.ai_format_title()}</h2></Card.Title></Card.Header>
			<Card.Content>
				{#if analysis.format_issues.length === 0}
					<p class="text-sm text-muted-foreground">{m.ai_format_none()}</p>
				{:else}
					<ul class="flex list-disc flex-col gap-1 pl-5 text-sm" data-testid="format-issues">
						{#each analysis.format_issues as issue, i (i)}
							<li class="break-words">{issue}</li>
						{/each}
					</ul>
				{/if}
			</Card.Content>
		</Card.Root>
	</div>
</section>
