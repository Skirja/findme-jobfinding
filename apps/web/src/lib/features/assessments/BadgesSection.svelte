<script lang="ts">
	import { resolve } from '$app/paths';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import SectionCard from '#lib/features/profile/SectionCard.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { assessmentErrorMessage } from './errors';
	import { createBadgesQuery } from './queries';
	import SkillBadgeItem from './SkillBadgeItem.svelte';

	/**
	 * The seeker's skill badges (FR-637), newest first. `showCta` links an empty list to the
	 * assessments page (left out on that page itself).
	 */
	let { showCta = true }: { showCta?: boolean } = $props();

	const badges = createBadgesQuery();
</script>

<SectionCard id="badges" title={m.assess_badges_title()} description={m.assess_badges_hint()}>
	{#if badges.isPending}
		<Loading rows={2} />
	{:else if badges.isError}
		<ErrorState title={assessmentErrorMessage(badges.error)} retry={() => badges.refetch()} />
	{:else if badges.data.length === 0}
		<Empty title={m.assess_badges_empty_title()} description={m.assess_badges_empty_body()}>
			{#snippet action()}
				{#if showCta}
					<a href={resolve(localized('/seeker/assessments'))} class={buttonVariants()}
						>{m.assess_badges_cta()}</a
					>
				{/if}
			{/snippet}
		</Empty>
	{:else}
		<ul class="grid gap-3 sm:grid-cols-2" aria-label={m.assess_badges_title()} data-testid="badges">
			{#each badges.data as b (b.id)}
				<li>
					<SkillBadgeItem
						name={b.skill.name}
						score={b.score}
						issuedAt={b.issued_at}
						verified={b.skill_verified}
					/>
				</li>
			{/each}
		</ul>
	{/if}
</SectionCard>
