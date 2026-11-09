<script lang="ts">
	import BadgeCheckIcon from '@lucide/svelte/icons/badge-check';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import type { OrganizationType } from './types';

	/** The verified badge by organization type (FR-228); render it only when verified. */
	let { type }: { type: OrganizationType } = $props();
</script>

<Badge variant="secondary" class="gap-1" data-testid="verified-badge">
	<BadgeCheckIcon class="size-3.5 text-primary" aria-hidden="true" />
	{type === 'company' ? m.org_verified_badge_company() : m.org_verified_badge_campus()}
</Badge>
