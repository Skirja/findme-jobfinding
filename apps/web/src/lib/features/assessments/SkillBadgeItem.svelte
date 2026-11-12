<script lang="ts">
	import AwardIcon from '@lucide/svelte/icons/award';
	import BadgeCheckIcon from '@lucide/svelte/icons/badge-check';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';

	/**
	 * One skill badge as the web draws it (no badge image, ADR-0026 §5): the skill, the score
	 * and the issue date. `verified` is shown only when known (the seeker's own badges).
	 */
	let {
		name,
		score,
		issuedAt,
		verified
	}: { name: string; score: number; issuedAt: string; verified?: boolean } = $props();

	const locale = getLocale();
</script>

<div class="flex items-center gap-3 rounded-xl border p-3" data-testid="skill-badge">
	<span
		class="flex size-10 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary"
	>
		<AwardIcon class="size-5" aria-hidden="true" />
	</span>
	<div class="flex min-w-0 flex-col">
		<span class="font-semibold break-words" data-testid="skill-badge-name">{name}</span>
		<span class="text-xs text-muted-foreground">
			<span data-testid="skill-badge-score">{m.assess_badge_score({ score })}</span>
			· {m.assess_badge_issued({ date: formatLocalDate(issuedAt, locale) })}
		</span>
		{#if verified === true}
			<span class="flex items-center gap-1 text-xs text-emerald-700 dark:text-emerald-400">
				<BadgeCheckIcon class="size-3.5" aria-hidden="true" />{m.assess_badge_verified()}
			</span>
		{:else if verified === false}
			<span class="text-xs text-muted-foreground">{m.assess_badge_pending()}</span>
		{/if}
	</div>
</div>
