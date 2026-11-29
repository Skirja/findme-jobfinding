<script lang="ts">
	// Test-only host for PlanCards (TC-UX-701): the billing page's actions snippet, which offers
	// nothing on the live plan. Never import it from app code.
	import PlanCards from './PlanCards.svelte';
	import type { Plan } from './types';

	let { plans, currentSlug }: { plans: Plan[]; currentSlug: string } = $props();
</script>

<PlanCards {plans} {currentSlug}>
	{#snippet actions(plan)}
		{#if plan.slug !== currentSlug}
			<button type="button">Berlangganan</button>
		{/if}
	{/snippet}
</PlanCards>
