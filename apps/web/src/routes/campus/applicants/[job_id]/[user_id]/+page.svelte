<script lang="ts">
	import { page } from '$app/state';
	import ApplicantProfilePage from '#lib/features/applications/ApplicantProfilePage.svelte';
</script>

{#key page.params.user_id}
	<ApplicantProfilePage
		jobId={page.params.job_id ?? ''}
		userId={page.params.user_id ?? ''}
		area="campus"
	/>
{/key}
