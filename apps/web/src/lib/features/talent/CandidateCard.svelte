<script lang="ts">
	import BadgeCheckIcon from '@lucide/svelte/icons/badge-check';
	import MapPinIcon from '@lucide/svelte/icons/map-pin';
	import { resolve } from '$app/paths';
	import * as Avatar from '#lib/components/ui/avatar/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { initialsOf } from '#lib/features/profile/form.js';
	import { levelLabel } from '#lib/features/profile/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import type { TalentCandidate } from './types';

	/** One talent pool candidate (FR-361): who they are, their skills and the two actions. */
	let {
		candidate,
		oninvite
	}: { candidate: TalentCandidate; oninvite: (c: TalentCandidate) => void } = $props();

	const SKILLS_SHOWN = 6;
	const shown = $derived(candidate.skills.slice(0, SKILLS_SHOWN));
	const more = $derived(candidate.skills.length - shown.length);
</script>

<li class="flex min-w-0 flex-col gap-4 rounded-xl border p-4" data-testid="talent-candidate">
	<div class="flex items-start gap-3">
		<Avatar.Root class="size-12 shrink-0">
			{#if candidate.avatar_url}
				<Avatar.Image src={candidate.avatar_url} alt="" />
			{/if}
			<Avatar.Fallback>{initialsOf(candidate.full_name)}</Avatar.Fallback>
		</Avatar.Root>
		<div class="flex min-w-0 flex-1 flex-col gap-1">
			<h2 class="truncate text-lg font-semibold" data-testid="talent-candidate-name">
				{candidate.full_name}
			</h2>
			{#if candidate.headline}
				<p class="text-sm text-muted-foreground">{candidate.headline}</p>
			{/if}
			<div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground">
				{#if candidate.location_city}
					<span class="flex items-center gap-1">
						<MapPinIcon class="size-4" aria-hidden="true" />
						{candidate.location_city}
					</span>
				{/if}
				<span>{m.talent_completeness({ value: candidate.profile_completeness })}</span>
			</div>
		</div>
		<div class="flex shrink-0 flex-col items-end gap-1 text-right">
			<span class="text-xs text-muted-foreground">{m.talent_ats_label()}</span>
			<span class="text-xl font-bold" data-testid="talent-candidate-ats">
				{candidate.ats_score ?? '—'}
			</span>
		</div>
	</div>
	{#if shown.length > 0}
		<ul class="flex flex-wrap gap-2" aria-label={m.talent_skills_label()}>
			{#each shown as s (s.skill_id)}
				<li>
					<Badge variant={s.verified ? 'default' : 'secondary'} class="gap-1">
						{#if s.verified}
							<BadgeCheckIcon class="size-3" aria-label={m.talent_skill_verified()} />
						{/if}
						{s.name} · {levelLabel(s.level)}
					</Badge>
				</li>
			{/each}
			{#if more > 0}
				<li><Badge variant="outline">{m.talent_skills_more({ count: more })}</Badge></li>
			{/if}
		</ul>
	{:else}
		<p class="text-sm text-muted-foreground">{m.talent_no_skills()}</p>
	{/if}
	<div class="flex flex-wrap justify-end gap-2">
		<a
			href={resolve(localized(`/employer/talent/${candidate.user_id}`))}
			class={buttonVariants({ variant: 'outline', size: 'sm' })}
		>
			{m.talent_view_profile()}
		</a>
		<Button size="sm" onclick={() => oninvite(candidate)} data-testid="talent-invite">
			{m.talent_invite()}
		</Button>
	</div>
</li>
