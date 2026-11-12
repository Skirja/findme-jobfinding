<script lang="ts">
	import { resolve } from '$app/paths';
	import ChartNoAxesColumnIcon from '@lucide/svelte/icons/chart-no-axes-column';
	import { Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { priorityLabel } from '#lib/features/ai/labels.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { skillGapErrorMessage } from './errors';
	import { createJobSkillGapQuery } from './queries';

	/**
	 * The skill gap between the seeker's profile and one recommended job (FR-621 with
	 * `target_job_id`, ADR-0025 §13), loaded when the dialog opens.
	 */
	let { jobId, title }: { jobId: string; title: string } = $props();

	let open = $state(false);
	const gap = createJobSkillGapQuery(
		() => jobId,
		() => open
	);
</script>

<Dialog.Root bind:open>
	<Dialog.Trigger
		class={buttonVariants({ variant: 'ghost', size: 'sm', class: 'min-h-11 sm:min-h-8' })}
		data-testid="rec-gap-open"
	>
		<ChartNoAxesColumnIcon class="size-4" aria-hidden="true" />
		{m.rec_gap_open()}
	</Dialog.Trigger>
	<Dialog.Content data-testid="rec-gap-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.rec_gap_title()}</Dialog.Title>
			<Dialog.Description>{title}</Dialog.Description>
		</Dialog.Header>
		{#if gap.isPending}
			<Loading rows={3} />
		{:else if gap.isError}
			<FormAlert message={skillGapErrorMessage(gap.error)} />
		{:else}
			{@const g = gap.data}

			{#if g.required_skills.length === 0}
				<p class="text-sm text-muted-foreground" data-testid="rec-gap-no-skills">
					{m.rec_gap_no_skills()}
				</p>
			{:else}
				<p class="text-sm" data-testid="rec-gap-percent">
					{m.rec_gap_matched({ percent: g.matched_percentage })}
				</p>
			{/if}
			{#if g.required_skills.length > 0 && g.gap_skills.length === 0}
				<p class="text-sm text-muted-foreground" data-testid="rec-gap-none">{m.rec_gap_none()}</p>
			{:else if g.gap_skills.length > 0}
				<ul class="flex flex-col gap-2 text-sm" data-testid="rec-gap-list">
					{#each g.gap_skills as item (item.skill)}
						<li class="flex flex-wrap items-center justify-between gap-2 rounded-lg border p-2">
							<span class="font-medium">{item.skill}</span>
							<span class="flex items-center gap-2 text-muted-foreground">
								<Badge variant={item.priority === 'high' ? 'default' : 'secondary'}
									>{priorityLabel(item.priority)}</Badge
								>
								{item.estimated_time}
							</span>
						</li>
					{/each}
				</ul>
			{/if}
			<a
				href={resolve(localized('/seeker/ai/career'))}
				class={buttonVariants({ variant: 'link', class: 'min-h-11 justify-start px-0 sm:min-h-8' })}
				>{m.rec_gap_career()}</a
			>
		{/if}
	</Dialog.Content>
</Dialog.Root>
