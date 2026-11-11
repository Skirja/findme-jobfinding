<script lang="ts">
	import { page } from '$app/state';
	import ApplicantsPage from '#lib/features/applications/ApplicantsPage.svelte';
</script>

{#key page.params.job_id}
	<ApplicantsPage jobId={page.params.job_id ?? ''} area="campus" />
{/key}
