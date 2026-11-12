<script lang="ts">
	import { page } from '$app/state';
	import CandidateProfilePage from '#lib/features/talent/CandidateProfilePage.svelte';
</script>

{#key page.params.user_id}
	<CandidateProfilePage userId={page.params.user_id ?? ''} />
{/key}
