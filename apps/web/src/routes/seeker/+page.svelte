<script lang="ts">
	import SeekerDashboard from '#lib/features/profile/dashboard/SeekerDashboard.svelte';
	import RecommendationsWidget from '#lib/features/recommendations/RecommendationsWidget.svelte';
	import InvitationsWidget from '#lib/features/talent/InvitationsWidget.svelte';
	import { m } from '#lib/paraglide/messages.js';
</script>

<svelte:head>
	<title>{m.area_seeker_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<div>
		<SeekerDashboard />
	</div>
	<InvitationsWidget />
	<RecommendationsWidget />
</div>
