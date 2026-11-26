<script lang="ts">
	import ExternalLinkIcon from '@lucide/svelte/icons/external-link';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { levelLabel } from '#lib/features/profile/labels.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { priorityLabel, resourceTypeLabel, safeUrl } from './labels';
	import type { CareerPath, Resource } from './types';

	/**
	 * One career guide: current and gap skills with priority and time (FR-622), the step path
	 * (FR-623) and learning resources (FR-624).
	 */
	let { path }: { path: CareerPath } = $props();

	const locale = getLocale();
	const priorityTone = {
		high: 'border-destructive/40 text-destructive',
		medium: 'border-warning/40 text-warning',
		low: 'text-muted-foreground'
	} as const;
</script>

{#snippet resource(r: Resource)}
	{@const href = safeUrl(r.url)}
	<li class="flex flex-wrap items-center gap-2 text-sm">
		<Badge variant="outline">{resourceTypeLabel(r.type)}</Badge>
		{#if href}
			<a
				{href}
				target="_blank"
				rel="external noopener noreferrer"
				class="inline-flex min-h-6 items-center gap-1 break-all text-primary underline-offset-4 hover:underline"
			>
				{r.title}
				<ExternalLinkIcon class="size-3.5 shrink-0" aria-hidden="true" />
			</a>
		{:else}
			<span class="break-words">{r.title}</span>
		{/if}
	</li>
{/snippet}

<section class="flex flex-col gap-4" aria-label={path.target_role} data-testid="career-result">
	<div class="flex flex-col gap-0.5">
		<h2 class="text-xl font-bold break-words" data-testid="career-role">
			{m.ai_career_for({ role: path.target_role })}
		</h2>
		<p class="text-xs text-muted-foreground">
			{m.ai_generated_at({ date: formatLocalDate(path.generated_at, locale) })} ·
			{m.ai_generated_in({
				language: path.language === 'en' ? m.ai_language_en() : m.ai_language_id()
			})}
		</p>
	</div>

	<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
		<Card.Root>
			<Card.Header><Card.Title><h3>{m.ai_career_current()}</h3></Card.Title></Card.Header>
			<Card.Content>
				<div class="flex flex-wrap gap-1.5" data-testid="career-current">
					{#each path.current_skills as s (s.name)}
						<Badge variant="secondary">{s.name} · {levelLabel(s.level)}</Badge>
					{:else}
						<span class="text-sm text-muted-foreground">{m.ai_career_current_none()}</span>
					{/each}
				</div>
			</Card.Content>
		</Card.Root>

		<Card.Root>
			<Card.Header><Card.Title><h3>{m.ai_career_gap()}</h3></Card.Title></Card.Header>
			<Card.Content>
				{#if path.gap_skills.length === 0}
					<p class="text-sm text-muted-foreground">{m.ai_career_gap_none()}</p>
				{:else}
					<ul class="flex flex-col divide-y" data-testid="career-gap">
						{#each path.gap_skills as g (g.name)}
							<li class="flex flex-wrap items-center justify-between gap-2 py-2">
								<span class="font-medium break-words">{g.name}</span>
								<span class="flex items-center gap-2 text-xs">
									<Badge variant="outline" class={priorityTone[g.priority]}>
										{priorityLabel(g.priority)}
									</Badge>
									<span class="text-muted-foreground">{g.estimated_time}</span>
								</span>
							</li>
						{/each}
					</ul>
				{/if}
			</Card.Content>
		</Card.Root>
	</div>

	<Card.Root>
		<Card.Header><Card.Title><h3>{m.ai_career_path()}</h3></Card.Title></Card.Header>
		<Card.Content>
			<ol class="flex flex-col gap-4" data-testid="career-steps">
				{#each path.suggested_path as s (s.step)}
					<li class="flex gap-3">
						<span
							class="flex size-8 shrink-0 items-center justify-center rounded-full bg-primary text-sm font-bold text-primary-foreground"
							aria-hidden="true">{s.step}</span
						>
						<div class="flex min-w-0 flex-col gap-1">
							<h4 class="font-semibold break-words">
								<span class="sr-only">{m.ai_career_step({ step: s.step })}: </span>{s.title}
							</h4>
							<p class="text-sm break-words text-muted-foreground">{s.description}</p>
							<p class="text-xs">{m.ai_career_estimate({ time: s.estimated_time })}</p>
							{#if s.resources.length > 0}
								<ul class="mt-1 flex flex-col gap-1">
									{#each s.resources as r, i (i)}
										{@render resource(r)}
									{/each}
								</ul>
							{/if}
						</div>
					</li>
				{/each}
			</ol>
		</Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header><Card.Title><h3>{m.ai_career_resources()}</h3></Card.Title></Card.Header>
		<Card.Content>
			{#if path.resources.length === 0}
				<p class="text-sm text-muted-foreground">{m.ai_career_resources_none()}</p>
			{:else}
				<ul class="flex flex-col gap-2" data-testid="career-resources">
					{#each path.resources as r, i (i)}
						{@render resource(r)}
					{/each}
				</ul>
			{/if}
		</Card.Content>
	</Card.Root>
</section>
