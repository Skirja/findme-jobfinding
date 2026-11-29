<script lang="ts">
	import type { Attachment } from 'svelte/attachments';
	import BadgeCheckIcon from '@lucide/svelte/icons/badge-check';
	import MapPinIcon from '@lucide/svelte/icons/map-pin';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import * as Avatar from '#lib/components/ui/avatar/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { initialsOf } from '#lib/features/profile/form.js';
	import { levelLabel } from '#lib/features/profile/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import type { TalentCandidate } from './types';

	/**
	 * One talent pool candidate (FR-361): who they are, their skills and the two visible actions,
	 * "Lihat profil" and "Undang melamar". There is no overlay button over the content (U3/U4
	 * a11y findings): a pointer click on the card's own surface also opens the profile, while
	 * keyboard and assistive tech use the profile link.
	 */
	let {
		candidate,
		oninvite
	}: { candidate: TalentCandidate; oninvite: (c: TalentCandidate) => void } = $props();

	const SKILLS_SHOWN = 6;
	const shown = $derived(candidate.skills.slice(0, SKILLS_SHOWN));
	const more = $derived(candidate.skills.length - shown.length);
	const profileHref = $derived(resolve(localized(`/employer/talent/${candidate.user_id}`)));

	/** Clicks on links, buttons and fields, and a drag that selects text, keep their own meaning. */
	const openOnClick: Attachment<HTMLElement> = (card) => {
		const click = (e: MouseEvent) => {
			if (e.defaultPrevented || e.button !== 0) return;
			if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
			if (e.target instanceof Element && e.target.closest('a, button, input, select, textarea'))
				return;
			if (window.getSelection()?.isCollapsed === false) return;
			void goto(profileHref);
		};
		card.addEventListener('click', click);
		return () => card.removeEventListener('click', click);
	};
</script>

<li
	{@attach openOnClick}
	class="flex min-w-0 cursor-pointer flex-col gap-4 rounded-shape-lg border border-outline-variant p-4 transition-colors duration-(--dur-effects-fast) ease-effects hover:bg-on-surface/5"
	data-testid="talent-candidate"
>
	<div class="flex items-start gap-3">
		<Avatar.Root class="size-12 shrink-0">
			{#if candidate.avatar_url}
				<Avatar.Image src={candidate.avatar_url} alt="" />
			{/if}
			<Avatar.Fallback>{initialsOf(candidate.full_name)}</Avatar.Fallback>
		</Avatar.Root>
		<div class="flex min-w-0 flex-1 flex-col gap-1">
			<h3 class="text-title-lg break-words text-on-surface" data-testid="talent-candidate-name">
				{candidate.full_name}
			</h3>
			{#if candidate.headline}
				<p class="text-body-md text-on-surface-variant">{candidate.headline}</p>
			{/if}
			<div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-body-sm text-on-surface-variant">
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
			<span class="text-label-md text-on-surface-variant">{m.talent_ats_label()}</span>
			<span class="text-title-lg text-on-surface tabular-nums" data-testid="talent-candidate-ats">
				{candidate.ats_score ?? '—'}
			</span>
		</div>
	</div>
	{#if shown.length > 0}
		<ul class="flex flex-wrap gap-2" aria-label={m.talent_skills_label()}>
			{#each shown as s (s.skill_id)}
				<li>
					<Badge variant={s.verified ? 'primary' : 'secondary'} class="gap-1">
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
		<p class="text-body-sm text-on-surface-variant">{m.talent_no_skills()}</p>
	{/if}
	<div class="mt-auto flex flex-wrap justify-end gap-2">
		<a href={profileHref} class={buttonVariants({ variant: 'outline', size: 'sm' })}>
			{m.talent_view_profile()}
		</a>
		<Button size="sm" onclick={() => oninvite(candidate)} data-testid="talent-invite">
			{m.talent_invite()}
		</Button>
	</div>
</li>
