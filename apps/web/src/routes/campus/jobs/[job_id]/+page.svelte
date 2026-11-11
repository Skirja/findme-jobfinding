<script lang="ts">
	import { page } from '$app/state';
	import JobEditPage from '#lib/features/jobs-manage/JobEditPage.svelte';
</script>

{#key page.params.job_id}
	<JobEditPage jobId={page.params.job_id} area="campus" />
{/key}
