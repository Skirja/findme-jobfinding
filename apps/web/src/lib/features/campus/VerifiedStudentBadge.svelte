<script lang="ts">
	import BadgeCheckIcon from '@lucide/svelte/icons/badge-check';
	import { m } from '#lib/paraglide/messages.js';
	import type { VerifiedCampus } from './types';

	/**
	 * The "Verified Student" badge of a seeker a campus verified (FR-804). A campus that no admin
	 * verified (FR-228) gets a muted badge that says so, so a self-declared campus cannot pass
	 * for a real one (ADR-0022).
	 */
	let { campuses }: { campuses: VerifiedCampus[] } = $props();
</script>

{#each campuses as c (c.organization_id)}
	{#if c.campus_verified}
		<span
			class="inline-flex items-center gap-1 rounded-full border border-primary/30 bg-primary/10 px-2.5 py-0.5 text-xs font-semibold text-primary"
			data-testid="verified-student-badge"
		>
			<BadgeCheckIcon class="size-3.5" aria-hidden="true" />
			{c.name ? m.campus_badge({ campus: c.name }) : m.campus_badge_unnamed()}
		</span>
	{:else}
		<span
			class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-xs font-semibold text-muted-foreground"
			data-testid="verified-student-badge"
		>
			{c.name
				? m.campus_badge_unverified_campus({ campus: c.name })
				: m.campus_badge_unverified_unnamed()}
		</span>
	{/if}
{/each}
