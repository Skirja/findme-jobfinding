<script lang="ts">
	import BadgeCheckIcon from '@lucide/svelte/icons/badge-check';
	import { m } from '#lib/paraglide/messages.js';
	import type { VerifiedCampus } from './types';

	/** The "Verified Student" badge of a seeker a campus verified (FR-804). */
	let { campuses }: { campuses: VerifiedCampus[] } = $props();
</script>

{#each campuses as c (c.organization_id)}
	<span
		class="inline-flex items-center gap-1 rounded-full border border-primary/30 bg-primary/10 px-2.5 py-0.5 text-xs font-semibold text-primary"
		data-testid="verified-student-badge"
	>
		<BadgeCheckIcon class="size-3.5" aria-hidden="true" />
		{c.name ? m.campus_badge({ campus: c.name }) : m.campus_badge_unnamed()}
	</span>
{/each}
